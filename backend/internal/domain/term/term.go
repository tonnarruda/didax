// Package term descreve o ano letivo da escola: períodos (bimestres por
// padrão), média mínima e frequência mínima (SPEC-017 BL-01, BL-02).
package term

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

const (
	// DefaultMinGrade é a média mínima padrão.
	DefaultMinGrade = 6.0
	// DefaultMinAttendance é a frequência mínima padrão, em %: LDB art. 24, VI.
	DefaultMinAttendance = 75.0
	dateLayout           = "2006-01-02"
	maxPeriods           = 6
)

// Period é um período letivo, com datas inclusivas no formato AAAA-MM-DD.
type Period struct {
	ID    string
	Name  string
	Start string
	End   string
}

// Contains indica se a data (AAAA-MM-DD) cai no período.
func (p Period) Contains(date string) bool {
	return date >= p.Start && date <= p.End
}

// Term é o ano letivo de uma escola.
type Term struct {
	TenantID      string
	Year          int
	Periods       []Period
	MinGrade      float64
	MinAttendance float64
	// Diagnosis são os critérios do diagnóstico por habilidade (F2-02, D2).
	// Zerado (registro anterior) vale o padrão.
	Diagnosis diagnosis.Criteria
	// Custom indica que a coordenação salvou a configuração; falso é o padrão.
	Custom    bool
	UpdatedAt time.Time
}

// PeriodID monta o identificador estável de um período ("2026-1").
func PeriodID(year, n int) string { return fmt.Sprintf("%d-%d", year, n) }

// Default devolve o ano letivo padrão: 4 bimestres de fevereiro a dezembro,
// contínuos, para toda data do ano letivo cair em algum período.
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
		MinGrade: DefaultMinGrade, MinAttendance: DefaultMinAttendance, Diagnosis: diagnosis.DefaultCriteria(),
	}
}

// Period busca um período pelo ID.
func (t *Term) Period(id string) (Period, bool) {
	for _, p := range t.Periods {
		if p.ID == id {
			return p, true
		}
	}
	return Period{}, false
}

// PeriodAt devolve o período da data. Fora de todos (férias), o anterior mais
// próximo; antes do primeiro, o primeiro. Assim toda avaliação tem período.
func (t *Term) PeriodAt(at time.Time) Period {
	date := at.Format(dateLayout)
	chosen := t.Periods[0]
	for _, p := range t.Periods {
		if p.Contains(date) {
			return p
		}
		if p.Start <= date {
			chosen = p
		}
	}
	return chosen
}

// Validate confere períodos e mínimos. Normaliza a ordem por data de início
// e gera os IDs a partir da posição (1..n), estáveis para o mesmo ano.
func (t *Term) Validate() error {
	invalid := func(field, reason, msg string) error {
		return lessonplan.Invalid(msg, lessonplan.FieldError{Field: field, Reason: reason})
	}
	if t.Year < 2000 || t.Year > 2100 {
		return invalid("year", "invalid", "ano letivo inválido")
	}
	if len(t.Periods) == 0 || len(t.Periods) > maxPeriods {
		return invalid("periods", "count", fmt.Sprintf("informe de 1 a %d períodos", maxPeriods))
	}
	if t.MinGrade < 0 || t.MinGrade > 10 {
		return invalid("min_grade", "range", "a média mínima vai de 0 a 10")
	}
	if t.MinAttendance < 0 || t.MinAttendance > 100 {
		return invalid("min_attendance", "range", "a frequência mínima vai de 0 a 100%")
	}
	t.Diagnosis = t.Diagnosis.OrDefault()
	if err := t.Diagnosis.Validate(); err != nil {
		return err
	}
	for i := range t.Periods {
		p := &t.Periods[i]
		p.Name = strings.TrimSpace(p.Name)
		if p.Name == "" {
			return invalid(fmt.Sprintf("periods[%d].name", i), "required", "dê um nome a cada período")
		}
		start, err1 := time.Parse(dateLayout, p.Start)
		end, err2 := time.Parse(dateLayout, p.End)
		if err1 != nil || err2 != nil {
			return invalid(fmt.Sprintf("periods[%d]", i), "date", "datas no formato AAAA-MM-DD")
		}
		if end.Before(start) {
			return invalid(fmt.Sprintf("periods[%d]", i), "order", fmt.Sprintf("%s termina antes de começar", p.Name))
		}
		if start.Year() != t.Year && end.Year() != t.Year {
			return invalid(fmt.Sprintf("periods[%d]", i), "year", fmt.Sprintf("%s está fora do ano letivo", p.Name))
		}
	}
	sort.SliceStable(t.Periods, func(i, j int) bool { return t.Periods[i].Start < t.Periods[j].Start })
	for i := 1; i < len(t.Periods); i++ {
		if t.Periods[i].Start <= t.Periods[i-1].End {
			return invalid("periods", "overlap",
				fmt.Sprintf("%s e %s se sobrepõem", t.Periods[i-1].Name, t.Periods[i].Name))
		}
	}
	for i := range t.Periods {
		t.Periods[i].ID = PeriodID(t.Year, i+1)
	}
	return nil
}

// YearOfPeriod extrai o ano do ID do período ("2026-3" → 2026).
func YearOfPeriod(id string) (int, bool) {
	var year, n int
	if _, err := fmt.Sscanf(id, "%d-%d", &year, &n); err != nil || n < 1 {
		return 0, false
	}
	return year, true
}
