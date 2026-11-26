package plans

import (
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestUnitSkillsDropsCodesOutsideUnit(t *testing.T) {
	unit := []lessonplan.BNCCRef{{Code: "EF05MA03", Description: "Frações da unidade"}, {Code: "EF05MA04", Description: "Equivalência"}}
	got := unitSkills([]lessonplan.BNCCRef{
		{Code: "EF05MA04", Description: "texto da IA"},
		{Code: "EF09MA99", Description: "inventado"},
	}, unit)
	if len(got) != 1 || got[0].Code != "EF05MA04" || got[0].Description != "Equivalência" {
		t.Fatalf("habilidades = %v, quer só EF05MA04 com a descrição da unidade", got)
	}
	// Unidade sem habilidades: vale o que a IA trouxe.
	if got := unitSkills([]lessonplan.BNCCRef{{Code: "EF05MA01"}}, nil); len(got) != 1 {
		t.Fatalf("unidade vazia: %v", got)
	}
}
