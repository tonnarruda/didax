package lessonplan

import (
	"sort"
	"strings"
	"unicode"
)

// Limites de tamanho. Existem para impedir que um cliente (ou a IA) grave um
// documento que estoure o teto de 16 MB do BSON.
const (
	maxTitleLen       = 300
	maxTextLen        = 20000
	maxListItems      = 200
	maxListItemLen    = 2000
	maxStages         = 50
	maxActivities     = 100
	maxBNCCRefs       = 50
	maxBNCCCodeLen    = 40
	maxClassIDs       = 50
	maxDurationMinute = 60 * 24 // uma aula não passa de um dia
)

// Info são as informações gerais do plano — FR-05.
type Info struct {
	Title           string
	Subject         string
	Grade           string
	ClassIDs        []string
	DurationMinutes int
}

// BNCCRef é uma competência ou habilidade da BNCC — FR-07, FR-08.
//
// O código não é validado contra um catálogo BNCC: esse catálogo ainda não
// existe no produto (spec.md §9). BR-03 valida presença, não veracidade.
type BNCCRef struct {
	Code        string
	Description string
}

// Stage é uma etapa do desenvolvimento da aula — FR-10.
type Stage struct {
	Name            string
	DurationMinutes int
	Description     string
	// P2.2: o roteiro da etapa. TeacherScript é o que o professor diz ou
	// pergunta; StudentAction, o que os alunos fazem; Skills, os códigos BNCC
	// trabalhados nesta etapa.
	TeacherScript string
	StudentAction string
	Skills        []string
}

// Activity é uma atividade do plano — FR-11.
type Activity struct {
	Title           string
	Description     string
	DurationMinutes int
}

// Content é o corpo pedagógico do plano — FR-06 a FR-12.
type Content struct {
	Objectives   []string
	Competencies []BNCCRef
	Skills       []BNCCRef
	Syllabus     string
	Methodology  string
	Stages       []Stage
	Resources    []string
	Assessment   []string
	Activities   []Activity
	Homework     string
	Notes        string

	// Annual é a divisão do ano do plano anual (FR-39); nil no plano de aula.
	Annual *Annual
}

// ---------------------------------------------------------------- validação --

// Validate verifica as informações gerais. Só o título é obrigatório (FR-01);
// os demais campos podem ser preenchidos depois, no editor.
func (i Info) Validate() error {
	var v validation
	title := strings.TrimSpace(i.Title)
	v.require(title != "", "info.title", "required")
	v.require(len([]rune(title)) <= maxTitleLen, "info.title", "too_long")
	v.require(len([]rune(i.Subject)) <= maxTitleLen, "info.subject", "too_long")
	v.require(len([]rune(i.Grade)) <= maxTitleLen, "info.grade", "too_long")
	v.require(len(i.ClassIDs) <= maxClassIDs, "info.class_ids", "too_many")
	v.require(i.DurationMinutes >= 0, "info.duration_minutes", "negative")
	v.require(i.DurationMinutes <= maxDurationMinute, "info.duration_minutes", "too_large")
	for n, id := range i.ClassIDs {
		if strings.TrimSpace(id) == "" {
			v.add(indexed("info.class_ids", n), "blank")
		}
	}
	return v.result("informações gerais inválidas")
}

// Validate verifica o corpo do plano. Todo campo é opcional — um plano criado
// manualmente começa vazio (FR-01) —, mas nenhum pode ser malformado.
func (c Content) Validate() error {
	var v validation

	c.validateStringList(&v, "content.objectives", c.Objectives)
	c.validateStringList(&v, "content.resources", c.Resources)
	c.validateStringList(&v, "content.assessment", c.Assessment)

	c.validateBNCC(&v, "content.competencies", c.Competencies)
	c.validateBNCC(&v, "content.skills", c.Skills)

	v.require(len([]rune(c.Syllabus)) <= maxTextLen, "content.syllabus", "too_long")
	v.require(len([]rune(c.Methodology)) <= maxTextLen, "content.methodology", "too_long")
	v.require(len([]rune(c.Homework)) <= maxTextLen, "content.homework", "too_long")
	v.require(len([]rune(c.Notes)) <= maxTextLen, "content.notes", "too_long")

	v.require(len(c.Stages) <= maxStages, "content.stages", "too_many")
	for n, s := range c.Stages {
		path := indexed("content.stages", n)
		v.require(strings.TrimSpace(s.Name) != "", path+".name", "required")
		v.require(len([]rune(s.Name)) <= maxTitleLen, path+".name", "too_long")
		v.require(len([]rune(s.Description)) <= maxTextLen, path+".description", "too_long")
		v.require(s.DurationMinutes >= 0, path+".duration_minutes", "negative")
		v.require(s.DurationMinutes <= maxDurationMinute, path+".duration_minutes", "too_large")
		v.require(len([]rune(s.TeacherScript)) <= maxTextLen, path+".teacher_script", "too_long")
		v.require(len([]rune(s.StudentAction)) <= maxTextLen, path+".student_action", "too_long")
		v.require(len(s.Skills) <= maxBNCCRefs, path+".skills", "too_many")
		for k, code := range s.Skills {
			v.require(len([]rune(code)) <= maxBNCCCodeLen, indexed(path+".skills", k), "too_long")
		}
	}

	v.require(len(c.Activities) <= maxActivities, "content.activities", "too_many")
	for n, a := range c.Activities {
		path := indexed("content.activities", n)
		v.require(strings.TrimSpace(a.Title) != "", path+".title", "required")
		v.require(len([]rune(a.Title)) <= maxTitleLen, path+".title", "too_long")
		v.require(len([]rune(a.Description)) <= maxTextLen, path+".description", "too_long")
		v.require(a.DurationMinutes >= 0, path+".duration_minutes", "negative")
		v.require(a.DurationMinutes <= maxDurationMinute, path+".duration_minutes", "too_large")
	}

	if c.Annual != nil {
		c.Annual.Validate(&v)
	}

	return v.result("conteúdo do plano inválido")
}

func (Content) validateStringList(v *validation, path string, items []string) {
	v.require(len(items) <= maxListItems, path, "too_many")
	for n, it := range items {
		p := indexed(path, n)
		v.require(strings.TrimSpace(it) != "", p, "blank")
		v.require(len([]rune(it)) <= maxListItemLen, p, "too_long")
	}
}

func (Content) validateBNCC(v *validation, path string, refs []BNCCRef) {
	v.require(len(refs) <= maxBNCCRefs, path, "too_many")
	for n, r := range refs {
		p := indexed(path, n)
		v.require(strings.TrimSpace(r.Code) != "", p+".code", "required")
		v.require(len([]rune(r.Code)) <= maxBNCCCodeLen, p+".code", "too_long")
		v.require(len([]rune(r.Description)) <= maxListItemLen, p+".description", "too_long")
	}
}

func indexed(path string, n int) string {
	return path + "[" + itoa(n) + "]"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// -------------------------------------------------------------------- cópia --

// Clone devolve uma cópia profunda. Os snapshots de versão precisam ser
// independentes do plano atual (BR-09): sem isso, mutar uma etapa do plano
// mutaria o histórico, porque as slices compartilhariam o mesmo array.
func (i Info) Clone() Info {
	out := i
	out.ClassIDs = cloneStrings(i.ClassIDs)
	return out
}

// Clone devolve uma cópia profunda do conteúdo.
func (c Content) Clone() Content {
	return Content{
		Objectives:   cloneStrings(c.Objectives),
		Competencies: cloneRefs(c.Competencies),
		Skills:       cloneRefs(c.Skills),
		Syllabus:     c.Syllabus,
		Methodology:  c.Methodology,
		Stages:       cloneStages(c.Stages),
		Resources:    cloneStrings(c.Resources),
		Assessment:   cloneStrings(c.Assessment),
		Activities:   cloneActivities(c.Activities),
		Homework:     c.Homework,
		Notes:        c.Notes,
		Annual:       c.Annual.Clone(),
	}
}

func cloneStrings(in []string) []string {
	if in == nil {
		return nil
	}
	out := make([]string, len(in))
	copy(out, in)
	return out
}

func cloneRefs(in []BNCCRef) []BNCCRef {
	if in == nil {
		return nil
	}
	out := make([]BNCCRef, len(in))
	copy(out, in)
	return out
}

func cloneStages(in []Stage) []Stage {
	if in == nil {
		return nil
	}
	out := make([]Stage, len(in))
	copy(out, in)
	for i := range out {
		out[i].Skills = cloneStrings(in[i].Skills)
	}
	return out
}

func cloneActivities(in []Activity) []Activity {
	if in == nil {
		return nil
	}
	out := make([]Activity, len(in))
	copy(out, in)
	return out
}

// ------------------------------------------------------------------- busca ---

// SearchTerms materializa os termos indexáveis do plano — FR-20.
//
// Cobre prosa (título, tema, objetivos, conteúdo programático) e código BNCC no
// mesmo campo, porque a busca precisa casar os dois. Códigos entram em
// maiúsculas e sem tokenização, para casar exatamente.
func SearchTerms(info Info, content Content, theme string) []string {
	set := map[string]struct{}{}

	addTokens := func(s string) {
		for _, tok := range tokenize(s) {
			set[tok] = struct{}{}
		}
	}

	addTokens(info.Title)
	addTokens(info.Subject)
	addTokens(info.Grade)
	addTokens(theme)
	addTokens(content.Syllabus)
	for _, o := range content.Objectives {
		addTokens(o)
	}
	annualTexts, annualRefs := content.Annual.searchText()
	for _, t := range annualTexts {
		addTokens(t)
	}
	for _, refs := range [][]BNCCRef{content.Competencies, content.Skills, annualRefs} {
		for _, r := range refs {
			if code := strings.ToUpper(strings.TrimSpace(r.Code)); code != "" {
				set[code] = struct{}{}
			}
			addTokens(r.Description)
		}
	}

	out := make([]string, 0, len(set))
	for t := range set {
		out = append(out, t)
	}
	// Ordenado para que o documento gravado seja estável entre escritas
	// idênticas — facilita diff e evita atualização espúria de índice.
	sort.Strings(out)
	return out
}

// tokenize quebra o texto em palavras minúsculas, descartando tokens de menos
// de 3 caracteres (preposições e artigos não agregam à busca).
func tokenize(s string) []string {
	if s == "" {
		return nil
	}
	fields := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		if len([]rune(f)) >= 3 {
			out = append(out, f)
		}
	}
	return out
}

// TotalDuration soma a duração das etapas — usado na exportação e no prompt.
func (c Content) TotalDuration() int {
	total := 0
	for _, s := range c.Stages {
		total += s.DurationMinutes
	}
	return total
}

// FitStageDurations ajusta as durações das etapas para somarem exatamente o
// total da aula (P2.2), mantendo a proporção entre elas. A diferença do
// arredondamento vai para a etapa mais longa. Devolve se mudou algo. Sem
// total, sem etapas ou com todas as etapas zeradas, não mexe.
func FitStageDurations(stages []Stage, total int) bool {
	if total <= 0 || len(stages) == 0 {
		return false
	}
	sum := 0
	for _, s := range stages {
		if s.DurationMinutes > 0 {
			sum += s.DurationMinutes
		}
	}
	if sum == total || sum == 0 {
		return false
	}
	assigned, longest := 0, 0
	for i := range stages {
		d := stages[i].DurationMinutes
		if d < 0 {
			d = 0
		}
		scaled := (d*total + sum/2) / sum
		if d > 0 && scaled == 0 {
			scaled = 1
		}
		stages[i].DurationMinutes = scaled
		assigned += scaled
		if scaled > stages[longest].DurationMinutes {
			longest = i
		}
	}
	stages[longest].DurationMinutes += total - assigned
	return true
}
