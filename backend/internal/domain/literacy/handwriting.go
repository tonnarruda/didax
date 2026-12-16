package literacy

import (
	"math"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Produção manuscrita (SPEC-023 Entrega F).

// Parâmetros da transcrição.
const (
	// TranscriptionThreshold é o limiar de confiança (MS-13). PROVISÓRIO:
	// confiança autodeclarada pelo modelo não é calibrada; recalibrar com o
	// conjunto de referência (D2 do tasks.md).
	TranscriptionThreshold = 0.85
	// IllegibleCap é o teto de confiança quando há trecho ilegível.
	IllegibleCap = 0.5
	// IllegibleMark é como a transcrição marca o trecho ilegível.
	IllegibleMark = "[ilegível]"
	// HeavyEditRatio é a edição que sinaliza a validação (MS-21).
	HeavyEditRatio      = 0.15
	MaxHandwritingPages = 4
)

// TranscriptionLine é uma linha lida, com a confiança do modelo.
type TranscriptionLine struct {
	Text       string
	Confidence float64
}

// JoinTranscription monta o texto e a confiança da produção (MS-13): a menor
// confiança entre as linhas, com teto de 0,5 se houver trecho ilegível.
// Linhas vazias viram quebra de parágrafo.
func JoinTranscription(lines []TranscriptionLine) (text string, confidence float64) {
	var out []string
	confidence = 1
	any := false
	for _, l := range lines {
		t := strings.TrimRight(l.Text, " \t")
		if strings.TrimSpace(t) == "" {
			if len(out) > 0 && out[len(out)-1] != "" {
				out = append(out, "") // um parágrafo novo, sem empilhar linhas vazias
			}
			continue
		}
		out = append(out, t)
		any = true
		if c := math.Max(0, math.Min(1, l.Confidence)); c < confidence {
			confidence = c
		}
	}
	if !any {
		return "", 0
	}
	text = strings.TrimSpace(strings.Join(out, "\n"))
	if strings.Contains(strings.ToLower(text), IllegibleMark) && confidence > IllegibleCap {
		confidence = IllegibleCap
	}
	return text, confidence
}

// AttachFiles troca as páginas do manuscrito do rascunho (MS-01, MS-04).
// Devolve as chaves antigas, para apagar.
func (s *Submission) AttachFiles(keys, types []string, uploadedBy string, now time.Time) (old []string, err error) {
	if !s.Editable() || s.Rewriting {
		return nil, lessonplan.Conflict("só dá para enviar foto antes da primeira entrega")
	}
	if len(keys) == 0 || len(keys) > MaxHandwritingPages || len(keys) != len(types) {
		return nil, lessonplan.Invalid("envie de 1 a 4 páginas", lessonplan.FieldError{Field: "files", Reason: "count"})
	}
	old = s.FileKeys
	s.FileKeys, s.FileTypes, s.UploadedBy = keys, types, uploadedBy
	s.InputType = InputHandwritten
	s.UpdatedAt = now
	return old, nil
}

// SubmitHandwritten entrega as fotos. A leitura (e a correção) só começa
// quando o professor pede a correção por IA (D-18).
func (s *Submission) SubmitHandwritten(late bool, now time.Time) error {
	if !s.Editable() || s.InputType != InputHandwritten || len(s.FileKeys) == 0 {
		return lessonplan.Conflict("envie as fotos da redação antes")
	}
	s.Late, s.SubmittedAt = late, &now
	s.MarkStatus(SubmissionSubmitted, "", now)
	return nil
}

// NeedsTranscription diz se a correção começa pela leitura das fotos.
func (s *Submission) NeedsTranscription() bool {
	return s.InputType == InputHandwritten && len(s.FileKeys) > 0 && s.CurrentVersionID == ""
}

// StartTranscription põe o manuscrito entregue para leitura (status processing).
func (s *Submission) StartTranscription(now time.Time) error {
	if s.Status != SubmissionSubmitted || !s.NeedsTranscription() {
		return lessonplan.Conflict("este manuscrito não está esperando leitura")
	}
	s.MarkStatus(SubmissionProcessing, "", now)
	return nil
}

// ApplyTranscription grava a leitura e espera a validação do professor,
// sempre: nenhuma correção começa sobre um texto que ninguém conferiu com a
// foto. Antes, acima do limiar (MS-14) a correção seguia direto; a confiança
// é a própria IA que informa (decisão do Ton, QA IA-PROFESSOR 2026-12-16). A
// confiança fica gravada para a tela avisar quando a leitura é incerta.
func (s *Submission) ApplyTranscription(text string, confidence float64, model, versionID string, now time.Time) (*Version, error) {
	if s.Status != SubmissionProcessing {
		return nil, lessonplan.Conflict("a produção não está esperando leitura")
	}
	s.Transcription, s.TranscriptionConfidence, s.TranscriptionModel = text, confidence, model
	s.MarkStatus(SubmissionAwaitingValidation, "", now)
	return nil, nil
}

// ValidateTranscription confirma (e talvez corrige) a leitura (MS-20,
// MS-21). Edição acima de 15% das palavras sinaliza a produção para o
// professor conferir com a foto.
func (s *Submission) ValidateTranscription(text, versionID string, now time.Time) (*Version, error) {
	if s.Status != SubmissionAwaitingValidation {
		return nil, lessonplan.Conflict("a transcrição não está esperando validação")
	}
	text = strings.TrimSpace(text)
	if WordCount(text) < MinSubmitWords {
		return nil, lessonplan.Invalid("o texto validado precisa ter pelo menos 20 palavras", lessonplan.FieldError{Field: "content", Reason: "too_short"})
	}
	if len(text) > MaxContentLen {
		return nil, lessonplan.Invalid("texto longo demais", lessonplan.FieldError{Field: "content", Reason: "too_long"})
	}
	source := SourceTranscription
	if text != strings.TrimSpace(s.Transcription) {
		source = SourceTranscriptionEdited
		s.NeedsReview = EditRatio(s.Transcription, text) > HeavyEditRatio
	}
	v := s.newVersion(versionID, text, source, now)
	s.MarkStatus(SubmissionSubmitted, "", now)
	return v, nil
}

// EditRatio é a parte das palavras que mudou entre dois textos (0 a 1), pela
// maior subsequência comum de palavras.
func EditRatio(before, after string) float64 {
	a, b := strings.Fields(strings.ToLower(before)), strings.Fields(strings.ToLower(after))
	if len(a) == 0 {
		if len(b) == 0 {
			return 0
		}
		return 1
	}
	if len(a)*len(b) > 4_000_000 { // texto enorme: não alinha, considera muito editado
		return 1
	}
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			if a[i-1] == b[j-1] {
				cur[j] = prev[j-1] + 1
			} else {
				cur[j] = max(prev[j], cur[j-1])
			}
		}
		prev, cur = cur, prev
	}
	common := prev[len(b)]
	changed := max(len(a), len(b)) - common
	return float64(changed) / float64(max(len(a), len(b)))
}
