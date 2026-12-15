package domain

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/tonnarruda/didax/backend/shared/errs"
)

// AIAction é uma ação de IA sobre um plano (FR-71, valores da main).
type AIAction string

// Ações de reescrita.
const (
	AIRewrite          AIAction = "rewrite"
	AISimplify         AIAction = "simplify"
	AIHarden           AIAction = "harden"
	AIAdaptADHD        AIAction = "adapt_adhd"
	AIAdaptASD         AIAction = "adapt_asd"
	AIAdaptLowLiteracy AIAction = "adapt_low_literacy"
	AIShorten          AIAction = "shorten"
	AILengthen         AIAction = "lengthen"
)

// Ações de inserção.
const (
	AIInsertDynamic           AIAction = "insert_dynamic"
	AIInsertPracticalActivity AIAction = "insert_practical_activity"
	AIInsertGroupActivity     AIAction = "insert_group_activity"
	AIGenerateExercises       AIAction = "generate_exercises"
	AIGenerateRubric          AIAction = "generate_rubric"
	AIGenerateMaterialsList   AIAction = "generate_materials_list"
	AIGenerateHomework        AIAction = "generate_homework"
)

var rewriteActions = []AIAction{AIRewrite, AISimplify, AIHarden, AIAdaptADHD, AIAdaptASD, AIAdaptLowLiteracy, AIShorten, AILengthen}
var insertActions = []AIAction{AIInsertDynamic, AIInsertPracticalActivity, AIInsertGroupActivity, AIGenerateExercises, AIGenerateRubric, AIGenerateMaterialsList, AIGenerateHomework}

// Valid diz se a é uma das 15 ações da main (sem os encaminhamentos para slides e avaliações).
func (a AIAction) Valid() bool {
	return slices.Contains(rewriteActions, a) || slices.Contains(insertActions, a)
}

// AllowedForAnnual: no plano anual só as de reescrita e adaptação (FR-72).
func (a AIAction) AllowedForAnnual() bool { return slices.Contains(rewriteActions, a) }

// IsAdaptation diz se a ação é uma das adaptações (TEA, TDAH, baixa alfabetização).
func (a AIAction) IsAdaptation() bool {
	return a == AIAdaptASD || a == AIAdaptADHD || a == AIAdaptLowLiteracy
}

// ResizesDuration: encurtar e ampliar mudam a carga horária; as outras redistribuem.
func (a AIAction) ResizesDuration() bool { return a == AIShorten || a == AILengthen }

// AdaptationLabel é o sufixo do título da adaptação (FR-73, rótulos da main).
func AdaptationLabel(a AIAction) string {
	switch a {
	case AIAdaptASD:
		return "TEA"
	case AIAdaptADHD:
		return "TDAH"
	case AIAdaptLowLiteracy:
		return "baixa alfabetização"
	}
	return string(a)
}

// Section é a parte do plano que a ação muda (FR-71).
type Section string

// Seções.
const (
	SectionAll         Section = "all"
	SectionObjectives  Section = "objectives"
	SectionSyllabus    Section = "syllabus"
	SectionMethodology Section = "methodology"
	SectionStages      Section = "stages"
	SectionResources   Section = "resources"
	SectionAssessment  Section = "assessment"
	SectionActivities  Section = "activities"
	SectionHomework    Section = "homework"
	SectionNotes       Section = "notes"
)

// Valid diz se s é uma seção conhecida.
func (s Section) Valid() bool {
	switch s {
	case SectionAll, SectionObjectives, SectionSyllabus, SectionMethodology, SectionStages, SectionResources,
		SectionAssessment, SectionActivities, SectionHomework, SectionNotes:
		return true
	}
	return false
}

// TargetSections são as seções que a ação muda com o plano inteiro como alvo
// (main): seção alvo que volta vazia não é restaurada, porque a ação não teria
// sido feita. As de reescrita mudam o roteiro (etapas).
func (a AIAction) TargetSections() []Section {
	switch a {
	case AIGenerateExercises:
		return []Section{SectionActivities}
	case AIGenerateRubric:
		return []Section{SectionAssessment}
	case AIGenerateMaterialsList:
		return []Section{SectionResources}
	case AIGenerateHomework:
		return []Section{SectionHomework}
	}
	if a.Valid() {
		return []Section{SectionStages}
	}
	return nil
}

// MaxTransformAttempts: a revisão recusada pelas guardas é pedida de novo, até 3
// vezes (main: o Haiku errou ~1 em 3 respostas; com três tentativas, ~1 em 30
// chega ao professor). O crédito é cobrado uma vez só (BR-52).
const MaxTransformAttempts = 3

// TransformRequest é o pedido de uma ação de IA (FR-71..FR-73).
type TransformRequest struct {
	Action          AIAction
	Section         Section
	Instruction     string
	Kind            Kind
	DurationMinutes int
	Content         Content
	Annual          *Annual
}

// NewTransformRequest valida a ação e a seção para o plano (FR-71, FR-72):
// seção padrão "all"; no anual, só reescrita e seção forçada a "all"; instrução até 2.000.
func NewTransformRequest(p Plan, action AIAction, section Section, instruction string) (TransformRequest, error) {
	instruction = strings.TrimSpace(instruction)
	if section == "" {
		section = SectionAll
	}
	var f errs.Fields
	f.Check(action.Valid(), "action", errs.ReasonNotAllowed)
	f.Check(section.Valid(), "section", errs.ReasonNotAllowed)
	f.Check(runes(instruction) <= MaxListItemLen, "instruction", errs.ReasonTooLong)
	if p.Kind == KindAnnual {
		f.Check(!action.Valid() || action.AllowedForAnnual(), "action", "not_for_annual")
		section = SectionAll
	}
	if err := f.Err(); err != nil {
		return TransformRequest{}, err
	}
	return TransformRequest{
		Action: action, Section: section, Instruction: instruction, Kind: p.Kind, DurationMinutes: p.DurationMinutes,
		Content: cloneContent(p.Content), Annual: cloneAnnual(p.Annual),
	}, nil
}

// CheckAdaptable: só um plano de aula original vira adaptação (main); a ação
// precisa ser uma das três adaptações (FR-73).
func CheckAdaptable(p Plan, action AIAction) error {
	var f errs.Fields
	f.Check(action.IsAdaptation(), "action", errs.ReasonNotAllowed)
	f.Check(p.Kind == KindLesson && p.Origin != OriginAdaptation, "plan", "not_adaptable")
	return f.Err()
}

// Transformed é a resposta da IA a uma ação: o plano inteiro alterado e um resumo.
type Transformed struct {
	Content Content
	Annual  *Annual
	Summary string
}

// Revision é a resposta já conferida pelas guardas, pronta para gravar.
type Revision struct {
	Content         Content
	Annual          *Annual
	DurationMinutes int
	Summary         string
	BnccRemoved     []string
}

// CheckRevision aplica as guardas da main a uma resposta (BR-53), na ordem:
// limpar enchimento; recusar lixo e seção alvo apagada; devolver as seções
// esquecidas (plano inteiro como alvo); mesclar só a seção pedida; manter os
// campos do professor; limpar a BNCC (recusar se o plano perde todas as
// habilidades que tinha); conferir que encurtar/ampliar mudou a carga;
// ajustar as etapas; validar. Recusa → InvalidOutput (502), e o caso de uso
// tenta de novo até MaxTransformAttempts.
func CheckRevision(req TransformRequest, out Transformed, cand Candidates) (Revision, error) {
	out.Content = CleanFiller(req.Content, out.Content)
	if err := guardRevision(req, out); err != nil {
		return Revision{}, InvalidOutput(err)
	}
	if req.Section == SectionAll {
		out.Content, _ = RestoreEmptied(req.Content, out.Content)
		if req.Annual != nil && (out.Annual == nil || len(out.Annual.Periods) == 0) {
			out.Annual = cloneAnnual(req.Annual)
		}
	}
	out.Content = MergeSection(req.Content, out.Content, req.Section)
	out.Content = KeepTeacherFields(req.Content, out.Content, req.Action)
	if req.Kind == KindAnnual {
		if out.Annual == nil {
			out.Annual = cloneAnnual(req.Annual)
		}
		if req.Annual != nil && out.Annual != nil {
			KeepAnnualStructure(out.Annual, req.Annual)
		}
	} else {
		out.Annual = nil
	}
	removed := CleanBNCC(&out.Content, out.Annual, cand)
	if len(skillCodes(req.Content, req.Annual)) > 0 && len(skillCodes(out.Content, out.Annual)) == 0 {
		return Revision{}, InvalidOutput(errs.NewInvalid("content.skills", "required_by_bncc"))
	}
	rev := Revision{Content: out.Content, Annual: out.Annual, DurationMinutes: req.DurationMinutes, Summary: strings.TrimSpace(out.Summary), BnccRemoved: removed}
	if req.Kind == KindLesson {
		d, ok := RevisedDuration(req.Action, req.DurationMinutes, req.Content.Stages, out.Content.Stages)
		if !ok {
			return Revision{}, InvalidOutput(errs.NewInvalid("content.stages", "duration_not_changed"))
		}
		if d != req.DurationMinutes {
			rev.Summary = DurationSummary(req.Action, req.DurationMinutes, d, out.Content.Stages)
		}
		rev.DurationMinutes = d
		FitStageDurations(rev.Content.Stages, d)
	}
	var f errs.Fields
	requireFilledStages(&f, rev.Content.Stages)
	rev.Content.check(&f)
	if rev.Annual != nil {
		rev.Annual.check(&f)
	}
	if err := f.Err(); err != nil {
		return Revision{}, InvalidOutput(err)
	}
	return rev, nil
}

// KeepAnnualStructure devolve ao anual revisado a estrutura do original (main:
// keepAnnualStructure): divisão, alcance, aulas por semana e nomes dos períodos
// são do professor; período a mais sai; período que a IA esqueceu volta como estava.
func KeepAnnualStructure(out, orig *Annual) {
	out.PeriodKind, out.PeriodNumber, out.LessonsPerWeek = orig.PeriodKind, orig.PeriodNumber, orig.LessonsPerWeek
	if len(out.Periods) > len(orig.Periods) {
		out.Periods = out.Periods[:len(orig.Periods)]
	}
	for i := range out.Periods {
		out.Periods[i].Name = orig.Periods[i].Name
	}
	for i := len(out.Periods); i < len(orig.Periods); i++ {
		out.Periods = append(out.Periods, cloneAnnual(orig).Periods[i])
	}
}

// --- guardas (main: lessonplan/ai_guard.go) -------------------------------------------

var placeholderTexts = map[string]bool{"[]": true, "[ ]": true, "{}": true, "{ }": true, "null": true, "undefined": true, `""`: true}

func isPlaceholder(s string) bool { return placeholderTexts[strings.ToLower(strings.TrimSpace(s))] }

// nothingPhrase é o comentário que o modelo escreve num campo que estava vazio ("Sem tarefa de casa.").
var nothingPhrase = regexp.MustCompile(`^(sem|nenhum|nenhuma|não há|nao ha|não se aplica|nao se aplica|n/a|-+|—)(\s.*)?$`)

func isNothingPhrase(s string) bool {
	s = strings.ToLower(strings.TrimSpace(strings.TrimRight(strings.TrimSpace(s), ".")))
	return s != "" && runes(s) <= 100 && nothingPhrase.MatchString(s)
}

func blank(s string) bool { return strings.TrimSpace(s) == "" || isPlaceholder(s) }

func blankList(items []string) bool {
	for _, it := range items {
		if !blank(it) {
			return false
		}
	}
	return true
}

// CleanFiller limpa o enchimento ("[]" vira vazio e some das listas) e, onde o
// campo estava vazio, a frase "não há nada" da tarefa de casa e das observações.
func CleanFiller(before, after Content) Content {
	out := cloneContent(after)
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
	out.Syllabus, out.Methodology, out.Homework, out.Notes = clean(out.Syllabus), clean(out.Methodology), clean(out.Homework), clean(out.Notes)
	for i := range out.Stages {
		s := &out.Stages[i]
		s.Name, s.Description, s.TeacherScript, s.StudentAction = clean(s.Name), clean(s.Description), clean(s.TeacherScript), clean(s.StudentAction)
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

type sectionField struct {
	section Section
	path    string
	empty   func(Content) bool
	restore func(dst *Content, src Content)
}

// sectionFields liga as seções aos campos; competências e habilidades só mudam com o plano inteiro.
var sectionFields = []sectionField{
	{SectionObjectives, "objectives", func(c Content) bool { return blankList(c.Objectives) }, func(d *Content, s Content) { d.Objectives = s.Objectives }},
	{SectionAll, "competencies", func(c Content) bool { return len(c.Competencies) == 0 }, func(d *Content, s Content) { d.Competencies = s.Competencies }},
	{SectionAll, "skills", func(c Content) bool { return len(c.Skills) == 0 }, func(d *Content, s Content) { d.Skills = s.Skills }},
	{SectionSyllabus, "syllabus", func(c Content) bool { return blank(c.Syllabus) }, func(d *Content, s Content) { d.Syllabus = s.Syllabus }},
	{SectionMethodology, "methodology", func(c Content) bool { return blank(c.Methodology) }, func(d *Content, s Content) { d.Methodology = s.Methodology }},
	{SectionStages, "stages", func(c Content) bool { return len(c.Stages) == 0 }, func(d *Content, s Content) { d.Stages = s.Stages }},
	{SectionResources, "resources", func(c Content) bool { return blankList(c.Resources) }, func(d *Content, s Content) { d.Resources = s.Resources }},
	{SectionAssessment, "assessment", func(c Content) bool { return blankList(c.Assessment) }, func(d *Content, s Content) { d.Assessment = s.Assessment }},
	{SectionActivities, "activities", func(c Content) bool { return len(c.Activities) == 0 }, func(d *Content, s Content) { d.Activities = s.Activities }},
	{SectionHomework, "homework", func(c Content) bool { return blank(c.Homework) }, func(d *Content, s Content) { d.Homework = s.Homework }},
	{SectionNotes, "notes", func(c Content) bool { return blank(c.Notes) }, func(d *Content, s Content) { d.Notes = s.Notes }},
}

// guardRevision recusa a seção alvo apagada, mais da metade das seções
// preenchidas apagadas, ou o anual sem períodos.
func guardRevision(req TransformRequest, out Transformed) error {
	// Enchimento ("[]", "null") já virou vazio no CleanFiller, que roda antes: aqui
	// ele conta como seção apagada. (A main ainda procurava enchimento depois da
	// limpeza, sem nunca achar; essa conferência morta não foi portada.)
	var f errs.Fields
	targets := req.Action.TargetSections()
	filled, emptied, mustKeep := 0, []string{}, false
	for _, sf := range sectionFields {
		if req.Section != SectionAll && sf.section != req.Section {
			continue
		}
		if !sf.empty(req.Content) {
			filled++
			if sf.empty(out.Content) {
				emptied = append(emptied, sf.path)
				mustKeep = mustKeep || req.Section != SectionAll || slices.Contains(targets, sf.section)
			}
		}
	}
	if mustKeep || 2*len(emptied) > filled {
		for _, p := range emptied {
			f.Add(p, "emptied")
		}
	}
	if req.Section == SectionAll && req.Annual != nil && len(req.Annual.Periods) > 0 && (out.Annual == nil || len(out.Annual.Periods) == 0) {
		// Esquecer o anual inteiro é lixo, não esquecimento de uma seção.
		f.Add("annual.periods", "emptied")
	}
	return f.Err()
}

// RestoreEmptied devolve as seções que a IA esqueceu (vazias e preenchidas antes).
func RestoreEmptied(before, after Content) (Content, []string) {
	out, orig := cloneContent(after), cloneContent(before)
	var restored []string
	for _, sf := range sectionFields {
		if !sf.empty(before) && sf.empty(after) {
			sf.restore(&out, orig)
			restored = append(restored, sf.path)
		}
	}
	return out, restored
}

// MergeSection devolve o plano original com só a seção alvo trocada: "só esta
// aba" não depende do modelo respeitar o pedido. Com "all", vale a resposta.
func MergeSection(before, after Content, section Section) Content {
	if section == SectionAll {
		return after
	}
	out, src := cloneContent(before), cloneContent(after)
	for _, sf := range sectionFields {
		if sf.section == section {
			sf.restore(&out, src)
		}
	}
	return out
}

// KeepTeacherFields: as observações só mudam numa adaptação; a tarefa de casa
// vazia só é preenchida por "gerar tarefa de casa" (main).
func KeepTeacherFields(before, after Content, action AIAction) Content {
	if !action.IsAdaptation() {
		after.Notes = before.Notes
	}
	if blank(before.Homework) && action != AIGenerateHomework {
		after.Homework = before.Homework
	}
	return after
}

// StagesTotal soma a duração positiva das etapas.
func StagesTotal(stages []Stage) int {
	sum := 0
	for _, s := range stages {
		if s.DurationMinutes > 0 {
			sum += s.DurationMinutes
		}
	}
	return sum
}

// RevisedDuration é a carga depois da revisão (main): encurtar e ampliar
// adotam a soma das etapas devolvidas, se ela foi na direção pedida em relação
// à carga atual e às etapas de antes; as outras ações mantêm a carga. ok falso:
// a IA não encurtou (ou não ampliou), e a revisão é recusada.
func RevisedDuration(action AIAction, current int, before, after []Stage) (minutes int, ok bool) {
	if !action.ResizesDuration() || current <= 0 {
		return current, true
	}
	total, prev := StagesTotal(after), StagesTotal(before)
	if prev <= 0 {
		prev = current
	}
	switch {
	case total <= 0 || total > MaxDurationMinutes:
		return current, false
	case action == AIShorten && (total >= current || total >= prev):
		return current, false
	case action == AILengthen && (total <= current || total <= prev):
		return current, false
	}
	return total, true
}

// DurationSummary é o resumo de encurtar ou ampliar escrito pelo servidor (o
// modelo errava a conta no próprio resumo, main).
func DurationSummary(action AIAction, from, to int, stages []Stage) string {
	verb := "Reduzi"
	if action == AILengthen {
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

// --- esclarecimento (FR-66) --------------------------------------------------------------

// Limites do esclarecimento (main).
const (
	MaxClarifyQuestions = 3
	MaxClarifyOptions   = 5
)

// ClarifyQuestion é uma pergunta de múltipla escolha.
type ClarifyQuestion struct {
	Question string
	Options  []string
}

// CleanQuestions apara, descarta pergunta sem texto ou com menos de 2 opções
// (sem repetir opção, sem diferenciar caixa), corta em 5 opções e 3 perguntas
// (main: o professor não deve receber um questionário).
func CleanQuestions(in []ClarifyQuestion) []ClarifyQuestion {
	out := []ClarifyQuestion{}
	for _, q := range in {
		text := strings.TrimSpace(q.Question)
		var opts []string
		seen := map[string]bool{}
		for _, op := range q.Options {
			op = strings.TrimSpace(op)
			if op == "" || seen[strings.ToLower(op)] {
				continue
			}
			seen[strings.ToLower(op)] = true
			opts = append(opts, op)
		}
		if text == "" || len(opts) < 2 {
			continue
		}
		if len(opts) > MaxClarifyOptions {
			opts = opts[:MaxClarifyOptions]
		}
		out = append(out, ClarifyQuestion{Question: text, Options: opts})
		if len(out) == MaxClarifyQuestions {
			break
		}
	}
	return out
}

// SkipsClarify: o anual não passa pelo esclarecimento (main): devolve lista
// vazia, sem chamar a IA e sem cobrar.
func SkipsClarify(b Briefing) bool { return b.IsAnnual() }

// --- cópias -----------------------------------------------------------------------------

func cloneStrings(s []string) []string {
	if s == nil {
		return nil
	}
	return append([]string(nil), s...)
}

func cloneRefs(r []BNCCRef) []BNCCRef {
	if r == nil {
		return nil
	}
	return append([]BNCCRef(nil), r...)
}

func cloneContent(c Content) Content {
	out := c
	out.Objectives, out.Resources, out.Assessment = cloneStrings(c.Objectives), cloneStrings(c.Resources), cloneStrings(c.Assessment)
	out.Competencies, out.Skills = cloneRefs(c.Competencies), cloneRefs(c.Skills)
	if c.Stages != nil {
		out.Stages = make([]Stage, len(c.Stages))
		for i, s := range c.Stages {
			s.Skills = cloneStrings(s.Skills)
			out.Stages[i] = s
		}
	}
	if c.Activities != nil {
		out.Activities = append([]Activity(nil), c.Activities...)
	}
	return out
}

func cloneAnnual(a *Annual) *Annual {
	if a == nil {
		return nil
	}
	out := *a
	if a.Periods != nil {
		out.Periods = make([]AnnualPeriod, len(a.Periods))
		for i, p := range a.Periods {
			cp := AnnualPeriod{Name: p.Name, Assessment: cloneStrings(p.Assessment)}
			if p.Units != nil {
				cp.Units = make([]AnnualUnit, len(p.Units))
				for j, u := range p.Units {
					cp.Units[j] = AnnualUnit{Title: u.Title, Contents: cloneStrings(u.Contents), Skills: cloneRefs(u.Skills), Lessons: u.Lessons, Methodology: u.Methodology}
				}
			}
			out.Periods[i] = cp
		}
	}
	return &out
}
