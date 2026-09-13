package reports

import (
	"context"
	"sort"
	"time"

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
		Covered: []CoveredSkill{},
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
	byCode := map[string]*CoveredSkill{}
	planIDs := map[string]struct{}{}
	for _, p := range page.Items {
		if p.PublishedAt == nil || p.PublishedAt.Before(from) || !p.PublishedAt.Before(to) {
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
	return result, nil
}
