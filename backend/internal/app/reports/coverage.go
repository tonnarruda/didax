package reports

import (
	"context"
	"sort"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/analytics"
	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// CoveredSkill é uma habilidade BNCC presente em planos publicados.
type CoveredSkill struct {
	Code        string   `json:"code"`
	Description string   `json:"description"`
	PlanCount   int      `json:"plan_count"`
	PlanIDs     []string `json:"plan_ids"`
}

// CoverageResult descreve a cobertura BNCC de uma turma no bimestre.
type CoverageResult struct {
	ClassID      string         `json:"class_id,omitempty"`
	Year         int            `json:"year"`
	Bimester     int            `json:"bimester"`
	From         time.Time      `json:"from"`
	To           time.Time      `json:"to"`
	PlanCount    int            `json:"plan_count"`
	CoveredCount int            `json:"covered_count"`
	Covered      []CoveredSkill `json:"covered"`

	// FR-42: planejado x coberto. As habilidades que o plano anual publicado
	// da turma prevê para o período e se já apareceram em aula. O plano anual
	// não entra em Covered: planejar não é dar aula.
	Planned             []PlannedSkill `json:"planned"`
	PlannedCount        int            `json:"planned_count"`
	PlannedCoveredCount int            `json:"planned_covered_count"`
	AnnualPlanIDs       []string       `json:"annual_plan_ids"`
}

// PlannedSkill é uma habilidade prevista no plano anual para o período.
type PlannedSkill struct {
	Code        string `json:"code"`
	Description string `json:"description"`
	Period      string `json:"period"`
	Covered     bool   `json:"covered"`
}

// BimesterRange devolve o intervalo [from, to) do bimestre escolar.
func BimesterRange(year, bimester int) (time.Time, time.Time, error) {
	if year < 1900 || year > 2200 {
		return time.Time{}, time.Time{}, lessonplan.Invalid("ano inválido", lessonplan.FieldError{Field: "year", Reason: "out_of_range"})
	}
	if bimester < 1 || bimester > 4 {
		return time.Time{}, time.Time{}, lessonplan.Invalid("bimestre inválido", lessonplan.FieldError{Field: "bimester", Reason: "out_of_range"})
	}
	starts := []time.Month{time.February, time.May, time.August, time.November}
	from := time.Date(year, starts[bimester-1], 1, 0, 0, 0, 0, time.UTC)
	var to time.Time
	if bimester == 4 {
		to = time.Date(year+1, time.January, 1, 0, 0, 0, 0, time.UTC)
	} else {
		to = time.Date(year, starts[bimester], 1, 0, 0, 0, 0, time.UTC)
	}
	return from, to, nil
}

// Coverage consolida as habilidades BNCC dos planos publicados no bimestre.
func (s *Service) Coverage(ctx context.Context, actor lessonplan.Actor, classID string, year, bimester int) (*CoverageResult, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	from, to, err := BimesterRange(year, bimester)
	if err != nil {
		return nil, err
	}
	result := &CoverageResult{
		ClassID: classID, Year: year, Bimester: bimester, From: from, To: to,
		Covered: []CoveredSkill{}, Planned: []PlannedSkill{}, AnnualPlanIDs: []string{},
	}
	if s.plans == nil {
		return result, nil
	}
	q := lessonplan.Query{Statuses: []lessonplan.Status{lessonplan.StatusPublished}, ClassID: classID, Limit: lessonplan.MaxLimit}.Normalize()
	if err := q.Validate(); err != nil {
		return nil, err
	}
	page, err := s.plans.List(ctx, actor, q)
	if err != nil {
		return nil, err
	}
	lessons, err := s.lessonDates(ctx, actor.TenantID, classID, page.Items)
	if err != nil {
		return nil, err
	}
	now := s.now()
	byCode := map[string]*CoveredSkill{}
	planIDs := map[string]struct{}{}
	var annuals []*lessonplan.Plan
	for _, p := range page.Items {
		if p.Kind.OrLesson() == lessonplan.KindAnnual {
			annuals = append(annuals, p)
			continue
		}
		if !taughtIn(p, lessons[p.ID], from, to, now) {
			continue
		}
		planIDs[p.ID] = struct{}{}
		for _, skill := range p.Content.Skills {
			if skill.Code == "" {
				continue
			}
			item, ok := byCode[skill.Code]
			if !ok {
				item = &CoveredSkill{Code: skill.Code, Description: skill.Description, PlanIDs: []string{}}
				byCode[skill.Code] = item
			}
			item.PlanCount++
			item.PlanIDs = append(item.PlanIDs, p.ID)
			if item.Description == "" {
				item.Description = skill.Description
			}
		}
	}
	covered := make([]CoveredSkill, 0, len(byCode))
	for _, item := range byCode {
		covered = append(covered, *item)
	}
	sort.Slice(covered, func(i, j int) bool { return covered[i].Code < covered[j].Code })
	result.Covered = covered
	result.CoveredCount = len(covered)
	result.PlanCount = len(planIDs)
	fillPlanned(result, annuals, byCode, bimester, from, to)
	return result, nil
}

// WorkedSkills são as habilidades dos planos de aula publicados e já dados de
// uma turma no intervalo (Radar 1.4). subject vazio não filtra.
func (s *Service) WorkedSkills(ctx context.Context, actor lessonplan.Actor, classID, subject string, from, to time.Time) ([]analytics.WorkedSkill, error) {
	if s.plans == nil {
		return nil, nil
	}
	q := lessonplan.Query{Statuses: []lessonplan.Status{lessonplan.StatusPublished}, ClassID: classID, Limit: lessonplan.MaxLimit}.Normalize()
	if err := q.Validate(); err != nil {
		return nil, err
	}
	page, err := s.plans.List(ctx, actor, q)
	if err != nil {
		return nil, err
	}
	lessons, err := s.lessonDates(ctx, actor.TenantID, classID, page.Items)
	if err != nil {
		return nil, err
	}
	now, seen, out := s.now(), map[string]bool{}, []analytics.WorkedSkill{}
	for _, p := range page.Items {
		if p.Kind.OrLesson() != lessonplan.KindLesson || !taughtIn(p, lessons[p.ID], from, to, now) ||
			(subject != "" && !classroom.SameSubject(subject, p.Info.Subject)) {
			continue
		}
		for _, sk := range p.Content.Skills {
			if sk.Code != "" && !seen[sk.Code] {
				seen[sk.Code] = true
				out = append(out, analytics.WorkedSkill{Code: sk.Code, Description: sk.Description, Subject: p.Info.Subject})
			}
		}
	}
	return out, nil
}

// fillPlanned junta as habilidades previstas para o bimestre nos planos com
// períodos publicados do ano (do ano inteiro ou de um período só). O período
// que vale é o que cruza o bimestre pelas datas; sem datas, pela posição no
// ano (bimestre n; semestre n cobre os bimestres 2n-1 e 2n). Plano por
// trimestre sem datas fica de fora: não dá para saber.
func fillPlanned(r *CoverageResult, annuals []*lessonplan.Plan, covered map[string]*CoveredSkill, bimester int, from, to time.Time) {
	seen := map[string]bool{}
	for _, p := range annuals {
		if p.Year != r.Year || p.Content.Annual == nil {
			continue
		}
		used := false
		a := p.Content.Annual
		for i, per := range a.Periods {
			if !periodMatches(a.PeriodKind, a.PeriodPosition(i), per, bimester, from, to) {
				continue
			}
			used = true
			for _, sk := range per.PeriodSkills() {
				if seen[sk.Code] {
					continue
				}
				seen[sk.Code] = true
				_, ok := covered[sk.Code]
				r.Planned = append(r.Planned, PlannedSkill{Code: sk.Code, Description: sk.Description, Period: per.Name, Covered: ok})
				if ok {
					r.PlannedCoveredCount++
				}
			}
		}
		if used {
			r.AnnualPlanIDs = append(r.AnnualPlanIDs, p.ID)
		}
	}
	sort.Slice(r.Planned, func(i, j int) bool { return r.Planned[i].Code < r.Planned[j].Code })
	r.PlannedCount = len(r.Planned)
}

// periodMatches diz se o período (na posição idx do ano, 0-based) vale para
// o bimestre [from, to).
func periodMatches(kind lessonplan.PeriodKind, idx int, p lessonplan.AnnualPeriod, bimester int, from, to time.Time) bool {
	if p.Start != "" && p.End != "" {
		start, err1 := time.Parse("2006-01-02", p.Start)
		end, err2 := time.Parse("2006-01-02", p.End)
		if err1 == nil && err2 == nil && kind == lessonplan.PeriodSemester {
			// O semestre é maior que o bimestre: vale nos bimestres cujo meio
			// cai dentro dele, para o 1º semestre contar no 1º e no 2º.
			mid := from.Add(to.Sub(from) / 2)
			return !mid.Before(start) && !mid.After(end.Add(24*time.Hour-time.Nanosecond))
		}
		if err1 == nil && err2 == nil {
			// O meio do período decide o bimestre: períodos da escola e
			// bimestres do relatório não têm as mesmas bordas, e uma sobreposição
			// de dias faria a mesma habilidade aparecer em dois bimestres.
			mid := start.Add(end.Sub(start) / 2)
			return !mid.Before(from) && mid.Before(to)
		}
	}
	switch kind {
	case lessonplan.PeriodBimester:
		return idx == bimester-1
	case lessonplan.PeriodSemester:
		return idx == (bimester-1)/2
	}
	return false
}

// lessonDates devolve, por plano, o início das aulas agendadas (P1.1). Com
// turma no filtro, só as aulas daquela turma contam.
func (s *Service) lessonDates(ctx context.Context, tenantID, classID string, items []*lessonplan.Plan) (map[string][]time.Time, error) {
	out := map[string][]time.Time{}
	if s.calendar == nil {
		return out, nil
	}
	ids := make([]string, 0, len(items))
	for _, p := range items {
		if p.Kind.OrLesson() == lessonplan.KindLesson {
			ids = append(ids, p.ID)
		}
	}
	events, err := s.calendar.ListCalendarEventsByRef(ctx, tenantID, calevent.RefLessonPlan, ids)
	if err != nil {
		return nil, err
	}
	for _, ev := range events {
		if classID != "" && ev.ClassID != classID {
			continue
		}
		out[ev.RefID] = append(out[ev.RefID], ev.StartsAt)
	}
	return out, nil
}

// taughtIn diz se o plano conta como aula dada no intervalo. Com aula agendada,
// vale a data da aula, desde que já tenha acontecido: agendar não é dar aula.
// Sem aula agendada (planos de antes do P1.1), vale a data de publicação.
func taughtIn(p *lessonplan.Plan, lessons []time.Time, from, to, now time.Time) bool {
	if len(lessons) > 0 {
		for _, at := range lessons {
			if !at.Before(from) && at.Before(to) && !at.After(now) {
				return true
			}
		}
		return false
	}
	return p.PublishedAt != nil && !p.PublishedAt.Before(from) && p.PublishedAt.Before(to)
}
