package mongo_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/live"
	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
)

func liveQuiz(t *testing.T) *quiz.Quiz {
	t.Helper()
	q, err := quiz.New("quz_1", tenant, "usr_ana", quiz.Input{Title: "Planetas", Questions: []quiz.Question{
		{Type: quiz.TypeQuiz, Prompt: "Maior?", Choices: []string{"Terra", "Júpiter"}, Correct: 1, TimeLimit: 20},
	}}, func() string { return "qq_1" }, t0)
	if err != nil {
		t.Fatal(err)
	}
	return q
}

func errCode(err error) lessonplan.Code {
	var e *lessonplan.Error
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}

// SPEC-020 QZ-20, QZ-22, QZ-25, QZ-42 no Mongo: código único entre as salas
// abertas, lock otimista, apelido único, resposta idempotente e retenção.
func TestLiveSessionPlayersAnswers(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	s, _ := live.NewSession("lvs_1", "123456", liveQuiz(t), live.Options{Mode: live.ModeClassic}, t0)
	if err := repo.InsertSession(ctx, s); err != nil {
		t.Fatal(err)
	}
	dup, _ := live.NewSession("lvs_2", "123456", liveQuiz(t), live.Options{Mode: live.ModeClassic}, t0)
	if err := repo.InsertSession(ctx, dup); errCode(err) != lessonplan.CodeConflict {
		t.Fatalf("código repetido em sala aberta: %v", err)
	}
	// Pelo código e pelo ID, sem saber a escola (o vigia aceita: CrossTenant).
	if got, err := repo.FindOpenSessionByCode(ctx, "123456"); err != nil || got.ID != "lvs_1" || len(got.Questions) != 1 {
		t.Fatalf("por código: %+v %v", got, err)
	}
	if _, err := repo.FindSessionByID(ctx, "lvs_1"); err != nil {
		t.Fatal(err)
	}

	p := &live.Player{ID: "lvp_1", SessionID: "lvs_1", TenantID: tenant, Nickname: "Ana", NicknameKey: "ana", TokenHash: "h1", Status: live.PlayerActive, EliminatedAt: -1, JoinedAt: t0}
	if err := repo.InsertPlayer(ctx, p); err != nil {
		t.Fatal(err)
	}
	twin := *p
	twin.ID = "lvp_2"
	if err := repo.InsertPlayer(ctx, &twin); errCode(err) != lessonplan.CodeConflict {
		t.Fatalf("apelido repetido: %v", err)
	}
	if got, err := repo.FindPlayerByToken(ctx, tenant, "lvs_1", "h1"); err != nil || got.ID != "lvp_1" {
		t.Fatalf("por token: %+v %v", got, err)
	}

	if err := s.Start(t0, 1); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpdateSession(ctx, s, 1); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpdateSession(ctx, s, 1); errCode(err) != lessonplan.CodeVersionConflict {
		t.Fatalf("versão velha: %v", err)
	}

	a := live.Answer{SessionID: "lvs_1", TenantID: tenant, PlayerID: "lvp_1", Question: 0, Choice: 1, Correct: true, ElapsedMs: 2000, Points: 950, At: t0}
	if _, inserted, err := repo.InsertAnswer(ctx, a); err != nil || !inserted {
		t.Fatalf("primeira resposta: %v", err)
	}
	second := a
	second.Choice = 0
	if got, inserted, err := repo.InsertAnswer(ctx, second); err != nil || inserted || got.Choice != 1 {
		t.Fatalf("segunda resposta não pode trocar a primeira: %+v %v %v", got, inserted, err)
	}

	_ = s.End(t0)
	if err := repo.UpdateSession(ctx, s, 2); err != nil {
		t.Fatal(err)
	}
	// Sala fechada libera o código.
	if err := repo.InsertSession(ctx, dup); err != nil {
		t.Fatalf("código liberado no pódio: %v", err)
	}
	n, err := repo.PurgeAnonymous(ctx, t0.Add(time.Minute))
	if err != nil || n != 1 {
		t.Fatalf("retenção: %d %v", n, err)
	}
	left, _ := repo.ListAnswers(ctx, tenant, "lvs_1", -1)
	players, _ := repo.ListPlayers(ctx, tenant, "lvs_1")
	if len(left) != 0 || players[0].Nickname != "" || players[0].TokenHash != "" {
		t.Fatalf("depois da retenção: %d respostas, %+v", len(left), players[0])
	}
}
