package lessonplan

import "strings"

// A IA não devolve nada vazio (QA IA-PROFESSOR, 2026-12-16): um plano gerado
// chega ao professor com todo campo preenchido. Em produção o modelo devolvia
// etapas sem descrição, atividades só com título e marcadores como
// "placeholder" e "[]" no lugar do texto; a validação aceitava porque só
// exigia listas não vazias. Estas regras valem só para a saída da IA: o
// rascunho do professor pode ter campo vazio (FR-01).

// placeholders são textos que o modelo usa para "preencher" um campo sem
// conteúdo. Comparação sem caixa e sem espaços nas pontas.
var placeholders = map[string]bool{
	"placeholder": true, "[]": true, "{}": true, "-": true, "--": true, "...": true, "…": true,
	"n/a": true, "null": true, "none": true, "tbd": true, "todo": true,
}

// blankAI diz se um texto vindo da IA está vazio ou é só um marcador.
func blankAI(s string) bool {
	t := strings.ToLower(strings.TrimSpace(s))
	return t == "" || placeholders[t]
}

// requireCompleteLesson exige o plano de aula inteiro preenchido.
func requireCompleteLesson(v *validation, title string, c Content) {
	v.require(!blankAI(title), "title", "empty")
	requireTexts(v, "objectives", c.Objectives)
	requireRefs(v, "competencies", c.Competencies)
	requireRefs(v, "skills", c.Skills)
	v.require(!blankAI(c.Syllabus), "syllabus", "empty")
	v.require(!blankAI(c.Methodology), "methodology", "empty")
	v.require(!blankAI(c.Homework), "homework", "empty")
	v.require(!blankAI(c.Notes), "notes", "empty")
	v.require(len(c.Resources) > 0, "resources", "required")
	requireTexts(v, "resources", c.Resources)
	v.require(len(c.Assessment) > 0, "assessment", "required")
	requireTexts(v, "assessment", c.Assessment)
	v.require(len(c.Activities) > 0, "activities", "required")
	for n, a := range c.Activities {
		path := indexed("activities", n)
		v.require(!blankAI(a.Title), path+".title", "empty")
		v.require(!blankAI(a.Description), path+".description", "empty")
		v.require(a.DurationMinutes > 0, path+".duration_minutes", "required")
	}
	for n, s := range c.Stages {
		path := indexed("stages", n)
		v.require(!blankAI(s.Description), path+".description", "empty")
		v.require(!blankAI(s.TeacherScript), path+".teacher_script", "empty")
		v.require(!blankAI(s.StudentAction), path+".student_action", "empty")
		v.require(s.DurationMinutes > 0, path+".duration_minutes", "required")
		v.require(len(s.Skills) > 0, path+".skills", "required")
	}
}

// requireCompleteAnnual exige o plano anual inteiro preenchido.
func requireCompleteAnnual(v *validation, title string, c Content) {
	v.require(!blankAI(title), "title", "empty")
	requireTexts(v, "objectives", c.Objectives)
	requireRefs(v, "competencies", c.Competencies)
	v.require(!blankAI(c.Notes), "notes", "empty")
	for n, p := range c.Annual.Periods {
		pp := indexed("annual.periods", n)
		v.require(!blankAI(p.Name), pp+".name", "empty")
		v.require(len(p.Assessment) > 0, pp+".assessment", "required")
		requireTexts(v, pp+".assessment", p.Assessment)
		for m, u := range p.Units {
			up := indexed(pp+".units", m)
			v.require(!blankAI(u.Title), up+".title", "empty")
			v.require(len(u.Contents) > 0, up+".contents", "required")
			requireTexts(v, up+".contents", u.Contents)
			v.require(len(u.Skills) > 0, up+".skills", "required")
			requireRefs(v, up+".skills", u.Skills)
			v.require(u.Lessons > 0, up+".lessons", "required")
			v.require(!blankAI(u.Methodology), up+".methodology", "empty")
		}
	}
}

func requireTexts(v *validation, field string, items []string) {
	for n, s := range items {
		v.require(!blankAI(s), indexed(field, n), "empty")
	}
}

func requireRefs(v *validation, field string, refs []BNCCRef) {
	for n, r := range refs {
		path := indexed(field, n)
		v.require(!blankAI(r.Code), path+".code", "empty")
		v.require(!blankAI(r.Description), path+".description", "empty")
	}
}
