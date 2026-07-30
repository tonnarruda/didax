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
