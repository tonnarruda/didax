package literacy

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Diagnóstico da leitura: a categoria do leitor diante da referência oficial da
// série, com a análise pedagógica escrita pela IA. A IA classifica e explica; o
// sistema confere a categoria com os cortes e recusa a que os contrariar.

// ReadingLevel é a categoria do leitor.
type ReadingLevel string

const (
	LevelPreReader  ReadingLevel = "pre_leitor"
	LevelBeginner   ReadingLevel = "leitor_iniciante"
	LevelDeveloping ReadingLevel = "leitor_em_desenvolvimento"
	LevelFluent     ReadingLevel = "leitor_fluente"
	// Não são categorias do aluno: a gravação não permite avaliar, ou a série
	// não tem referência oficial.
	LevelInconclusive ReadingLevel = "inconclusivo"
	LevelNoReference  ReadingLevel = "sem_referencia"
)

// ReadingLevelLabels são os rótulos das categorias.
var ReadingLevelLabels = map[ReadingLevel]string{
	LevelPreReader: "Pré-leitor", LevelBeginner: "Leitor iniciante", LevelDeveloping: "Leitor em desenvolvimento", LevelFluent: "Leitor fluente",
	LevelInconclusive: "Inconclusivo", LevelNoReference: "Sem referência para a série",
}

// ReadingMark é a referência da série: o que separa o leitor fluente.
type ReadingMark struct {
	WCPM     float64 // palavras corretas por minuto
	Above    bool    // exige passar do número, não só atingir (CAEd: "mais de 65")
	Accuracy float64 // acima disso (estrito)
	Source   string
}

const (
	// preReaderMax: o CAEd descreve o pré-leitor como quem lê até 10 palavras em um minuto.
	preReaderMax = 10
	// developingShare separa iniciante de "em desenvolvimento". NÃO é oficial: o
	// CAEd tem uma faixa só entre o pré-leitor e o fluente. Subdivisão do DIDAX,
	// que não muda quem está apto; a validação com especialistas (V05) decide.
	developingShare = 0.5
	// markTextWords: a referência é de um minuto de leitura; texto menor mede mal o ritmo.
	markTextWords = 60

	sourceCAEd = "CAEd/UFJF, avaliação da fluência em leitura do 2º ano"
	sourcePNA  = "velocidade: MEC, Caderno da PNA (2019, p. 34); precisão: CAEd/UFJF"
)

// O 2º ano segue o CAEd, que é o teste aplicado pelas redes, e não a média da
// PNA (80), para a mesma criança não receber dois resultados.
var readingMarks = map[Grade]ReadingMark{
	"EF1": {WCPM: 60, Accuracy: 0.90, Source: sourcePNA},
	"EF2": {WCPM: 65, Above: true, Accuracy: 0.90, Source: sourceCAEd},
	"EF3": {WCPM: 90, Accuracy: 0.90, Source: sourcePNA},
	"EF4": {WCPM: 100, Accuracy: 0.90, Source: sourcePNA},
	"EF5": {WCPM: 130, Accuracy: 0.90, Source: sourcePNA},
}

// MarkFor é a referência da série; do 6º ano em diante não há.
func MarkFor(g Grade) (ReadingMark, bool) {
	m, ok := readingMarks[g]
	return m, ok
}

// SpeedMet e AccuracyMet comparam a leitura com a referência.
func (k ReadingMark) SpeedMet(wcpm float64) bool {
	return wcpm > k.WCPM || (!k.Above && wcpm == k.WCPM)
}
func (k ReadingMark) AccuracyMet(acc float64) bool { return acc > k.Accuracy }

// DevelopingFrom é a velocidade a partir da qual o leitor deixa de ser iniciante.
func (k ReadingMark) DevelopingFrom() float64 { return k.WCPM * developingShare }

// Classify aplica os cortes às medidas do texto. textWords é o tamanho do texto:
// acertar 8 de 8 palavras não é o mesmo que parar na oitava.
func (k ReadingMark) Classify(correct int, wcpm, accuracy float64, textWords int) ReadingLevel {
	switch {
	case wcpm <= preReaderMax || (correct <= preReaderMax && textWords > preReaderMax):
		return LevelPreReader
	case k.SpeedMet(wcpm) && k.AccuracyMet(accuracy):
		return LevelFluent
	case wcpm < k.DevelopingFrom():
		return LevelBeginner
	}
	return LevelDeveloping
}

// DiagnosisStatus é a situação da análise.
type DiagnosisStatus string

const (
	DiagnosisPending DiagnosisStatus = "pendente"
	DiagnosisDone    DiagnosisStatus = "pronto"
	DiagnosisFailed  DiagnosisStatus = "falhou"
)

// DiagnosisPoint é uma dificuldade com as palavras que a mostram.
type DiagnosisPoint struct {
	Text  string
	Words []string
}

// DiagnosisText é o que a IA escreve.
type DiagnosisText struct {
	Level          ReadingLevel
	Summary        string
	Strengths      []string
	Difficulties   []DiagnosisPoint
	NextSteps      []string
	StudentMessage string // a única parte que o aluno vê, depois da publicação
}

// ReadingDiagnosis é o diagnóstico de uma leitura. O ID muda a cada análise
// pedida: a resposta de uma análise antiga é descartada.
type ReadingDiagnosis struct {
	ID     string
	Status DiagnosisStatus
	DiagnosisText
	SetBy       string // professor que definiu a categoria
	Mark        *ReadingMark
	SpeedMet    bool
	AccuracyMet bool
	Cautions    []string
	Model       string
	PromptName  string
	PromptHash  string
	At          time.Time
}

// Apt diz se o aluno está no esperado para a série.
func (d *ReadingDiagnosis) Apt() bool { return d.Status == DiagnosisDone && d.Level == LevelFluent }

// Verdict diz se há uma categoria do aluno, e não um aviso.
func (d *ReadingDiagnosis) Verdict() bool {
	return d.Status == DiagnosisDone && slices.Contains(readerLevels, d.Level)
}

var readerLevels = []ReadingLevel{LevelPreReader, LevelBeginner, LevelDeveloping, LevelFluent}

// ExpectedLevel é a categoria pelos cortes. No teste do 2º ano vale o perfil do
// CAEd, que também olha as listas de palavras.
func (t *ReadingAttempt) ExpectedLevel(a *ReadingActivity) ReadingLevel {
	mark, ok := MarkFor(t.Grade)
	if !ok {
		return LevelNoReference
	}
	tx, ok := t.PartResult(PartText)
	if !ok || tx.Metrics == nil {
		return LevelInconclusive
	}
	m := tx.Metrics
	switch t.Profile {
	case "":
		return mark.Classify(m.Correct, m.WCPM, m.Accuracy, len(TokenizeReference(a.Reference(PartText))))
	case ReaderFluent:
		return LevelFluent
	case ReaderBeginner:
		if m.WCPM < mark.DevelopingFrom() {
			return LevelBeginner
		}
		return LevelDeveloping
	}
	return LevelPreReader
}

// StartDiagnosis abre o diagnóstico da leitura medida. Devolve true quando a IA
// precisa analisar; gravação em que não se pode confiar fica inconclusiva sem
// gastar uma chamada, até o professor corrigir as palavras.
func (t *ReadingAttempt) StartDiagnosis(id string, a *ReadingActivity, now time.Time) bool {
	tx, ok := t.PartResult(PartText)
	if !ok || tx.Metrics == nil || (t.Status != ReadingCompleted && t.Status != ReadingPublished) {
		return false
	}
	m := tx.Metrics
	d := &ReadingDiagnosis{ID: id, Status: DiagnosisPending, At: now}
	t.Diagnosis = d
	if mark, ok := MarkFor(t.Grade); ok {
		d.Mark, d.SpeedMet, d.AccuracyMet = &mark, mark.SpeedMet(m.WCPM), mark.AccuracyMet(m.Accuracy)
		if n := len(TokenizeReference(a.Reference(PartText))); n < markTextWords {
			d.Cautions = append(d.Cautions, fmt.Sprintf("O texto tem só %d palavras. A referência é de um minuto de leitura: confirme com um texto mais longo.", n))
		}
		if g := a.Text.Grade; g.Valid() && g != t.Grade {
			d.Cautions = append(d.Cautions, fmt.Sprintf("O texto é do %s e o aluno está no %s: a dificuldade não é a da série.", g.Label(), t.Grade.Label()))
		}
	}
	inconclusive := func(why string) bool {
		d.Status, d.Level, d.Summary = DiagnosisDone, LevelInconclusive, why
		return false
	}
	checked := tx.Adjusted || len(tx.Reviewed) > 0
	switch {
	case m.TotalWords == 0:
		return inconclusive("Nenhuma palavra do texto foi reconhecida. Ouça a gravação: se o aluno leu, informe as contagens; se não leu, defina a categoria.")
	case !checked && m.Confidence == nil:
		return inconclusive("A leitura não foi medida automaticamente. Ouça a gravação e informe as contagens.")
	case !checked && m.Confidence.Score < m.Confidence.ReviewBelow:
		return inconclusive(fmt.Sprintf("O sistema não ouviu bem esta gravação (confiança %d de 100). Corrija as palavras para receber o diagnóstico ou peça outra gravação.", m.Confidence.Score))
	}
	// Sem limite calibrado (V05), confiança média ainda pode esconder muita
	// palavra lida certa e ouvida errado.
	if c := m.Confidence; !checked && c != nil && c.Score < c.HighFrom {
		d.Cautions = append([]string{fmt.Sprintf("Confirme ouvindo a gravação: a confiança é média (%d de 100) e parte dos erros pode ser do sistema, não do aluno.", c.Score)}, d.Cautions...)
	}
	return true
}

// AwaitsDiagnosis diz se esta análise ainda é a que a leitura espera.
func (t *ReadingAttempt) AwaitsDiagnosis(id string) bool {
	return t.Diagnosis != nil && t.Diagnosis.ID == id && t.Diagnosis.Status == DiagnosisPending
}

// FailDiagnosis marca a análise que a IA não conseguiu fazer.
func (t *ReadingAttempt) FailDiagnosis(id string, now time.Time) bool {
	if !t.AwaitsDiagnosis(id) {
		return false
	}
	t.Diagnosis.Status, t.Diagnosis.At, t.UpdatedAt = DiagnosisFailed, now, now
	return true
}

const (
	maxDiagnosisText  = 700
	maxDiagnosisItems = 5
)

// Começos de palavra que transformariam a medida de leitura em hipótese clínica (PRD §2.2).
var clinicalTerms = []string{"dislex", "disgraf", "disortograf", "discalcul", "tdah", "transtorno", "deficit", "autis", "deficien", "fonoaudiolog", "neurolog", "laudo"}

func letterWords(s string) []string {
	return strings.FieldsFunc(fold(s), func(r rune) bool { return !unicode.IsLetter(r) })
}

// ApplyDiagnosis confere e grava a análise da IA. O erro diz o que ela
// descumpriu; a leitura não muda.
func (t *ReadingAttempt) ApplyDiagnosis(id string, a *ReadingActivity, out DiagnosisText, now time.Time) error {
	if !t.AwaitsDiagnosis(id) {
		return lessonplan.Conflict("a análise não é mais a esperada")
	}
	bad := func(why string) error { return lessonplan.AIInvalidOutput("diagnóstico da leitura: "+why, nil) }
	if want := t.ExpectedLevel(a); out.Level != want && out.Level != LevelInconclusive {
		return bad(fmt.Sprintf("categoria %q contraria os cortes da série (esperada %q)", out.Level, want))
	}
	all := append([]string{out.Summary, out.StudentMessage}, out.Strengths...)
	all = append(all, out.NextSteps...)
	for _, d := range out.Difficulties {
		all = append(all, d.Text)
	}
	for _, s := range all {
		if strings.TrimSpace(s) == "" || utf8.RuneCountInString(s) > maxDiagnosisText {
			return bad("texto vazio ou longo demais")
		}
		for _, w := range letterWords(s) {
			if slices.ContainsFunc(clinicalTerms, func(term string) bool { return strings.HasPrefix(w, term) }) {
				return bad("menciona hipótese clínica")
			}
		}
	}
	if len(out.NextSteps) == 0 || len(out.NextSteps) > maxDiagnosisItems || len(out.Strengths) > maxDiagnosisItems || len(out.Difficulties) > maxDiagnosisItems {
		return bad("quantidade de itens fora do limite")
	}
	for _, w := range letterWords(out.StudentMessage) {
		if w == "apto" || w == "apta" || w == "inapto" || w == "inapta" {
			return bad("a mensagem ao aluno traz o veredito")
		}
	}
	known := map[string]bool{}
	for _, p := range t.Parts {
		for _, w := range p.Alignment(a) {
			for _, s := range strings.Fields(w.Ref + " " + w.Read) {
				known[foldWord(s)] = true
			}
		}
	}
	for _, d := range out.Difficulties {
		for _, w := range d.Words {
			for _, s := range strings.Fields(w) {
				if f := foldWord(s); f != "" && !known[f] {
					return bad("cita palavra que não está na leitura")
				}
			}
		}
	}
	t.Diagnosis.DiagnosisText, t.Diagnosis.Status, t.Diagnosis.At, t.UpdatedAt = out, DiagnosisDone, now, now
	return nil
}

// SetReadingLevel é a decisão do professor sobre a categoria. Se ela muda, a
// mensagem que a IA escreveu ao aluno sai: foi escrita para outro resultado.
func (t *ReadingAttempt) SetReadingLevel(id string, level ReadingLevel, by, reason string, now time.Time) error {
	if _, err := t.reviewable(PartText, reason); err != nil {
		return err
	}
	if !slices.Contains(readerLevels, level) {
		return lessonplan.Invalid("categoria inválida", lessonplan.FieldError{Field: "level", Reason: "invalid"})
	}
	if t.Diagnosis == nil {
		t.Diagnosis = &ReadingDiagnosis{}
	}
	d := t.Diagnosis
	before := string(d.Level)
	if d.Level != level {
		d.StudentMessage = ""
	}
	if d.Level == LevelInconclusive { // o aviso perdeu o sentido
		d.Summary = ""
	}
	// ID novo: uma análise em andamento não passa por cima da decisão.
	d.ID, d.Status, d.Level, d.SetBy, d.At, t.UpdatedAt = id, DiagnosisDone, level, by, now, now
	t.Adjustments = append(t.Adjustments, Adjustment{At: now, By: by, Field: "diagnostico", Before: before, After: string(level), Reason: strings.TrimSpace(reason)})
	return nil
}
