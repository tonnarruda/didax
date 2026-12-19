// Package usage define o dia de referência dos indicadores de uso (SPEC-016 BO-15).
package usage

import "time"

// Brasília não tem horário de verão desde 2019: fuso fixo, sem depender de tzdata.
var brt = time.FixedZone("BRT", -3*60*60)

// Day devolve o dia (AAAA-MM-DD) no horário de Brasília: "uso de hoje" bate
// com o dia da escola, não com o dia UTC.
func Day(t time.Time) string {
	return t.In(brt).Format("2006-01-02")
}

// DaysBack devolve o dia de n dias atrás (n=0 é hoje).
func DaysBack(now time.Time, n int) string {
	return Day(now.In(brt).AddDate(0, 0, -n))
}
