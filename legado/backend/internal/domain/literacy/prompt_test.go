package literacy

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func validPrompt() PromptInput {
	return PromptInput{Title: " Meu bairro ", Grade: "EF5", Genre: GenreRelato, MinWords: 80, MaxWords: 150,
		SkillCodes: []string{"ef05lp26", "EF05LP26", " "}, RubricID: "rub_didax_ei_narrativo"}
}

func TestNewPromptValidation(t *testing.T) {
	p, err := NewPrompt("pr1", "sch", "usr", validPrompt(), OriginManual, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if p.Title != "Meu bairro" || len(p.SkillCodes) != 1 || p.SkillCodes[0] != "EF05LP26" || p.Stage != StageEFIniciais || p.Status != PromptDraft {
		t.Fatalf("proposta = %+v", p)
	}
	bad := map[string]func(*PromptInput){
		"sem título":                func(in *PromptInput) { in.Title = "" },
		"série inválida":            func(in *PromptInput) { in.Grade = "EF10" },
		"gênero fora da etapa":      func(in *PromptInput) { in.Genre = GenreDissertativoArg },
		"mínimo maior que máximo":   func(in *PromptInput) { in.MinWords = 200 },
		"texto motivador vazio":     func(in *PromptInput) { in.MotivatingTexts = []MotivatingText{{Title: "x"}} },
		"textos motivadores demais": func(in *PromptInput) { in.MotivatingTexts = make([]MotivatingText, 5) },
	}
	for name, mut := range bad {
		in := validPrompt()
		mut(&in)
		if _, err := NewPrompt("x", "s", "u", in, OriginManual, time.Now()); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
			t.Errorf("%s: erro = %v", name, err)
		}
	}
}

func TestPromptApproveAndUpdate(t *testing.T) {
	now := time.Now()
	p, _ := NewPrompt("pr1", "sch", "usr", validPrompt(), OriginAI, now)
	rubrics := DefaultRubrics(now)
	var narrative, dissert *Rubric
	for _, r := range rubrics {
		switch r.RubricID {
		case "rub_didax_ei_narrativo":
			narrative = r
		case "rub_didax_em_dissertativo":
			dissert = r
		}
	}
	p.RubricID = dissert.RubricID
	if err := p.Approve(dissert, now); err == nil {
		t.Fatal("rubrica do EM aprovou proposta do 5º ano")
	}
	p.RubricID = narrative.RubricID
	if err := p.Approve(narrative, now); err != nil || p.Status != PromptApproved {
		t.Fatalf("aprovar = %v", err)
	}
	if err := p.Update(validPrompt(), 7, now); lessonplan.CodeOf(err) != lessonplan.CodeVersionConflict {
		t.Fatalf("versão velha = %v", err)
	}
	if err := p.Update(validPrompt(), 1, now); err != nil || p.Version != 2 {
		t.Fatalf("editar = %v, versão %d", err, p.Version)
	}
	cp := p.Copy("pr2", "sch", "outro", now)
	if cp.Status != PromptDraft || cp.CopiedFrom != "pr1" || cp.Shared || cp.Version != 1 {
		t.Fatalf("cópia = %+v", cp)
	}
	p.Archive(now)
	if err := p.Update(validPrompt(), 2, now); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("editar arquivada = %v", err)
	}
}
