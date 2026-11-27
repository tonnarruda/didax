package lessonplan

import "testing"

// A IA que erra o esquema devolve etapa sem conteúdo (ex.: {"name": "x"} com o
// roteiro em atividades). Essa saída é recusada na geração e na revisão; o
// rascunho do professor continua podendo ter etapa vazia.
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
		if tc.ok && (genErr != nil || trErr != nil) {
			t.Errorf("%s: recusada (gerar=%v, revisar=%v)", name, genErr, trErr)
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
