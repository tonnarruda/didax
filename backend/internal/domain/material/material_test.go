package material_test

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
)

func TestNewUpdatePublish(t *testing.T) {
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	value, err := material.New("mat_1", "sch_a", "usr_ana", material.Input{
		Title: " Frações ", Type: material.TypeSlides, Subject: "Matemática", Outline: []string{" Conceito "},
	}, material.OriginManual, now)
	if err != nil {
		t.Fatal(err)
	}
	if value.Title != "Frações" || value.Status != material.StatusDraft {
		t.Fatalf("material = %+v", value)
	}
	title := "Frações equivalentes"
	if err := value.Update(material.Patch{Title: &title}, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := value.Publish(now.Add(2 * time.Hour)); err != nil {
		t.Fatal(err)
	}
	if value.Status != material.StatusPublished {
		t.Fatalf("status = %q", value.Status)
	}
}

func TestNewRejeitaDadosInvalidos(t *testing.T) {
	tests := []material.Input{
		{},
		{Title: "X", Type: "invalid"},
	}
	for _, input := range tests {
		if _, err := material.New("mat_1", "sch_a", "usr_ana", input, material.OriginManual, time.Now()); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
			t.Fatalf("New(%+v) = %v", input, err)
		}
	}
}
