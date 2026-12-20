package ai

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/material"
)

func TestFakeGenerateMaterialsBuildsSlides(t *testing.T) {
	out, err := Fake{}.GenerateMaterials(context.Background(), MaterialInput{
		Title: "Frações", Type: string(material.TypeSlides), Subject: "Matemática", Grade: "5º ano",
		Outline: []string{"Metade", "Terço"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Type != material.TypeSlides || len(out.Slides) < 2 || out.Slides[0].Title == "" {
		t.Fatalf("slides = %+v", out)
	}
}

func TestFakeGenerateMaterialsBuildsWorksheet(t *testing.T) {
	out, err := Fake{}.GenerateMaterials(context.Background(), MaterialInput{
		Title: "Lista", Type: string(material.TypeWorksheet), Subject: "Matemática", Grade: "5º ano",
	})
	if err != nil || out.Body == "" || len(out.Slides) != 0 {
		t.Fatalf("folha = %+v %v", out, err)
	}
}
