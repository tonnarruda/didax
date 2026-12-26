package literacy

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Revisão humana da leitura (PRD FL-001 §6): correção por palavra,
// expressividade e decisão. Tudo entra em Adjustments com autor e motivo, e a
// transcrição do reconhecedor nunca muda.

// WordRemove tira uma palavra a mais que o aluno não disse (invenção do
// reconhecedor). Não vale para palavra do texto.
const WordRemove AlignOp = "remover"

const maxReadWord = 60

// WordEdit corrige uma posição do alinhamento que o professor está vendo.
type WordEdit struct {
	Index int
	Op    AlignOp
	Read  string // o que o aluno leu; obrigatório na troca
}

// Alignment é o alinhamento que vale para a parte: o corrigido pelo professor
// ou, sem correção, o automático.
func (r *ReadingPartResult) Alignment(a *ReadingActivity) []AlignedWord {
	if len(r.Reviewed) > 0 {
		return slices.Clone(r.Reviewed)
	}
	// Leitura anonimizada: sem áudio e sem palavras, marcaria o texto todo como
	// omissão.
	if r.AudioKey == "" && len(r.Words) == 0 {
		return nil
	}
	return Align(TokenizeReference(a.Reference(r.Part)), withinTime(r.Words, a.TimedPart()))
}

// Revision muda a cada alteração humana: quem corrige índices de uma tela
// desatualizada recebe conflito, em vez de corrigir a palavra errada.
func (t *ReadingAttempt) Revision() int { return len(t.Adjustments) }

// reviewable confere se a leitura aceita mudança e se há motivo.
func (t *ReadingAttempt) reviewable(p ReadingPart, reason string) (*ReadingPartResult, error) {
	if t.Status == ReadingRejected {
		return nil, lessonplan.Conflict("a leitura foi rejeitada; reabra a revisão antes de mudar")
	}
	if t.Status != ReadingCompleted && t.Status != ReadingPublished {
		return nil, lessonplan.Conflict("a leitura ainda não foi medida")
	}
	if strings.TrimSpace(reason) == "" {
		return nil, lessonplan.Invalid("diga o motivo do ajuste", lessonplan.FieldError{Field: "reason", Reason: "required"})
	}
	r, ok := t.PartResult(p)
	if !ok || r.Metrics == nil {
		return nil, lessonplan.NotFound("parte não medida")
	}
	return r, nil
}

func applyWordEdit(w AlignedWord, e WordEdit) (AlignedWord, error) {
	bad := func(why string) (AlignedWord, error) {
		return w, lessonplan.Invalid(why, lessonplan.FieldError{Field: fmt.Sprintf("words[%d]", e.Index), Reason: "invalid"})
	}
	read := strings.Join(strings.Fields(e.Read), " ")
	if utf8.RuneCountInString(read) > maxReadWord {
		return bad("palavra lida longa demais")
	}
	out := AlignedWord{Op: e.Op, Ref: w.Ref, Read: read, Start: w.Start, End: w.End, Confidence: w.Confidence}
	switch e.Op {
	case OpCorrect, OpOmission, OpSubstitution:
		if w.Ref == "" {
			return bad("esta palavra não é do texto")
		}
		switch {
		case e.Op == OpCorrect:
			out.Read = strings.TrimFunc(w.Ref, func(r rune) bool { return strings.ContainsRune(".,;:!?…\"“”()", r) })
		case e.Op == OpOmission:
			out.Read = ""
		case read == "":
			return bad("diga o que o aluno leu no lugar")
		}
	case OpInsertion, OpRepetition, OpSelfCorrection:
		if w.Ref != "" {
			return bad("esta palavra é do texto")
		}
		if out.Read == "" {
			out.Read = w.Read
		}
	case WordRemove:
		if w.Ref != "" {
			return bad("palavra do texto não pode ser removida; marque como omitida")
		}
	default:
		return bad("marcação desconhecida")
	}
	return out, nil
}

func describeWord(w AlignedWord) string {
	switch {
	case w.Op == WordRemove:
		return string(WordRemove)
	case w.Ref == "" || w.Read == "":
		return string(w.Op) + " " + w.Ref + w.Read
	}
	return string(w.Op) + " " + w.Ref + " / " + w.Read
}

// ReviewWords corrige palavras de uma parte e recalcula os indicadores. Vale
// tudo ou nada: uma correção inválida não aplica as outras.
func (t *ReadingAttempt) ReviewWords(a *ReadingActivity, p ReadingPart, edits []WordEdit, revision int, by, reason string, now time.Time) error {
	r, err := t.reviewable(p, reason)
	if err != nil {
		return err
	}
	if revision != t.Revision() {
		return lessonplan.Conflict("a leitura mudou desde que você abriu; recarregue e corrija de novo")
	}
	al := r.Alignment(a)
	seen := map[int]bool{}
	var log []Adjustment
	for _, e := range edits {
		if e.Index < 0 || e.Index >= len(al) || seen[e.Index] {
			return lessonplan.Invalid("palavra inexistente ou repetida", lessonplan.FieldError{Field: "words", Reason: "invalid"})
		}
		seen[e.Index] = true
		w, err := applyWordEdit(al[e.Index], e)
		if err != nil {
			return err
		}
		log = append(log, Adjustment{At: now, By: by, Field: fmt.Sprintf("palavra:%s:%d", p, e.Index+1),
			Before: describeWord(al[e.Index]), After: describeWord(w), Reason: strings.TrimSpace(reason)})
		al[e.Index] = w
	}
	if len(log) == 0 {
		return lessonplan.Invalid("nenhuma palavra corrigida", lessonplan.FieldError{Field: "words", Reason: "required"})
	}
	r.Reviewed = slices.DeleteFunc(al, func(w AlignedWord) bool { return w.Op == WordRemove })
	r.Adjusted = false // os totais voltam a vir das palavras
	before := r.Metrics.countsLabel()
	r.Metrics.tally(reached(r.Reviewed))
	r.Metrics.rates()
	if r.Metrics.AccentDoubts == 0 {
		r.Metrics.ReviewReasons = slices.DeleteFunc(r.Metrics.ReviewReasons, func(s string) bool { return s == accentReason })
	}
	if after := r.Metrics.countsLabel(); after != before {
		log = append(log, Adjustment{At: now, By: by, Field: "contagem:" + string(p), Before: before, After: after, Reason: "recalculada pelas palavras"})
	}
	t.Adjustments = append(t.Adjustments, log...)
	t.refreshProfile(a, by, now)
	t.UpdatedAt = now
	return nil
}

// AdjustProsody troca a expressividade estimada pela avaliação do professor.
func (t *ReadingAttempt) AdjustProsody(label, by, reason string, now time.Time) error {
	r, err := t.reviewable(PartText, reason)
	if err != nil {
		return err
	}
	if !slices.Contains([]string{"baixa", "media", "boa"}, label) {
		return lessonplan.Invalid("expressividade inválida", lessonplan.FieldError{Field: "prosody_label", Reason: "invalid"})
	}
	pr := &r.Metrics.Prosody
	t.Adjustments = append(t.Adjustments, Adjustment{At: now, By: by, Field: "expressividade", Before: pr.Label, After: label, Reason: strings.TrimSpace(reason)})
	pr.Label, pr.Adjusted, t.UpdatedAt = label, true, now
	return nil
}

// Publish é a aprovação: libera os indicadores ao aluno e aos relatórios.
func (t *ReadingAttempt) Publish(by string, now time.Time) error {
	if t.Status != ReadingCompleted {
		return lessonplan.Conflict("a leitura não está pronta para publicar")
	}
	if t.ProfileNeedsConfirm {
		return lessonplan.Conflict("confirme o perfil de leitor antes de publicar")
	}
	if t.Diagnosis != nil && t.Diagnosis.Status == DiagnosisPending {
		return lessonplan.Conflict("a IA ainda está analisando esta leitura; aguarde alguns segundos")
	}
	t.decide(ReadingPublished, by, "", now)
	t.PublishedAt, t.NeedsReview = &now, false
	return nil
}

// Reject descarta o resultado: ele sai do aluno e dos relatórios, que só leem
// leituras publicadas. A gravação e as medidas ficam para a escola.
func (t *ReadingAttempt) Reject(by, reason string, now time.Time) error {
	if t.Status != ReadingCompleted && t.Status != ReadingPublished {
		return lessonplan.Conflict("só uma leitura medida pode ser rejeitada")
	}
	if strings.TrimSpace(reason) == "" {
		return lessonplan.Invalid("diga o motivo da rejeição", lessonplan.FieldError{Field: "reason", Reason: "required"})
	}
	t.decide(ReadingRejected, by, reason, now)
	t.PublishedAt, t.NeedsReview = nil, false
	return nil
}

// Reopen desfaz a rejeição: a leitura volta a esperar a decisão.
func (t *ReadingAttempt) Reopen(by string, now time.Time) error {
	if t.Status != ReadingRejected {
		return lessonplan.Conflict("a leitura não está rejeitada")
	}
	t.decide(ReadingCompleted, by, "", now)
	t.NeedsReview = true
	return nil
}

func (t *ReadingAttempt) decide(to ReadingAttemptStatus, by, reason string, now time.Time) {
	t.Adjustments = append(t.Adjustments, Adjustment{At: now, By: by, Field: "decisao", Before: string(t.Status), After: string(to), Reason: strings.TrimSpace(reason)})
	t.Status, t.UpdatedAt = to, now
}

func (t *ReadingAttempt) refreshProfile(a *ReadingActivity, by string, now time.Time) {
	if a.Kind != ReadingTest || !ProfileAppliesTo(t.Grade) {
		return
	}
	prev := t.Profile
	t.suggestProfile(a)
	if prev != t.Profile {
		t.Adjustments = append(t.Adjustments, Adjustment{At: now, By: by, Field: "perfil", Before: string(prev), After: string(t.Profile), Reason: "recalculado depois do ajuste"})
	}
}

// ----------------------------------------------------------- contagem ----

// withinTime corta o que passou dos 60 s no teste de fluência.
func withinTime(read []RecognizedWord, timed bool) []RecognizedWord {
	if !timed || len(read) == 0 {
		return read
	}
	limit := read[0].Start + TestPartSeconds
	var kept []RecognizedWord
	for _, w := range read {
		if w.Start <= limit {
			kept = append(kept, w)
		}
	}
	return kept
}

// reached corta as omissões do fim: a leitura parou ali.
func reached(al []AlignedWord) []AlignedWord {
	last := len(al)
	for last > 0 && al[last-1].Op == OpOmission {
		last--
	}
	return al[:last]
}

// tally refaz as contagens a partir do alinhamento.
func (m *ReadingMetrics) tally(al []AlignedWord) {
	m.TotalWords, m.Correct, m.Omissions, m.Substitutions, m.Insertions = 0, 0, 0, 0, 0
	m.Repetitions, m.SelfCorrections, m.Unrecognized, m.AccentDoubts = 0, 0, 0, 0
	for _, a := range al {
		switch a.Op {
		case OpCorrect:
			m.Correct++
		case OpSubstitution:
			m.Substitutions++
		case OpOmission:
			m.Omissions++
		case OpInsertion:
			m.Insertions++
		case OpRepetition:
			m.Repetitions++
		case OpSelfCorrection:
			m.SelfCorrections++
		}
		if a.LowRec {
			m.Unrecognized++
		}
		if a.Accent {
			m.AccentDoubts++
		}
		if a.Ref != "" {
			m.TotalWords++
		}
	}
}

// rates calcula velocidade e precisão das contagens (PRD §5.4: palavras
// lidas − incorretas, por minuto).
func (m *ReadingMetrics) rates() {
	errs := m.Substitutions + m.Omissions
	m.WCPM, m.Accuracy = 0, 0
	if m.DurationSeconds >= 1 {
		m.WCPM = math.Round(float64(m.TotalWords-errs)/(m.DurationSeconds/60)*10) / 10
	}
	if m.Correct+errs > 0 {
		m.Accuracy = math.Round(float64(m.Correct)/float64(m.Correct+errs)*1000) / 1000
	}
}

func (m *ReadingMetrics) countsLabel() string {
	return itoa(m.Correct) + "/" + itoa(m.Omissions) + "/" + itoa(m.Substitutions) + "/" + itoa(m.Insertions)
}
