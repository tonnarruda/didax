package lessonplan

import (
	"regexp"
	"strconv"
	"strings"
)

// Plano anual (FR-38..FR-44). Um plano anual é um Plan de Kind = KindAnnual:
// usa os campos gerais de Content (objetivos, competências, recursos,
// observações) e guarda a divisão do ano em Content.Annual. Os campos de aula
// (etapas, atividades, tarefa de casa) ficam vazios.

// Kind distingue o plano de uma aula do plano anual.
type Kind string

const (
	KindLesson Kind = "aula"
	KindAnnual Kind = "anual"
)

// Valid aceita os dois tipos. Vazio é tratado como aula (planos anteriores ao
// FR-38 não têm o campo).
func (k Kind) Valid() bool {
	switch k {
	case KindLesson, KindAnnual:
		return true
	}
	return false
}

// OrLesson devolve o tipo, com vazio virando aula.
func (k Kind) OrLesson() Kind {
	if k == "" {
		return KindLesson
	}
	return k
}

// PeriodKind é a divisão do ano letivo.
type PeriodKind string

const (
	PeriodBimester  PeriodKind = "bimestre"
	PeriodTrimester PeriodKind = "trimestre"
)

func (p PeriodKind) Valid() bool { return p == PeriodBimester || p == PeriodTrimester }

// Count é o número de períodos do ano: 4 bimestres ou 3 trimestres.
func (p PeriodKind) Count() int {
	if p == PeriodTrimester {
		return 3
	}
	return 4
}

// Label é o nome do período no singular, para títulos ("1º bimestre").
func (p PeriodKind) Label() string {
	if p == PeriodTrimester {
		return "trimestre"
	}
	return "bimestre"
}

// Limites do plano anual.
const (
	maxAnnualPeriods      = 6 // o calendário escolar admite até 6 períodos (SPEC-017)
	maxUnitsPerPeriod     = 20
	maxUnitContents       = 50
	maxLessonsPerUnit     = 400
	maxLessonsPerWeek     = 40
	maxAnnualSkillsInUnit = 30
)

var isoDate = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// Annual é a divisão do ano: períodos com unidades e avaliação (FR-39).
type Annual struct {
	PeriodKind     PeriodKind
	LessonsPerWeek int
	Periods        []AnnualPeriod
}

// AnnualPeriod é um bimestre ou trimestre. Start e End (AAAA-MM-DD) vêm do
// calendário escolar quando a escola tem o ano letivo cadastrado (FR-44).
type AnnualPeriod struct {
	Name       string
	Start      string
	End        string
	Units      []AnnualUnit
	Assessment []string
}

// AnnualUnit é uma unidade temática do período.
type AnnualUnit struct {
	Title       string
	Contents    []string
	Skills      []BNCCRef
	Lessons     int // aulas previstas
	Methodology string
}

// Validate verifica a divisão do ano. Os campos de texto são opcionais, mas
// todo período precisa de nome e toda unidade de título.
func (a Annual) Validate(v *validation) {
	v.require(a.PeriodKind.Valid(), "content.annual.period_kind", "invalid")
	v.require(a.LessonsPerWeek >= 0, "content.annual.lessons_per_week", "negative")
	v.require(a.LessonsPerWeek <= maxLessonsPerWeek, "content.annual.lessons_per_week", "too_large")
	v.require(len(a.Periods) <= maxAnnualPeriods, "content.annual.periods", "too_many")
	for n, p := range a.Periods {
		path := indexed("content.annual.periods", n)
		v.require(strings.TrimSpace(p.Name) != "", path+".name", "required")
		v.require(len([]rune(p.Name)) <= maxTitleLen, path+".name", "too_long")
		v.require(p.Start == "" || isoDate.MatchString(p.Start), path+".start", "invalid")
		v.require(p.End == "" || isoDate.MatchString(p.End), path+".end", "invalid")
		v.require(p.Start == "" || p.End == "" || p.Start <= p.End, path+".end", "before_start")
		Content{}.validateStringList(v, path+".assessment", p.Assessment)
		v.require(len(p.Units) <= maxUnitsPerPeriod, path+".units", "too_many")
		for m, u := range p.Units {
			up := indexed(path+".units", m)
			v.require(strings.TrimSpace(u.Title) != "", up+".title", "required")
			v.require(len([]rune(u.Title)) <= maxTitleLen, up+".title", "too_long")
			v.require(len(u.Contents) <= maxUnitContents, up+".contents", "too_many")
			for k, c := range u.Contents {
				v.require(strings.TrimSpace(c) != "", indexed(up+".contents", k), "blank")
				v.require(len([]rune(c)) <= maxTextLen, indexed(up+".contents", k), "too_long")
			}
			v.require(len(u.Skills) <= maxAnnualSkillsInUnit, up+".skills", "too_many")
			Content{}.validateBNCC(v, up+".skills", u.Skills)
			v.require(u.Lessons >= 0, up+".lessons", "negative")
			v.require(u.Lessons <= maxLessonsPerUnit, up+".lessons", "too_large")
			v.require(len([]rune(u.Methodology)) <= maxTextLen, up+".methodology", "too_long")
		}
	}
}

// Clone devolve uma cópia profunda.
func (a *Annual) Clone() *Annual {
	if a == nil {
		return nil
	}
	out := &Annual{PeriodKind: a.PeriodKind, LessonsPerWeek: a.LessonsPerWeek}
	if a.Periods != nil {
		out.Periods = make([]AnnualPeriod, len(a.Periods))
		for i, p := range a.Periods {
			cp := AnnualPeriod{Name: p.Name, Start: p.Start, End: p.End, Assessment: cloneStrings(p.Assessment)}
			if p.Units != nil {
				cp.Units = make([]AnnualUnit, len(p.Units))
				for j, u := range p.Units {
					cp.Units[j] = AnnualUnit{
						Title: u.Title, Contents: cloneStrings(u.Contents), Skills: cloneRefs(u.Skills),
						Lessons: u.Lessons, Methodology: u.Methodology,
					}
				}
			}
			out.Periods[i] = cp
		}
	}
	return out
}

// TotalLessons soma as aulas previstas de todas as unidades.
func (a *Annual) TotalLessons() int {
	if a == nil {
		return 0
	}
	total := 0
	for _, p := range a.Periods {
		for _, u := range p.Units {
			total += u.Lessons
		}
	}
	return total
}

// Skills devolve as habilidades BNCC de todas as unidades, sem repetir código,
// na ordem em que aparecem (cobertura e handoff, FR-42/FR-43).
func (a *Annual) Skills() []BNCCRef {
	if a == nil {
		return nil
	}
	seen := map[string]bool{}
	var out []BNCCRef
	for _, p := range a.Periods {
		for _, u := range p.Units {
			for _, s := range u.Skills {
				code := strings.ToUpper(strings.TrimSpace(s.Code))
				if code == "" || seen[code] {
					continue
				}
				seen[code] = true
				out = append(out, s)
			}
		}
	}
	return out
}

// PeriodSkills devolve as habilidades das unidades de um período.
func (p AnnualPeriod) PeriodSkills() []BNCCRef {
	a := Annual{Periods: []AnnualPeriod{p}}
	return a.Skills()
}

// searchText junta o texto pesquisável do plano anual.
func (a *Annual) searchText() (texts []string, refs []BNCCRef) {
	if a == nil {
		return nil, nil
	}
	for _, p := range a.Periods {
		for _, u := range p.Units {
			texts = append(texts, u.Title)
			texts = append(texts, u.Contents...)
			refs = append(refs, u.Skills...)
		}
	}
	return texts, refs
}

// diffAnnual compara a divisão do ano período a período. Unidades são
// comparadas inteiras por período: o professor reorganiza unidades com
// frequência, e um diff campo a campo de lista reordenável vira ruído.
func diffAnnual(from, to *Annual) []Change {
	var out []Change
	add := func(field string, before, after any) {
		out = append(out, Change{Field: field, Before: before, After: after})
	}
	if from == nil && to == nil {
		return nil
	}
	if from == nil || to == nil {
		add("content.annual", from, to)
		return out
	}
	if from.PeriodKind != to.PeriodKind {
		add("content.annual.period_kind", from.PeriodKind, to.PeriodKind)
	}
	if from.LessonsPerWeek != to.LessonsPerWeek {
		add("content.annual.lessons_per_week", from.LessonsPerWeek, to.LessonsPerWeek)
	}
	n := max(len(from.Periods), len(to.Periods))
	for i := 0; i < n; i++ {
		path := indexed("content.annual.periods", i)
		switch {
		case i >= len(from.Periods):
			add(path, nil, to.Periods[i])
			continue
		case i >= len(to.Periods):
			add(path, from.Periods[i], nil)
			continue
		}
		a, b := from.Periods[i], to.Periods[i]
		if a.Name != b.Name {
			add(path+".name", a.Name, b.Name)
		}
		if a.Start != b.Start || a.End != b.End {
			add(path+".dates", [2]string{a.Start, a.End}, [2]string{b.Start, b.End})
		}
		if !equalStrings(a.Assessment, b.Assessment) {
			add(path+".assessment", a.Assessment, b.Assessment)
		}
		if !equalUnits(a.Units, b.Units) {
			add(path+".units", a.Units, b.Units)
		}
	}
	return out
}

func equalUnits(a, b []AnnualUnit) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		x, y := a[i], b[i]
		if x.Title != y.Title || x.Lessons != y.Lessons || x.Methodology != y.Methodology ||
			!equalStrings(x.Contents, y.Contents) || !equalRefs(x.Skills, y.Skills) {
			return false
		}
	}
	return true
}

// DefaultPeriodName é o nome padrão do n-ésimo período (1-based): "1º bimestre".
func DefaultPeriodName(kind PeriodKind, n int) string {
	return strconv.Itoa(n) + "º " + kind.Label()
}

// AllowedForAnnual informa se a ação de IA se aplica ao plano anual (FR-47).
// Inserir dinâmica, atividade, exercícios, rubrica ou tarefa de casa é coisa
// de aula; no ano inteiro ficam as de reescrita e adaptação, além de gerar
// prova ou material (handoff, FR-43).
func (a AIAction) AllowedForAnnual() bool {
	switch a {
	case ActionRewrite, ActionSimplify, ActionHarden, ActionShorten, ActionLengthen,
		ActionAdaptADHD, ActionAdaptASD, ActionAdaptLowLiteracy,
		ActionGenerateSlides, ActionGenerateAssessment:
		return true
	}
	return false
}
