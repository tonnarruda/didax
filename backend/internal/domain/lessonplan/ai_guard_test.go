package lessonplan

import (
	"errors"
	"strings"
	"testing"
)

func guardBase() Content {
	return Content{
		Objectives:   []string{"Comparar frações"},
		Competencies: []BNCCRef{{Code: "CEMAT01"}},
		Skills:       []BNCCRef{{Code: "EF05MA03"}},
		Syllabus:     "Frações equivalentes",
		Methodology:  "Expositiva dialogada",
		Stages: []Stage{
			{Name: "Introdução", DurationMinutes: 10, Description: "Pizza"},
			{Name: "Prática", DurationMinutes: 40, Description: "Exercícios"},
		},
		Resources:  []string{"Folhas"},
		Assessment: []string{"Participação"},
		Activities: []Activity{{Title: "Dobradura", Description: "Dobrar a folha"}},
		Homework:   "Lista 3",
		Notes:      "Separar material",
	}
}

func guardFields(t *testing.T, err error) string {
	t.Helper()
	var e *Error
	if !errors.As(err, &e) {
		t.Fatalf("erro sem campos: %v", err)
	}
	var out []string
	for _, f := range e.Fields {
		out = append(out, f.Field+":"+f.Reason)
	}
	return strings.Join(out, " ")
}

// Reproduz o que a IA real devolveu em 2026-12-14: seção que some e plano
// inteiro trocado por "[]".
func TestGuardRevisionRecusaConteudoApagado(t *testing.T) {
	t.Parallel()
	before := guardBase()

	// Mais da metade das seções apagadas é lixo, não esquecimento.
	metade := Content{Objectives: before.Objectives, Competencies: before.Competencies, Skills: before.Skills}
	got := guardFields(t, Transformed{Content: metade}.GuardRevision(before, SectionAll, ActionRewrite))
	if !strings.Contains(got, "stages:emptied") || !strings.Contains(got, "methodology:emptied") {
		t.Fatalf("plano quase todo apagado: %s", got)
	}

	zerado := Content{Syllabus: "[]", Methodology: "[]", Homework: "[]", Notes: "[]"}
	err := Transformed{Content: zerado}.GuardRevision(before, SectionAll, ActionRewrite)
	got = guardFields(t, err)
	for _, want := range []string{"syllabus:placeholder", "methodology:placeholder", "objectives:emptied",
		"stages:emptied", "syllabus:emptied", "competencies:emptied", "skills:emptied", "notes:emptied"} {
		if !strings.Contains(got, want) {
			t.Errorf("plano zerado sem %q: %s", want, got)
		}
	}

	enchimento := before.Clone()
	enchimento.Stages[1].Description = " [ ] "
	enchimento.Objectives = []string{"null"}
	got = guardFields(t, Transformed{Content: enchimento}.GuardRevision(before, SectionAll, ActionRewrite))
	if !strings.Contains(got, "stages[1].description:placeholder") || !strings.Contains(got, "objectives[0]:placeholder") {
		t.Fatalf("enchimento: %s", got)
	}
}

// Uma seção esquecida com o resto certo passa pela proteção e volta com o
// conteúdo original (o que o Haiku fez em 1 de cada 3 respostas reais).
func TestRestoreEmptiedDevolveASecaoEsquecida(t *testing.T) {
	t.Parallel()
	before := guardBase()
	after := before.Clone()
	after.Stages = append(after.Stages, Stage{Name: "Dinâmica", DurationMinutes: 5, Description: "Pares"})
	after.Objectives, after.Activities = nil, nil
	if err := (Transformed{Content: after}).GuardRevision(before, SectionAll, ActionRewrite); err != nil {
		t.Fatalf("duas seções esquecidas em onze não é lixo: %v", err)
	}
	got, restored := RestoreEmptied(before, after)
	if strings.Join(restored, ",") != "objectives,activities" {
		t.Fatalf("restauradas: %v", restored)
	}
	if got.Objectives[0] != "Comparar frações" || got.Activities[0].Title != "Dobradura" || len(got.Stages) != 3 {
		t.Fatalf("resultado: %+v", got)
	}
	// A cópia não amarra o resultado ao plano original.
	got.Objectives[0] = "mexido"
	if before.Objectives[0] != "Comparar frações" {
		t.Fatal("RestoreEmptied compartilhou a lista com o original")
	}
	// Nada esquecido: nada restaurado.
	if _, r := RestoreEmptied(before, before.Clone()); len(r) != 0 {
		t.Fatalf("restaurou sem precisar: %v", r)
	}
}

func TestGuardRevisionAceitaRevisaoBoa(t *testing.T) {
	t.Parallel()
	before := guardBase()
	after := before.Clone()
	after.Stages = append(after.Stages, Stage{Name: "Dinâmica", DurationMinutes: 10, Description: "Em grupos"})
	after.Methodology = "Dialogada com material concreto"
	if err := (Transformed{Content: after}).GuardRevision(before, SectionAll, ActionRewrite); err != nil {
		t.Fatalf("revisão boa recusada: %v", err)
	}
	// Seção que já era vazia pode continuar vazia.
	before.Notes, after.Notes = "", ""
	if err := (Transformed{Content: after}).GuardRevision(before, SectionAll, ActionRewrite); err != nil {
		t.Fatalf("seção vazia antes e depois: %v", err)
	}
}

// Com uma seção como alvo, só ela é conferida: o resto vem do original.
func TestGuardRevisionSoConfereASecaoAlvo(t *testing.T) {
	t.Parallel()
	before := guardBase()
	after := before.Clone()
	after.Stages, after.Homework = nil, "[]"
	if err := (Transformed{Content: after}).GuardRevision(before, SectionObjectives, ActionSimplify); err != nil {
		t.Fatalf("alvo objetivos não deveria olhar etapas: %v", err)
	}
	if got := guardFields(t, Transformed{Content: after}.GuardRevision(before, SectionStages, ActionSimplify)); got != "stages:emptied" {
		t.Fatalf("alvo etapas: %s", got)
	}
}

func TestGuardRevisionPlanoAnual(t *testing.T) {
	t.Parallel()
	before := Content{Annual: &Annual{Periods: []AnnualPeriod{{Name: "1º bimestre", Units: []AnnualUnit{{Title: "Frações"}}}}}}
	if got := guardFields(t, Transformed{Content: Content{Annual: &Annual{}}}.GuardRevision(before, SectionAll, ActionRewrite)); got != "annual.periods:emptied" {
		t.Fatalf("anual sem períodos: %s", got)
	}
	bad := Content{Annual: &Annual{Periods: []AnnualPeriod{{Name: "1º bimestre", Units: []AnnualUnit{{Title: "[]"}}}}}}
	if got := guardFields(t, Transformed{Content: bad}.GuardRevision(before, SectionAll, ActionRewrite)); got != "annual.periods[0].units[0].title:placeholder" {
		t.Fatalf("anual com enchimento: %s", got)
	}
}

func TestMergeSectionTrocaSoOAlvo(t *testing.T) {
	t.Parallel()
	before := guardBase()
	after := Content{
		Objectives: []string{"Novo objetivo"}, Methodology: "Outra",
		Stages: []Stage{{Name: "Única", DurationMinutes: 50, Description: "Tudo"}},
	}
	got := MergeSection(before, after, SectionStages)
	if len(got.Stages) != 1 || got.Stages[0].Name != "Única" {
		t.Fatalf("etapas não vieram da IA: %+v", got.Stages)
	}
	if got.Objectives[0] != "Comparar frações" || got.Methodology != "Expositiva dialogada" || got.Homework != "Lista 3" || len(got.Skills) != 1 {
		t.Fatalf("o resto não ficou como estava: %+v", got)
	}
	got = MergeSection(before, after, SectionAll)
	if got.Methodology != "Outra" {
		t.Fatalf("plano inteiro deveria vir da IA: %+v", got)
	}
	// O original não é alterado pela fusão.
	got = MergeSection(before, after, SectionObjectives)
	got.Stages[0].Name = "mexido"
	if before.Stages[0].Name != "Introdução" {
		t.Fatal("MergeSection alterou o plano original")
	}
}

func TestRevisedDuration(t *testing.T) {
	t.Parallel()
	stages := func(ds ...int) []Stage {
		var out []Stage
		for _, d := range ds {
			out = append(out, Stage{DurationMinutes: d})
		}
		return out
	}
	for _, c := range []struct {
		name   string
		action AIAction
		stages []Stage
		want   int
		ok     bool
	}{
		{"encurtar", ActionShorten, stages(10, 25), 35, true},
		{"encurtar sem encurtar", ActionShorten, stages(10, 40), 50, false},
		{"encurtar aumentando", ActionShorten, stages(30, 40), 50, false},
		{"ampliar", ActionLengthen, stages(40, 60), 100, true},
		{"ampliar sem ampliar", ActionLengthen, stages(20, 20), 50, false},
		{"encurtar sem etapas", ActionShorten, nil, 50, false},
		{"ampliar além de um dia", ActionLengthen, stages(60*24, 10), 50, false},
		{"outra ação mantém", ActionSimplify, stages(5, 5), 50, true},
	} {
		got, ok := RevisedDuration(c.action, 50, stages(20, 30), c.stages)
		if got != c.want || ok != c.ok {
			t.Errorf("%s: %d, %v; quero %d, %v", c.name, got, ok, c.want, c.ok)
		}
	}
	if got, ok := RevisedDuration(ActionShorten, 0, nil, stages(10)); got != 0 || !ok {
		t.Errorf("plano sem carga horária: %d %v", got, ok)
	}
	// Etapas somando 40 numa aula de 50: devolver as mesmas 40 não é encurtar.
	if _, ok := RevisedDuration(ActionShorten, 50, stages(10, 30), stages(10, 30)); ok {
		t.Error("mesmas etapas aceitas como encurtadas")
	}
	if got, ok := RevisedDuration(ActionShorten, 50, stages(10, 30), stages(10, 20)); got != 30 || !ok {
		t.Errorf("encurtar plano com etapas abaixo da carga: %d %v", got, ok)
	}
	// Sem etapas antes, a base é a carga horária.
	if got, ok := RevisedDuration(ActionLengthen, 50, nil, stages(30, 40)); got != 70 || !ok {
		t.Errorf("ampliar sem etapas antes: %d %v", got, ok)
	}
	if err := DurationNotChanged(ActionLengthen, 50); CodeOf(err) != CodeAIInvalidOutput || !strings.Contains(err.Error(), "não ampliou a aula de 50 minutos") {
		t.Errorf("erro: %v", err)
	}
}

// Com o plano inteiro como alvo, a seção que a ação muda não pode voltar
// vazia; as outras podem (são restauradas).
func TestGuardRevisionAlvoDaAcao(t *testing.T) {
	t.Parallel()
	before := guardBase()
	after := before.Clone()
	after.Stages = nil
	if got := guardFields(t, Transformed{Content: after}.GuardRevision(before, SectionAll, ActionInsertDynamic)); got != "stages:emptied" {
		t.Fatalf("Criar dinâmica sem etapas: %s", got)
	}
	if err := (Transformed{Content: after}).GuardRevision(before, SectionAll, ActionGenerateRubric); err != nil {
		t.Fatalf("rubrica que esquece as etapas deveria passar (etapas restauradas): %v", err)
	}
	after = before.Clone()
	after.Assessment = nil
	if got := guardFields(t, Transformed{Content: after}.GuardRevision(before, SectionAll, ActionGenerateRubric)); got != "assessment:emptied" {
		t.Fatalf("rubrica sem avaliação: %s", got)
	}
	for a, want := range map[AIAction]Section{
		ActionShorten: SectionStages, ActionGenerateExercises: SectionActivities,
		ActionGenerateMaterialsList: SectionResources, ActionGenerateHomework: SectionHomework,
	} {
		if got := a.TargetSections(); len(got) != 1 || got[0] != want {
			t.Errorf("%s: %v", a, got)
		}
	}
	for _, a := range []AIAction{ActionRewrite, ActionSimplify, ActionHarden, ActionAdaptASD, ActionAdaptADHD, ActionAdaptLowLiteracy} {
		if got := a.TargetSections(); len(got) != 1 || got[0] != SectionStages {
			t.Errorf("%s deveria ter o roteiro como alvo: %v", a, got)
		}
	}
}

// Rodada real de 2026-12-14: a adaptação devolvia homework "\"\"" ou "Sem
// tarefa de casa." num plano sem tarefa.
func TestCleanFiller(t *testing.T) {
	t.Parallel()
	before := guardBase()
	before.Homework, before.Notes = "", ""
	after := before.Clone()
	after.Homework, after.Notes = `""`, "Não há tarefa de casa definida no plano original."
	after.Methodology = "[]"
	after.Resources = []string{"Folhas", "null"}
	after.Stages[0].TeacherScript = "{}"
	got := CleanFiller(before, after)
	if got.Homework != "" || got.Notes != "" || got.Methodology != "" || len(got.Resources) != 1 || got.Stages[0].TeacherScript != "" {
		t.Fatalf("enchimento ficou: %+v", got)
	}
	for _, s := range []string{"Sem tarefa de casa.", "Nenhum", "nenhuma.", "N/A", "—"} {
		if !isNothingPhrase(s) {
			t.Errorf("%q deveria contar como nada", s)
		}
	}
	// Falsificação: campo que tinha tarefa de verdade não é apagado, mesmo
	// começando com "Sem"; texto normal também fica.
	before.Homework = "Lista 3"
	after = before.Clone()
	after.Homework = "Sem usar calculadora, resolva os exercícios 1 a 5."
	after.Notes = "Separar as folhas antes da aula."
	if got := CleanFiller(before, after); got.Homework != after.Homework || got.Notes != after.Notes {
		t.Fatalf("texto de verdade apagado: %+v", got)
	}
	if isNothingPhrase("Sempre começar pela revisão") || isNothingPhrase("Semana que vem: prova") {
		t.Error("palavra que só começa com 'sem' não é frase de nada")
	}
}

func TestKeepTeacherFields(t *testing.T) {
	t.Parallel()
	before := guardBase()
	before.Homework = ""
	after := before.Clone()
	after.Notes = "Mantido o mesmo nível de exigência."
	after.Homework = "Vazio no plano atual; mantido sem alteração."
	got := KeepTeacherFields(before, after, ActionRewrite)
	if got.Notes != "Separar material" || got.Homework != "" {
		t.Fatalf("reescrever mexeu nos campos do professor: %+v", got)
	}
	// Adaptação escreve orientação nas observações; gerar tarefa preenche a
	// tarefa vazia.
	if got := KeepTeacherFields(before, after, ActionAdaptASD); got.Notes != after.Notes {
		t.Fatalf("adaptação perdeu a orientação: %q", got.Notes)
	}
	after.Homework = "Lista 4, exercícios 1 a 6."
	if got := KeepTeacherFields(before, after, ActionGenerateHomework); got.Homework != after.Homework {
		t.Fatalf("gerar tarefa não preencheu: %q", got.Homework)
	}
	// Tarefa que já existia pode ser revisada por qualquer ação.
	before.Homework = "Lista 3"
	after.Homework = "Lista 3, só os ímpares"
	if got := KeepTeacherFields(before, after, ActionSimplify); got.Homework != after.Homework {
		t.Fatalf("tarefa existente travada: %q", got.Homework)
	}
}

func TestDurationSummary(t *testing.T) {
	t.Parallel()
	got := DurationSummary(ActionShorten, 50, 21, []Stage{{Name: "Introdução", DurationMinutes: 6}, {Name: "Prática", DurationMinutes: 15}})
	if got != "Reduzi a aula de 50 para 21 minutos: Introdução (6 min), Prática (15 min)." {
		t.Fatalf("resumo: %q", got)
	}
	if got := DurationSummary(ActionLengthen, 21, 45, nil); got != "Ampliei a aula de 21 para 45 minutos." {
		t.Fatalf("resumo: %q", got)
	}
}
