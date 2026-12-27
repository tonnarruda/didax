package fluency

import (
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// SessionState é a máquina do PRD §6.1.
type SessionState string

const (
	StateCreated              SessionState = "created"
	StateAudioValidated       SessionState = "audio_validated"
	StateProcessingAI         SessionState = "processing_ai"
	StatePendingTeacherReview SessionState = "pending_teacher_review"
	StateTeacherAdjusted      SessionState = "teacher_adjusted"
	StateConsolidated         SessionState = "consolidated"
	StateAudioPurged          SessionState = "audio_purged"
	StateInvalidAudio         SessionState = "invalid_audio"
	StateFailedRetryable      SessionState = "failed_retryable"
	StateDeadLetter           SessionState = "dead_letter"
	StateCancelled            SessionState = "cancelled"
	StateExpired              SessionState = "expired"
)

// AudioMeta descreve o binário da sessão.
type AudioMeta struct {
	ObjectKey   string  `json:"object_key,omitempty"`
	ContentType string  `json:"content_type,omitempty"`
	Checksum    string  `json:"checksum,omitempty"`
	DurationS   float64 `json:"duration_s,omitempty"`
	SNRDB       float64 `json:"snr_db,omitempty"`
}

// Prosody é o nível 1–4 sugerido ou ajustado.
type Prosody struct {
	SuggestedLevel int     `json:"suggested_level"`
	Confidence     float64 `json:"confidence"`
}

// Analysis é o rascunho da IA ou o estado corrente após revisão.
// Os campos de evento cobrem o contrato FluencyAnalysisCompleted (PRD §7.2).
type Analysis struct {
	EventID              string         `json:"event_id,omitempty"`
	IdempotencyKey       string         `json:"idempotency_key"`
	SessionID            string         `json:"session_id,omitempty"`
	TenantID             string         `json:"tenant_id,omitempty"`
	SchoolID             string         `json:"school_id,omitempty"`
	TextVersionID        string         `json:"text_version_id,omitempty"`
	RubricVersion        string         `json:"rubric_version,omitempty"`
	ModelPipelineVersion string         `json:"model_pipeline_version,omitempty"`
	AudioQuality         AudioQuality   `json:"audio_quality,omitempty"`
	Metrics              Metrics        `json:"metrics"`
	Prosody              Prosody        `json:"prosody"`
	Tokens               []Token        `json:"tokens"`
	Classification       Classification `json:"classification"`
	Flags                []string       `json:"flags,omitempty"`
}

// Session é a coleta e o laudo de uma leitura (PRD §7.3 fluency_sessions).
type Session struct {
	ID                 string
	TenantID           string
	SchoolID           string
	ClassID            string
	StudentRef         string
	WindowID           string
	TextVersionID      string
	AssessmentType     MaterialKind
	MaterialTitle      string
	MaterialBody       string
	Words              []string
	Grade              int
	AccessibilityFlags []string
	ShowTimer          bool
	StartsAt           time.Time
	DueAt              time.Time
	State              SessionState
	IdempotencyKey     string
	AudioMeta          AudioMeta
	AIDraft            *Analysis
	Current            *Analysis
	FinalSnapshot      *Analysis
	CreditReserved     bool
	CreditSettled      bool
	CreditLedgerRef    string
	PurgeAt            time.Time
	InvalidReason      string
	RetryCount         int
	NextRetryAt        time.Time
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// SessionInput cria a sessão.
type SessionInput struct {
	ID                 string
	TenantID           string
	SchoolID           string
	ClassID            string
	StudentRef         string
	WindowID           string
	TextVersionID      string
	AssessmentType     MaterialKind
	MaterialTitle      string
	MaterialBody       string
	Words              []string
	Grade              int
	AccessibilityFlags []string
	ShowTimer          *bool
	StartsAt           time.Time
	DueAt              time.Time
	IdempotencyKey     string
}

// NewSession exige Idempotency-Key e série do 1º ao 5º ano.
func NewSession(in SessionInput, now time.Time) (*Session, error) {
	if strings.TrimSpace(in.IdempotencyKey) == "" {
		return nil, lessonplan.Invalid("Idempotency-Key é obrigatória", lessonplan.FieldError{Field: "idempotency_key", Reason: "required"})
	}
	if in.Grade < 1 || in.Grade > 5 {
		return nil, lessonplan.Invalid("a sessão é do 1º ao 5º ano", lessonplan.FieldError{Field: "grade", Reason: "out_of_range"})
	}
	for _, pair := range [][2]string{
		{"id", in.ID}, {"tenant_id", in.TenantID}, {"school_id", in.SchoolID},
		{"class_id", in.ClassID}, {"student_ref", in.StudentRef},
	} {
		if strings.TrimSpace(pair[1]) == "" {
			return nil, lessonplan.Invalid("campo obrigatório", lessonplan.FieldError{Field: pair[0], Reason: "required"})
		}
	}
	kind := NormalizeKind(in.AssessmentType)
	words := append([]string{}, in.Words...)
	body := strings.TrimSpace(in.MaterialBody)
	if kind == MaterialWords {
		if len(words) == 0 && body != "" {
			parsed, err := ParseWordList(body)
			if err != nil {
				return nil, err
			}
			words = parsed
		}
		if len(words) == 0 {
			return nil, lessonplan.Invalid("a lista de palavras não pode ser vazia", lessonplan.FieldError{Field: "words", Reason: "required"})
		}
		body = strings.Join(words, "\n")
	} else {
		body = strings.TrimSpace(in.MaterialBody)
		if body == "" && strings.TrimSpace(in.TextVersionID) == "" {
			return nil, lessonplan.Invalid("campo obrigatório", lessonplan.FieldError{Field: "text", Reason: "required"})
		}
	}
	if !in.StartsAt.IsZero() && !in.DueAt.IsZero() && !in.DueAt.After(in.StartsAt) {
		return nil, lessonplan.Invalid("o prazo precisa ser depois do início", lessonplan.FieldError{Field: "due_at", Reason: "before_start"})
	}
	showTimer := true
	if in.ShowTimer != nil {
		showTimer = *in.ShowTimer
	}
	return &Session{
		ID: in.ID, TenantID: in.TenantID, SchoolID: in.SchoolID, ClassID: in.ClassID,
		StudentRef: in.StudentRef, WindowID: in.WindowID, TextVersionID: in.TextVersionID,
		AssessmentType: kind, MaterialTitle: strings.TrimSpace(in.MaterialTitle), MaterialBody: body, Words: words,
		Grade: in.Grade, AccessibilityFlags: append([]string{}, in.AccessibilityFlags...),
		ShowTimer: showTimer, StartsAt: in.StartsAt, DueAt: in.DueAt,
		State: StateCreated, IdempotencyKey: in.IdempotencyKey, CreatedAt: now, UpdatedAt: now,
	}, nil
}

// AllowReading recusa a coleta fora do início e do prazo, quando existirem.
func (s *Session) AllowReading(now time.Time) error {
	if !s.StartsAt.IsZero() && now.Before(s.StartsAt) {
		return lessonplan.Conflict("a leitura ainda não começou")
	}
	if !s.DueAt.IsZero() && now.After(s.DueAt) {
		return lessonplan.Conflict("o prazo da leitura acabou")
	}
	return nil
}

// MarkAudioValidated avança created → audio_validated.
func (s *Session) MarkAudioValidated(now time.Time) error {
	return s.transit(StateCreated, StateAudioValidated, now)
}

// StartProcessing avança audio_validated → processing_ai.
func (s *Session) StartProcessing(now time.Time) error {
	return s.transit(StateAudioValidated, StateProcessingAI, now)
}

// ApplyAIDraft grava o rascunho e vai para pending_teacher_review.
// A mesma idempotency_key não duplica tokens nem métricas.
func (s *Session) ApplyAIDraft(draft Analysis, now time.Time) error {
	if s.AIDraft != nil && s.AIDraft.IdempotencyKey == draft.IdempotencyKey && s.State == StatePendingTeacherReview {
		return nil
	}
	if s.State != StateProcessingAI {
		return lessonplan.Conflict("a análise só entra em processing_ai")
	}
	cp := cloneAnalysis(draft)
	s.AIDraft = &cp
	cur := cloneAnalysis(draft)
	s.Current = &cur
	s.State = StatePendingTeacherReview
	s.UpdatedAt = now
	return nil
}

// TeacherReview é o PATCH de revisão docente.
type TeacherReview struct {
	Tokens      []Token `json:"tokens"`
	Prosody     int     `json:"prosody"`
	ProsodyOnly bool    `json:"prosody_only"`
	Tier        Tier    `json:"tier,omitempty"`
}

// ApplyTeacherReview recalcula métricas e faixa com a tabela v1, preservando ai_draft.
func (s *Session) ApplyTeacherReview(rev TeacherReview, body string, now time.Time) error {
	return s.ApplyTeacherReviewWith(rev, body, DefaultThresholds(), now)
}

// ApplyTeacherReviewWith recalcula métricas e faixa com a tabela publicada.
func (s *Session) ApplyTeacherReviewWith(rev TeacherReview, body string, th Thresholds, now time.Time) error {
	if s.State != StatePendingTeacherReview && s.State != StateTeacherAdjusted {
		return lessonplan.Conflict("a revisão só vale enquanto a sessão espera o professor")
	}
	if s.AIDraft == nil || s.Current == nil {
		return lessonplan.Conflict("não há rascunho da IA para revisar")
	}
	chosen := s.Current.Classification
	next := cloneAnalysis(*s.Current)
	if rev.ProsodyOnly {
		next.Prosody.SuggestedLevel = rev.Prosody
	} else if len(rev.Tokens) > 0 {
		next.Tokens = append([]Token{}, rev.Tokens...)
		if rev.Prosody > 0 {
			next.Prosody.SuggestedLevel = rev.Prosody
		}
	} else if rev.Tier == "" {
		return lessonplan.Invalid("informe os tokens revisados", lessonplan.FieldError{Field: "tokens", Reason: "required"})
	}
	bodyTokens := ReadingTokens(s.AssessmentType, tokensForMetrics(next.Tokens))
	next.Metrics = ComputeMetrics(bodyTokens, next.Metrics.ElapsedS, th.RulesFor(s.Grade))
	calculated := Classify(ClassifyInput{
		Grade: s.Grade, AccuracyPct: next.Metrics.AccuracyPct, PCPM: next.Metrics.PCPM,
		Prosody: next.Prosody.SuggestedLevel, CompleteSentences: CountCompleteSentences(body, bodyTokens),
		TextSentences: CountSentences(body),
		OmissionRate:  next.Metrics.OmissionRate, SyllabificationRate: next.Metrics.SyllabificationRate,
		AIConfidence: 1, NeedsPriorityReview: hasCriticalFlag(next),
		WordList: NormalizeKind(s.AssessmentType) == MaterialWords,
	}, th)
	final := calculated.SuggestedTier
	if rev.Tier != "" {
		if !ValidTier(rev.Tier) {
			return lessonplan.Invalid("faixa inválida", lessonplan.FieldError{Field: "tier", Reason: "invalid"})
		}
		final = rev.Tier
	} else if chosen.TeacherChose() {
		final = chosen.Tier
	}
	calculated.Tier = final
	next.Classification = calculated
	s.Current = &next
	s.State = StateTeacherAdjusted
	s.UpdatedAt = now
	return nil
}

// Consolidate grava o snapshot imutável.
func (s *Session) Consolidate(now time.Time, auto bool) error {
	if s.State != StatePendingTeacherReview && s.State != StateTeacherAdjusted {
		return lessonplan.Conflict("só consolida sessão revisável")
	}
	if s.Current == nil {
		return lessonplan.Conflict("não há resultado para consolidar")
	}
	snap := cloneAnalysis(*s.Current)
	if auto {
		snap.Flags = append(snap.Flags, "auto_consolidated_policy")
	}
	s.FinalSnapshot = &snap
	s.CreditSettled = true
	s.State = StateConsolidated
	s.UpdatedAt = now
	return nil
}

// MarkInvalidAudio vai para invalid_audio sem liquidar crédito.
func (s *Session) MarkInvalidAudio(reason string, now time.Time) error {
	if s.State != StateCreated && s.State != StateAudioValidated && s.State != StateProcessingAI {
		return lessonplan.Conflict("áudio inválido só antes da revisão")
	}
	s.State = StateInvalidAudio
	s.InvalidReason = reason
	s.CreditSettled = false
	s.UpdatedAt = now
	return nil
}

// RetryAfterInvalidAudio permite nova tentativa.
func (s *Session) RetryAfterInvalidAudio(now time.Time) error {
	if s.State != StateInvalidAudio {
		return lessonplan.Conflict("só invalid_audio permite nova tentativa")
	}
	s.State = StateCreated
	s.InvalidReason = ""
	s.AudioMeta = AudioMeta{}
	s.UpdatedAt = now
	return nil
}

const maxPipelineAttempts = 5

// MarkFailedRetryable registra falha temporária do worker.
func (s *Session) MarkFailedRetryable(now time.Time) {
	s.RetryCount++
	s.State = StateFailedRetryable
	backoff := time.Duration(1<<min(s.RetryCount, 6)) * time.Second
	jitter := time.Duration(now.UnixNano()%500) * time.Millisecond
	s.NextRetryAt = now.Add(backoff + jitter)
	s.UpdatedAt = now
}

// MarkDeadLetter esgota as tentativas e estorna o crédito reservado.
func (s *Session) MarkDeadLetter(now time.Time) {
	s.State = StateDeadLetter
	s.CreditReserved = false
	s.CreditSettled = false
	s.UpdatedAt = now
}

// ReadyToRetry informa se o backoff já passou.
func (s *Session) ReadyToRetry(now time.Time) bool {
	return s.State == StateFailedRetryable && (s.NextRetryAt.IsZero() || !now.Before(s.NextRetryAt))
}

// ExhaustedRetries diz se a sessão deve ir para a DLQ.
func (s *Session) ExhaustedRetries() bool { return s.RetryCount >= maxPipelineAttempts }

// ResumeDeadLetter devolve a sessão à fila para reprocessamento manual.
func (s *Session) ResumeDeadLetter(now time.Time) error {
	if s.State != StateDeadLetter {
		return lessonplan.Conflict("só dead_letter permite reprocessamento manual")
	}
	s.State = StateAudioValidated
	s.RetryCount = 0
	s.NextRetryAt = time.Time{}
	s.UpdatedAt = now
	return nil
}

// ResumeAfterFailure volta a audio_validated para nova tentativa do pipeline.
func (s *Session) ResumeAfterFailure(now time.Time) error {
	if s.State != StateFailedRetryable {
		return lessonplan.Conflict("só failed_retryable retoma o pipeline")
	}
	s.State = StateAudioValidated
	s.UpdatedAt = now
	return nil
}

// Cancel descarta rascunho incompleto.
func (s *Session) Cancel(now time.Time) error {
	if s.State == StateConsolidated || s.State == StateAudioPurged {
		return lessonplan.Conflict("sessão consolidada não cancela")
	}
	s.State = StateCancelled
	s.CreditReserved = false
	s.UpdatedAt = now
	return nil
}

// PurgeAudio remove o binário e mantém métricas.
func (s *Session) PurgeAudio(now time.Time) error {
	if s.State != StateConsolidated {
		return lessonplan.Conflict("só sessão consolidada entra em expurgo")
	}
	if s.PurgeAt.IsZero() || now.Before(s.PurgeAt) {
		return lessonplan.Conflict("purge_at ainda não venceu")
	}
	s.AudioMeta.ObjectKey = ""
	s.State = StateAudioPurged
	s.UpdatedAt = now
	return nil
}

func (s *Session) transit(from, to SessionState, now time.Time) error {
	if s.State != from {
		return lessonplan.Conflict("transição de estado inválida")
	}
	s.State = to
	s.UpdatedAt = now
	return nil
}

func cloneAnalysis(a Analysis) Analysis {
	a.Tokens = append([]Token{}, a.Tokens...)
	a.Flags = append([]string{}, a.Flags...)
	return a
}

func tokensForMetrics(tokens []Token) []Token {
	var out []Token
	for _, tok := range tokens {
		if tok.SectionType == "title" {
			continue
		}
		out = append(out, tok)
	}
	if len(out) == 0 {
		return tokens
	}
	return out
}

func hasCriticalFlag(a Analysis) bool {
	for _, f := range a.Flags {
		if f == "overlapping_speech" || f == "regional_variation" {
			return true
		}
	}
	for _, tok := range a.Tokens {
		for _, f := range tok.Flags {
			if f == "overlapping_speech" || f == "regional_variation" {
				return true
			}
		}
	}
	return a.Classification.NeedsPriorityReview
}
