package ai

import (
	"context"
	"testing"
)

func TestFakeGenerateBuildsPlanContent(t *testing.T) {
	out, err := Fake{}.Generate(context.Background(), Input{Subject: "Matemática", Grade: "5º ano", Theme: "Frações"})
	if err != nil {
		t.Fatal(err)
	}
	if out.Title == "" || len(out.Objectives) == 0 || len(out.Stages) == 0 {
		t.Fatalf("geração = %+v", out)
	}
}

func TestFakeClarifyAsksAboutTheClass(t *testing.T) {
	questions, err := Fake{}.Clarify(context.Background(), Input{Subject: "Matemática", Grade: "5º ano", Theme: "Frações"})
	if err != nil || len(questions) == 0 {
		t.Fatalf("perguntas = %+v %v", questions, err)
	}
}
