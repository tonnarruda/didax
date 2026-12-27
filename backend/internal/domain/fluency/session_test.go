package fluency

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestNewSessionShowsTimerByDefault(t *testing.T) {
	s := newSession(t)
	if !s.ShowTimer {
		t.Fatal("o cronômetro do aluno vem ligado por padrão")
	}
}

func TestNewSessionKeepsTimerChoiceAndSchedule(t *testing.T) {
	hide := false
	start := time.Date(2026, 12, 27, 8, 0, 0, 0, time.UTC)
	due := time.Date(2026, 12, 28, 18, 0, 0, 0, time.UTC)
	s, err := NewSession(SessionInput{
		ID: "sess_1", TenantID: "sch_a", SchoolID: "sch_a", ClassID: "cls_3a",
		StudentRef: "usr_al", WindowID: "win_1", TextVersionID: "txt_3ano_v1",
		IdempotencyKey: "idem_1", Grade: 3, ShowTimer: &hide, StartsAt: start, DueAt: due,
	}, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if s.ShowTimer {
		t.Fatal("o professor desligou o cronômetro")
	}
	if !s.StartsAt.Equal(start) || !s.DueAt.Equal(due) {
		t.Fatalf("prazos = %s %s", s.StartsAt, s.DueAt)
	}
}

func TestNewSessionRejectsDueBeforeStart(t *testing.T) {
	_, err := NewSession(SessionInput{
		ID: "sess_1", TenantID: "sch_a", SchoolID: "sch_a", ClassID: "cls_3a",
		StudentRef: "usr_al", WindowID: "win_1", TextVersionID: "txt_3ano_v1",
		IdempotencyKey: "idem_1", Grade: 3,
		StartsAt: time.Date(2026, 12, 28, 18, 0, 0, 0, time.UTC),
		DueAt:    time.Date(2026, 12, 27, 8, 0, 0, 0, time.UTC),
	}, time.Now().UTC())
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("prazo antes do início deve falhar: %v", err)
	}
}

func TestSessionReadingWindow(t *testing.T) {
	start := time.Date(2026, 12, 27, 8, 0, 0, 0, time.UTC)
	due := time.Date(2026, 12, 28, 18, 0, 0, 0, time.UTC)
	s, err := NewSession(SessionInput{
		ID: "sess_1", TenantID: "sch_a", SchoolID: "sch_a", ClassID: "cls_3a",
		StudentRef: "usr_al", WindowID: "win_1", TextVersionID: "txt_3ano_v1",
		IdempotencyKey: "idem_1", Grade: 3, StartsAt: start, DueAt: due,
	}, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if err := s.AllowReading(start.Add(-time.Minute)); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("antes do início: %v", err)
	}
	if err := s.AllowReading(start); err != nil {
		t.Fatal(err)
	}
	if err := s.AllowReading(due); err != nil {
		t.Fatal(err)
	}
	if err := s.AllowReading(due.Add(time.Minute)); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("depois do prazo: %v", err)
	}
	open := newSession(t)
	if err := open.AllowReading(time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
}

func TestSessionHappyPath(t *testing.T) {
	s := newSession(t)
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	if err := s.MarkAudioValidated(now); err != nil {
		t.Fatal(err)
	}
	if err := s.StartProcessing(now); err != nil {
		t.Fatal(err)
	}
	draft := sampleDraft()
	if err := s.ApplyAIDraft(draft, now); err != nil {
		t.Fatal(err)
	}
	if s.State != StatePendingTeacherReview {
		t.Fatalf("estado = %s", s.State)
	}
	if err := s.Consolidate(now, false); err != nil {
		t.Fatal(err)
	}
	if s.State != StateConsolidated || s.FinalSnapshot == nil {
		t.Fatalf("consolidar grava snapshot: %+v", s)
	}
}

func TestInvalidTransitionIsRejected(t *testing.T) {
	s := newSession(t)
	if err := s.StartProcessing(time.Now()); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("created → processing_ai deve falhar: %v", err)
	}
}

func TestInvalidAudioAllowsRetryWithoutConsolidatedCredit(t *testing.T) {
	s := newSession(t)
	now := time.Now().UTC()
	if err := s.MarkInvalidAudio("snr_below_threshold", now); err != nil {
		t.Fatal(err)
	}
	if s.State != StateInvalidAudio {
		t.Fatalf("estado = %s", s.State)
	}
	if s.CreditSettled {
		t.Fatal("invalid_audio não liquida crédito de laudo consolidado")
	}
	if err := s.RetryAfterInvalidAudio(now); err != nil {
		t.Fatal(err)
	}
	if s.State != StateCreated {
		t.Fatalf("nova tentativa volta a created, veio %s", s.State)
	}
}

func TestTeacherTokenAdjustRecalculatesAndKeepsAIDraft(t *testing.T) {
	s := reviewedSession(t)
	original := *s.AIDraft
	tokens := append([]Token{}, s.AIDraft.Tokens...)
	tokens[2].Status = TokenCorrect
	now := time.Now().UTC()
	if err := s.ApplyTeacherReview(TeacherReview{Tokens: tokens, Prosody: s.AIDraft.Prosody.SuggestedLevel}, "O gato subiu na árvore.", now); err != nil {
		t.Fatal(err)
	}
	if s.State != StateTeacherAdjusted {
		t.Fatalf("estado = %s", s.State)
	}
	if s.AIDraft.Tokens[2].Status != original.Tokens[2].Status {
		t.Fatal("ai_draft deve permanecer intacto")
	}
	if s.Current.Metrics.UncorrectedErrors >= original.Metrics.UncorrectedErrors {
		t.Fatal("ajuste de token deve recalcular métricas")
	}
}

func TestProsodyOnlyAdjustRecalculatesTierWithoutWipingTokenDiff(t *testing.T) {
	s := reviewedSession(t)
	before := append([]Token{}, s.Current.Tokens...)
	if err := s.ApplyTeacherReview(TeacherReview{Prosody: 4, ProsodyOnly: true}, "O gato subiu na árvore.", time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	if len(s.Current.Tokens) != len(before) || s.Current.Tokens[2].Status != before[2].Status {
		t.Fatal("ajuste só de prosódia não apaga o diff de tokens")
	}
	if s.Current.Prosody.SuggestedLevel != 4 {
		t.Fatalf("prosódia = %d", s.Current.Prosody.SuggestedLevel)
	}
}

func TestPurgeRemovesAudioKeepsMetrics(t *testing.T) {
	s := reviewedSession(t)
	now := time.Now().UTC()
	if err := s.Consolidate(now, false); err != nil {
		t.Fatal(err)
	}
	s.PurgeAt = now.Add(-time.Minute)
	s.AudioMeta.ObjectKey = "fluency/sch_a/sess_1"
	if err := s.PurgeAudio(now); err != nil {
		t.Fatal(err)
	}
	if s.State != StateAudioPurged || s.AudioMeta.ObjectKey != "" {
		t.Fatalf("áudio deve sair: %+v", s.AudioMeta)
	}
	if s.FinalSnapshot == nil || s.FinalSnapshot.Metrics.PCPM == 0 && s.FinalSnapshot.Metrics.AccuracyPct == 0 {
		t.Fatal("métricas e histórico permanecem")
	}
}

func TestTeacherReviewAppliesYearErrorRules(t *testing.T) {
	s := reviewedSession(t)
	tokens := append([]Token{}, s.Current.Tokens...)
	tokens[1].Status = TokenRepetition
	th := DefaultThresholds()
	th.ErrorRulesByGrade = map[int]ErrorRules{3: {CountRepetition: true}}
	if err := s.ApplyTeacherReviewWith(TeacherReview{Tokens: tokens, Prosody: 3}, "O gato subiu na árvore.", th, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	if s.Current.Metrics.UncorrectedErrors < 2 {
		t.Fatalf("regra do 3º ano deve somar a repetição ao erro: %+v", s.Current.Metrics)
	}
}

func TestTeacherTierOverridesSuggestionAndSurvivesTokenEdit(t *testing.T) {
	s := reviewedSession(t)
	draftTier := s.AIDraft.Classification.SuggestedTier
	if err := s.ApplyTeacherReview(TeacherReview{Tier: TierLeitorEmDesenvolvimento}, "O gato subiu na árvore.", time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	if s.Current.Classification.Tier != TierLeitorEmDesenvolvimento {
		t.Fatalf("faixa do professor = %s", s.Current.Classification.Tier)
	}
	if s.AIDraft.Classification.SuggestedTier != draftTier {
		t.Fatal("ai_draft não guarda mais a sugestão original")
	}
	tokens := append([]Token{}, s.Current.Tokens...)
	tokens[0].Status = TokenOmission
	if err := s.ApplyTeacherReview(TeacherReview{Tokens: tokens, Prosody: 3}, "O gato subiu na árvore.", time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	if s.Current.Classification.Tier != TierLeitorEmDesenvolvimento {
		t.Fatalf("ajuste de trecho não pode trocar a faixa do professor, veio %s", s.Current.Classification.Tier)
	}
	if err := s.Consolidate(time.Now().UTC(), false); err != nil {
		t.Fatal(err)
	}
	if s.FinalSnapshot.Classification.Tier != TierLeitorEmDesenvolvimento {
		t.Fatalf("consolidação gravou %s", s.FinalSnapshot.Classification.Tier)
	}
}

func TestTeacherTierRejectsUnknownValue(t *testing.T) {
	s := reviewedSession(t)
	err := s.ApplyTeacherReview(TeacherReview{Tier: "leitor_avancado"}, "O gato subiu na árvore.", time.Now().UTC())
	if err == nil {
		t.Fatal("faixa fora das quatro deve ser recusada")
	}
}

func TestTeacherReviewUsesCompleteSentencesFromBody(t *testing.T) {
	s := reviewedSession(t)
	tokens := []Token{
		{Index: 0, Expected: "O", Status: TokenCorrect, Confidence: 0.99},
		{Index: 1, Expected: "gato", Status: TokenOmission, Confidence: 0.9},
		{Index: 2, Expected: "subiu", Status: TokenOmission, Confidence: 0.9},
		{Index: 3, Expected: "na", Status: TokenOmission, Confidence: 0.9},
		{Index: 4, Expected: "árvore", Status: TokenOmission, Confidence: 0.9},
	}
	if err := s.ApplyTeacherReview(TeacherReview{Tokens: tokens, Prosody: 3}, "O gato subiu na árvore.", time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	if s.Current.Classification.Tier != TierPreLeitor {
		t.Fatalf("frase incompleta no texto de uma frase deve ir a pré-leitor, veio %s", s.Current.Classification.Tier)
	}
}

func TestResumeDeadLetterReturnsToAudioValidated(t *testing.T) {
	s := newSession(t)
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	s.MarkDeadLetter(now)
	if err := s.ResumeDeadLetter(now); err != nil {
		t.Fatal(err)
	}
	if s.State != StateAudioValidated || s.RetryCount != 0 {
		t.Fatalf("reprocessar: %+v", s)
	}
	if err := s.ResumeDeadLetter(now); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("só dead_letter reprocessa: %v", err)
	}
}

func TestBackoffIncludesJitterWindow(t *testing.T) {
	s := newSession(t)
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	s.MarkFailedRetryable(now)
	min := now.Add(2 * time.Second)
	max := now.Add(2*time.Second + 500*time.Millisecond)
	if s.NextRetryAt.Before(min) || s.NextRetryAt.After(max) {
		t.Fatalf("backoff com jitter fora da janela: %s", s.NextRetryAt)
	}
}

func TestDuplicateAnalysisKeyIsIdempotent(t *testing.T) {
	s := newSession(t)
	now := time.Now().UTC()
	_ = s.MarkAudioValidated(now)
	_ = s.StartProcessing(now)
	draft := sampleDraft()
	if err := s.ApplyAIDraft(draft, now); err != nil {
		t.Fatal(err)
	}
	if err := s.ApplyAIDraft(draft, now); err != nil {
		t.Fatal(err)
	}
	if s.State != StatePendingTeacherReview {
		t.Fatalf("duplicata não muda o estado: %s", s.State)
	}
}

func TestWordSessionDoesNotNeedPublishedText(t *testing.T) {
	s, err := NewSession(SessionInput{
		ID: "sess_w", TenantID: "sch_a", SchoolID: "sch_a", ClassID: "cls_1a",
		StudentRef: "usr_al", WindowID: "win_1", Grade: 1, IdempotencyKey: "idem_w",
		AssessmentType: MaterialWords, MaterialBody: "casa\nbola", Words: []string{"casa", "bola"},
	}, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if s.AssessmentType != MaterialWords || s.TextVersionID != "" {
		t.Fatalf("sessão de palavras: %+v", s)
	}
}

func TestTextSessionStillRequiresPublishedVersion(t *testing.T) {
	_, err := NewSession(SessionInput{
		ID: "sess_t", TenantID: "sch_a", SchoolID: "sch_a", ClassID: "cls_3a",
		StudentRef: "usr_al", WindowID: "win_1", Grade: 3, IdempotencyKey: "idem_t",
	}, time.Now().UTC())
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("texto sem versão deve falhar: %v", err)
	}
}

func TestTypedTextSessionDoesNotNeedPublishedVersion(t *testing.T) {
	s, err := NewSession(SessionInput{
		ID: "sess_txt", TenantID: "sch_a", SchoolID: "sch_a", ClassID: "cls_1a",
		StudentRef: "usr_al", WindowID: "win_1", Grade: 1, IdempotencyKey: "idem_txt",
		AssessmentType: MaterialText, MaterialBody: "O sol aparece cedo.",
	}, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if s.AssessmentType != MaterialText || s.TextVersionID != "" {
		t.Fatalf("sessão de texto digitado: %+v", s)
	}
	if s.MaterialBody != "O sol aparece cedo." {
		t.Fatalf("corpo = %q", s.MaterialBody)
	}
}

func TestTypedTextSessionRejectsEmptyBody(t *testing.T) {
	_, err := NewSession(SessionInput{
		ID: "sess_empty", TenantID: "sch_a", SchoolID: "sch_a", ClassID: "cls_1a",
		StudentRef: "usr_al", WindowID: "win_1", Grade: 1, IdempotencyKey: "idem_empty",
		AssessmentType: MaterialText, MaterialBody: "   ",
	}, time.Now().UTC())
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("texto vazio deve falhar: %v", err)
	}
}

func newSession(t *testing.T) *Session {
	t.Helper()
	s, err := NewSession(SessionInput{
		ID: "sess_1", TenantID: "sch_a", SchoolID: "sch_a", ClassID: "cls_3a",
		StudentRef: "usr_al", WindowID: "win_1", TextVersionID: "txt_3ano_v1",
		IdempotencyKey: "idem_1", Grade: 3,
	}, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func reviewedSession(t *testing.T) *Session {
	t.Helper()
	s := newSession(t)
	now := time.Now().UTC()
	_ = s.MarkAudioValidated(now)
	_ = s.StartProcessing(now)
	if err := s.ApplyAIDraft(sampleDraft(), now); err != nil {
		t.Fatal(err)
	}
	return s
}

func sampleDraft() Analysis {
	tokens := []Token{
		{Index: 0, Expected: "O", Status: TokenCorrect, StartMS: 100, EndMS: 180, Confidence: 0.99},
		{Index: 1, Expected: "gato", Status: TokenCorrect, StartMS: 200, EndMS: 400, Confidence: 0.98},
		{Index: 2, Expected: "subiu", Status: TokenSubstitution, Spoken: "caiu", StartMS: 420, EndMS: 700, Confidence: 0.7},
		{Index: 3, Expected: "na", Status: TokenCorrect, StartMS: 720, EndMS: 800, Confidence: 0.97},
		{Index: 4, Expected: "árvore", Status: TokenCorrect, StartMS: 820, EndMS: 1200, Confidence: 0.96},
	}
	metrics := ComputeMetrics(tokens, 60, DefaultErrorRules())
	return Analysis{
		IdempotencyKey: "sess_1:pipeline_v1",
		Metrics:        metrics,
		Prosody:        Prosody{SuggestedLevel: 2, Confidence: 0.8},
		Tokens:         tokens,
		Classification: Classify(ClassifyInput{
			Grade: 3, AccuracyPct: metrics.AccuracyPct, PCPM: metrics.PCPM, Prosody: 2,
			CompleteSentences: 3, AIConfidence: 0.8,
		}, DefaultThresholds()),
	}
}
