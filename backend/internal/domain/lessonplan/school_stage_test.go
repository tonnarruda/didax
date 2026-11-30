package lessonplan

import "testing"

func TestSchoolStageOf(t *testing.T) {
	cases := map[string]SchoolStage{
		"Infantil 5":            SchoolStageInfantil,
		"Infantil V":            SchoolStageInfantil,
		"Pré II":                SchoolStageInfantil,
		"Maternal I":            SchoolStageInfantil,
		"Berçário":              SchoolStageInfantil,
		"Educação Infantil":     SchoolStageInfantil,
		"5º ano":                SchoolStageFundamental,
		"9º ano":                SchoolStageFundamental,
		"1º ano EM":             SchoolStageMedio,
		"2ª série Ensino Médio": SchoolStageMedio,
		"":                      "",
		"Turma Azul":            "",
	}
	for grade, want := range cases {
		if got := SchoolStageOf(grade); got != want {
			t.Errorf("SchoolStageOf(%q) = %q, quer %q", grade, got, want)
		}
	}
}

func TestWizardNormalizeInfersStageAndKeepsExplicit(t *testing.T) {
	w := WizardInput{Subject: "Matemática", Grade: "Infantil 5", Theme: "Cores"}.Normalize()
	if w.SchoolStage != SchoolStageInfantil {
		t.Fatalf("etapa deduzida = %q, quer EI", w.SchoolStage)
	}
	// A escolha explícita vence a série: "Turma Azul" não diz a etapa.
	w = WizardInput{Subject: "Matemática", Grade: "Turma Azul", Theme: "Cores", SchoolStage: "ei"}.Normalize()
	if w.SchoolStage != SchoolStageInfantil {
		t.Fatalf("etapa explícita = %q, quer EI", w.SchoolStage)
	}
	if err := w.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	bad := WizardInput{Subject: "Matemática", Grade: "5º ano", Theme: "Frações", SchoolStage: "XX"}.Normalize()
	if err := bad.Validate(); err == nil {
		t.Fatal("etapa inválida passou na validação")
	}
}

func TestInfantilAgeGroup(t *testing.T) {
	cases := map[string]string{
		"Berçário": "01", "Berçário II": "01",
		"Maternal I": "02", "Maternal II": "02", "Infantil 2": "02", "Infantil III": "02", "G3": "02",
		"Infantil 4": "03", "Infantil 5": "03", "Infantil V": "03", "Pré I": "03", "Pré II": "03", "Jardim": "03", "Grupo 5": "03",
		"Educação Infantil": "", "Turma Azul": "", "": "",
	}
	for grade, want := range cases {
		if got := InfantilAgeGroup(grade); got != want {
			t.Errorf("InfantilAgeGroup(%q) = %q, quer %q", grade, got, want)
		}
	}
}
