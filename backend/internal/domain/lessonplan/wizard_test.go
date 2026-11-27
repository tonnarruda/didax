package lessonplan

import (
	"errors"
	"testing"
)

func TestWizardRequiresSubjectGradeTheme(t *testing.T) {
	base := WizardInput{
		Subject: "Matemática",
		Grade:   "9º ano",
		Theme:   "Frações",
	}
	if err := base.Normalize().Validate(); err != nil {
		t.Fatalf("wizard válido: %v", err)
	}

	cases := []struct {
		name  string
		mut   func(*WizardInput)
		field string
	}{
		{"sem disciplina", func(w *WizardInput) { w.Subject = "" }, "subject"},
		{"sem série", func(w *WizardInput) { w.Grade = "" }, "grade"},
		{"sem assunto", func(w *WizardInput) { w.Theme = "" }, "theme"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := base
			c.mut(&w)
			err := w.Normalize().Validate()
			if CodeOf(err) != CodeValidation {
				t.Fatalf("quer validation, got %v", err)
			}
			if !hasField(err, c.field) {
				t.Errorf("erro = %v, quer campo %s", err, c.field)
			}
		})
	}
}

func TestWizardNormalizeDefaults(t *testing.T) {
	w := WizardInput{Subject: "História", Grade: "8º ano", Theme: "Império"}.Normalize()
	if w.DurationMinutes != 50 {
		t.Errorf("duration = %d, quer 50", w.DurationMinutes)
	}
	if w.Language != LanguagePTBR {
		t.Errorf("language = %q, quer %q", w.Language, LanguagePTBR)
	}
	if w.Methodology != "" {
		t.Errorf("methodology = %q, quer vazio (IA escolhe)", w.Methodology)
	}
}

func TestWizardAcceptsOptionalMethodologyAndSkills(t *testing.T) {
	w := WizardInput{
		Subject: "Matemática", Grade: "4º ano", Theme: "Frações",
		Methodology: MethodologyFlippedClass,
		Skills: []BNCCRef{
			{Code: "EF04MA05", Description: "Utilizar frações"},
			{Code: "CUSTOM01", Description: "Habilidade personalizada"},
		},
		KnowledgeObjects: "Usar exemplos com pizza",
	}.Normalize()
	if err := w.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

func TestWizardRejectsInvalidLanguageAndMethodology(t *testing.T) {
	w := WizardInput{
		Subject: "Matemática", Grade: "9º ano", Theme: "Frações",
		Language:    "xx-YY",
		Methodology: Methodology("telepatia"),
	}.Normalize()
	err := w.Validate()
	if CodeOf(err) != CodeValidation {
		t.Fatalf("quer validation, got %v", err)
	}
	if !hasField(err, "language") || !hasField(err, "methodology") {
		t.Errorf("erro = %v, quer language e methodology", err)
	}
}

func TestWizardAttachmentRequiresName(t *testing.T) {
	w := WizardInput{
		Subject: "Matemática", Grade: "9º ano", Theme: "Frações",
		Attachments: []Attachment{{URL: "https://exemplo.com/a.pdf"}},
	}.Normalize()
	err := w.Validate()
	if CodeOf(err) != CodeValidation || !hasField(err, "attachments[0].name") {
		t.Fatalf("quer attachments[0].name, got %v", err)
	}
}

func TestWizardRejectsInvalidSkill(t *testing.T) {
	w := WizardInput{
		Subject: "Matemática", Grade: "9º ano", Theme: "Frações",
		Skills: []BNCCRef{{Code: "", Description: "sem código"}},
	}.Normalize()
	err := w.Validate()
	if CodeOf(err) != CodeValidation || !hasField(err, "skills[0].code") {
		t.Fatalf("quer skills[0].code, got %v", err)
	}
}

func TestWizardKnowledgeObjectsTooLong(t *testing.T) {
	long := make([]rune, maxTextLen+1)
	for i := range long {
		long[i] = 'a'
	}
	w := WizardInput{
		Subject: "Matemática", Grade: "9º ano", Theme: "Frações",
		KnowledgeObjects: string(long),
	}.Normalize()
	err := w.Validate()
	if CodeOf(err) != CodeValidation || !hasField(err, "knowledge_objects") {
		t.Fatalf("quer knowledge_objects, got %v", err)
	}
}

func TestWizardAcceptsLearningObjectives(t *testing.T) {
	w := WizardInput{
		Subject: "Matemática", Grade: "3º ano", Theme: "Geometria",
		LearningObjectives: "Identificar sólidos geométricos.\nRelacionar faces, arestas e vértices.",
	}.Normalize()
	if err := w.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if w.LearningObjectives == "" {
		t.Fatal("learning_objectives sumiu na normalização")
	}
}

func TestWizardLearningObjectivesTooLong(t *testing.T) {
	long := make([]rune, maxTextLen+1)
	for i := range long {
		long[i] = 'a'
	}
	w := WizardInput{
		Subject: "Matemática", Grade: "9º ano", Theme: "Frações",
		LearningObjectives: string(long),
	}.Normalize()
	err := w.Validate()
	if CodeOf(err) != CodeValidation || !hasField(err, "learning_objectives") {
		t.Fatalf("quer learning_objectives, got %v", err)
	}
}

func hasField(err error, field string) bool {
	var e *Error
	if !errors.As(err, &e) {
		return false
	}
	for _, f := range e.Fields {
		if f.Field == field {
			return true
		}
	}
	return false
}

func TestWizardClassIDs(t *testing.T) {
	w := WizardInput{Subject: "Matemática", Grade: "9º ano", Theme: "Frações",
		ClassIDs: []string{" cls_a ", "cls_b", "cls_a"}}.Normalize()
	if err := w.Validate(); err != nil {
		t.Fatalf("turmas válidas: %v", err)
	}
	if len(w.ClassIDs) != 2 || w.ClassIDs[0] != "cls_a" || w.ClassIDs[1] != "cls_b" {
		t.Fatalf("ClassIDs = %v, quer [cls_a cls_b]", w.ClassIDs)
	}

	blank := WizardInput{Subject: "M", Grade: "9", Theme: "F", ClassIDs: []string{"cls_a", " "}}.Normalize()
	if err := blank.Validate(); !hasField(err, "class_ids[1]") {
		t.Fatalf("turma em branco: erro = %v, quer class_ids[1]", err)
	}

	many := make([]string, maxClassIDs+1)
	for i := range many {
		many[i] = "cls_" + string(rune('a'+i%26)) + string(rune('a'+i/26))
	}
	tooMany := WizardInput{Subject: "M", Grade: "9", Theme: "F", ClassIDs: many}.Normalize()
	if err := tooMany.Validate(); !hasField(err, "class_ids") {
		t.Fatalf("turmas demais: erro = %v, quer class_ids", err)
	}
}

func TestClarifyClean(t *testing.T) {
	out := ClarifyOutput{Questions: []ClarifyQuestion{
		{Question: "  Qual recorte? ", Options: []string{" A ", "a", "B", "", "C", "D", "E", "F"}},
		{Question: "Só uma opção", Options: []string{"Única"}},
		{Question: "", Options: []string{"X", "Y"}},
		{Question: "Q3", Options: []string{"1", "2"}},
		{Question: "Q4", Options: []string{"1", "2"}},
		{Question: "Q5", Options: []string{"1", "2"}},
	}}.Clean()
	if len(out.Questions) != 3 {
		t.Fatalf("perguntas = %d, quer 3 (limite)", len(out.Questions))
	}
	first := out.Questions[0]
	if first.Question != "Qual recorte?" || len(first.Options) != 5 || first.Options[0] != "A" || first.Options[1] != "B" {
		t.Errorf("1ª pergunta = %+v (quer aparada, sem repetida, até 5 opções)", first)
	}
	if out.Questions[1].Question != "Q3" {
		t.Errorf("pergunta sem opções suficientes ou sem texto não foi descartada: %+v", out.Questions)
	}
}
