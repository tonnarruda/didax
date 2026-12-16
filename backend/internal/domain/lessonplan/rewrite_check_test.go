package lessonplan

import "testing"

func TestRewriteChangedEnough(t *testing.T) {
	before := completeLesson()
	if RewriteChangedEnough(before, before.Clone()) {
		t.Fatal("conteúdo idêntico não é reescrita")
	}
	after := before.Clone()
	after.Syllabus, after.Methodology, after.Homework, after.Notes = "Outra redação", "Outra", "Outra", "Outra"
	after.Objectives = []string{"Outro objetivo"}
	after.Stages[0].Description, after.Stages[0].TeacherScript = "Nova", "Nova fala"
	if !RewriteChangedEnough(before, after) {
		t.Fatal("mais da metade dos textos mudou: é reescrita")
	}
	// Só espaços e caixa não contam como mudança.
	ws := before.Clone()
	ws.Syllabus = "  FRAÇÕES   equivalentes "
	if RewriteChangedEnough(before, ws) {
		t.Fatal("mudança só de espaço/caixa não é reescrita")
	}
}

// QA IA-PROFESSOR A-16: ações que só acrescentam miram a sua seção; as que
// reescrevem o plano continuam no plano inteiro.
func TestOutputSection(t *testing.T) {
	want := map[AIAction]Section{
		ActionGenerateRubric: SectionAssessment, ActionGenerateHomework: SectionHomework,
		ActionGenerateMaterialsList: SectionResources, ActionGenerateExercises: SectionActivities,
		ActionInsertDynamic: SectionStages, ActionInsertPracticalActivity: SectionStages, ActionInsertGroupActivity: SectionStages,
		ActionRewrite: SectionAll, ActionSimplify: SectionAll, ActionHarden: SectionAll, ActionShorten: SectionAll,
		ActionLengthen: SectionAll, ActionAdaptADHD: SectionAll, ActionAdaptASD: SectionAll, ActionAdaptLowLiteracy: SectionAll,
	}
	for a, s := range want {
		if got := a.OutputSection(); got != s {
			t.Errorf("%s: seção %s, quer %s", a, got, s)
		}
	}
}
