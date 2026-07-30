package materials_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/materials"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestCRUDGenerateHandoffEExport(t *testing.T) {
	svc := materials.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	created, err := svc.Create(context.Background(), actor, material.Input{Title: "Frações", Type: material.TypeSlides})
	if err != nil {
		t.Fatal(err)
	}
	title := "Frações equivalentes"
	if _, err = svc.Update(context.Background(), actor, created.ID, material.Patch{Title: &title}); err != nil {
		t.Fatal(err)
	}
	if values, err := svc.List(context.Background(), actor, materials.ListFilter{Type: material.TypeSlides}); err != nil || len(values) != 1 {
		t.Fatalf("List() = %+v, %v", values, err)
	}
	generated, err := svc.Generate(context.Background(), actor, materials.GenerateInput{Title: "Água", Type: material.TypeWorksheet, Subject: "Ciências", Grade: "5º ano"})
	if err != nil || generated.Origin != material.OriginAI {
		t.Fatalf("Generate() = %+v, %v", generated, err)
	}
	handoff, err := svc.CreateFromHandoff(context.Background(), actor, materials.HandoffSeed{SourcePlanID: "p_1", Title: "Água", Outline: []string{"Ciclo"}})
	if err != nil || handoff.SourcePlanID != "p_1" {
		t.Fatalf("handoff = %+v, %v", handoff, err)
	}
	exported, err := svc.ExportHTML(context.Background(), actor, created.ID)
	if err != nil || !strings.Contains(string(exported.Body), "Frações equivalentes") {
		t.Fatalf("export = %+v, %v", exported, err)
	}
	if err := svc.Delete(context.Background(), actor, created.ID); err != nil {
		t.Fatal(err)
	}
}
