package lessonplan

import (
	"math"
	"time"
)

// As aulas previstas do plano anual são conta, não julgamento: o modelo
// planejava de 48% a 68% das aulas de cada período, mesmo com a regra no
// prompt (QA IA-PROFESSOR A-11). FitAnnualLessons ajusta as aulas das
// unidades, na proporção que o modelo deu, para ocupar annualLessonsTarget das
// aulas do período; o resto fica para avaliação e retomada.

const (
	annualLessonsTarget = 0.9
	annualLessonsMin    = 0.8
)

// defaultPeriodWeeks é a duração usada quando o período não tem datas.
func defaultPeriodWeeks(k PeriodKind) float64 {
	switch k {
	case PeriodTrimester:
		return 12
	case PeriodSemester:
		return 18
	default:
		return 9
	}
}

// periodWeeks é a duração do período em semanas: pelas datas, quando houver.
func periodWeeks(p AnnualPeriod, kind PeriodKind) float64 {
	start, err1 := time.Parse("2006-01-02", p.Start)
	end, err2 := time.Parse("2006-01-02", p.End)
	if err1 != nil || err2 != nil || !end.After(start) {
		return defaultPeriodWeeks(kind)
	}
	return (end.Sub(start).Hours()/24 + 1) / 7
}

// AvailableLessons é o número de aulas do período: semanas × aulas por semana.
func AvailableLessons(p AnnualPeriod, kind PeriodKind, perWeek int) int {
	if perWeek <= 0 {
		return 0
	}
	return int(math.Round(periodWeeks(p, kind) * float64(perWeek)))
}

// FitAnnualLessons ajusta as aulas das unidades de cada período que ficou
// abaixo de 80% ou acima de 100% das aulas disponíveis. Mantém a proporção
// entre as unidades, e toda unidade fica com ao menos 1 aula. Sem aulas por
// semana, não mexe. Devolve se alterou algo.
func FitAnnualLessons(a *Annual) bool {
	if a == nil || a.LessonsPerWeek <= 0 {
		return false
	}
	changed := false
	for i := range a.Periods {
		p := &a.Periods[i]
		avail := AvailableLessons(*p, a.PeriodKind, a.LessonsPerWeek)
		if avail <= 0 || len(p.Units) == 0 {
			continue
		}
		sum := 0
		for _, u := range p.Units {
			sum += max(u.Lessons, 0)
		}
		if float64(sum) >= annualLessonsMin*float64(avail) && sum <= avail {
			continue
		}
		target := max(int(math.Round(annualLessonsTarget*float64(avail))), len(p.Units))
		scaleLessons(p.Units, sum, target)
		changed = true
	}
	return changed
}

// scaleLessons distribui target aulas entre as unidades, na proporção atual
// (maiores restos primeiro), com ao menos 1 por unidade. Sem proporção (soma
// zero), divide igualmente.
func scaleLessons(units []AnnualUnit, sum, target int) {
	n := len(units)
	weights := make([]float64, n)
	for i, u := range units {
		if sum > 0 {
			weights[i] = float64(max(u.Lessons, 0)) / float64(sum)
		} else {
			weights[i] = 1 / float64(n)
		}
	}
	spare := target - n // 1 aula garantida por unidade
	assigned := 0
	rest := make([]float64, n)
	for i := range units {
		exact := weights[i] * float64(spare)
		whole := int(math.Floor(exact))
		units[i].Lessons = 1 + whole
		rest[i] = exact - float64(whole)
		assigned += whole
	}
	for left := spare - assigned; left > 0; left-- {
		best := 0
		for i := 1; i < n; i++ {
			if rest[i] > rest[best] {
				best = i
			}
		}
		units[best].Lessons++
		rest[best] = -1
	}
}
