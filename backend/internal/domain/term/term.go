// Package term descreve o ano letivo e os períodos da escola.
package term

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

const (
	dateLayout = "2006-01-02"
	maxPeriods = 6
)

// Period é um período letivo com datas inclusivas AAAA-MM-DD.
type Period struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Start string `json:"start"`
	End   string `json:"end"`
}

// Term é o ano letivo da escola.
type Term struct {
	TenantID      string    `json:"-"`
	Year          int       `json:"year"`
	Periods       []Period  `json:"periods"`
	MinGrade      float64   `json:"min_grade"`
	MinAttendance float64   `json:"min_attendance"`
	UpdatedAt     time.Time `json:"-"`
}

// PeriodID monta o identificador estável do período.
func PeriodID(year, n int) string { return fmt.Sprintf("%d-%d", year, n) }

// Default devolve quatro bimestres.
func Default(tenantID string, year int) *Term {
	d := func(m, day int) string { return fmt.Sprintf("%04d-%02d-%02d", year, m, day) }
	return &Term{
		TenantID: tenantID, Year: year,
		Periods: []Period{
			{ID: PeriodID(year, 1), Name: "1º bimestre", Start: d(2, 1), End: d(4, 15)},
			{ID: PeriodID(year, 2), Name: "2º bimestre", Start: d(4, 16), End: d(6, 30)},
			{ID: PeriodID(year, 3), Name: "3º bimestre", Start: d(7, 1), End: d(9, 30)},
			{ID: PeriodID(year, 4), Name: "4º bimestre", Start: d(10, 1), End: d(12, 20)},
		},
		MinGrade: 6, MinAttendance: 75,
	}
}

// Period busca o período pelo id.
func (t *Term) Period(id string) (Period, bool) {
	for _, item := range t.Periods {
		if item.ID == id {
			return item, true
		}
	}
	return Period{}, false
}

// Validate confere os períodos.
func (t *Term) Validate() error {
	if t.Year < 2000 || t.Year > 2100 {
		return errors.New("ano letivo inválido")
	}
	if len(t.Periods) == 0 || len(t.Periods) > maxPeriods {
		return errors.New("informe de 1 a 6 períodos")
	}
	if t.MinGrade < 0 || t.MinGrade > 10 {
		return errors.New("a média mínima vai de 0 a 10")
	}
	if t.MinAttendance < 0 || t.MinAttendance > 100 {
		return errors.New("a frequência mínima vai de 0 a 100%")
	}
	for i := range t.Periods {
		p := &t.Periods[i]
		p.Name = strings.TrimSpace(p.Name)
		if p.Name == "" {
			return errors.New("dê um nome a cada período")
		}
		start, err1 := time.Parse(dateLayout, p.Start)
		end, err2 := time.Parse(dateLayout, p.End)
		if err1 != nil || err2 != nil {
			return errors.New("datas no formato AAAA-MM-DD")
		}
		if end.Before(start) {
			return fmt.Errorf("%s termina antes de começar", p.Name)
		}
	}
	sort.SliceStable(t.Periods, func(i, j int) bool { return t.Periods[i].Start < t.Periods[j].Start })
	for i := 1; i < len(t.Periods); i++ {
		if t.Periods[i].Start <= t.Periods[i-1].End {
			return fmt.Errorf("%s e %s se sobrepõem", t.Periods[i-1].Name, t.Periods[i].Name)
		}
	}
	for i := range t.Periods {
		t.Periods[i].ID = PeriodID(t.Year, i+1)
	}
	return nil
}
