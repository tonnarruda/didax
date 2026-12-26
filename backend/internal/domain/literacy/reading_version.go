package literacy

import (
	"slices"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Versões da leitura (PRD FL-001 §6.3, §9): analisar de novo ou gravar de novo
// guarda antes o que existia, com as correções do professor.

// VersionCause diz por que a versão foi guardada.
type VersionCause string

const (
	CauseReanalysis   VersionCause = "nova_analise"
	CauseNewRecording VersionCause = "nova_gravacao"
)

// MaxReadingVersions limita o tamanho do documento da leitura.
const MaxReadingVersions = 10

// ReadingVersion é o estado da leitura antes de uma nova análise ou gravação.
type ReadingVersion struct {
	Number              int
	At                  time.Time // quando foi substituída
	By                  string
	Cause               VersionCause
	Reason              string
	Parts               []ReadingPartResult
	Answers             []ReadingAnswer
	Status              ReadingAttemptStatus
	ProfileSuggested    ReaderProfile
	Profile             ReaderProfile
	ProfileNeedsConfirm bool
	ProfileScale        string
	Diagnosis           *ReadingDiagnosis
	NeedsReview         bool
	SubmittedAt         *time.Time
	PublishedAt         *time.Time
}

func (t *ReadingAttempt) archive(cause VersionCause, by, reason string, now time.Time) error {
	if len(t.Versions) >= MaxReadingVersions {
		return lessonplan.Conflict("esta leitura já tem o máximo de versões guardadas")
	}
	t.Versions = append(t.Versions, ReadingVersion{Number: len(t.Versions) + 1, At: now, By: by, Cause: cause, Reason: reason,
		Parts: slices.Clone(t.Parts), Answers: slices.Clone(t.Answers), Status: t.Status, ProfileSuggested: t.ProfileSuggested, Profile: t.Profile,
		ProfileNeedsConfirm: t.ProfileNeedsConfirm, ProfileScale: t.ProfileScale, Diagnosis: t.Diagnosis, NeedsReview: t.NeedsReview,
		SubmittedAt: t.SubmittedAt, PublishedAt: t.PublishedAt})
	t.ProfileSuggested, t.Profile, t.ProfileNeedsConfirm, t.ProfileScale = "", "", false, ""
	t.Diagnosis = nil
	t.NeedsReview, t.PublishedAt, t.UpdatedAt = false, nil, now
	return nil
}

func (t *ReadingAttempt) restore(v ReadingVersion) {
	t.Parts, t.Answers, t.Status, t.NeedsReview = slices.Clone(v.Parts), slices.Clone(v.Answers), v.Status, v.NeedsReview
	t.ProfileSuggested, t.Profile, t.ProfileNeedsConfirm, t.ProfileScale = v.ProfileSuggested, v.Profile, v.ProfileNeedsConfirm, v.ProfileScale
	t.Diagnosis = v.Diagnosis
	t.SubmittedAt, t.PublishedAt = v.SubmittedAt, v.PublishedAt
}

// Reanalyze guarda a versão atual e devolve a mesma gravação à análise. Uma
// leitura publicada sai do aluno até nova aprovação.
func (t *ReadingAttempt) Reanalyze(by, reason string, now time.Time) error {
	switch t.Status {
	case ReadingCompleted, ReadingPublished:
	case ReadingRejected:
		return lessonplan.Conflict("a leitura foi rejeitada; reabra a revisão antes de mudar")
	default:
		return lessonplan.Conflict("a leitura ainda não foi medida")
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return lessonplan.Invalid("diga o motivo da nova análise", lessonplan.FieldError{Field: "reason", Reason: "required"})
	}
	from := t.Status
	if err := t.archive(CauseReanalysis, by, reason, now); err != nil {
		return err
	}
	for i, p := range t.Parts {
		t.Parts[i] = ReadingPartResult{Part: p.Part, AudioKey: p.AudioKey, AudioType: p.AudioType, AudioSeconds: p.AudioSeconds}
	}
	t.Status = ReadingSubmitted
	t.Adjustments = append(t.Adjustments, Adjustment{At: now, By: by, Field: "analise", Before: string(from), After: string(CauseReanalysis), Reason: reason})
	return nil
}

// Reanalyzing diz se há uma nova análise em andamento.
func (t *ReadingAttempt) Reanalyzing() bool {
	n := len(t.Versions)
	return t.Status == ReadingSubmitted && n > 0 && t.Versions[n-1].Cause == CauseReanalysis
}

// Rerecording diz se o aluno ainda deve a nova gravação que o professor pediu.
func (t *ReadingAttempt) Rerecording() bool {
	n := len(t.Versions)
	return t.Status == ReadingInProgress && n > 0 && t.Versions[n-1].Cause == CauseNewRecording
}

// CancelReanalysis devolve a versão anterior quando a nova análise falha: o
// professor não perde o resultado que já tinha.
func (t *ReadingAttempt) CancelReanalysis(now time.Time) bool {
	if !t.Reanalyzing() {
		return false
	}
	n := len(t.Versions)
	t.restore(t.Versions[n-1])
	t.Versions, t.UpdatedAt = t.Versions[:n-1], now
	t.Adjustments = append(t.Adjustments, Adjustment{At: now, Field: "analise", Before: string(CauseReanalysis), After: string(t.Status), Reason: "a nova análise falhou; a versão anterior foi mantida"})
	return true
}

// RequestRecording guarda a leitura rejeitada e deixa o aluno gravar de novo.
func (t *ReadingAttempt) RequestRecording(by string, now time.Time) error {
	if t.Status != ReadingRejected {
		return lessonplan.Conflict("rejeite a leitura antes de pedir outra gravação")
	}
	var reason string // o da rejeição, que explica a versão guardada
	for _, a := range t.Adjustments {
		if a.Field == "decisao" {
			reason = a.Reason
		}
	}
	if err := t.archive(CauseNewRecording, by, reason, now); err != nil {
		return err
	}
	t.Parts, t.Answers, t.SubmittedAt = nil, nil, nil
	t.Status = ReadingInProgress
	t.Adjustments = append(t.Adjustments, Adjustment{At: now, By: by, Field: "decisao", Before: string(ReadingRejected), After: string(CauseNewRecording)})
	return nil
}

// AtVersion é a leitura como estava numa versão guardada, para consulta.
func (t *ReadingAttempt) AtVersion(number int) (*ReadingAttempt, bool) {
	for _, v := range t.Versions {
		if v.Number == number {
			out := *t
			out.restore(v)
			out.Versions, out.Adjustments, out.Checks = nil, nil, nil
			return &out, true
		}
	}
	return nil, false
}
