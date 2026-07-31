package assessment_test

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestNewManualValidaAvaliacao(t *testing.T) {
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	item := assessment.AssessmentItem{Prompt: "Quanto é 2 + 2?", Type: "mcq", Choices: []string{"3", "4"}, Answer: "4", Points: 1}
	got, err := assessment.New("a_1", "sch_a", "usr_ana", assessment.Input{
		Title: "Avaliação de Matemática", Subject: "Matemática", Grade: "5º ano", Items: []assessment.AssessmentItem{item},
	}, assessment.OriginManual, now)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != assessment.StatusDraft || got.Origin != assessment.OriginManual {
		t.Fatalf("avaliação = %+v", got)
	}
	if _, err := assessment.New("a_2", "sch_a", "usr_ana", assessment.Input{}, assessment.OriginManual, now); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("New() vazio = %v", err)
	}
	if _, err := assessment.New("a_3", "sch_a", "usr_ana", assessment.Input{Title: "X", Items: []assessment.AssessmentItem{{Prompt: "X", Type: "open", Points: 0}}}, assessment.OriginManual, now); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("New() pontos inválidos = %v", err)
	}
}

func TestNewFromHandoffEPublicacao(t *testing.T) {
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	got, err := assessment.NewFromHandoff("a_1", "sch_a", "usr_ana", assessment.HandoffSeed{
		SourcePlanID: "p_1", Title: "Frações", Subject: "Matemática", Grade: "5º ano",
		Objectives: []string{"Comparar frações"}, Skills: []string{"EF05MA03"}, Outline: []string{"Introdução", "Prática"},
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if got.Origin != assessment.OriginAI || got.SourcePlanID != "p_1" || len(got.Items) == 0 {
		t.Fatalf("handoff = %+v", got)
	}
	if err := got.Publish(now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if got.Status != assessment.StatusPublished {
		t.Fatalf("status = %q", got.Status)
	}
	if err := got.Publish(now.Add(2 * time.Hour)); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("segunda publicação = %v", err)
	}
}

func TestUpdateAssessment(t *testing.T) {
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	item := assessment.AssessmentItem{Prompt: "Q1", Type: "open", Points: 1}
	got, err := assessment.New("a_1", "sch_a", "usr_ana", assessment.Input{
		Title: "Prova", Subject: "Mat", Grade: "5º ano", Items: []assessment.AssessmentItem{item},
	}, assessment.OriginManual, now)
	if err != nil {
		t.Fatal(err)
	}
	title := "Prova 2"
	subject := "Ciências"
	grade := "6º ano"
	classIDs := []string{"cls_1"}
	rubric := "Critérios"
	items := []assessment.AssessmentItem{{Prompt: "Q2", Type: "open", Points: 2}}
	status := assessment.StatusPublished
	if err := got.Update(assessment.Patch{
		Title: &title, Subject: &subject, Grade: &grade, ClassIDs: &classIDs,
		Rubric: &rubric, Items: &items, Status: &status,
	}, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if got.Title != title || got.Status != status || len(got.Items) != 1 {
		t.Fatalf("Update() = %+v", got)
	}
}

func TestUpdateRejectsInvalidStatus(t *testing.T) {
	now := time.Now().UTC()
	got, _ := assessment.New("a_1", "sch_a", "usr_ana", assessment.Input{
		Title: "X", Items: []assessment.AssessmentItem{{Prompt: "Q", Type: "open", Points: 1}},
	}, assessment.OriginManual, now)
	bad := assessment.Status("invalid")
	if err := got.Update(assessment.Patch{Status: &bad}, now); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Update() = %v", err)
	}
}

func TestStatusValid(t *testing.T) {
	valid := []assessment.Status{assessment.StatusDraft, assessment.StatusPublished, assessment.StatusArchived, assessment.StatusTrashed}
	for _, s := range valid {
		if !s.Valid() {
			t.Fatalf("status %q deveria ser válido", s)
		}
	}
	if assessment.Status("x").Valid() {
		t.Fatal("status inválido deveria falhar")
	}
}
