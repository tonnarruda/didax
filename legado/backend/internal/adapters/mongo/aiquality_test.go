package mongo_test

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/live"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// F2-10: o acompanhamento volta do banco, e a leitura do painel junta as
// escolas, conta os envios e deixa de fora o manual e o antigo.
func TestAITrackRoundTripAndContentSince(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	items := []assessment.AssessmentItem{{Prompt: "a", Type: question.TypeOpen, Points: 1}, {Prompt: "b", Type: question.TypeOpen, Points: 1}}
	mk := func(id, tenant string, origin assessment.Origin, at time.Time) *assessment.Assessment {
		a, err := assessment.New(id, tenant, "u", assessment.Input{Title: id, Subject: "C", Grade: "7", Items: items, Kind: assessment.KindExam}, origin, at)
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	pubd := mk("asm_ai", tenant, assessment.OriginAI, t0)
	pubd.Items = pubd.Items[:1]
	if err := pubd.Publish(t0.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	for _, a := range []*assessment.Assessment{pubd, mk("asm_b", "sch_outra", assessment.OriginAI, t0),
		mk("asm_manual", tenant, assessment.OriginManual, t0), mk("asm_old", tenant, assessment.OriginAI, t0.Add(-60*24*time.Hour))} {
		if err := repo.InsertAssessment(ctx, a); err != nil {
			t.Fatal(err)
		}
	}
	got, err := repo.FindAssessmentByID(ctx, tenant, "asm_ai")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.AITrack, pubd.AITrack) || got.AITrack.Changed != 1 {
		t.Fatalf("acompanhamento:\n %+v\nquer\n %+v", got.AITrack, pubd.AITrack)
	}
	if err := repo.InsertSubmission(ctx, &correction.Submission{ID: "sub_1", TenantID: tenant, AssessmentID: "asm_ai", StudentID: "s1",
		Status: correction.StatusPending, CreatedAt: t0, UpdatedAt: t0}); err != nil {
		t.Fatal(err)
	}
	m, err := material.New("mat_ai", tenant, "u", material.Input{Title: "m", Type: material.TypeWorksheet, Subject: "C", Grade: "7", Body: "texto"}, material.OriginAI, t0)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertMaterial(ctx, m); err != nil {
		t.Fatal(err)
	}
	list, err := repo.AIContentSince(ctx, t0.Add(-24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]int{}
	for _, c := range list {
		by[c.ID] = c.Submissions
		if c.ID == "mat_ai" && (c.Feature != usage.FeatureMaterial || c.Track == nil || len(c.Track.Units) != 1) {
			t.Fatalf("material = %+v", c)
		}
		if c.ID == "asm_ai" && (c.Feature != usage.FeatureAssessment || c.Track == nil || c.Status != "published") {
			t.Fatalf("avaliação = %+v", c)
		}
	}
	if len(list) != 3 || by["asm_ai"] != 1 || by["asm_b"] != 0 {
		t.Fatalf("lista = %+v", list)
	}
}

// F2-10 estendida: plano e quiz gerados guardam o acompanhamento; o painel
// lê o plano e, no quiz, toma a primeira partida como publicação e as
// respostas como uso.
func TestAITrackPlansAndQuizzesMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	actor := lessonplan.Actor{UserID: "u", Role: lessonplan.RoleProfessor, TenantID: tenant}
	p, err := lessonplan.NewPlan("pln_ai", actor, lessonplan.OriginAI, lessonplan.Info{Title: "p", Subject: "C", Grade: "7"},
		lessonplan.Content{Objectives: []string{"a", "b"}}, t0)
	if err != nil {
		t.Fatal(err)
	}
	p.StartAITrack(string(usage.FeaturePlanAnnual), t0)
	if err := repo.Insert(ctx, p); err != nil {
		t.Fatal(err)
	}
	back, err := repo.FindByID(ctx, tenant, "pln_ai")
	if err != nil || !reflect.DeepEqual(back.AITrack, p.AITrack) {
		t.Fatalf("plano: acompanhamento = %+v, quer %+v (%v)", back.AITrack, p.AITrack, err)
	}

	n := 0
	q, err := quiz.New("quz_ai", tenant, "u", quiz.Input{Title: "q", Questions: []quiz.Question{
		{Type: quiz.TypeQuiz, Prompt: "2+2?", Choices: []string{"3", "4"}, Correct: 1, TimeLimit: quiz.DefaultTimeLimit},
		{Type: quiz.TypeQuiz, Prompt: "3+3?", Choices: []string{"6", "7"}, Correct: 0, TimeLimit: quiz.DefaultTimeLimit},
	}}, func() string { n++; return "qq" + string(rune('a'+n)) }, t0)
	if err != nil {
		t.Fatal(err)
	}
	q.StartAITrack(string(usage.FeatureQuiz), t0)
	if err := repo.InsertQuiz(ctx, q); err != nil {
		t.Fatal(err)
	}
	played := *q
	played.Questions = append([]quiz.Question(nil), q.Questions...)
	played.Questions[0].Prompt = "5+5?"
	s, err := live.NewSession("ses_ai", "654321", &played, live.Options{Mode: live.ModeClassic}, t0.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertSession(ctx, s); err != nil {
		t.Fatal(err)
	}
	if _, _, err := repo.InsertAnswer(ctx, live.Answer{SessionID: "ses_ai", TenantID: tenant, PlayerID: "p1", Question: 0, At: t0.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}

	list, err := repo.AIContentSince(ctx, t0.Add(-24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	var plan, qz *ports.AIContent
	for i := range list {
		switch list[i].ID {
		case "pln_ai":
			plan = &list[i]
		case "quz_ai":
			qz = &list[i]
		}
	}
	if plan == nil || plan.Kind != "plan" || plan.Feature != usage.FeaturePlanAnnual || plan.Status != "draft" || plan.Track == nil || len(plan.Track.Units) != 2 {
		t.Fatalf("plano no painel = %+v", plan)
	}
	if qz == nil || qz.Kind != "quiz" || qz.Status != "published" || qz.Submissions != 1 ||
		qz.Track == nil || qz.Track.PublishedAt == nil || qz.Track.Changed != 1 || qz.Track.Total != 2 {
		t.Fatalf("quiz no painel = %+v %+v", qz, qz.Track)
	}
}
