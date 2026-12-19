package ports_test

import (
	"reflect"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func testCatalog() *bncc.Catalog {
	return bncc.New([]bncc.Skill{{Code: "EF05MA03"}, {Code: "EF05MA04"}, {Code: "EM13MAT101"}})
}

func TestCheckSkillCodesNormalizesAndSplitsUnknown(t *testing.T) {
	official, unknown := ports.CheckSkillCodes(testCatalog(), []string{"ef05ma03", "(EF05MA03)", "EF05MA99", "EM13MAT101", "EF05MA99"})
	if !reflect.DeepEqual(official, []string{"EF05MA03", "EM13MAT101"}) || !reflect.DeepEqual(unknown, []string{"EF05MA99"}) {
		t.Fatalf("official=%v unknown=%v", official, unknown)
	}
	if got, unk := ports.CheckSkillCodes(nil, []string{"QUALQUER"}); !reflect.DeepEqual(got, []string{"QUALQUER"}) || unk != nil {
		t.Fatalf("sem catálogo deveria passar como veio: %v %v", got, unk)
	}
}

func TestValidateSkillCodesRejectsUnknownAndToleratesStored(t *testing.T) {
	cat := testCatalog()
	got, err := ports.ValidateSkillCodes(cat, []string{"ef05ma04", "EF05MA04"}, nil, "skill_codes")
	if err != nil || !reflect.DeepEqual(got, []string{"EF05MA04"}) {
		t.Fatalf("válido: %v, %v", got, err)
	}
	_, err = ports.ValidateSkillCodes(cat, []string{"EF05MA03", "EF05MA99"}, nil, "items.2.skill_codes")
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("código inexistente: err=%v, quer validation", err)
	}
	if de, _ := err.(*lessonplan.Error); de == nil || len(de.Fields) != 1 || de.Fields[0].Field != "items.2.skill_codes" || de.Fields[0].Reason != "unknown_bncc_code" {
		t.Fatalf("campo do erro = %+v", err)
	}
	// Código antigo já gravado não bloqueia a edição; um novo inválido, sim.
	got, err = ports.ValidateSkillCodes(cat, []string{"LEGADO01", "EF05MA03"}, []string{"LEGADO01"}, "skill_codes")
	if err != nil || !reflect.DeepEqual(got, []string{"LEGADO01", "EF05MA03"}) {
		t.Fatalf("tolerado: %v, %v", got, err)
	}
	if _, err := ports.ValidateSkillCodes(cat, []string{"LEGADO01", "NOVO99"}, []string{"LEGADO01"}, "skill_codes"); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("código novo inválido passou junto com o tolerado: %v", err)
	}
}

func TestFixSkillCodesOnlyFixesSpelling(t *testing.T) {
	fixed, unknown := ports.FixSkillCodes(testCatalog(), []string{"ef05ma03", "EF05MA03", "LEGADO01", "em13mat101"})
	if !reflect.DeepEqual(fixed, []string{"EF05MA03", "LEGADO01", "EM13MAT101"}) || !reflect.DeepEqual(unknown, []string{"LEGADO01"}) {
		t.Fatalf("fixed=%v unknown=%v: código fora do catálogo tem que ficar, só listado", fixed, unknown)
	}
}
