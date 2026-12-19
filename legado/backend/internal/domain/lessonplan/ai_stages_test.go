package lessonplan

import "testing"

// completeLesson é um plano de aula com todo campo preenchido, como a geração
// da IA precisa vir (QA IA-PROFESSOR: a IA não devolve nada vazio).
func completeLesson() Content {
	return Content{
		Objectives:   []string{"objetivo"},
		Competencies: []BNCCRef{{Code: "CG02", Description: "Competência geral"}},
		Skills:       []BNCCRef{{Code: "EF05MA03", Description: "Frações"}},
		Syllabus:     "Frações equivalentes",
		Methodology:  "Investigação em duplas",
		Stages: []Stage{{Name: "Abertura", DurationMinutes: 50, Description: "Retomada.", TeacherScript: "Pergunte: por quê?",
			StudentAction: "Respondem no caderno.", Skills: []string{"EF05MA03"}}},
		Resources:  []string{"Papel"},
		Assessment: []string{"Bilhete de saída"},
		Activities: []Activity{{Title: "Dobradura", Description: "Dobram e comparam.", DurationMinutes: 15}},
		Homework:   "Três exercícios",
		Notes:      "Retome metade e quarto.",
	}
}

// A geração exige o plano inteiro: cada campo vazio, ou só com um marcador,
// é recusado.
func TestGeneratedRejectsEveryEmptyField(t *testing.T) {
	t.Parallel()
	if err := (Generated{Title: "t", Content: completeLesson()}).Validate(); err != nil {
		t.Fatalf("plano completo recusado: %v", err)
	}
	cases := map[string]func(c *Content){
		"descrição da etapa":   func(c *Content) { c.Stages[0].Description = "" },
		"fala do professor":    func(c *Content) { c.Stages[0].TeacherScript = " " },
		"ação dos alunos":      func(c *Content) { c.Stages[0].StudentAction = "placeholder" },
		"habilidades da etapa": func(c *Content) { c.Stages[0].Skills = nil },
		"duração da etapa":     func(c *Content) { c.Stages[0].DurationMinutes = 0 },
		"descrição atividade":  func(c *Content) { c.Activities[0].Description = "" },
		"sem atividades":       func(c *Content) { c.Activities = nil },
		"sem recursos":         func(c *Content) { c.Resources = nil },
		"sem avaliação":        func(c *Content) { c.Assessment = nil },
		"objetivo marcador":    func(c *Content) { c.Objectives = []string{"[]"} },
		"conteúdo":             func(c *Content) { c.Syllabus = "" },
		"metodologia":          func(c *Content) { c.Methodology = "…" },
		"tarefa":               func(c *Content) { c.Homework = "" },
		"observações":          func(c *Content) { c.Notes = "placeholder" },
		"texto da habilidade":  func(c *Content) { c.Skills[0].Description = "" },
	}
	for name, mutate := range cases {
		c := completeLesson()
		mutate(&c)
		if CodeOf((Generated{Title: "t", Content: c}).Validate()) != CodeValidation {
			t.Errorf("%s vazio passou", name)
		}
	}
	if CodeOf((Generated{Title: "placeholder", Content: completeLesson()}).Validate()) != CodeValidation {
		t.Error("título marcador passou")
	}
}

// A IA que erra o esquema devolve etapa sem conteúdo (ex.: {"name": "x"} com o
// roteiro em atividades). Na revisão basta um texto por etapa; na geração a
// etapa precisa vir inteira (TestGeneratedRejectsEveryEmptyField). O rascunho
// do professor continua podendo ter etapa vazia.
func TestAIOutputRejectsEmptyStages(t *testing.T) {
	t.Parallel()
	base := Content{
		Objectives:   []string{"objetivo"},
		Competencies: []BNCCRef{{Code: "CG02"}},
		Skills:       []BNCCRef{{Code: "EF05MA03"}},
	}
	cases := map[string]struct {
		stage Stage
		ok    bool
	}{
		"nome de uma letra":      {Stage{Name: "x", DurationMinutes: 50, Description: "algo"}, false},
		"sem nenhum texto":       {Stage{Name: "Abertura", DurationMinutes: 50}, false},
		"só espaços":             {Stage{Name: "Abertura", Description: "  ", TeacherScript: "\n"}, false},
		"só a fala do professor": {Stage{Name: "Abertura", TeacherScript: "Pergunte: por quê?"}, true},
		"só a ação dos alunos":   {Stage{Name: "Abertura", StudentAction: "Respondem no caderno."}, true},
		"descrição":              {Stage{Name: "Abertura", Description: "Retomada."}, true},
	}
	for name, tc := range cases {
		c := base.Clone()
		c.Stages = []Stage{tc.stage}
		genErr := Generated{Title: "t", Content: c}.Validate()
		trErr := Transformed{Content: c}.Validate()
		if tc.ok && trErr != nil {
			t.Errorf("%s: recusada na revisão (%v)", name, trErr)
		}
		if tc.ok && CodeOf(genErr) != CodeValidation {
			t.Errorf("%s: etapa incompleta aceita na geração", name)
		}
		if !tc.ok && (CodeOf(genErr) != CodeValidation || CodeOf(trErr) != CodeValidation) {
			t.Errorf("%s: aceita (gerar=%v, revisar=%v)", name, genErr, trErr)
		}
	}

	// O conteúdo do professor não passa por essa regra.
	draft := Content{Stages: []Stage{{Name: "Abertura"}}}
	if err := draft.Validate(); err != nil {
		t.Errorf("rascunho com etapa vazia recusado: %v", err)
	}
}
