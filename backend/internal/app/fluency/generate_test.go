package fluency_test

import (
	"context"
	"errors"
	"testing"

	app "github.com/tonnarruda/didax/backend/internal/app/fluency"
	"github.com/tonnarruda/didax/backend/internal/domain/fluency"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

type stubMaterialAI struct {
	last ports.FluencyMaterialInput
	out  ports.GeneratedFluencyMaterial
	err  error
}

func (s *stubMaterialAI) GenerateFluencyMaterial(_ context.Context, in ports.FluencyMaterialInput) (ports.GeneratedFluencyMaterial, error) {
	s.last = in
	if s.err != nil {
		return ports.GeneratedFluencyMaterial{}, s.err
	}
	return s.out, nil
}

func TestGenerateMaterialReturnsDraftForTheRequestedGrade(t *testing.T) {
	svc, _ := setup(t)
	ai := &stubMaterialAI{out: ports.GeneratedFluencyMaterial{
		Title: "O gato e a bola", Body: "O gato pulou a bola.", BNCCCodes: []string{"EF35LP01", "EF01LP01"},
	}}
	svc.SetMaterialAI(ai)

	got, err := svc.GenerateMaterial(context.Background(), teacher(), app.GenerateMaterialInput{Grade: 3, Kind: fluency.MaterialText})
	if err != nil {
		t.Fatal(err)
	}
	if ai.last.Grade != 3 || ai.last.Kind != fluency.MaterialText {
		t.Fatalf("pedido à IA = %+v", ai.last)
	}
	if got.Grade != 3 || got.Kind != fluency.MaterialText || got.Title != "O gato e a bola" || got.Body != "O gato pulou a bola." {
		t.Fatalf("rascunho = %+v", got)
	}
	if got.WordCount != 5 {
		t.Fatalf("word_count = %d", got.WordCount)
	}
	if len(got.BNCCCodes) != 1 || got.BNCCCodes[0] != "EF35LP01" {
		t.Fatalf("BNCC filtrada = %#v", got.BNCCCodes)
	}
}

func TestGenerateMaterialBuildsWordListFromAIWords(t *testing.T) {
	svc, _ := setup(t)
	svc.SetMaterialAI(&stubMaterialAI{out: ports.GeneratedFluencyMaterial{
		Title: "Lista do 1º ano", Words: []string{"casa", "bola", "pato"}, Body: "ignorado",
		BNCCCodes: []string{"EF01LP02"},
	}})

	got, err := svc.GenerateMaterial(context.Background(), teacher(), app.GenerateMaterialInput{Grade: 1, Kind: fluency.MaterialWords})
	if err != nil {
		t.Fatal(err)
	}
	if got.Kind != fluency.MaterialWords || got.Body != "casa\nbola\npato" || got.WordCount != 3 {
		t.Fatalf("lista = %+v", got)
	}
	if len(got.Words) != 3 || got.Words[0] != "casa" {
		t.Fatalf("palavras = %#v", got.Words)
	}
}

func TestGenerateMaterialRejectsInvalidGradeKindAndRole(t *testing.T) {
	svc, _ := setup(t)
	svc.SetMaterialAI(&stubMaterialAI{out: ports.GeneratedFluencyMaterial{Body: "Texto."}})

	if _, err := svc.GenerateMaterial(context.Background(), teacher(), app.GenerateMaterialInput{Grade: 6, Kind: fluency.MaterialText}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("6º ano: %v", err)
	}
	if _, err := svc.GenerateMaterial(context.Background(), teacher(), app.GenerateMaterialInput{Grade: 3, Kind: "pseudo"}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("tipo inválido: %v", err)
	}
	if _, err := svc.GenerateMaterial(context.Background(), student(), app.GenerateMaterialInput{Grade: 3, Kind: fluency.MaterialText}); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("aluno: %v", err)
	}
	if _, err := svc.GenerateMaterial(context.Background(), coordinator(), app.GenerateMaterialInput{Grade: 3, Kind: fluency.MaterialText}); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("coordenação: %v", err)
	}
}

func TestGenerateMaterialRequiresAIAndValidDraft(t *testing.T) {
	svc, _ := setup(t)
	if _, err := svc.GenerateMaterial(context.Background(), teacher(), app.GenerateMaterialInput{Grade: 3, Kind: fluency.MaterialText}); lessonplan.CodeOf(err) != lessonplan.CodeAIUnavailable {
		t.Fatalf("sem IA: %v", err)
	}

	svc.SetMaterialAI(&stubMaterialAI{err: errors.New("timeout")})
	if _, err := svc.GenerateMaterial(context.Background(), teacher(), app.GenerateMaterialInput{Grade: 3, Kind: fluency.MaterialText}); lessonplan.CodeOf(err) != lessonplan.CodeAIUnavailable {
		t.Fatalf("falha da IA: %v", err)
	}

	svc.SetMaterialAI(&stubMaterialAI{out: ports.GeneratedFluencyMaterial{Title: "Vazio", Body: "   "}})
	if _, err := svc.GenerateMaterial(context.Background(), teacher(), app.GenerateMaterialInput{Grade: 3, Kind: fluency.MaterialText}); lessonplan.CodeOf(err) != lessonplan.CodeAIInvalidOutput {
		t.Fatalf("texto vazio: %v", err)
	}

	svc.SetMaterialAI(&stubMaterialAI{out: ports.GeneratedFluencyMaterial{Words: []string{"  "}}})
	if _, err := svc.GenerateMaterial(context.Background(), teacher(), app.GenerateMaterialInput{Grade: 2, Kind: fluency.MaterialWords}); lessonplan.CodeOf(err) != lessonplan.CodeAIInvalidOutput {
		t.Fatalf("lista vazia: %v", err)
	}
}

func TestGenerateMaterialAllowsCurator(t *testing.T) {
	svc, _ := setup(t)
	svc.SetMaterialAI(&stubMaterialAI{out: ports.GeneratedFluencyMaterial{
		Title: "Texto oficial", Body: "A casa é azul.", BNCCCodes: []string{"EF35LP01"},
	}})
	got, err := svc.GenerateMaterial(context.Background(), curator(), app.GenerateMaterialInput{Grade: 4, Kind: fluency.MaterialText})
	if err != nil {
		t.Fatal(err)
	}
	if got.Grade != 4 || got.Title != "Texto oficial" {
		t.Fatalf("curadoria = %+v", got)
	}
}
