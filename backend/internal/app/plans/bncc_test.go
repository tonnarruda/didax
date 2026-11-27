package plans_test

import (
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// P2.5: código que a IA cita e não existe na BNCC sai do plano; o que existe
// fica com a descrição oficial. P2.2: a soma das etapas fecha com a aula.
func TestGenerateChecksBNCCAndFitsStages(t *testing.T) {
	h := newHarness(t)
	h.svc.SetCatalog(bncc.New([]bncc.Skill{{Code: "EF09MA01", Description: "Descrição oficial"}}))

	w := wizard()
	w.DurationMinutes = 45
	w.Skills = []lessonplan.BNCCRef{
		{Code: "(ef09ma01)", Description: "texto do professor"},
		{Code: "EF09ZZ99", Description: "inventado"},
	}
	p, err := h.svc.Generate(h.ctx(), h.ana, w)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if len(p.Content.Skills) != 1 || p.Content.Skills[0].Code != "EF09MA01" || p.Content.Skills[0].Description != "Descrição oficial" {
		t.Errorf("habilidades = %v, quer só EF09MA01 oficial", p.Content.Skills)
	}
	if len(p.BNCCRemoved) != 1 || p.BNCCRemoved[0] != "EF09ZZ99" {
		t.Errorf("removidos = %v, quer [EF09ZZ99]", p.BNCCRemoved)
	}
	if got := p.Content.TotalDuration(); got != 45 {
		t.Errorf("etapas somam %d, quer 45", got)
	}
	// O que foi removido não é gravado: só informa a resposta.
	again, _ := h.svc.Get(h.ctx(), h.ana, p.ID)
	if len(again.BNCCRemoved) != 0 {
		t.Errorf("BNCCRemoved persistiu: %v", again.BNCCRemoved)
	}
}

func TestGenerateWithoutValidSkillFails(t *testing.T) {
	h := newHarness(t)
	h.svc.SetCatalog(bncc.New([]bncc.Skill{{Code: "EF09MA01", Description: "x"}}))
	w := wizard()
	w.Skills = []lessonplan.BNCCRef{{Code: "EF09ZZ99"}}
	// Falsificação: se nenhum código existe, o plano não nasce sem BNCC.
	if _, err := h.svc.Generate(h.ctx(), h.ana, w); lessonplan.CodeOf(err) != lessonplan.CodeAIInvalidOutput {
		t.Fatalf("quer ai_invalid_output, veio %v", err)
	}
}

func TestApplyAIChecksBNCC(t *testing.T) {
	h := newHarness(t)
	base := h.createPlan()
	skills := []lessonplan.BNCCRef{{Code: "EF09HI01", Description: "x"}}
	p, err := h.svc.Update(h.ctx(), h.ana, base.ID, plans.UpdateInput{
		ExpectedVersion: base.Version,
		Patch:           lessonplan.Patch{Content: &lessonplan.ContentPatch{Skills: &skills}},
	})
	if err != nil {
		t.Fatal(err)
	}
	h.svc.SetCatalog(bncc.New(nil))
	res, err := h.svc.ApplyAI(h.ctx(), h.ana, p.ID, plans.AIInput{Action: lessonplan.ActionRewrite, ExpectedVersion: p.Version})
	// Catálogo vazio: a habilidade some, e a ação é recusada em vez de gravar
	// o plano sem BNCC.
	if lessonplan.CodeOf(err) != lessonplan.CodeAIInvalidOutput {
		t.Fatalf("quer ai_invalid_output com catálogo vazio, veio %v (%+v)", err, res)
	}
}
