package backoffice_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/live"
	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// F2-10 estendida: planos de aula e quizzes gerados entram com aprovação,
// edição e uso; funcionalidades sem "publicar" entram só com chamadas.
//
// Planos: g1 gerado, 1 de 3 objetivos reescrito e publicado; g2 gerado em
// rascunho; a1 anual publicado sem mudar; um plano manual fica fora.
// Quizzes: q1 gerado, jogado com 1 das 2 perguntas mudada e com resposta;
// q2 gerado sem partida; q3 gerado na lixeira; um quiz manual fica fora.
// Chamadas: chat 4 (1 falha); entram no total.
func TestAIQualityPlansQuizzesAndCalls(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	day := now.Add(-24 * time.Hour)
	repo := memrepo.New()
	ctx := context.Background()
	actor := lessonplan.Actor{UserID: "u", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}

	plan := func(id string, origin lessonplan.Origin, feature string) *lessonplan.Plan {
		p, err := lessonplan.NewPlan(id, actor, origin, lessonplan.Info{Title: id, Subject: "Ciências", Grade: "7º ano"},
			lessonplan.Content{Objectives: []string{"a", "b", "c"}, Syllabus: "célula"}, day)
		if err != nil {
			t.Fatal(err)
		}
		if feature != "" {
			p.StartAITrack(feature, day)
		}
		return p
	}
	g1 := plan("g1", lessonplan.OriginAI, string(usage.FeaturePlanGenerate))
	g1.Content.Objectives[1] = "b reescrito"
	if err := g1.Publish(now); err != nil {
		t.Fatal(err)
	}
	g2 := plan("g2", lessonplan.OriginAI, string(usage.FeaturePlanGenerate))
	a1 := plan("a1", lessonplan.OriginAI, string(usage.FeaturePlanAnnual))
	_ = a1.Publish(now)
	man := plan("man", lessonplan.OriginManual, "")
	_ = man.Publish(now)
	for _, p := range []*lessonplan.Plan{g1, g2, a1, man} {
		if err := repo.Insert(ctx, p); err != nil {
			t.Fatal(err)
		}
	}

	seq := 0
	id := func() string { seq++; return fmt.Sprintf("qq%d", seq) }
	mkQuiz := func(qid string, ai bool) *quiz.Quiz {
		q, err := quiz.New(qid, "sch_a", "u", quiz.Input{Title: qid, Questions: []quiz.Question{
			{Type: quiz.TypeQuiz, Prompt: "2+2?", Choices: []string{"3", "4"}, Correct: 1, TimeLimit: quiz.DefaultTimeLimit},
			{Type: quiz.TypeQuiz, Prompt: "3+3?", Choices: []string{"6", "7"}, Correct: 0, TimeLimit: quiz.DefaultTimeLimit},
		}}, id, day)
		if err != nil {
			t.Fatal(err)
		}
		if ai {
			q.StartAITrack(string(usage.FeatureQuiz), day)
		}
		return q
	}
	q1, q2, q3, qman := mkQuiz("q1", true), mkQuiz("q2", true), mkQuiz("q3", true), mkQuiz("qman", false)
	_ = q3.Trash(now)
	for _, q := range []*quiz.Quiz{q1, q2, q3, qman} {
		if err := repo.InsertQuiz(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	// O professor mudou uma pergunta antes de abrir a partida.
	played := *q1
	played.Questions = append([]quiz.Question(nil), q1.Questions...)
	played.Questions[1].Prompt = "4+4?"
	s, err := live.NewSession("ses1", "123456", &played, live.Options{Mode: live.ModeClassic}, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertSession(ctx, s); err != nil {
		t.Fatal(err)
	}
	if _, _, err := repo.InsertAnswer(ctx, live.Answer{SessionID: "ses1", TenantID: "sch_a", PlayerID: "p1", Question: 0}); err != nil {
		t.Fatal(err)
	}
	for i := range 4 {
		_ = repo.RecordAICall(ctx, ports.AICall{TenantID: "sch_a", Feature: usage.FeatureChat, Model: "m", OK: i != 0, At: day, CostMicroUSD: 100, Priced: true})
	}

	svc := backoffice.New(backoffice.Deps{Clock: &sys.FixedClock{T: now}, Usage: repo, AIContent: repo})
	got, err := svc.AIQuality(ctx, 7)
	if err != nil {
		t.Fatal(err)
	}
	row := map[usage.Feature]backoffice.AIQualityRow{}
	for _, r := range got.Rows {
		row[r.Feature] = r
	}
	f := func(p *float64) string {
		if p == nil {
			return "—"
		}
		return fmt.Sprintf("%.2f", *p)
	}
	line := func(r backoffice.AIQualityRow) string {
		return fmt.Sprintf("só-chamadas %v ger %d pub %d pend %d desc %d apr %s | ed %d/%d parte %s | uso %d %s | cham %d falha %s",
			r.CallsOnly, r.Generated, r.Published, r.Pending, r.Discarded, f(r.Approval), r.Edited, r.Tracked, f(r.ChangedShare),
			r.Used, f(r.UseRate), r.Calls, f(r.FailureRate))
	}
	want := map[usage.Feature]string{
		// 1 de 3 objetivos (e o conteúdo programático igual): 1 de 4 unidades.
		usage.FeaturePlanGenerate: "só-chamadas false ger 2 pub 1 pend 1 desc 0 apr 0.50 | ed 1/1 parte 0.25 | uso 0 — | cham 0 falha —",
		usage.FeaturePlanAnnual:   "só-chamadas false ger 1 pub 1 pend 0 desc 0 apr 1.00 | ed 0/1 parte 0.00 | uso 0 — | cham 0 falha —",
		// q1 jogado (aprovado) com 1 de 2 perguntas mudada e resposta (uso);
		// q2 sem partida; q3 na lixeira.
		usage.FeatureQuiz: "só-chamadas false ger 3 pub 1 pend 1 desc 1 apr 0.33 | ed 1/1 parte 0.50 | uso 1 0.33 | cham 0 falha —",
		usage.FeatureChat: "só-chamadas true ger 0 pub 0 pend 0 desc 0 apr — | ed 0/0 parte — | uso 0 — | cham 4 falha 0.25",
	}
	for feat, w := range want {
		if g := line(row[feat]); g != w {
			t.Errorf("%s:\n %s\nquer\n %s", feat, g, w)
		}
	}
	if got.Total.Calls != 4 || got.Total.Generated != 6 {
		t.Errorf("total: %d chamadas, %d gerados; quer 4 e 6 (o plano e o quiz manuais fora)", got.Total.Calls, got.Total.Generated)
	}
	// Conteúdo publicável antes das funcionalidades só de chamadas.
	seenCalls := false
	for _, r := range got.Rows {
		if r.CallsOnly {
			seenCalls = true
		} else if seenCalls {
			t.Fatalf("linha de conteúdo %s depois das de só chamadas", r.Feature)
		}
	}
}
