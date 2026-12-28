package fluency_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	app "github.com/tonnarruda/didax/backend/internal/app/fluency"
	"github.com/tonnarruda/didax/backend/internal/domain/fluency"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/notification"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestCreateSessionIsIdempotent(t *testing.T) {
	svc, _ := setup(t)
	in := app.CreateSessionInput{
		ClassID: "cls_3a", StudentRef: "usr_al", WindowID: "win_1",
		TextVersionID: "txt_3ano_v1", Grade: 3, IdempotencyKey: "idem-1",
	}
	a, err := svc.CreateSession(context.Background(), teacher(), in)
	if err != nil {
		t.Fatal(err)
	}
	b, err := svc.CreateSession(context.Background(), teacher(), in)
	if err != nil {
		t.Fatal(err)
	}
	if a.ID != b.ID {
		t.Fatal("a mesma Idempotency-Key deve devolver a sessão original")
	}
	if !a.CreditReserved {
		t.Fatal("crédito reservado na criação")
	}
}

func TestInvalidAudioDoesNotSettleCredit(t *testing.T) {
	svc, fake := setup(t)
	fake.Quality = fluency.AudioQuality{SNRDB: 8, Valid: false, Flags: []string{"snr_below_threshold"}}
	sess := mustSession(t, svc)
	audio := speechWAV()
	if err := svc.PutAudio(context.Background(), teacher(), sess.ID, audio, "audio/wav"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CompleteUpload(context.Background(), teacher(), sess.ID, checksum(audio)); err != nil {
		t.Fatal(err)
	}
	got := drainPipeline(t, svc, sess.ID)
	if got.State != fluency.StateInvalidAudio || got.CreditSettled {
		t.Fatalf("invalid_audio sem crédito definitivo: %+v", got)
	}
}

func TestNoSpeechFromEngineInvalidatesAndRefunds(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status": "review_required", "reasons": []string{"no_speech_recognized"},
			"words": []any{}, "metrics": nil, "audio_seconds": 1,
		})
	}))
	t.Cleanup(srv.Close)

	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 5, 20, 14, 0, 0, 0, time.UTC)}
	svc := app.New(app.Deps{
		Repo: repo, Blobs: newMemBlobs(), Analyzer: app.NewEngineAnalyzer(srv.URL, "secret", srv.Client()),
		Clock: clock, IDs: &sys.SeqIDGen{}, Classes: stubClasses{},
	})
	txt, err := svc.CreateText(context.Background(), curator(), app.CreateTextInput{
		Grade: 3, BNCCCodes: []string{"EF35LP01"}, Body: "O gato subiu na árvore.",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PublishText(context.Background(), curator(), txt.ID, "txt_3ano_v1"); err != nil {
		t.Fatal(err)
	}
	sess := mustSession(t, svc)
	audio := speechWAV()
	if err := svc.PutAudio(context.Background(), teacher(), sess.ID, audio, "audio/wav"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CompleteUpload(context.Background(), teacher(), sess.ID, checksum(audio)); err != nil {
		t.Fatal(err)
	}
	got := drainPipeline(t, svc, sess.ID)
	if got.State != fluency.StateInvalidAudio || got.CreditSettled || got.CreditReserved {
		t.Fatalf("sem fala reconhecida deve ir a invalid_audio e estornar: %+v", got)
	}
	if got.InvalidReason != "no_speech_recognized" {
		t.Fatalf("motivo = %q", got.InvalidReason)
	}
}

func TestPipelineElapsedSUsesFirstEmission(t *testing.T) {
	svc, _ := setup(t)
	sess := mustSession(t, svc)
	audio := speechWAV()
	if err := svc.PutAudio(context.Background(), teacher(), sess.ID, audio, "audio/wav"); err != nil {
		t.Fatal(err)
	}
	got, err := svc.CompleteUpload(context.Background(), teacher(), sess.ID, checksum(audio))
	if err != nil {
		t.Fatal(err)
	}
	got = drainPipeline(t, svc, sess.ID)
	if got.AIDraft == nil {
		t.Fatal("rascunho ausente")
	}
	if got.AIDraft.Metrics.ElapsedS == 60 {
		t.Fatal("elapsed_s não pode ficar 60 quando a janela real é mais curta")
	}
	if got.AIDraft.Metrics.ElapsedS <= 0 || got.AIDraft.Metrics.ElapsedS > 1 {
		t.Fatalf("elapsed_s = %v, quer o tempo da primeira emissão até o fim do áudio de 1s", got.AIDraft.Metrics.ElapsedS)
	}
}

func TestCompleteUploadPublishesWithoutRunningAI(t *testing.T) {
	svc, fake, repo := setupRepo(t)
	sess := mustSession(t, svc)
	audio := speechWAV()
	if err := svc.PutAudio(context.Background(), teacher(), sess.ID, audio, "audio/wav"); err != nil {
		t.Fatal(err)
	}
	got, err := svc.CompleteUpload(context.Background(), teacher(), sess.ID, checksum(audio))
	if err != nil {
		t.Fatal(err)
	}
	if got.State != fluency.StateAudioValidated || got.AIDraft != nil {
		t.Fatalf("complete-upload deve parar em audio_validated: %+v", got)
	}
	if fake.Calls != 0 {
		t.Fatalf("complete-upload não pode esperar o worker: calls=%d", fake.Calls)
	}
	logs, err := repo.ListFluencyAudit(context.Background(), "sch_a", sess.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) == 0 || logs[0].Action != "FluencySessionCreated" {
		t.Fatalf("complete-upload deve publicar FluencySessionCreated: %+v", logs)
	}
}

func TestProcessQueuedConsumesAnalysisToTeacherReview(t *testing.T) {
	svc, fake := setup(t)
	sess := mustSession(t, svc)
	audio := speechWAV()
	if err := svc.PutAudio(context.Background(), teacher(), sess.ID, audio, "audio/wav"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CompleteUpload(context.Background(), teacher(), sess.ID, checksum(audio)); err != nil {
		t.Fatal(err)
	}
	got := drainPipeline(t, svc, sess.ID)
	if got.State != fluency.StatePendingTeacherReview || got.AIDraft == nil {
		t.Fatalf("worker: %+v", got)
	}
	if fake.Calls != 1 {
		t.Fatalf("analyzer calls = %d", fake.Calls)
	}
	if err := svc.ProcessQueued(context.Background()); err != nil {
		t.Fatal(err)
	}
	if fake.Calls != 1 {
		t.Fatal("fila já consumida não pode reanalisar")
	}
}

func TestDuplicateAnalysisDoesNotDuplicate(t *testing.T) {
	svc, fake, repo := setupRepo(t)
	sess := mustSession(t, svc)
	audio := speechWAV()
	_ = svc.PutAudio(context.Background(), teacher(), sess.ID, audio, "audio/wav")
	if _, err := svc.CompleteUpload(context.Background(), teacher(), sess.ID, checksum(audio)); err != nil {
		t.Fatal(err)
	}
	got := drainPipeline(t, svc, sess.ID)
	n := len(got.AIDraft.Tokens)
	reserved := got.CreditReserved
	logs, err := repo.ListFluencyAudit(context.Background(), "sch_a", got.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.ApplyCompleted(context.Background(), "sch_a", got.ID, *got.AIDraft); err != nil {
		t.Fatal(err)
	}
	again, _ := svc.GetSession(context.Background(), teacher(), got.ID)
	if len(again.AIDraft.Tokens) != n {
		t.Fatal("evento duplicado não pode duplicar tokens")
	}
	if again.CreditReserved != reserved {
		t.Fatal("evento duplicado não pode duplicar crédito")
	}
	againLogs, _ := repo.ListFluencyAudit(context.Background(), "sch_a", got.ID)
	if len(againLogs) != len(logs) {
		t.Fatalf("evento duplicado não pode duplicar logs: %d -> %d", len(logs), len(againLogs))
	}
	if fake.Calls != 1 {
		t.Fatalf("analyzer calls = %d", fake.Calls)
	}
	if got.AIDraft.EventID == "" || got.AIDraft.RubricVersion == "" || got.AIDraft.ModelPipelineVersion == "" {
		t.Fatalf("FluencyAnalysisCompleted incompleto: %+v", got.AIDraft)
	}
}

func TestTeacherReviewKeepsAIDraft(t *testing.T) {
	svc, _, repo := setupRepo(t)
	sess := readyReview(t, svc)
	tokens := append([]fluency.Token{}, sess.AIDraft.Tokens...)
	tokens[0].Status = fluency.TokenOmission
	beforePPM := sess.Current.Metrics.PPM
	beforeAcc := sess.Current.Metrics.AccuracyPct
	beforeTier := sess.Current.Classification.Tier
	got, err := svc.Review(context.Background(), teacher(), sess.ID, fluency.TeacherReview{Tokens: tokens, Prosody: 3})
	if err != nil {
		t.Fatal(err)
	}
	if got.State != fluency.StateTeacherAdjusted {
		t.Fatalf("estado = %s", got.State)
	}
	if got.Current.Metrics.PPM == beforePPM || got.Current.Metrics.AccuracyPct == beforeAcc {
		t.Fatalf("PATCH deve recalcular PPM e precisão: %+v", got.Current.Metrics)
	}
	if got.Current.Classification.Tier == beforeTier && beforeTier == fluency.TierLeitorFluente {
		t.Fatalf("faixa deve refletir o novo estado: %s", got.Current.Classification.Tier)
	}
	if got.AIDraft.Tokens[0].Status == fluency.TokenOmission {
		t.Fatal("ai_draft intacto")
	}
	logs, err := repo.ListFluencyAudit(context.Background(), "sch_a", sess.ID)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, log := range logs {
		if log.Action == "teacher_adjusted" && log.Before != nil && log.After != nil {
			found = true
		}
	}
	if !found {
		t.Fatalf("audit log da revisão ausente: %+v", logs)
	}
}

func TestStudentCannotReview(t *testing.T) {
	svc, _ := setup(t)
	sess := readyReview(t, svc)
	_, err := svc.Review(context.Background(), student(), sess.ID, fluency.TeacherReview{Prosody: 3, ProsodyOnly: true})
	if lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("aluno não revisa: %v", err)
	}
}

func TestStudentCannotSeeReviewPayload(t *testing.T) {
	svc, _ := setup(t)
	sess := readyReview(t, svc)
	_, err := svc.ReviewView(context.Background(), student(), sess.ID)
	if lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("aluno não vê faixa nem áudio: %v", err)
	}
}

func TestStudentCannotGetProcessedSession(t *testing.T) {
	svc, _ := setup(t)
	sess := readyReview(t, svc)
	_, err := svc.GetSession(context.Background(), student(), sess.ID)
	if lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("aluno não acessa histórico da sessão processada: %v", err)
	}
	active, err := svc.CreateSession(context.Background(), teacher(), app.CreateSessionInput{
		ClassID: "cls_3a", StudentRef: "usr_al", WindowID: "win_1",
		TextVersionID: "txt_3ano_v1", Grade: 3, IdempotencyKey: "k-student-active",
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.GetSession(context.Background(), student(), active.ID)
	if err != nil || got.ID != active.ID {
		t.Fatalf("aluno lê a sessão ativa: %+v %v", got, err)
	}
}

func TestPurgeRemovesBlobKeepsSnapshot(t *testing.T) {
	svc, _, repo := setupRepo(t)
	sess := readyReview(t, svc)
	if _, err := svc.Consolidate(context.Background(), teacher(), sess.ID); err != nil {
		t.Fatal(err)
	}
	stored, _ := repo.FindFluencySession(context.Background(), "sch_a", sess.ID)
	stored.PurgeAt = time.Date(2026, 5, 20, 13, 0, 0, 0, time.UTC)
	_ = repo.UpdateFluencySession(context.Background(), stored)
	if err := svc.PurgeDue(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, _ := repo.FindFluencySession(context.Background(), "sch_a", sess.ID)
	if got.State != fluency.StateAudioPurged || got.AudioMeta.ObjectKey != "" || got.FinalSnapshot == nil {
		t.Fatalf("expurgo: %+v", got)
	}
}

func TestKillSwitchKeepsCollectionWithoutAI(t *testing.T) {
	svc, fake := setup(t)
	svc.SetAIEnabled(false)
	sess := mustSession(t, svc)
	_ = svc.PutAudio(context.Background(), teacher(), sess.ID, speechWAV(), "audio/wav")
	got, err := svc.CompleteUpload(context.Background(), teacher(), sess.ID, checksum(speechWAV()))
	if err != nil {
		t.Fatal(err)
	}
	if got.State != fluency.StateAudioValidated || fake.Calls != 0 {
		t.Fatalf("kill switch: estado=%s calls=%d", got.State, fake.Calls)
	}
}

func TestKillSwitchStillPublishesSessionCreated(t *testing.T) {
	svc, _, repo := setupRepo(t)
	svc.SetAIEnabled(false)
	sess := mustSession(t, svc)
	_ = svc.PutAudio(context.Background(), teacher(), sess.ID, speechWAV(), "audio/wav")
	if _, err := svc.CompleteUpload(context.Background(), teacher(), sess.ID, checksum(speechWAV())); err != nil {
		t.Fatal(err)
	}
	logs, err := repo.ListFluencyAudit(context.Background(), "sch_a", sess.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) == 0 || logs[0].Action != "FluencySessionCreated" {
		t.Fatalf("complete-upload deve publicar FluencySessionCreated: %+v", logs)
	}
}

func TestLowSNRGoesInvalidWithoutSettlingCredit(t *testing.T) {
	svc, _ := setup(t)
	sess := mustSession(t, svc)
	audio := noisyWAV()
	if err := svc.PutAudio(context.Background(), teacher(), sess.ID, audio, "audio/wav"); err != nil {
		t.Fatal(err)
	}
	got, err := svc.CompleteUpload(context.Background(), teacher(), sess.ID, checksum(audio))
	if err != nil {
		t.Fatal(err)
	}
	if got.State != fluency.StateInvalidAudio || got.CreditSettled {
		t.Fatalf("SNR baixo: %+v", got)
	}
}

func TestChecksumMismatchIsInvalidAudio(t *testing.T) {
	svc, _ := setup(t)
	sess := mustSession(t, svc)
	if err := svc.PutAudio(context.Background(), teacher(), sess.ID, speechWAV(), "audio/wav"); err != nil {
		t.Fatal(err)
	}
	got, err := svc.CompleteUpload(context.Background(), teacher(), sess.ID, "deadbeef")
	if err != nil {
		t.Fatal(err)
	}
	if got.State != fluency.StateInvalidAudio {
		t.Fatalf("checksum: %s", got.State)
	}
}

func TestTeacherListsOnlyLinkedClassSessions(t *testing.T) {
	svc, _ := setup(t)
	_ = mustSession(t, svc)
	other := lessonplan.Actor{UserID: "usr_outro", Role: lessonplan.RoleProfessor, TenantID: "sch_a", ClassIDs: []string{"cls_outra"}}
	list, err := svc.ListSessions(context.Background(), other, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 0 {
		t.Fatalf("professor de outra turma não lista a sessão: %d", len(list))
	}
	queue, err := svc.ListReviewQueue(context.Background(), other, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(queue) != 0 {
		t.Fatalf("professor de outra turma não vê a fila: %d", len(queue))
	}
}

func TestStudentListShowsOwnReadings(t *testing.T) {
	svc, _ := setup(t)
	done := readyReview(t, svc)
	pending, err := svc.CreateSession(context.Background(), teacher(), app.CreateSessionInput{
		ClassID: "cls_3a", StudentRef: "usr_al", WindowID: "win_1",
		TextVersionID: "txt_3ano_v1", Grade: 3, IdempotencyKey: "k-student-pending",
	})
	if err != nil {
		t.Fatal(err)
	}
	list, err := svc.ListSessions(context.Background(), student(), "")
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]fluency.SessionState{}
	for _, sess := range list {
		ids[sess.ID] = sess.State
	}
	if ids[done.ID] != fluency.StatePendingTeacherReview {
		t.Fatalf("aluno vê a leitura em revisão: %+v", ids)
	}
	if ids[pending.ID] != fluency.StateCreated {
		t.Fatalf("aluno vê a leitura pendente: %+v", ids)
	}
	other := lessonplan.Actor{UserID: "usr_al2", Role: lessonplan.RoleStudent, TenantID: "sch_a", ClassIDs: []string{"cls_3a"}}
	hidden, err := svc.ListSessions(context.Background(), other, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(hidden) != 0 {
		t.Fatalf("aluno não vê leitura de outro aluno: %d", len(hidden))
	}
}

func TestCreditCeilingBlocksNewSession(t *testing.T) {
	svc, _ := setup(t)
	svc.SetCreditBudget(1)
	_ = mustSession(t, svc)
	_, err := svc.CreateSession(context.Background(), teacher(), app.CreateSessionInput{
		ClassID: "cls_3a", StudentRef: "usr_al", WindowID: "win_1",
		TextVersionID: "txt_3ano_v1", Grade: 3, IdempotencyKey: "segunda",
	})
	if lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("teto 100%% deve bloquear: %v", err)
	}
}

func TestClassCreditCeilingBlocksOnlyThatClass(t *testing.T) {
	svc, _ := setup(t)
	svc.SetCreditBudget(10)
	svc.SetClassCreditBudget(1)
	_ = mustSession(t, svc)
	_, err := svc.CreateSession(context.Background(), curator(), app.CreateSessionInput{
		ClassID: "cls_3a", StudentRef: "usr_al", WindowID: "win_1",
		TextVersionID: "txt_3ano_v1", Grade: 3, IdempotencyKey: "mesma-turma",
	})
	if lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("teto da turma deve bloquear a mesma turma: %v", err)
	}
	other, err := svc.CreateSession(context.Background(), curator(), app.CreateSessionInput{
		ClassID: "cls_3b", StudentRef: "usr_al2", WindowID: "win_1",
		TextVersionID: "txt_3ano_v1", Grade: 3, IdempotencyKey: "outra-turma",
	})
	if err != nil || other == nil {
		t.Fatalf("outra turma ainda cabe no teto da escola: %v", err)
	}
}

func TestDashboardWarnsWhenClassReachesEightyPercent(t *testing.T) {
	svc, _ := setup(t)
	svc.SetCreditBudget(10)
	svc.SetClassCreditBudget(1)
	_ = mustSession(t, svc)
	dash, err := svc.Dashboard(context.Background(), coordinator(), "")
	if err != nil {
		t.Fatal(err)
	}
	if dash["cost_alert"] != "budget_blocked" && dash["cost_alert"] != "budget_warning" {
		t.Fatalf("turma no teto deve alertar: %+v", dash)
	}
}

func TestPublishedSNRThresholdInvalidatesUpload(t *testing.T) {
	svc, _ := setup(t)
	audio := speechWAV()
	base := fluency.AssessAudio(audio, "audio/wav")
	th := fluency.DefaultThresholds()
	th.MinSNRDB = base.SNRDB + 1
	if _, err := svc.PublishThresholds(context.Background(), curator(), th); err != nil {
		t.Fatal(err)
	}
	sess := mustSession(t, svc)
	_ = svc.PutAudio(context.Background(), teacher(), sess.ID, audio, "audio/wav")
	got, err := svc.CompleteUpload(context.Background(), teacher(), sess.ID, checksum(audio))
	if err != nil {
		t.Fatal(err)
	}
	if got.State != fluency.StateInvalidAudio || got.CreditSettled {
		t.Fatalf("SNR abaixo do limiar publicado: %+v", got)
	}
}

func TestPublishedYearRulesCountRepetitionInPipeline(t *testing.T) {
	svc, fake := setup(t)
	fake.Repeat = true
	th := fluency.DefaultThresholds()
	th.ErrorRulesByGrade = map[int]fluency.ErrorRules{3: {CountRepetition: true}}
	if _, err := svc.PublishThresholds(context.Background(), curator(), th); err != nil {
		t.Fatal(err)
	}
	sess := mustSession(t, svc)
	audio := speechWAV()
	_ = svc.PutAudio(context.Background(), teacher(), sess.ID, audio, "audio/wav")
	if _, err := svc.CompleteUpload(context.Background(), teacher(), sess.ID, checksum(audio)); err != nil {
		t.Fatal(err)
	}
	got := drainPipeline(t, svc, sess.ID)
	if got.Current == nil || got.Current.Metrics.UncorrectedErrors < 1 {
		t.Fatalf("pipeline deve contar repetição do 3º ano: %+v", got.Current)
	}
}

func TestPublishedYearRulesCountRepetitionOnReview(t *testing.T) {
	svc, _ := setup(t)
	th := fluency.DefaultThresholds()
	th.ErrorRulesByGrade = map[int]fluency.ErrorRules{3: {CountRepetition: true}}
	if _, err := svc.PublishThresholds(context.Background(), curator(), th); err != nil {
		t.Fatal(err)
	}
	sess := mustSession(t, svc)
	audio := speechWAV()
	_ = svc.PutAudio(context.Background(), teacher(), sess.ID, audio, "audio/wav")
	if _, err := svc.CompleteUpload(context.Background(), teacher(), sess.ID, checksum(audio)); err != nil {
		t.Fatal(err)
	}
	got := drainPipeline(t, svc, sess.ID)
	tokens := append([]fluency.Token{}, got.Current.Tokens...)
	tokens[1].Status = fluency.TokenRepetition
	reviewed, err := svc.Review(context.Background(), teacher(), sess.ID, fluency.TeacherReview{Tokens: tokens, Prosody: 3})
	if err != nil {
		t.Fatal(err)
	}
	if reviewed.Current.Metrics.UncorrectedErrors < 2 {
		t.Fatalf("regra do 3º ano deve somar a repetição ao erro: %+v", reviewed.Current.Metrics)
	}
}

func TestRetryExhaustionGoesDeadLetterAndRefunds(t *testing.T) {
	svc, fake, repo := setupRepo(t)
	fake.Err = errBoom{}
	sess := mustSession(t, svc)
	_ = svc.PutAudio(context.Background(), teacher(), sess.ID, speechWAV(), "audio/wav")
	_, _ = svc.CompleteUpload(context.Background(), teacher(), sess.ID, checksum(speechWAV()))
	_ = svc.ProcessQueued(context.Background())
	for i := 0; i < 6; i++ {
		stored, _ := repo.FindFluencySession(context.Background(), "sch_a", sess.ID)
		stored.NextRetryAt = time.Time{}
		_ = repo.UpdateFluencySession(context.Background(), stored)
		_ = svc.RetryFailed(context.Background())
	}
	got, _ := svc.GetSession(context.Background(), teacher(), sess.ID)
	if got.State != fluency.StateDeadLetter || got.CreditReserved {
		t.Fatalf("dead_letter com estorno: %+v", got)
	}
}

func TestAutoConsolidateUsesPublishedConfidence(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 5, 20, 14, 0, 0, 0, time.UTC)}
	fake := app.NewFakeAnalyzer()
	svc := app.New(app.Deps{
		Repo: repo, Blobs: newMemBlobs(), Analyzer: fake, Clock: clock, IDs: &sys.SeqIDGen{},
		Classes: stubClasses{},
	})
	txt, err := svc.CreateText(context.Background(), curator(), app.CreateTextInput{
		Grade: 3, BNCCCodes: []string{"EF35LP01"}, Body: "O gato subiu na árvore.",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PublishText(context.Background(), curator(), txt.ID, "txt_3ano_v1"); err != nil {
		t.Fatal(err)
	}
	svc.SetAutoConsolidateDays(1)
	sess := mustSession(t, svc)
	audio := speechWAV()
	_ = svc.PutAudio(context.Background(), teacher(), sess.ID, audio, "audio/wav")
	if _, err := svc.CompleteUpload(context.Background(), teacher(), sess.ID, checksum(audio)); err != nil {
		t.Fatal(err)
	}
	got := drainPipeline(t, svc, sess.ID)
	if got.Current == nil || got.Current.Prosody.Confidence >= 0.8 {
		t.Fatalf("pré-condição: confiança acústica abaixo de 0,8: %+v", got.Current)
	}
	clock.Advance(48 * time.Hour)
	if err := svc.AutoConsolidateDue(context.Background()); err != nil {
		t.Fatal(err)
	}
	stored, err := svc.GetSession(context.Background(), teacher(), sess.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.State != fluency.StateConsolidated {
		t.Fatalf("confiança acima do limiar publicado deve consolidar: %s", stored.State)
	}
}

func TestDeadLetterNotifiesClassTeacher(t *testing.T) {
	svc, fake, repo := setupRepo(t)
	notes := &stubNotes{}
	svc.SetNotifications(notes)
	fake.Err = errBoom{}
	sess := mustSession(t, svc)
	_ = svc.PutAudio(context.Background(), teacher(), sess.ID, speechWAV(), "audio/wav")
	_, _ = svc.CompleteUpload(context.Background(), teacher(), sess.ID, checksum(speechWAV()))
	_ = svc.ProcessQueued(context.Background())
	for i := 0; i < 6; i++ {
		stored, _ := repo.FindFluencySession(context.Background(), "sch_a", sess.ID)
		stored.NextRetryAt = time.Time{}
		_ = repo.UpdateFluencySession(context.Background(), stored)
		_ = svc.RetryFailed(context.Background())
	}
	if len(notes.items) == 0 || notes.items[0].UserID != "usr_prof" {
		t.Fatalf("dead_letter deve avisar o professor: %+v", notes.items)
	}
}

func TestDeadLetterNotifiesSchoolOperation(t *testing.T) {
	svc, fake, repo := setupRepo(t)
	notes := &stubNotes{}
	svc.SetNotifications(notes)
	svc.SetOperators(stubOperators{ids: []string{"usr_admin"}})
	fake.Err = errBoom{}
	sess := mustSession(t, svc)
	_ = svc.PutAudio(context.Background(), teacher(), sess.ID, speechWAV(), "audio/wav")
	_, _ = svc.CompleteUpload(context.Background(), teacher(), sess.ID, checksum(speechWAV()))
	_ = svc.ProcessQueued(context.Background())
	for i := 0; i < 6; i++ {
		stored, _ := repo.FindFluencySession(context.Background(), "sch_a", sess.ID)
		stored.NextRetryAt = time.Time{}
		_ = repo.UpdateFluencySession(context.Background(), stored)
		_ = svc.RetryFailed(context.Background())
	}
	seen := map[string]bool{}
	for _, n := range notes.items {
		seen[n.UserID] = true
	}
	if !seen["usr_prof"] || !seen["usr_admin"] {
		t.Fatalf("dead_letter deve avisar docente e operação: %+v", notes.items)
	}
}

type stubOperators struct{ ids []string }

func (s stubOperators) SchoolOperators(context.Context, string) ([]string, error) {
	return s.ids, nil
}

type stubNotes struct{ items []notification.Notification }

func (s *stubNotes) AddNotification(_ context.Context, n *notification.Notification) (bool, error) {
	s.items = append(s.items, *n)
	return true, nil
}
func (s *stubNotes) FindNotification(context.Context, string, string, string) (*notification.Notification, error) {
	return nil, nil
}
func (s *stubNotes) UpdateNotification(context.Context, *notification.Notification) error { return nil }
func (s *stubNotes) ListNotifications(context.Context, string, string, int) ([]*notification.Notification, error) {
	return nil, nil
}
func (s *stubNotes) ClearNotificationRead(context.Context, string, string, string) error { return nil }

type errBoom struct{}

func (errBoom) Error() string { return "timeout" }

func setup(t *testing.T) (*app.Service, *app.FakeAnalyzer) {
	t.Helper()
	svc, fake, _ := setupRepo(t)
	return svc, fake
}

func setupRepo(t *testing.T) (*app.Service, *app.FakeAnalyzer, *memrepo.Repo) {
	t.Helper()
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 5, 20, 14, 0, 0, 0, time.UTC)}
	fake := app.NewFakeAnalyzer()
	svc := app.New(app.Deps{
		Repo: repo, Blobs: newMemBlobs(), Analyzer: fake, Clock: clock, IDs: &sys.SeqIDGen{},
		Classes: stubClasses{},
	})
	txt, err := svc.CreateText(context.Background(), curator(), app.CreateTextInput{
		Grade: 3, BNCCCodes: []string{"EF35LP01"}, Body: "O gato subiu na árvore.",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PublishText(context.Background(), curator(), txt.ID, "txt_3ano_v1"); err != nil {
		t.Fatal(err)
	}
	return svc, fake, repo
}

func mustSession(t *testing.T, svc *app.Service) *fluency.Session {
	t.Helper()
	s, err := svc.CreateSession(context.Background(), teacher(), app.CreateSessionInput{
		ClassID: "cls_3a", StudentRef: "usr_al", WindowID: "win_1",
		TextVersionID: "txt_3ano_v1", Grade: 3, IdempotencyKey: "k-" + t.Name(),
	})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func readyReview(t *testing.T, svc *app.Service) *fluency.Session {
	t.Helper()
	sess := mustSession(t, svc)
	audio := speechWAV()
	_ = svc.PutAudio(context.Background(), teacher(), sess.ID, audio, "audio/wav")
	if _, err := svc.CompleteUpload(context.Background(), teacher(), sess.ID, checksum(audio)); err != nil {
		t.Fatal(err)
	}
	return drainPipeline(t, svc, sess.ID)
}

func drainPipeline(t *testing.T, svc *app.Service, sessionID string) *fluency.Session {
	t.Helper()
	if err := svc.ProcessQueued(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, err := svc.GetSession(context.Background(), teacher(), sessionID)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func teacher() lessonplan.Actor {
	return lessonplan.Actor{UserID: "usr_prof", Role: lessonplan.RoleProfessor, TenantID: "sch_a", ClassIDs: []string{"cls_3a"}}
}
func student() lessonplan.Actor {
	return lessonplan.Actor{UserID: "usr_al", Role: lessonplan.RoleStudent, TenantID: "sch_a", ClassIDs: []string{"cls_3a"}}
}
func curator() lessonplan.Actor {
	return lessonplan.Actor{UserID: "usr_cur", Role: lessonplan.RoleAdmin, TenantID: "sch_a"}
}
func coordinator() lessonplan.Actor {
	return lessonplan.Actor{UserID: "usr_coord", Role: lessonplan.RoleCoordinator, TenantID: "sch_a"}
}

type stubClasses struct{}

func (stubClasses) TeacherHasClass(_ context.Context, _, teacherID, classID string) (bool, error) {
	return teacherID == "usr_prof" && classID == "cls_3a", nil
}
func (stubClasses) StudentInClass(_ context.Context, _, studentID, classID string) (bool, error) {
	return studentID == "usr_al" && classID == "cls_3a", nil
}
func (stubClasses) TeachersOfClass(_ context.Context, _, classID string) ([]string, error) {
	if classID == "cls_3a" {
		return []string{"usr_prof"}, nil
	}
	return nil, nil
}

type memBlobs struct {
	data map[string][]byte
	ct   map[string]string
}

func newMemBlobs() *memBlobs {
	return &memBlobs{data: map[string][]byte{}, ct: map[string]string{}}
}

func (m *memBlobs) Put(_ context.Context, key string, data []byte, contentType string) error {
	m.data[key] = append([]byte{}, data...)
	m.ct[key] = contentType
	return nil
}
func (m *memBlobs) Get(_ context.Context, key string) ([]byte, string, error) {
	return m.data[key], m.ct[key], nil
}
func (m *memBlobs) Delete(_ context.Context, key string) error {
	delete(m.data, key)
	return nil
}

func TestReviewQueuePutsPriorityFirst(t *testing.T) {
	svc, fake := setup(t)
	fake.Quality = fluency.AudioQuality{SNRDB: 22, Valid: true, Flags: []string{"overlapping_speech"}}
	first := mustSession(t, svc)
	_ = svc.PutAudio(context.Background(), teacher(), first.ID, speechWAV(), "audio/wav")
	if _, err := svc.CompleteUpload(context.Background(), teacher(), first.ID, checksum(speechWAV())); err != nil {
		t.Fatal(err)
	}
	got := drainPipeline(t, svc, first.ID)
	if !got.Current.Classification.NeedsPriorityReview {
		t.Fatal("overlapping_speech deve priorizar a revisão")
	}
	queue, err := svc.ListReviewQueue(context.Background(), teacher(), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(queue) == 0 || !queue[0].Current.Classification.NeedsPriorityReview {
		t.Fatalf("fila priorizada: %+v", queue)
	}
}

func TestDashboardShowsEvolutionWithoutStudentRanking(t *testing.T) {
	svc, _ := setup(t)
	sess := readyReview(t, svc)
	if _, err := svc.Consolidate(context.Background(), teacher(), sess.ID); err != nil {
		t.Fatal(err)
	}
	dash, err := svc.Dashboard(context.Background(), coordinator(), "")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := dash["ranking"]; ok {
		t.Fatal("painel não pode trazer ranking de alunos")
	}
	evo, _ := dash["evolution"].([]map[string]any)
	if len(evo) == 0 {
		t.Fatalf("evolução por janela ausente: %+v", dash)
	}
}

func TestCancelDiscardsIncompleteDraft(t *testing.T) {
	svc, _ := setup(t)
	sess := mustSession(t, svc)
	got, err := svc.Cancel(context.Background(), teacher(), sess.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.State != fluency.StateCancelled || got.CreditReserved {
		t.Fatalf("cancelar: %+v", got)
	}
}

func TestExpireStaleCreatedSessions(t *testing.T) {
	svc, _, repo := setupRepo(t)
	sess := mustSession(t, svc)
	stored, _ := repo.FindFluencySession(context.Background(), "sch_a", sess.ID)
	stored.CreatedAt = time.Date(2026, 5, 18, 14, 0, 0, 0, time.UTC)
	_ = repo.UpdateFluencySession(context.Background(), stored)
	if err := svc.ExpireStale(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, _ := repo.FindFluencySession(context.Background(), "sch_a", sess.ID)
	if got.State != fluency.StateExpired || got.CreditReserved {
		t.Fatalf("expired: %+v", got)
	}
}

func TestRetryAfterInvalidAudioRespectsClassCeiling(t *testing.T) {
	svc, _ := setup(t)
	svc.SetCreditBudget(10)
	svc.SetClassCreditBudget(1)
	first := mustSession(t, svc)
	audio := noisyWAV()
	_ = svc.PutAudio(context.Background(), teacher(), first.ID, audio, "audio/wav")
	if _, err := svc.CompleteUpload(context.Background(), teacher(), first.ID, checksum(audio)); err != nil {
		t.Fatal(err)
	}
	_, err := svc.CreateSession(context.Background(), teacher(), app.CreateSessionInput{
		ClassID: "cls_3a", StudentRef: "usr_al", WindowID: "win_1",
		TextVersionID: "txt_3ano_v1", Grade: 3, IdempotencyKey: "ocupa-teto",
	})
	if err != nil {
		t.Fatal(err)
	}
	err = svc.PutAudio(context.Background(), teacher(), first.ID, speechWAV(), "audio/wav")
	if lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("nova tentativa não pode furar o teto da turma: %v", err)
	}
}

func TestRetryAfterInvalidAudioReservesCreditAgain(t *testing.T) {
	svc, _ := setup(t)
	sess := mustSession(t, svc)
	audio := noisyWAV()
	_ = svc.PutAudio(context.Background(), teacher(), sess.ID, audio, "audio/wav")
	got, err := svc.CompleteUpload(context.Background(), teacher(), sess.ID, checksum(audio))
	if err != nil {
		t.Fatal(err)
	}
	if got.CreditReserved {
		t.Fatal("invalid_audio estorna a reserva")
	}
	if err := svc.PutAudio(context.Background(), teacher(), sess.ID, speechWAV(), "audio/wav"); err != nil {
		t.Fatal(err)
	}
	again, _ := svc.GetSession(context.Background(), teacher(), sess.ID)
	if !again.CreditReserved {
		t.Fatal("nova tentativa reserva crédito de novo")
	}
}

func TestPublishThresholdsRequiresCurator(t *testing.T) {
	svc, _ := setup(t)
	if _, err := svc.PublishThresholds(context.Background(), teacher(), fluency.DefaultThresholds()); err == nil {
		t.Fatal("professor não publica tabela de limiares")
	}
}

func TestPublishedThresholdsChangeClassification(t *testing.T) {
	svc, _ := setup(t)
	th := fluency.DefaultThresholds()
	th.PreReaderAccuracy = 90
	th.BeginnerAccuracyMax = 90
	ver, err := svc.PublishThresholds(context.Background(), curator(), th)
	if err != nil {
		t.Fatal(err)
	}
	if ver.Version != 1 || ver.TenantID != "sch_a" {
		t.Fatalf("versão publicada: %+v", ver)
	}
	got, err := svc.GetThresholds(context.Background(), curator())
	if err != nil || got.Values.PreReaderAccuracy != 90 {
		t.Fatalf("tabela vigente: %+v %v", got, err)
	}
	sess := mustSession(t, svc)
	audio := speechWAV()
	_ = svc.PutAudio(context.Background(), teacher(), sess.ID, audio, "audio/wav")
	if _, err := svc.CompleteUpload(context.Background(), teacher(), sess.ID, checksum(audio)); err != nil {
		t.Fatal(err)
	}
	done := drainPipeline(t, svc, sess.ID)
	if done.Current == nil || done.Current.Classification.Tier != fluency.TierPreLeitor {
		t.Fatalf("limiar publicado deve classificar a sessão: %+v", done.Current)
	}
}

func TestGetThresholdsReturnsDefaultsWhenUnpublished(t *testing.T) {
	svc, _ := setup(t)
	got, err := svc.GetThresholds(context.Background(), curator())
	if err != nil {
		t.Fatal(err)
	}
	if got.Version != 0 || got.Values.PreReaderAccuracy != fluency.DefaultThresholds().PreReaderAccuracy {
		t.Fatalf("sem publicação usa a tabela v1: %+v", got)
	}
}

func TestPipelineUsesAcousticProsody(t *testing.T) {
	svc, _ := setup(t)
	sess := mustSession(t, svc)
	audio := speechWAV()
	_ = svc.PutAudio(context.Background(), teacher(), sess.ID, audio, "audio/wav")
	if _, err := svc.CompleteUpload(context.Background(), teacher(), sess.ID, checksum(audio)); err != nil {
		t.Fatal(err)
	}
	got := drainPipeline(t, svc, sess.ID)
	want := fluency.EstimateProsody(audio, "audio/wav")
	if got.AIDraft == nil || got.AIDraft.Prosody.SuggestedLevel != want.SuggestedLevel {
		t.Fatalf("prosódia do pipeline = %+v, acústica = %+v", got.AIDraft, want)
	}
	if got.AIDraft.Prosody.Confidence == 0.5 && got.AIDraft.Prosody.SuggestedLevel == 2 {
		t.Fatal("pipeline não pode devolver o nível fixo do motor")
	}
}

func TestSignedUploadURLHasTTL(t *testing.T) {
	svc, _ := setup(t)
	svc.SetUploadSecret("secret")
	sess := mustSession(t, svc)
	ticket, err := svc.IssueUploadURL(context.Background(), teacher(), sess.ID)
	if err != nil {
		t.Fatal(err)
	}
	if ticket.ExpiresAt.IsZero() || ticket.Signature == "" || ticket.URL == "" {
		t.Fatalf("URL assinada com TTL: %+v", ticket)
	}
}

func TestReprocessDeadLetterRunsPipelineAgain(t *testing.T) {
	svc, fake, repo := setupRepo(t)
	fake.Err = errBoom{}
	sess := mustSession(t, svc)
	_ = svc.PutAudio(context.Background(), teacher(), sess.ID, speechWAV(), "audio/wav")
	_, _ = svc.CompleteUpload(context.Background(), teacher(), sess.ID, checksum(speechWAV()))
	_ = svc.ProcessQueued(context.Background())
	for i := 0; i < 6; i++ {
		stored, _ := repo.FindFluencySession(context.Background(), "sch_a", sess.ID)
		stored.NextRetryAt = time.Time{}
		_ = repo.UpdateFluencySession(context.Background(), stored)
		_ = svc.RetryFailed(context.Background())
	}
	got, _ := svc.GetSession(context.Background(), teacher(), sess.ID)
	if got.State != fluency.StateDeadLetter {
		t.Fatalf("pré-condição dead_letter: %s", got.State)
	}
	fake.Err = nil
	reprocessed, err := svc.Reprocess(context.Background(), teacher(), sess.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reprocessed.State != fluency.StatePendingTeacherReview || reprocessed.AIDraft == nil {
		t.Fatalf("reprocessar dead_letter: %+v", reprocessed)
	}
	if !reprocessed.CreditReserved {
		t.Fatal("reprocessar reserva crédito de novo")
	}
}

func TestReprocessDeadLetterRespectsClassCeiling(t *testing.T) {
	svc, fake, repo := setupRepo(t)
	svc.SetCreditBudget(10)
	svc.SetClassCreditBudget(1)
	fake.Err = errBoom{}
	sess := mustSession(t, svc)
	_ = svc.PutAudio(context.Background(), teacher(), sess.ID, speechWAV(), "audio/wav")
	_, _ = svc.CompleteUpload(context.Background(), teacher(), sess.ID, checksum(speechWAV()))
	_ = svc.ProcessQueued(context.Background())
	for i := 0; i < 6; i++ {
		stored, _ := repo.FindFluencySession(context.Background(), "sch_a", sess.ID)
		stored.NextRetryAt = time.Time{}
		_ = repo.UpdateFluencySession(context.Background(), stored)
		_ = svc.RetryFailed(context.Background())
	}
	_, err := svc.CreateSession(context.Background(), teacher(), app.CreateSessionInput{
		ClassID: "cls_3a", StudentRef: "usr_al", WindowID: "win_1",
		TextVersionID: "txt_3ano_v1", Grade: 3, IdempotencyKey: "ocupa-teto-dlq",
	})
	if err != nil {
		t.Fatal(err)
	}
	fake.Err = nil
	_, err = svc.Reprocess(context.Background(), teacher(), sess.ID)
	if lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("reprocessar não pode furar o teto da turma: %v", err)
	}
}

func TestKillSwitchQueueDrainsWhenAIReturns(t *testing.T) {
	svc, fake := setup(t)
	svc.SetAIEnabled(false)
	sess := mustSession(t, svc)
	_ = svc.PutAudio(context.Background(), teacher(), sess.ID, speechWAV(), "audio/wav")
	got, err := svc.CompleteUpload(context.Background(), teacher(), sess.ID, checksum(speechWAV()))
	if err != nil {
		t.Fatal(err)
	}
	if got.State != fluency.StateAudioValidated {
		t.Fatalf("kill switch: %s", got.State)
	}
	svc.SetAIEnabled(true)
	if err := svc.ProcessQueued(context.Background()); err != nil {
		t.Fatal(err)
	}
	again, _ := svc.GetSession(context.Background(), teacher(), sess.ID)
	if again.State != fluency.StatePendingTeacherReview || fake.Calls == 0 {
		t.Fatalf("fila do kill switch: estado=%s calls=%d", again.State, fake.Calls)
	}
}

func TestTeacherListsOnlyPublishedTexts(t *testing.T) {
	svc, _ := setup(t)
	if _, err := svc.CreateText(context.Background(), curator(), app.CreateTextInput{
		Grade: 3, BNCCCodes: []string{"EF35LP02"}, Body: "Rascunho ainda não publicado.",
	}); err != nil {
		t.Fatal(err)
	}
	got, err := svc.ListTexts(context.Background(), teacher(), 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Status != fluency.TextPublished {
		t.Fatalf("professor só vê texto publicado: %+v", got)
	}
}

func TestStudentCannotListOfficialTexts(t *testing.T) {
	svc, _ := setup(t)
	if _, err := svc.ListTexts(context.Background(), student(), 3); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("aluno não lista o banco de textos: %v", err)
	}
}

func TestStudentReadsOnlyOwnSessionTextVersion(t *testing.T) {
	svc, _ := setup(t)
	if _, err := svc.GetTextVersion(context.Background(), student(), "txt_3ano_v1"); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("aluno sem sessão não lê a versão: %v", err)
	}
	_ = mustSession(t, svc)
	ver, err := svc.GetTextVersion(context.Background(), student(), "txt_3ano_v1")
	if err != nil || ver.Body == "" {
		t.Fatalf("aluno da sessão ativa lê o texto: %+v %v", ver, err)
	}
}

func TestRevisePublishedTextCreatesNewDraftWithoutMutatingVersion(t *testing.T) {
	svc, _ := setup(t)
	texts, err := svc.ListTexts(context.Background(), curator(), 3)
	if err != nil || len(texts) == 0 {
		t.Fatalf("textos: %v %d", err, len(texts))
	}
	txt := texts[0]
	oldID := txt.CurrentVersionID
	revised, err := svc.ReviseText(context.Background(), curator(), txt.ID, app.CreateTextInput{
		Grade: 3, BNCCCodes: []string{"EF35LP01"}, Title: "O gato", Body: "O gato subiu no muro.",
	})
	if err != nil {
		t.Fatal(err)
	}
	if revised.Status != fluency.TextDraft || revised.Body != "O gato subiu no muro." {
		t.Fatalf("rascunho revisado: %+v", revised)
	}
	ver, err := svc.GetTextVersion(context.Background(), curator(), oldID)
	if err != nil {
		t.Fatal(err)
	}
	if ver.Body != "O gato subiu na árvore." {
		t.Fatalf("versão publicada permanece: %+v", ver)
	}
	published, err := svc.PublishText(context.Background(), curator(), txt.ID, "txt_3ano_v2")
	if err != nil {
		t.Fatal(err)
	}
	if published.TextVersionID != "txt_3ano_v2" || published.Version != 2 {
		t.Fatalf("nova versão: %+v", published)
	}
}

func TestConfiguredTTLSetsPurgeAt(t *testing.T) {
	svc, _ := setup(t)
	svc.SetTTL(2 * 24 * time.Hour)
	sess := readyReview(t, svc)
	got, err := svc.Consolidate(context.Background(), teacher(), sess.ID)
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, 5, 22, 14, 0, 0, 0, time.UTC)
	if !got.PurgeAt.Equal(want) {
		t.Fatalf("purge_at = %s, quer %s", got.PurgeAt, want)
	}
}

func TestDeadLetterNotifiesOperatorsWithoutClassDirectory(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 5, 20, 14, 0, 0, 0, time.UTC)}
	fake := app.NewFakeAnalyzer()
	svc := app.New(app.Deps{
		Repo: repo, Blobs: newMemBlobs(), Analyzer: fake, Clock: clock, IDs: &sys.SeqIDGen{},
	})
	txt, err := svc.CreateText(context.Background(), curator(), app.CreateTextInput{
		Grade: 3, BNCCCodes: []string{"EF35LP01"}, Body: "O gato subiu na árvore.",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PublishText(context.Background(), curator(), txt.ID, "txt_3ano_v1"); err != nil {
		t.Fatal(err)
	}
	notes := &stubNotes{}
	svc.SetNotifications(notes)
	svc.SetOperators(stubOperators{ids: []string{"usr_admin"}})
	fake.Err = errBoom{}
	sess, err := svc.CreateSession(context.Background(), curator(), app.CreateSessionInput{
		ClassID: "cls_3a", StudentRef: "usr_al", WindowID: "win_1",
		TextVersionID: "txt_3ano_v1", Grade: 3, IdempotencyKey: "ops-sem-turma",
	})
	if err != nil {
		t.Fatal(err)
	}
	_ = svc.PutAudio(context.Background(), curator(), sess.ID, speechWAV(), "audio/wav")
	_, _ = svc.CompleteUpload(context.Background(), curator(), sess.ID, checksum(speechWAV()))
	_ = svc.ProcessQueued(context.Background())
	for i := 0; i < 6; i++ {
		stored, _ := repo.FindFluencySession(context.Background(), "sch_a", sess.ID)
		stored.NextRetryAt = time.Time{}
		_ = repo.UpdateFluencySession(context.Background(), stored)
		_ = svc.RetryFailed(context.Background())
	}
	if len(notes.items) == 0 || notes.items[0].UserID != "usr_admin" {
		t.Fatalf("operação deve ser avisada mesmo sem diretório de turmas: %+v", notes.items)
	}
}

func TestCreateTypedTextSessionSnapshotsBody(t *testing.T) {
	svc, _ := setup(t)
	sess, err := svc.CreateSession(context.Background(), teacher(), app.CreateSessionInput{
		ClassID: "cls_3a", StudentRef: "usr_al", WindowID: "win_1", Grade: 1,
		AssessmentType: fluency.MaterialText, Text: "  A bola está no pátio.  ",
		IdempotencyKey: "idem-text-typed",
	})
	if err != nil {
		t.Fatal(err)
	}
	if sess.AssessmentType != fluency.MaterialText || sess.TextVersionID != "" {
		t.Fatalf("sessão de texto digitado: %+v", sess)
	}
	if sess.MaterialBody != "A bola está no pátio." {
		t.Fatalf("material = %q", sess.MaterialBody)
	}
}

func TestCreateTypedTextSessionRejectsEmpty(t *testing.T) {
	svc, _ := setup(t)
	_, err := svc.CreateSession(context.Background(), teacher(), app.CreateSessionInput{
		ClassID: "cls_3a", StudentRef: "usr_al", WindowID: "win_1", Grade: 1,
		AssessmentType: fluency.MaterialText, Text: "   ",
		IdempotencyKey: "idem-text-empty",
	})
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("texto vazio deve falhar: %v", err)
	}
}

func TestCreateTypedWordSessionSnapshotsWords(t *testing.T) {
	svc, _ := setup(t)
	sess, err := svc.CreateSession(context.Background(), teacher(), app.CreateSessionInput{
		ClassID: "cls_3a", StudentRef: "usr_al", WindowID: "win_1", Grade: 1,
		AssessmentType: fluency.MaterialWords, Words: []string{"casa", "bola", "pato"},
		IdempotencyKey: "idem-words-typed",
	})
	if err != nil {
		t.Fatal(err)
	}
	if sess.AssessmentType != fluency.MaterialWords || sess.TextVersionID != "" {
		t.Fatalf("sessão digitada: %+v", sess)
	}
	if sess.MaterialBody != "casa\nbola\npato" {
		t.Fatalf("material = %q", sess.MaterialBody)
	}
}

func TestCreatePublishedWordListSession(t *testing.T) {
	svc, _ := setup(t)
	txt, err := svc.CreateText(context.Background(), curator(), app.CreateTextInput{
		Grade: 1, Kind: fluency.MaterialWords, BNCCCodes: []string{"EF01LP01"},
		Title: "Lista 1", Body: "casa\nbola",
	})
	if err != nil {
		t.Fatal(err)
	}
	ver, err := svc.PublishText(context.Background(), curator(), txt.ID, "lst_1_v1")
	if err != nil {
		t.Fatal(err)
	}
	sess, err := svc.CreateSession(context.Background(), teacher(), app.CreateSessionInput{
		ClassID: "cls_3a", StudentRef: "usr_al", WindowID: "win_1", Grade: 1,
		TextVersionID: ver.TextVersionID, IdempotencyKey: "idem-words-list",
	})
	if err != nil {
		t.Fatal(err)
	}
	if sess.AssessmentType != fluency.MaterialWords || sess.MaterialBody != "casa\nbola" {
		t.Fatalf("sessão da lista publicada: %+v", sess)
	}
}

func TestCreateWordSessionRejectsEmptyList(t *testing.T) {
	svc, _ := setup(t)
	_, err := svc.CreateSession(context.Background(), teacher(), app.CreateSessionInput{
		ClassID: "cls_3a", StudentRef: "usr_al", WindowID: "win_1", Grade: 1,
		AssessmentType: fluency.MaterialWords, Words: []string{"  "},
		IdempotencyKey: "idem-words-empty",
	})
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("lista vazia deve falhar: %v", err)
	}
}

func TestTypedWordSessionCompletesWithoutPublishedText(t *testing.T) {
	svc, fake := setup(t)
	sess, err := svc.CreateSession(context.Background(), teacher(), app.CreateSessionInput{
		ClassID: "cls_3a", StudentRef: "usr_al", WindowID: "win_1", Grade: 1,
		AssessmentType: fluency.MaterialWords, Words: []string{"casa", "bola", "pato", "lua"},
		IdempotencyKey: "idem-words-flow",
	})
	if err != nil {
		t.Fatal(err)
	}
	audio := speechWAV()
	if err := svc.PutAudio(context.Background(), teacher(), sess.ID, audio, "audio/wav"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CompleteUpload(context.Background(), teacher(), sess.ID, checksum(audio)); err != nil {
		t.Fatal(err)
	}
	if err := svc.ProcessQueued(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, err := svc.GetSession(context.Background(), teacher(), sess.ID)
	if err != nil {
		t.Fatal(err)
	}
	if fake.Calls == 0 || got.State != fluency.StatePendingTeacherReview {
		t.Fatalf("lista digitada deve chegar à revisão: calls=%d state=%s", fake.Calls, got.State)
	}
}

func TestStudentProgressKeepsOnlyClassReadings(t *testing.T) {
	svc, _ := setup(t)
	pending := mustSession(t, svc)
	audio := speechWAV()
	if err := svc.PutAudio(context.Background(), teacher(), pending.ID, audio, "audio/wav"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CompleteUpload(context.Background(), teacher(), pending.ID, checksum(audio)); err != nil {
		t.Fatal(err)
	}
	drainPipeline(t, svc, pending.ID)

	done, err := svc.CreateSession(context.Background(), teacher(), app.CreateSessionInput{
		ClassID: "cls_3a", StudentRef: "usr_al", WindowID: "janela_2026",
		TextVersionID: "txt_3ano_v1", Grade: 3, IdempotencyKey: "idem-progress-done",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.PutAudio(context.Background(), teacher(), done.ID, audio, "audio/wav"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CompleteUpload(context.Background(), teacher(), done.ID, checksum(audio)); err != nil {
		t.Fatal(err)
	}
	drainPipeline(t, svc, done.ID)
	if _, err := svc.Consolidate(context.Background(), teacher(), done.ID); err != nil {
		t.Fatal(err)
	}

	waiting, err := svc.CreateSession(context.Background(), teacher(), app.CreateSessionInput{
		ClassID: "cls_3a", StudentRef: "usr_al", WindowID: "janela_2026",
		AssessmentType: fluency.MaterialWords, Words: []string{"casa", "bola"}, Grade: 3,
		IdempotencyKey: "idem-progress-wait",
	})
	if err != nil {
		t.Fatal(err)
	}

	got, err := svc.StudentProgress(context.Background(), teacher(), "usr_al", "cls_3a")
	if err != nil {
		t.Fatal(err)
	}
	if got.StudentRef != "usr_al" || got.ClassID != "cls_3a" {
		t.Fatalf("ficha = %+v", got)
	}
	if len(got.Readings) != 3 {
		t.Fatalf("leituras = %d, quer 3", len(got.Readings))
	}
	byID := map[string]app.ProgressReading{}
	for _, row := range got.Readings {
		byID[row.ID] = row
	}
	if !byID[done.ID].Consolidated || byID[done.ID].Tier == "" || byID[done.ID].AccuracyPct <= 0 {
		t.Fatalf("consolidada sem faixa ou precisão: %+v", byID[done.ID])
	}
	if byID[pending.ID].Consolidated {
		t.Fatal("leitura em revisão não entra como consolidada")
	}
	if byID[waiting.ID].AssessmentType != "words" || byID[waiting.ID].Consolidated {
		t.Fatalf("lista aguardando: %+v", byID[waiting.ID])
	}
	if byID[done.ID].CreatedAt.IsZero() || byID[done.ID].WindowID != "janela_2026" {
		t.Fatalf("data e janela da consolidada: %+v", byID[done.ID])
	}
}

func TestStudentProgressForbidsStudentAndOtherClass(t *testing.T) {
	svc, _ := setup(t)
	mustSession(t, svc)
	if _, err := svc.StudentProgress(context.Background(), student(), "usr_al", "cls_3a"); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("aluno não vê a ficha: %v", err)
	}
	other := lessonplan.Actor{UserID: "usr_outro", Role: lessonplan.RoleProfessor, TenantID: "sch_a", ClassIDs: []string{"cls_outra"}}
	if _, err := svc.StudentProgress(context.Background(), other, "usr_al", "cls_3a"); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("professor de outra turma: %v", err)
	}
	if _, err := svc.StudentProgress(context.Background(), teacher(), "usr_al", ""); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("turma obrigatória: %v", err)
	}
}

func speechWAV() []byte { return app.TestWAV(0.4) }
func noisyWAV() []byte  { return app.TestNoisyWAV() }

func checksum(b []byte) string { return app.SHA256Hex(b) }

func TestWithoutAnalyzerReadingWaitsWithoutResult(t *testing.T) {
	_, _, repo := setupRepo(t)
	svc := app.New(app.Deps{
		Repo: repo, Blobs: newMemBlobs(), Clock: &sys.FixedClock{T: time.Date(2026, 5, 20, 14, 0, 0, 0, time.UTC)},
		IDs: &sys.SeqIDGen{}, Classes: stubClasses{},
	})
	if svc.AnalysisAvailable() {
		t.Fatal("sem analisador não há análise")
	}
	sess := mustSession(t, svc)
	_ = svc.PutAudio(context.Background(), teacher(), sess.ID, speechWAV(), "audio/wav")
	if _, err := svc.CompleteUpload(context.Background(), teacher(), sess.ID, checksum(speechWAV())); err != nil {
		t.Fatal(err)
	}
	got := drainPipeline(t, svc, sess.ID)
	if got.State != fluency.StateAudioValidated || got.Current != nil || got.AIDraft != nil {
		t.Fatalf("a leitura deve esperar sem nota: %s %+v", got.State, got.Current)
	}

	got.State = fluency.StateFailedRetryable
	_ = repo.UpdateFluencySession(context.Background(), got)
	if err := svc.RetryFailed(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, _ = repo.FindFluencySession(context.Background(), "sch_a", sess.ID)
	if got.State != fluency.StateFailedRetryable {
		t.Fatalf("sem analisador não há nova tentativa: %s", got.State)
	}

	got.State = fluency.StateDeadLetter
	_ = repo.UpdateFluencySession(context.Background(), got)
	if _, err := svc.Reprocess(context.Background(), teacher(), sess.ID); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("reprocessar sem analisador = %v", err)
	}
}

func TestUntitledTextKeepsFirstParagraphInMetrics(t *testing.T) {
	svc, _ := setup(t)
	sess, err := svc.CreateSession(context.Background(), teacher(), app.CreateSessionInput{
		ClassID: "cls_3a", StudentRef: "usr_al", WindowID: "win_1", Grade: 3, IdempotencyKey: "k-" + t.Name(),
		AssessmentType: fluency.MaterialText, Text: "O gato subiu.\n\nA ave voou.",
	})
	if err != nil {
		t.Fatal(err)
	}
	_ = svc.PutAudio(context.Background(), teacher(), sess.ID, speechWAV(), "audio/wav")
	if _, err := svc.CompleteUpload(context.Background(), teacher(), sess.ID, checksum(speechWAV())); err != nil {
		t.Fatal(err)
	}
	got := drainPipeline(t, svc, sess.ID)
	if got.Current == nil || got.Current.Metrics.TotalTokensRead != 6 {
		t.Fatalf("as 6 palavras contam: %+v", got.Current)
	}
	for _, tok := range got.Current.Tokens {
		if tok.SectionType == "title" {
			t.Fatalf("texto sem título não tem token de título: %+v", tok)
		}
	}
}
