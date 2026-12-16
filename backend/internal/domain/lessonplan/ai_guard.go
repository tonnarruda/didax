package lessonplan

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Proteções sobre o que a IA devolve numa revisão de plano. O modelo devolve
// o plano inteiro, e um modelo que se perde no formato já devolveu seções
// inteiras vazias e texto "[]" no lugar do conteúdo (teste com IA real de
// 2026-12-14: "Criar dinâmica" apagou as etapas; o pedido livre zerou o
// plano). Nada disso pode virar a versão nova do plano do professor.
//
// Na segunda rodada real, o Haiku 5.5 deixou uma seção inteira de fora em
// cerca de 1 de cada 3 respostas, sempre uma só, com o resto certo. Isso é
// esquecimento, não intenção (o pedido diz para devolver o plano completo):
// RestoreEmptied devolve a seção original. Recusa (GuardRevision) fica para o
// que é lixo: texto de enchimento, a maior parte do plano apagada, ou a seção
// alvo de "só esta aba" vazia.

// placeholderTexts são valores que um modelo perdido no esquema escreve no
// lugar do conteúdo. Nenhum é texto de plano de aula.
var placeholderTexts = map[string]bool{
	"[]": true, "[ ]": true, "{}": true, "{ }": true, "null": true, "undefined": true, "\"\"": true,
}

func isPlaceholder(s string) bool { return placeholderTexts[strings.ToLower(strings.TrimSpace(s))] }

// nothingPhrase é o comentário que o modelo escreve num campo que estava vazio
// ("Sem tarefa de casa.", "Nenhum", "Não há tarefa de casa definida no plano
// original."). Só é limpo onde o campo estava vazio antes: uma tarefa de
// verdade pode começar com "Sem usar calculadora...".
var nothingPhrase = regexp.MustCompile(`^(sem|nenhum|nenhuma|não há|nao ha|não se aplica|nao se aplica|n/a|-+|—)(\s.*)?$`)

func isNothingPhrase(s string) bool {
	s = strings.ToLower(strings.TrimSpace(strings.TrimRight(strings.TrimSpace(s), ".")))
	return s != "" && len([]rune(s)) <= 100 && nothingPhrase.MatchString(s)
}

// CleanFiller limpa o enchimento da resposta da IA antes das proteções: texto
// como "[]" ou "\"\"" vira vazio (e some das listas), e a tarefa de casa e as
// observações que estavam vazias em before voltam vazias quando a IA só
// escreveu que não há nada. Depois disso, GuardRevision e RestoreEmptied
// tratam o campo vazio como qualquer seção esquecida.
func CleanFiller(before, after Content) Content {
	out := after.Clone()
	clean := func(s string) string {
		if isPlaceholder(s) {
			return ""
		}
		return s
	}
	list := func(items []string) []string {
		var kept []string
		for _, it := range items {
			if !isPlaceholder(it) {
				kept = append(kept, it)
			}
		}
		return kept
	}
	out.Objectives, out.Resources, out.Assessment = list(out.Objectives), list(out.Resources), list(out.Assessment)
	out.Syllabus, out.Methodology = clean(out.Syllabus), clean(out.Methodology)
	out.Homework, out.Notes = clean(out.Homework), clean(out.Notes)
	for i := range out.Stages {
		s := &out.Stages[i]
		s.Name, s.Description = clean(s.Name), clean(s.Description)
		s.TeacherScript, s.StudentAction = clean(s.TeacherScript), clean(s.StudentAction)
	}
	for i := range out.Activities {
		out.Activities[i].Title, out.Activities[i].Description = clean(out.Activities[i].Title), clean(out.Activities[i].Description)
	}
	if blank(before.Homework) && isNothingPhrase(out.Homework) {
		out.Homework = ""
	}
	if blank(before.Notes) && isNothingPhrase(out.Notes) {
		out.Notes = ""
	}
	return out
}

// GuardRevision recusa a revisão que é lixo ou que não fez a ação: texto de
// enchimento; a seção alvo vazia (a aba pedida ou, com o plano inteiro como
// alvo, a seção que a ação muda, como as etapas em "Criar dinâmica"); ou mais
// da metade das seções preenchidas apagadas. before é o plano antes da IA.
// Uma seção esquecida que não é alvo da ação passa: RestoreEmptied a devolve.
func (t Transformed) GuardRevision(before Content, section Section, action AIAction) error {
	var v validation
	checkPlaceholders(&v, t.Content, section)
	targets := action.TargetSections()
	filled, emptied, mustKeep := 0, []string{}, false
	for _, f := range sectionFields {
		if section != SectionAll && f.section != section {
			continue
		}
		if !f.empty(before) {
			filled++
			if f.empty(t.Content) {
				emptied = append(emptied, f.path)
				mustKeep = mustKeep || section != SectionAll || slices.Contains(targets, f.section)
			}
		}
	}
	if mustKeep || 2*len(emptied) > filled {
		for _, path := range emptied {
			v.add(path, "emptied")
		}
	}
	if section == SectionAll && before.Annual != nil && len(before.Annual.Periods) > 0 &&
		(t.Content.Annual == nil || len(t.Content.Annual.Periods) == 0) {
		v.add("annual.periods", "emptied")
	}
	return v.result("a revisão apagou parte do plano")
}

// RestoreEmptied devolve a after as seções que a IA deixou vazias e que
// tinham conteúdo em before, e diz quais foram. Só vale com o plano inteiro
// como alvo: com uma seção como alvo, MergeSection já mantém o resto.
func RestoreEmptied(before, after Content) (Content, []string) {
	out, orig := after.Clone(), before.Clone()
	var restored []string
	for _, f := range sectionFields {
		if !f.empty(before) && f.empty(after) {
			f.restore(&out, orig)
			restored = append(restored, f.path)
		}
	}
	return out, restored
}

// MergeSection devolve o plano original com só a seção alvo trocada pela da
// IA. Com SectionAll, devolve o que a IA mandou. Assim "só esta aba" não
// depende do modelo respeitar o pedido.
func MergeSection(before, after Content, section Section) Content {
	if section == SectionAll {
		return after
	}
	out := before.Clone()
	src := after.Clone()
	for _, f := range sectionFields {
		if f.section == section {
			f.restore(&out, src)
		}
	}
	return out
}

// sectionField liga uma seção do plano aos campos que ela cobre. Competências
// e habilidades só mudam com o plano inteiro como alvo. restore copia o campo
// de src para dst; src já deve ser uma cópia (Clone).
type sectionField struct {
	section Section
	path    string
	empty   func(Content) bool
	restore func(dst *Content, src Content)
}

var sectionFields = []sectionField{
	{SectionObjectives, "objectives", func(c Content) bool { return blankList(c.Objectives) },
		func(d *Content, s Content) { d.Objectives = s.Objectives }},
	{SectionAll, "competencies", func(c Content) bool { return len(c.Competencies) == 0 },
		func(d *Content, s Content) { d.Competencies = s.Competencies }},
	{SectionAll, "skills", func(c Content) bool { return len(c.Skills) == 0 },
		func(d *Content, s Content) { d.Skills = s.Skills }},
	{SectionSyllabus, "syllabus", func(c Content) bool { return blank(c.Syllabus) },
		func(d *Content, s Content) { d.Syllabus = s.Syllabus }},
	{SectionMethodology, "methodology", func(c Content) bool { return blank(c.Methodology) },
		func(d *Content, s Content) { d.Methodology = s.Methodology }},
	{SectionStages, "stages", func(c Content) bool { return len(c.Stages) == 0 },
		func(d *Content, s Content) { d.Stages = s.Stages }},
	{SectionResources, "resources", func(c Content) bool { return blankList(c.Resources) },
		func(d *Content, s Content) { d.Resources = s.Resources }},
	{SectionAssessment, "assessment", func(c Content) bool { return blankList(c.Assessment) },
		func(d *Content, s Content) { d.Assessment = s.Assessment }},
	{SectionActivities, "activities", func(c Content) bool { return len(c.Activities) == 0 },
		func(d *Content, s Content) { d.Activities = s.Activities }},
	{SectionHomework, "homework", func(c Content) bool { return blank(c.Homework) },
		func(d *Content, s Content) { d.Homework = s.Homework }},
	{SectionNotes, "notes", func(c Content) bool { return blank(c.Notes) },
		func(d *Content, s Content) { d.Notes = s.Notes }},
}

// blank: vazio ou só enchimento ("[]" conta como vazio).
func blank(s string) bool { return strings.TrimSpace(s) == "" || isPlaceholder(s) }

func blankList(items []string) bool {
	for _, it := range items {
		if !blank(it) {
			return false
		}
	}
	return true
}

func checkPlaceholders(v *validation, c Content, section Section) {
	in := func(s Section) bool { return section == SectionAll || section == s }
	text := func(path, s string) {
		if isPlaceholder(s) {
			v.add(path, "placeholder")
		}
	}
	list := func(path string, items []string) {
		for n, it := range items {
			text(indexed(path, n), it)
		}
	}
	if in(SectionObjectives) {
		list("objectives", c.Objectives)
	}
	if in(SectionSyllabus) {
		text("syllabus", c.Syllabus)
	}
	if in(SectionMethodology) {
		text("methodology", c.Methodology)
	}
	if in(SectionStages) {
		for n, s := range c.Stages {
			p := indexed("stages", n)
			text(p+".name", s.Name)
			text(p+".description", s.Description)
			text(p+".teacher_script", s.TeacherScript)
			text(p+".student_action", s.StudentAction)
		}
	}
	if in(SectionResources) {
		list("resources", c.Resources)
	}
	if in(SectionAssessment) {
		list("assessment", c.Assessment)
	}
	if in(SectionActivities) {
		for n, a := range c.Activities {
			text(indexed("activities", n)+".title", a.Title)
			text(indexed("activities", n)+".description", a.Description)
		}
	}
	if in(SectionHomework) {
		text("homework", c.Homework)
	}
	if in(SectionNotes) {
		text("notes", c.Notes)
	}
	if section == SectionAll && c.Annual != nil {
		for n, p := range c.Annual.Periods {
			pp := indexed("annual.periods", n)
			text(pp+".name", p.Name)
			list(pp+".assessment", p.Assessment)
			for m, u := range p.Units {
				up := indexed(pp+".units", m)
				text(up+".title", u.Title)
				text(up+".methodology", u.Methodology)
				list(up+".contents", u.Contents)
			}
		}
	}
}

// IsAdaptation diz se a ação é uma das adaptações (TEA, TDAH, baixa
// alfabetização).
func (a AIAction) IsAdaptation() bool {
	return a == ActionAdaptASD || a == ActionAdaptADHD || a == ActionAdaptLowLiteracy
}

// KeepTeacherFields protege os campos do professor que o modelo usa como
// rascunho da revisão (rodada real de 2026-12-14: "Mantido o mesmo nível de
// exigência..." nas observações, "x", e "Vazio no plano atual; mantido sem
// alteração." na tarefa de casa). As observações só mudam numa adaptação, onde
// trazem orientação para a turma; a tarefa de casa vazia só é preenchida por
// "Gerar tarefa de casa".
func KeepTeacherFields(before, after Content, action AIAction) Content {
	if !action.IsAdaptation() {
		after.Notes = before.Notes
	}
	if blank(before.Homework) && action != ActionGenerateHomework {
		after.Homework = before.Homework
	}
	return after
}

// DurationSummary é o resumo de encurtar ou ampliar, escrito a partir da
// carga horária gravada e das etapas: o modelo errava a conta no próprio
// resumo ("de 50 para 30" com etapas somando 21).
func DurationSummary(action AIAction, from, to int, stages []Stage) string {
	verb := "Reduzi"
	if action == ActionLengthen {
		verb = "Ampliei"
	}
	parts := make([]string, 0, len(stages))
	for _, s := range stages {
		parts = append(parts, fmt.Sprintf("%s (%d min)", strings.TrimSpace(s.Name), s.DurationMinutes))
	}
	out := fmt.Sprintf("%s a aula de %d para %d minutos", verb, from, to)
	if len(parts) > 0 {
		out += ": " + strings.Join(parts, ", ")
	}
	return out + "."
}

// TargetSections são as seções que a ação muda quando o alvo é o plano
// inteiro. Seção alvo que volta vazia não é restaurada: a ação não teria sido
// feita. Reescrever, simplificar, aumentar a exigência e adaptar mudam o plano
// todo, e o núcleo dele é o roteiro: etapas restauradas dariam uma "versão
// adaptada" com o roteiro original (rodada real de 2026-12-14).
func (a AIAction) TargetSections() []Section {
	switch a {
	case ActionInsertDynamic, ActionInsertPracticalActivity, ActionInsertGroupActivity,
		ActionShorten, ActionLengthen,
		ActionRewrite, ActionSimplify, ActionHarden,
		ActionAdaptASD, ActionAdaptADHD, ActionAdaptLowLiteracy:
		return []Section{SectionStages}
	case ActionGenerateExercises:
		return []Section{SectionActivities}
	case ActionGenerateRubric:
		return []Section{SectionAssessment}
	case ActionGenerateMaterialsList:
		return []Section{SectionResources}
	case ActionGenerateHomework:
		return []Section{SectionHomework}
	}
	return nil
}

// OutputSection é a seção que a ação altera quando o professor pede "Todo o
// plano": as ações que só acrescentam mexem numa parte e a IA devolve só ela,
// em vez de reescrever o plano inteiro (QA IA-PROFESSOR A-16: a rubrica
// truncava em 8.192 tokens porque a IA reescrevia ~7.500 tokens de plano para
// acrescentar a avaliação). As que reescrevem o plano devolvem SectionAll.
func (a AIAction) OutputSection() Section {
	switch a {
	case ActionGenerateRubric:
		return SectionAssessment
	case ActionGenerateHomework:
		return SectionHomework
	case ActionGenerateMaterialsList:
		return SectionResources
	case ActionGenerateExercises:
		return SectionActivities
	case ActionInsertDynamic, ActionInsertPracticalActivity, ActionInsertGroupActivity:
		return SectionStages
	}
	return SectionAll
}

// ResizesDuration diz se a ação muda a carga horária da aula: encurtar e
// ampliar. As demais redistribuem o tempo dentro da carga atual.
func (a AIAction) ResizesDuration() bool { return a == ActionShorten || a == ActionLengthen }

// StagesTotal soma a duração das etapas.
func StagesTotal(stages []Stage) int {
	sum := 0
	for _, s := range stages {
		if s.DurationMinutes > 0 {
			sum += s.DurationMinutes
		}
	}
	return sum
}

// RevisedDuration é a carga horária depois da revisão de uma aula. Encurtar e
// ampliar adotam a soma das etapas que a IA devolveu, desde que ela vá na
// direção pedida em relação à carga atual e ao tempo das etapas antes da
// revisão (um plano pode ter etapas que somam menos que a carga). As outras
// ações mantêm a carga atual. ok falso: a IA não encurtou (ou não ampliou) a
// aula, e a revisão deve ser recusada.
func RevisedDuration(action AIAction, current int, before, after []Stage) (minutes int, ok bool) {
	if !action.ResizesDuration() || current <= 0 {
		return current, true
	}
	total, prev := StagesTotal(after), StagesTotal(before)
	if prev <= 0 {
		prev = current
	}
	switch {
	case total <= 0 || total > maxDurationMinute:
		return current, false
	case action == ActionShorten && (total >= current || total >= prev):
		return current, false
	case action == ActionLengthen && (total <= current || total <= prev):
		return current, false
	}
	return total, true
}

// DurationNotChanged é o erro da revisão que não encurtou ou não ampliou.
func DurationNotChanged(action AIAction, current int) error {
	verb := "encurtou"
	if action == ActionLengthen {
		verb = "ampliou"
	}
	return AIInvalidOutput(fmt.Sprintf("a IA não %s a aula de %d minutos", verb, current), nil)
}
