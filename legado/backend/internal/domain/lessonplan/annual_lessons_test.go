package lessonplan

import "testing"

// QA IA-PROFESSOR A-11: 4 aulas/semana num bimestre de ~10,6 semanas são 42
// aulas; o modelo planejou 22. O ajuste leva a ~90% e mantém a proporção.
func TestFitAnnualLessonsFillsThePeriod(t *testing.T) {
	a := &Annual{PeriodKind: PeriodBimester, LessonsPerWeek: 4, Periods: []AnnualPeriod{
		{Name: "1º bimestre", Start: "2026-02-01", End: "2026-04-15", Units: []AnnualUnit{{Lessons: 12}, {Lessons: 10}}},
	}}
	if got := AvailableLessons(a.Periods[0], a.PeriodKind, 4); got != 42 {
		t.Fatalf("aulas disponíveis = %d, quer 42", got)
	}
	if !FitAnnualLessons(a) {
		t.Fatal("deveria ajustar um período com 52% das aulas")
	}
	u := a.Periods[0].Units
	if sum := u[0].Lessons + u[1].Lessons; sum != 38 {
		t.Fatalf("soma = %d, quer 38 (90%% de 42)", sum)
	}
	if u[0].Lessons <= u[1].Lessons {
		t.Fatalf("proporção perdida: %d, %d", u[0].Lessons, u[1].Lessons)
	}
}

func TestFitAnnualLessonsKeepsWhatFits(t *testing.T) {
	a := &Annual{PeriodKind: PeriodBimester, LessonsPerWeek: 4, Periods: []AnnualPeriod{
		{Name: "1º bimestre", Units: []AnnualUnit{{Lessons: 16}, {Lessons: 16}}}, // 32 de 36: 89%
	}}
	if FitAnnualLessons(a) {
		t.Fatal("período entre 80% e 100% não deveria mudar")
	}
	over := &Annual{PeriodKind: PeriodBimester, LessonsPerWeek: 2, Periods: []AnnualPeriod{
		{Name: "1º bimestre", Units: []AnnualUnit{{Lessons: 20}, {Lessons: 20}, {Lessons: 0}}}, // 40 de 18
	}}
	FitAnnualLessons(over)
	sum := 0
	for _, u := range over.Periods[0].Units {
		if u.Lessons < 1 {
			t.Fatalf("unidade ficou sem aula: %+v", over.Periods[0].Units)
		}
		sum += u.Lessons
	}
	if sum != 16 {
		t.Fatalf("soma = %d, quer 16 (90%% de 18)", sum)
	}
	if FitAnnualLessons(&Annual{PeriodKind: PeriodBimester, Periods: over.Periods}) {
		t.Fatal("sem aulas por semana não há o que ajustar")
	}
}
