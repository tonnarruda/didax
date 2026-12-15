package domain

import (
	"fmt"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/shared/errs"
)

// fieldReasons devolve "campo:motivo" de um erro Invalid, na ordem.
func fieldReasons(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		return ""
	}
	e, ok := errs.As(err)
	if !ok || e.Kind != errs.Invalid {
		t.Fatalf("erro = %v, quero errs.Invalid", err)
	}
	var out []string
	for _, d := range e.Details {
		out = append(out, d.Field+":"+d.Reason)
	}
	return strings.Join(out, ",")
}

// --- catálogo -------------------------------------------------------------------------

func TestCatalogCodes(t *testing.T) {
	if len(GradeLevelCodes) != 17 || len(SubjectCodes) != 15 {
		t.Fatalf("%d séries e %d disciplinas, quero 17 e 15", len(GradeLevelCodes), len(SubjectCodes))
	}
	stages := map[string]EducationStage{"EI_BER": StageEI, "EI_INF5": StageEI, "EF1_01": StageEF1, "EF1_05": StageEF1, "EF2_06": StageEF2, "EF2_09": StageEF2, "EM_01": StageEM, "EM_03": StageEM}
	for code, want := range stages {
		if got, ok := StageForGradeCode(code); !ok || got != want {
			t.Errorf("StageForGradeCode(%s) = %v %v, quero %v", code, got, ok, want)
		}
	}
	for _, bad := range []string{"", "EF1_06", "EF2_05", "EM_04", "ef1_01", "EF1_1", "EI_INF6", "EI_"} {
		if _, ok := StageForGradeCode(bad); ok || IsGradeLevelCode(bad) {
			t.Errorf("%q deveria ser recusado", bad)
		}
	}
	if !IsSubjectCode("FIL") || !IsSubjectCode("ER") || !IsSubjectCode("EI") || IsSubjectCode("mat") || IsSubjectCode("CG") {
		t.Error("IsSubjectCode errado")
	}
	groups := map[string]string{"EI_BER": "01", "EI_MAT1": "02", "EI_MAT2": "02", "EI_INF4": "03", "EI_INF5": "03", "EF1_01": "", "EM_03": "", "X": ""}
	for code, want := range groups {
		if got := AgeGroupForGradeCode(code); got != want {
			t.Errorf("AgeGroupForGradeCode(%s) = %q, quero %q", code, got, want)
		}
	}
	ei := EIGradeCodes()
	if strings.Join(ei, ",") != "EI_BER,EI_MAT1,EI_MAT2,EI_INF4,EI_INF5" {
		t.Fatalf("EIGradeCodes = %v", ei)
	}
	ei[0] = "alterado"
	if EIGradeCodes()[0] != "EI_BER" {
		t.Fatal("EIGradeCodes expõe a lista interna")
	}
}

// --- FR-01 ---------------------------------------------------------------------------

func TestNormalizeGradeLevel(t *testing.T) {
	ok := GradeLevelInput{Name: "  6º ano ", EducationStage: StageEF2, SortOrder: 6, IsActive: true}
	got, err := NormalizeGradeLevel("EF2_06", ok)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "6º ano" || got.EducationStage != StageEF2 || got.SortOrder != 6 || !got.IsActive {
		t.Fatalf("normalizado = %+v", got)
	}

	cases := []struct {
		name string
		code string
		in   GradeLevelInput
		want string
	}{
		{"código fora da lista", "EF2_10", GradeLevelInput{Name: "x", EducationStage: StageEF2}, "code:not_allowed"},
		{"nome vazio", "EF2_06", GradeLevelInput{Name: "   ", EducationStage: StageEF2}, "name:required"},
		{"nome longo", "EF2_06", GradeLevelInput{Name: strings.Repeat("á", 81), EducationStage: StageEF2}, "name:too_long"},
		{"etapa ausente", "EF2_06", GradeLevelInput{Name: "x"}, "educationStage:required"},
		{"etapa desconhecida", "EF2_06", GradeLevelInput{Name: "x", EducationStage: "EJA"}, "educationStage:not_allowed"},
		{"EI com etapa de EF", "EI_BER", GradeLevelInput{Name: "x", EducationStage: StageEF1}, "educationStage:invalid"},
		{"etapa incoerente com o código", "EF2_06", GradeLevelInput{Name: "x", EducationStage: StageEF1}, "educationStage:invalid"},
		{"ordem negativa", "EM_01", GradeLevelInput{Name: "x", EducationStage: StageEM, SortOrder: -1}, "sortOrder:out_of_range"},
		{"vários erros juntos", "X", GradeLevelInput{SortOrder: -1}, "code:not_allowed,name:required,educationStage:required,sortOrder:out_of_range"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := NormalizeGradeLevel(c.code, c.in)
			if r := fieldReasons(t, err); r != c.want {
				t.Fatalf("erros = %q, quero %q", r, c.want)
			}
			if got != (GradeLevelInput{}) {
				t.Fatalf("com erro, deveria devolver o valor zero: %+v", got)
			}
		})
	}
	// 80 caracteres (contando runas, não bytes) é o limite aceito.
	if _, err := NormalizeGradeLevel("EF2_06", GradeLevelInput{Name: strings.Repeat("á", 80), EducationStage: StageEF2}); err != nil {
		t.Fatalf("80 runas deveria passar: %v", err)
	}
}

// --- FR-02 ---------------------------------------------------------------------------

func TestNormalizeSubject(t *testing.T) {
	got, err := NormalizeSubject("MAT", SubjectInput{Name: " Matemática ", IsActive: true})
	if err != nil || got.Name != "Matemática" || !got.IsActive {
		t.Fatalf("got=%+v err=%v", got, err)
	}
	for _, c := range []struct {
		code, name, want string
	}{
		{"XYZ", "x", "code:not_allowed"},
		{"CG", "Corpo, gestos e movimentos", "code:not_allowed"},
		{"MAT", "", "name:required"},
		{"MAT", strings.Repeat("a", 81), "name:too_long"},
	} {
		_, err := NormalizeSubject(c.code, SubjectInput{Name: c.name})
		if r := fieldReasons(t, err); r != c.want {
			t.Errorf("(%s, %q): erros = %q, quero %q", c.code, c.name, r, c.want)
		}
	}
}

// --- FR-03 ---------------------------------------------------------------------------

func TestValidateMatrix(t *testing.T) {
	ok := MatrixInput{GradeLevelCode: "EF1_03", SubjectCode: "MAT", IsMandatory: true, WeeklyLessonsDefault: 5, IsActive: true}
	if err := ValidateMatrix(ok); err != nil {
		t.Fatal(err)
	}
	for _, w := range []int{0, 20} {
		ok.WeeklyLessonsDefault = w
		if err := ValidateMatrix(ok); err != nil {
			t.Errorf("weeklyLessonsDefault=%d deveria passar: %v", w, err)
		}
	}
	for _, c := range []struct {
		in   MatrixInput
		want string
	}{
		{MatrixInput{SubjectCode: "MAT"}, "gradeLevelCode:required"},
		{MatrixInput{GradeLevelCode: "EF1_03"}, "subjectCode:required"},
		{MatrixInput{GradeLevelCode: "EF3_01", SubjectCode: "MAT"}, "gradeLevelCode:not_allowed"},
		{MatrixInput{GradeLevelCode: "EF1_03", SubjectCode: "LP"}, "subjectCode:not_allowed"},
		{MatrixInput{GradeLevelCode: "EF1_03", SubjectCode: "MAT", WeeklyLessonsDefault: -1}, "weeklyLessonsDefault:out_of_range"},
		{MatrixInput{GradeLevelCode: "EF1_03", SubjectCode: "MAT", WeeklyLessonsDefault: 21}, "weeklyLessonsDefault:out_of_range"},
	} {
		if r := fieldReasons(t, ValidateMatrix(c.in)); r != c.want {
			t.Errorf("%+v: erros = %q, quero %q", c.in, r, c.want)
		}
	}
}

// --- FR-04 ---------------------------------------------------------------------------

func TestValidateBnccSkill(t *testing.T) {
	valid := BnccSkill{Code: "EF67LP01", Stage: "EF", Description: "x", Targets: []Target{{"g6", "s"}, {"g7", "s"}}}
	if err := ValidateBnccSkill(valid); err != nil {
		t.Fatal(err)
	}
	ei := BnccSkill{Code: "EI03CG01", Stage: "EI", AgeGroup: "03", Description: "x", Targets: []Target{{"g", "s"}}}
	if err := ValidateBnccSkill(ei); err != nil {
		t.Fatalf("EI válida: %v", err)
	}
	for _, c := range []struct {
		age, want string
	}{{"", "ageGroup:invalid"}, {"04", "ageGroup:invalid"}} {
		bad := ei
		bad.AgeGroup = c.age
		if r := fieldReasons(t, ValidateBnccSkill(bad)); r != c.want {
			t.Errorf("EI com ageGroup %q: %q, quero %q", c.age, r, c.want)
		}
	}
	for _, code := range []string{"EF01CI01", "EF69AR31", "EF07ER01", "EM13LP01", "EM13CNT101", "EM13MAT101"} {
		s := valid
		s.Code = code
		if err := ValidateBnccSkill(s); err != nil {
			t.Errorf("código %s deveria passar: %v", code, err)
		}
	}
	mutate := func(f func(*BnccSkill)) BnccSkill {
		s := valid
		s.Targets = append([]Target(nil), valid.Targets...)
		f(&s)
		return s
	}
	for _, c := range []struct {
		name string
		s    BnccSkill
		want string
	}{
		{"código vazio", mutate(func(s *BnccSkill) { s.Code = "" }), "code:invalid"},
		{"código EI com grupo inexistente", mutate(func(s *BnccSkill) { s.Code = "EI04CG01" }), "code:invalid"},
		{"código minúsculo", mutate(func(s *BnccSkill) { s.Code = "ef67lp01" }), "code:invalid"},
		{"etapa desconhecida", mutate(func(s *BnccSkill) { s.Stage = "EJA" }), "stage:not_allowed"},
		{"grupo etário fora de EI", mutate(func(s *BnccSkill) { s.AgeGroup = "01" }), "ageGroup:not_allowed"},
		{"descrição vazia", mutate(func(s *BnccSkill) { s.Description = " " }), "description:required"},
		{"descrição longa", mutate(func(s *BnccSkill) { s.Description = strings.Repeat("a", 2001) }), "description:too_long"},
		{"sem alvos", mutate(func(s *BnccSkill) { s.Targets = nil }), "targets:required"},
		{"alvo sem série", mutate(func(s *BnccSkill) { s.Targets[0].GradeLevelID = "" }), "targets:invalid"},
		{"alvo repetido", mutate(func(s *BnccSkill) { s.Targets[1] = s.Targets[0] }), "targets:invalid"},
	} {
		if r := fieldReasons(t, ValidateBnccSkill(c.s)); r != c.want {
			t.Errorf("%s: erros = %q, quero %q", c.name, r, c.want)
		}
	}
}

// --- BR-20, BR-21: conversão BNCC → alvos ---------------------------------------------

func codes(ts []TargetCode) string {
	var out []string
	for _, t := range ts {
		out = append(out, t.GradeLevelCode+"/"+t.SubjectCode)
	}
	return strings.Join(out, " ")
}

func TestTargetCodesForTable(t *testing.T) {
	eiAll := "EI_BER/EI EI_MAT1/EI EI_MAT2/EI EI_INF4/EI EI_INF5/EI"
	cases := []struct {
		skill RawSkill
		want  string
	}{
		{RawSkill{Code: "EF15LP01", Stage: "EF", Years: "15", Component: "LP"},
			"EF1_01/POR EF1_02/POR EF1_03/POR EF1_04/POR EF1_05/POR"},
		{RawSkill{Code: "EF69LP01", Stage: "EF", Years: "69", Component: "LP"},
			"EF2_06/POR EF2_07/POR EF2_08/POR EF2_09/POR"},
		{RawSkill{Code: "EM13CNT101", Stage: "EM", Area: "CNT"},
			"EM_01/BIO EM_01/FIS EM_01/QUI EM_02/BIO EM_02/FIS EM_02/QUI EM_03/BIO EM_03/FIS EM_03/QUI"},
		{RawSkill{Code: "EM13LP01", Stage: "EM", Area: "LP"},
			"EM_01/POR EM_02/POR EM_03/POR"},
		// D-07: EI vale para as 5 séries da etapa; ER é disciplina do EF.
		{RawSkill{Code: "EI01CG01", Stage: "EI", AgeGroup: "01", Field: "CG"}, eiAll},
		{RawSkill{Code: "EI03EF01", Stage: "EI", AgeGroup: "03", Field: "EF"}, eiAll},
		{RawSkill{Code: "EF01ER01", Stage: "EF", Years: "01", Component: "ER"}, "EF1_01/ER"},
		{RawSkill{Code: "EF07ER01", Stage: "EF", Years: "07", Component: "ER"}, "EF2_07/ER"},
		// Demais faixas e mapeamentos.
		{RawSkill{Code: "EF07MA01", Stage: "EF", Years: "07", Component: "MA"}, "EF2_07/MAT"},
		{RawSkill{Code: "EF01CI01", Stage: "EF", Years: "01", Component: "CI"}, "EF1_01/CIE"},
		{RawSkill{Code: "EF12EF01", Stage: "EF", Years: "12", Component: "EF"}, "EF1_01/EDF EF1_02/EDF"},
		{RawSkill{Code: "EF35AR01", Stage: "EF", Years: "35", Component: "AR"}, "EF1_03/ART EF1_04/ART EF1_05/ART"},
		{RawSkill{Code: "EF67LI01", Stage: "EF", Years: "67", Component: "LI"}, "EF2_06/ING EF2_07/ING"},
		{RawSkill{Code: "EF89GE01", Stage: "EF", Years: "89", Component: "GE"}, "EF2_08/GEO EF2_09/GEO"},
		{RawSkill{Code: "EF05HI01", Stage: "EF", Years: "05", Component: "HI"}, "EF1_05/HIS"},
		{RawSkill{Code: "EM13LGG101", Stage: "EM", Area: "LGG"},
			"EM_01/POR EM_01/ING EM_01/ART EM_01/EDF EM_02/POR EM_02/ING EM_02/ART EM_02/EDF EM_03/POR EM_03/ING EM_03/ART EM_03/EDF"},
		{RawSkill{Code: "EM13CHS101", Stage: "EM", Area: "CHS"},
			"EM_01/HIS EM_01/GEO EM_01/FIL EM_01/SOC EM_02/HIS EM_02/GEO EM_02/FIL EM_02/SOC EM_03/HIS EM_03/GEO EM_03/FIL EM_03/SOC"},
		{RawSkill{Code: "EM13MAT101", Stage: "EM", Area: "MAT"}, "EM_01/MAT EM_02/MAT EM_03/MAT"},
	}
	for _, c := range cases {
		t.Run(c.skill.Code, func(t *testing.T) {
			got, err := TargetCodesFor(c.skill)
			if err != nil {
				t.Fatal(err)
			}
			if codes(got) != c.want {
				t.Fatalf("alvos = %q\nquero    %q", codes(got), c.want)
			}
		})
	}
}

func TestBnccComponent(t *testing.T) {
	for _, c := range []struct {
		s    RawSkill
		want string
	}{
		{RawSkill{Stage: "EI", Field: "CG", Component: "x", Area: "y"}, "CG"},
		{RawSkill{Stage: "EF", Component: "ER", Field: "x", Area: "y"}, "ER"},
		{RawSkill{Stage: "EM", Area: "CNT", Component: "x", Field: "y"}, "CNT"},
	} {
		if got := c.s.BnccComponent(); got != c.want {
			t.Errorf("%+v: %q, quero %q", c.s, got, c.want)
		}
	}
}

// Dado fora do mapeamento é erro que nomeia a habilidade, nunca descarte silencioso.
func TestTargetCodesForRejectsUnknownData(t *testing.T) {
	for _, s := range []RawSkill{
		{Code: "XX01AA01", Stage: "XX"},
		{Code: "EF01ZZ01", Stage: "EF", Years: "01", Component: "ZZ"},
		{Code: "EM13ZZZ101", Stage: "EM", Area: "ZZZ"},
		{Code: "EF06LP01", Stage: "EF", Years: "07", Component: "LP"}, // anos não batem com o código
		{Code: "EF00LP01", Stage: "EF", Years: "00", Component: "LP"},
		{Code: "EF51LP01", Stage: "EF", Years: "51", Component: "LP"}, // faixa invertida
		{Code: "EF55LP01", Stage: "EF", Years: "55", Component: "LP"},
		{Code: "EF0xLP01", Stage: "EF", Years: "0x", Component: "LP"},
		{Code: "EFxxLP01", Stage: "EF", Years: "xx", Component: "LP"},
		{Code: "EF", Stage: "EF", Years: "", Component: "LP"},
		{Code: "EI04CG01", Stage: "EI", AgeGroup: "04", Field: "CG"},
		{Code: "EI01CG01", Stage: "EI", AgeGroup: "", Field: "CG"},
		{Code: "EI01CG01", Stage: "EI", AgeGroup: "02", Field: "CG"}, // grupo não bate com o código
		{Code: "EI", Stage: "EI", AgeGroup: "01", Field: "CG"},
	} {
		got, err := TargetCodesFor(s)
		if err == nil || !strings.Contains(err.Error(), s.Code) {
			t.Errorf("%+v: erro = %v, quero erro citando o código", s, err)
		}
		if got != nil {
			t.Errorf("%s: com erro, não deveria ter alvos", s.Code)
		}
	}
}

func TestYearRangeAllFaixasDoDataset(t *testing.T) {
	// Todos os valores de "years" presentes no bncc.json.
	for years, want := range map[string][2]int{
		"01": {1, 1}, "02": {2, 2}, "03": {3, 3}, "04": {4, 4}, "05": {5, 5},
		"06": {6, 6}, "07": {7, 7}, "08": {8, 8}, "09": {9, 9},
		"12": {1, 2}, "15": {1, 5}, "35": {3, 5}, "67": {6, 7}, "69": {6, 9}, "89": {8, 9},
	} {
		first, last, err := yearRange(years)
		if err != nil || first != want[0] || last != want[1] {
			t.Errorf("yearRange(%s) = %d..%d %v, quero %d..%d", years, first, last, err, want[0], want[1])
		}
	}
}

func TestResolveTargets(t *testing.T) {
	grades := map[string]string{"EF2_06": "g6", "EF2_07": "g7"}
	subjects := map[string]string{"POR": "sp"}
	got, err := ResolveTargets("EF67LP01", []TargetCode{{"EF2_06", "POR"}, {"EF2_07", "POR"}}, grades, subjects)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(got) != "[{g6 sp} {g7 sp}]" {
		t.Fatalf("alvos = %v", got)
	}

	// BR-22: série ou disciplina ausente aborta com o código BNCC na mensagem.
	for _, c := range []struct {
		target TargetCode
		miss   string
	}{
		{TargetCode{"EF2_08", "POR"}, "série EF2_08"},
		{TargetCode{"EF2_06", "ING"}, "disciplina ING"},
	} {
		_, err := ResolveTargets("EF69LP01", []TargetCode{c.target}, grades, subjects)
		if err == nil || !strings.Contains(err.Error(), "EF69LP01") || !strings.Contains(err.Error(), c.miss) || !strings.Contains(err.Error(), "BR-22") {
			t.Errorf("%+v: erro = %v", c.target, err)
		}
	}
	if got, err := ResolveTargets("X", nil, grades, subjects); err != nil || len(got) != 0 {
		t.Errorf("lista vazia: %v %v", got, err)
	}
}
