package domain

import (
	"strconv"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/shared/errs"
)

// BNCCRef é uma competência ou habilidade citada no plano.
type BNCCRef struct {
	Code        string
	Description string
}

// Stage é uma etapa da aula.
type Stage struct {
	Name            string
	DurationMinutes int
	Description     string
	TeacherScript   string
	StudentAction   string
	Skills          []string
}

// Activity é uma atividade proposta.
type Activity struct {
	Title           string
	Description     string
	DurationMinutes int
}

// Content é o conteúdo do plano (campos da main, §5).
type Content struct {
	Summary      string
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
}

// AnnualUnit é uma unidade temática de um período.
type AnnualUnit struct {
	Title       string
	Contents    []string
	Skills      []BNCCRef
	Lessons     int
	Methodology string
}

// AnnualPeriod é um bimestre, trimestre ou semestre (sem datas: não há calendário escolar).
type AnnualPeriod struct {
	Name       string
	Units      []AnnualUnit
	Assessment []string
}

// Annual é a divisão do ano do plano anual. PeriodNumber 0 = ano todo; n = só o n-ésimo período.
type Annual struct {
	PeriodKind     PeriodKind
	PeriodNumber   int
	LessonsPerWeek int
	Periods        []AnnualPeriod
}

// Origin diz de onde veio o plano.
type Origin string

// Origens.
const (
	OriginManual     Origin = "MANUAL"
	OriginAI         Origin = "AI"
	OriginAdaptation Origin = "ADAPTATION"
)

// Plan é um plano de ai_lesson_plans.
type Plan struct {
	ID             string
	SchoolID       string
	AcademicYearID string
	ClassGroupID   string
	GradeLevelID   string
	SubjectID      string
	AuthorUserID   string
	Kind           Kind
	Origin         Origin
	SourcePlanID   string
	Adaptation     string
	Title          string
	// DurationMinutes é a duração da aula; 0 no plano anual.
	DurationMinutes int
	Wizard          *Briefing
	Content         Content
	Annual          *Annual
	BnccRemoved     []string
	OperationID     string
	IdempotencyKey  string
	Version         int
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// SkillCodes são os códigos BNCC do plano, sem repetição, na ordem em que
// aparecem: habilidades do plano, das etapas e das unidades do anual.
func (p Plan) SkillCodes() []string { return skillCodes(p.Content, p.Annual) }

func skillCodes(c Content, a *Annual) []string {
	var out []string
	seen := map[string]bool{}
	add := func(code string) {
		if code != "" && !seen[code] {
			seen[code] = true
			out = append(out, code)
		}
	}
	for _, r := range c.Skills {
		add(r.Code)
	}
	for _, s := range c.Stages {
		for _, code := range s.Skills {
			add(code)
		}
	}
	if a != nil {
		for _, p := range a.Periods {
			for _, u := range p.Units {
				for _, r := range u.Skills {
					add(r.Code)
				}
			}
		}
	}
	return out
}

func idx(path string, n int) string { return path + "[" + strconv.Itoa(n) + "]" }

func checkList(f *errs.Fields, path string, items []string, itemLen int) {
	f.Check(len(items) <= MaxListItems, path, "too_many")
	for n, it := range items {
		p := idx(path, n)
		f.Check(strings.TrimSpace(it) != "", p, "blank")
		f.Check(runes(it) <= itemLen, p, errs.ReasonTooLong)
	}
}

func checkRefs(f *errs.Fields, path string, refs []BNCCRef, max int) {
	f.Check(len(refs) <= max, path, "too_many")
	for n, r := range refs {
		p := idx(path, n)
		f.Check(strings.TrimSpace(r.Code) != "", p+".code", errs.ReasonRequired)
		f.Check(runes(r.Code) <= MaxBNCCCodeLen, p+".code", errs.ReasonTooLong)
		f.Check(runes(r.Description) <= MaxListItemLen, p+".description", errs.ReasonTooLong)
	}
}

func checkMinutes(f *errs.Fields, path string, m int) {
	f.Check(m >= 0 && m <= MaxDurationMinutes, path, errs.ReasonOutOfRange)
}

// Validate confere os limites de forma do conteúdo (os da main). Vale para a
// saída da IA e para a edição manual.
func (c Content) Validate() error {
	var f errs.Fields
	c.check(&f)
	return f.Err()
}

func (c Content) check(f *errs.Fields) {
	f.Check(runes(c.Summary) <= MaxTextLen, "content.summary", errs.ReasonTooLong)
	checkList(f, "content.objectives", c.Objectives, MaxListItemLen)
	checkList(f, "content.resources", c.Resources, MaxListItemLen)
	checkList(f, "content.assessment", c.Assessment, MaxListItemLen)
	checkRefs(f, "content.competencies", c.Competencies, MaxBNCCRefs)
	checkRefs(f, "content.skills", c.Skills, MaxBNCCRefs)
	for _, t := range []struct{ name, v string }{{"syllabus", c.Syllabus}, {"methodology", c.Methodology}, {"homework", c.Homework}, {"notes", c.Notes}} {
		f.Check(runes(t.v) <= MaxTextLen, "content."+t.name, errs.ReasonTooLong)
	}
	f.Check(len(c.Stages) <= MaxStages, "content.stages", "too_many")
	for n, s := range c.Stages {
		p := idx("content.stages", n)
		f.Check(strings.TrimSpace(s.Name) != "", p+".name", errs.ReasonRequired)
		f.Check(runes(s.Name) <= MaxTitleLen, p+".name", errs.ReasonTooLong)
		checkMinutes(f, p+".durationMinutes", s.DurationMinutes)
		for _, t := range []struct{ name, v string }{{"description", s.Description}, {"teacherScript", s.TeacherScript}, {"studentAction", s.StudentAction}} {
			f.Check(runes(t.v) <= MaxTextLen, p+"."+t.name, errs.ReasonTooLong)
		}
		f.Check(len(s.Skills) <= MaxBNCCRefs, p+".skills", "too_many")
		for k, code := range s.Skills {
			f.Check(runes(code) <= MaxBNCCCodeLen, idx(p+".skills", k), errs.ReasonTooLong)
		}
	}
	f.Check(len(c.Activities) <= MaxActivities, "content.activities", "too_many")
	for n, a := range c.Activities {
		p := idx("content.activities", n)
		f.Check(strings.TrimSpace(a.Title) != "", p+".title", errs.ReasonRequired)
		f.Check(runes(a.Title) <= MaxTitleLen, p+".title", errs.ReasonTooLong)
		f.Check(runes(a.Description) <= MaxTextLen, p+".description", errs.ReasonTooLong)
		checkMinutes(f, p+".durationMinutes", a.DurationMinutes)
	}
}

// check confere os limites do anual (os da main, sem datas).
func (a Annual) check(f *errs.Fields) {
	f.Check(a.PeriodKind.Valid(), "annual.periodKind", errs.ReasonNotAllowed)
	f.Check(a.LessonsPerWeek >= 0 && a.LessonsPerWeek <= MaxLessonsPerWeek, "annual.lessonsPerWeek", errs.ReasonOutOfRange)
	f.Check(a.PeriodNumber >= 0 && (!a.PeriodKind.Valid() || a.PeriodNumber <= a.PeriodKind.Count()), "annual.periodNumber", errs.ReasonOutOfRange)
	f.Check(len(a.Periods) <= MaxAnnualPeriods, "annual.periods", "too_many")
	f.Check(a.PeriodNumber == 0 || len(a.Periods) <= 1, "annual.periods", "single_period")
	for n, p := range a.Periods {
		path := idx("annual.periods", n)
		f.Check(strings.TrimSpace(p.Name) != "", path+".name", errs.ReasonRequired)
		f.Check(runes(p.Name) <= MaxTitleLen, path+".name", errs.ReasonTooLong)
		checkList(f, path+".assessment", p.Assessment, MaxListItemLen)
		f.Check(len(p.Units) <= MaxUnitsPerPeriod, path+".units", "too_many")
		for m, u := range p.Units {
			up := idx(path+".units", m)
			f.Check(strings.TrimSpace(u.Title) != "", up+".title", errs.ReasonRequired)
			f.Check(runes(u.Title) <= MaxTitleLen, up+".title", errs.ReasonTooLong)
			f.Check(len(u.Contents) <= MaxUnitContents, up+".contents", "too_many")
			for k, c := range u.Contents {
				f.Check(strings.TrimSpace(c) != "", idx(up+".contents", k), "blank")
				f.Check(runes(c) <= MaxTextLen, idx(up+".contents", k), errs.ReasonTooLong)
			}
			checkRefs(f, up+".skills", u.Skills, MaxSkillsPerUnit)
			f.Check(u.Lessons >= 0 && u.Lessons <= MaxLessonsPerUnit, up+".lessons", errs.ReasonOutOfRange)
			f.Check(runes(u.Methodology) <= MaxTextLen, up+".methodology", errs.ReasonTooLong)
		}
	}
}

// ManualInput é o plano feito à mão (FR-74).
type ManualInput struct {
	Kind            Kind
	Title           string
	DurationMinutes int
	Content         Content
	Annual          *Annual
}

// DefaultManualTitle é o título de um plano à mão sem título.
const DefaultManualTitle = "Plano sem título"

// Edit é o PATCH do plano (FR-76). Campos nil não mudam.
type Edit struct {
	Title           *string
	DurationMinutes *int
	Content         *Content
	Annual          *Annual
}

// CheckManual valida um plano à mão ou editado: limites de forma e códigos BNCC
// que existem na série e disciplina (known). Etapa ainda vazia é permitida (é
// rascunho do professor), ao contrário da saída da IA.
func CheckManual(kind Kind, title string, duration int, c Content, a *Annual, known map[string]string) error {
	var f errs.Fields
	f.Check(kind.Valid(), "kind", errs.ReasonNotAllowed)
	f.Check(runes(title) <= MaxTitleLen, "title", errs.ReasonTooLong)
	if kind == KindLesson {
		checkMinutes(&f, "durationMinutes", duration)
		f.Check(a == nil, "annual", "only_for_annual")
	} else if a != nil {
		a.check(&f)
	}
	c.check(&f)
	for _, code := range skillCodes(c, a) {
		if _, ok := known[code]; !ok {
			f.Add("bnccSkills."+code, ReasonUnknownSkill)
		}
	}
	return f.Err()
}

// ReasonUnknownSkill marca código BNCC que não é da série e disciplina do plano.
const ReasonUnknownSkill = "NOT_IN_GRADE_SUBJECT"

// Apply aplica a edição manual, conferida por CheckManual, e sobe a versão.
// expectedVersion diferente da atual → Conflict (FR-76).
func (p *Plan) Apply(e Edit, expectedVersion int, known map[string]string, now time.Time) error {
	if expectedVersion != p.Version {
		return errs.NewConflict(MsgVersionConflict)
	}
	if e.Title == nil && e.DurationMinutes == nil && e.Content == nil && e.Annual == nil {
		return errs.NewInvalid("body", errs.ReasonRequired)
	}
	next := *p
	if e.Title != nil {
		next.Title = strings.TrimSpace(*e.Title)
		if next.Title == "" {
			next.Title = DefaultManualTitle
		}
	}
	if e.DurationMinutes != nil {
		next.DurationMinutes = *e.DurationMinutes
	}
	if e.Content != nil {
		next.Content = *e.Content
	}
	if e.Annual != nil {
		next.Annual = e.Annual
	}
	if err := CheckManual(next.Kind, next.Title, next.DurationMinutes, next.Content, next.Annual, known); err != nil {
		return err
	}
	next.Version++
	next.UpdatedAt = now
	*p = next
	return nil
}

// MsgVersionConflict é o 409 da edição concorrente.
const MsgVersionConflict = "O plano foi alterado por outra pessoa ou em outra aba: recarregue e tente de novo."
