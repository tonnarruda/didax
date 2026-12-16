package lessonplan

import "strings"

// RewriteChangedEnough diz se "Reescrever" reescreveu de fato: ao menos metade
// dos textos preenchidos do plano mudou. A IA devolvia 30 de 36 campos
// idênticos e dizia "Reescrevi o conteúdo do plano inteiro com nova redação"
// (QA IA-PROFESSOR A-15).
func RewriteChangedEnough(before, after Content) bool {
	b, a := rewriteTexts(before), rewriteTexts(after)
	total, changed := 0, 0
	for k, old := range b {
		if strings.TrimSpace(old) == "" {
			continue
		}
		total++
		if normalizeText(old) != normalizeText(a[k]) {
			changed++
		}
	}
	return total == 0 || changed*2 >= total
}

// rewriteTexts são os textos que "Reescrever" precisa redigir de novo, por
// posição. Nomes de etapa e títulos ficam de fora: podem continuar iguais.
func rewriteTexts(c Content) map[string]string {
	out := map[string]string{
		"syllabus": c.Syllabus, "methodology": c.Methodology, "homework": c.Homework, "notes": c.Notes,
	}
	for i, o := range c.Objectives {
		out[indexed("objectives", i)] = o
	}
	for i, s := range c.Stages {
		p := indexed("stages", i)
		out[p+".description"] = s.Description
		out[p+".teacher_script"] = s.TeacherScript
		out[p+".student_action"] = s.StudentAction
	}
	for i, a := range c.Activities {
		out[indexed("activities", i)+".description"] = a.Description
	}
	return out
}

func normalizeText(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(s)), " ")
}
