package mongo_test

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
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
