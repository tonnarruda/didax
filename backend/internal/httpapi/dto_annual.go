package httpapi

import "github.com/tonnarruda/didax/backend/internal/domain/lessonplan"

// DTOs do plano anual (FR-39). O mesmo formato serve para pedido e resposta:
// o editor envia o plano anual inteiro a cada salvamento.

type annualDTO struct {
	PeriodKind     string            `json:"period_kind"`
	PeriodNumber   int               `json:"period_number"`
	LessonsPerWeek int               `json:"lessons_per_week"`
	Periods        []annualPeriodDTO `json:"periods"`
}

type annualPeriodDTO struct {
	Name       string          `json:"name"`
	Start      string          `json:"start,omitempty"`
	End        string          `json:"end,omitempty"`
	Units      []annualUnitDTO `json:"units"`
	Assessment []string        `json:"assessment"`
}

type annualUnitDTO struct {
	Title       string       `json:"title"`
	Contents    []string     `json:"contents"`
	Skills      []refRequest `json:"skills"`
	Lessons     int          `json:"lessons"`
	Methodology string       `json:"methodology"`
}

func (d annualDTO) toDomain() *lessonplan.Annual {
	a := &lessonplan.Annual{PeriodKind: lessonplan.PeriodKind(d.PeriodKind), PeriodNumber: d.PeriodNumber, LessonsPerWeek: d.LessonsPerWeek}
	for _, p := range d.Periods {
		ap := lessonplan.AnnualPeriod{Name: p.Name, Start: p.Start, End: p.End, Assessment: p.Assessment}
		for _, u := range p.Units {
			ap.Units = append(ap.Units, lessonplan.AnnualUnit{
				Title: u.Title, Contents: u.Contents, Skills: toRefs(u.Skills),
				Lessons: u.Lessons, Methodology: u.Methodology,
			})
		}
		a.Periods = append(a.Periods, ap)
	}
	return a
}

func newAnnualDTO(a *lessonplan.Annual) *annualDTO {
	if a == nil {
		return nil
	}
	out := &annualDTO{PeriodKind: string(a.PeriodKind), PeriodNumber: a.PeriodNumber, LessonsPerWeek: a.LessonsPerWeek, Periods: []annualPeriodDTO{}}
	for _, p := range a.Periods {
		pd := annualPeriodDTO{Name: p.Name, Start: p.Start, End: p.End, Units: []annualUnitDTO{}, Assessment: nonNil(p.Assessment)}
		for _, u := range p.Units {
			ud := annualUnitDTO{Title: u.Title, Contents: nonNil(u.Contents), Skills: []refRequest{}, Lessons: u.Lessons, Methodology: u.Methodology}
			for _, s := range u.Skills {
				ud.Skills = append(ud.Skills, refRequest{Code: s.Code, Description: s.Description})
			}
			pd.Units = append(pd.Units, ud)
		}
		out.Periods = append(out.Periods, pd)
	}
	return out
}
