package assessments_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestCRUDPublishGenerateEHandoff(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	svc := assessments.New(repo, &ai.Fake{}, &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}

	created, err := svc.Create(ctx, actor, assessments.CreateInput{
		Title: "Prova", Subject: "Matemática", Grade: "5º ano",
		Items: []assessment.AssessmentItem{{Prompt: "Explique frações.", Type: "open", Points: 2}},
	})
	if err != nil {
		t.Fatal(err)
	}
	title := "Prova de Frações"
	if _, err := svc.Update(ctx, actor, created.ID, assessments.UpdateInput{Title: &title}); err != nil {
		t.Fatal(err)
	}
	items, err := svc.List(ctx, actor, assessments.ListFilter{Subject: "matemática", Grade: "5º ano"})
	if err != nil || len(items) != 1 {
		t.Fatalf("List() = %+v, %v", items, err)
	}
	published, err := svc.Publish(ctx, actor, created.ID)
	if err != nil || published.Status != assessment.StatusPublished {
		t.Fatalf("Publish() = %+v, %v", published, err)
	}
	generated, err := svc.Generate(ctx, actor, assessments.GenerateInput{Theme: "Frações", Subject: "Matemática", Grade: "5º ano", Count: 2})
	if err != nil || len(generated.Items) != 2 || generated.Origin != assessment.OriginAI {
		t.Fatalf("Generate() = %+v, %v", generated, err)
	}
	handoff, err := svc.CreateFromHandoff(ctx, actor, assessments.HandoffSeed{
		SourcePlanID: "p_1", Title: "Frações", Subject: "Matemática", Grade: "5º ano",
		Objectives: []string{"Comparar frações"}, Skills: []string{"EF05MA03"}, Outline: []string{"Prática"},
	})
	if err != nil || handoff.SourcePlanID != "p_1" {
		t.Fatalf("CreateFromHandoff() = %+v, %v", handoff, err)
	}
	if err := svc.Delete(ctx, actor, created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Get(ctx, actor, created.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("Get() após delete = %v", err)
	}
}
