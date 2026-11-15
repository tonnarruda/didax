package term

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestDefaultCobreOAnoSemBuracos(t *testing.T) {
	d := Default("t", 2026)
	if err := d.Validate(); err != nil {
		t.Fatalf("padrão inválido: %v", err)
	}
	cases := map[string]string{
		"2026-03-10": "2026-1", "2026-04-15": "2026-1", "2026-04-16": "2026-2",
		"2026-07-20": "2026-3", "2026-12-01": "2026-4",
		// Antes do ano letivo: primeiro período. Depois: último.
		"2026-01-10": "2026-1", "2026-12-28": "2026-4",
	}
	for date, want := range cases {
		at, _ := time.Parse("2006-01-02", date)
		if got := d.PeriodAt(at).ID; got != want {
			t.Fatalf("%s: período %s, quer %s", date, got, want)
		}
	}
}

func TestValidateRecusa(t *testing.T) {
	base := func() *Term { return Default("t", 2026) }
	cases := map[string]func(*Term){
		"sobreposicao": func(x *Term) { x.Periods[1].Start = "2026-04-10" },
		"fim_antes":    func(x *Term) { x.Periods[0].End = "2026-01-01" },
		"data_ruim":    func(x *Term) { x.Periods[0].Start = "10/02/2026" },
		"sem_nome":     func(x *Term) { x.Periods[0].Name = " " },
		"media":        func(x *Term) { x.MinGrade = 11 },
		"frequencia":   func(x *Term) { x.MinAttendance = -1 },
		"sem_periodos": func(x *Term) { x.Periods = nil },
		"fora_do_ano":  func(x *Term) { x.Periods[0].Start, x.Periods[0].End = "2025-02-01", "2025-03-01" },
	}
	for name, mutate := range cases {
		x := base()
		mutate(x)
		if err := x.Validate(); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
			t.Fatalf("%s: quer inválido, veio %v", name, err)
		}
	}
}

func TestValidateOrdenaERenumera(t *testing.T) {
	x := &Term{Year: 2026, MinGrade: 7, MinAttendance: 75, Periods: []Period{
		{Name: "2º trimestre", Start: "2026-05-15", End: "2026-08-31"},
		{Name: "1º trimestre", Start: "2026-02-01", End: "2026-05-14"},
		{Name: "3º trimestre", Start: "2026-09-01", End: "2026-12-15"},
	}}
	if err := x.Validate(); err != nil {
		t.Fatal(err)
	}
	if x.Periods[0].Name != "1º trimestre" || x.Periods[0].ID != "2026-1" || x.Periods[2].ID != "2026-3" {
		t.Fatalf("períodos = %+v", x.Periods)
	}
	if y, ok := YearOfPeriod("2026-3"); !ok || y != 2026 {
		t.Fatalf("YearOfPeriod = %d %v", y, ok)
	}
}
