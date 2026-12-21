package backoffice

import "time"

// maxConsumptionMonths é quantos meses as telas de uso deixam consultar.
const maxConsumptionMonths = 12

// defaultBRLPerUSDCents converte custo de dias anteriores à primeira cotação
// do cadastro de câmbio: R$ 6,00.
const defaultBRLPerUSDCents = 600

// statementZone é o fuso da escola para agrupar por dia e datar documentos.
var statementZone = func() *time.Location {
	if loc, err := time.LoadLocation("America/Sao_Paulo"); err == nil {
		return loc
	}
	return time.FixedZone("BRT", -3*60*60)
}()

// monthOf é o mês (AAAA-MM) de t no horário de Brasília.
func monthOf(t time.Time) string { return t.In(statementZone).Format("2006-01") }

// previousMonth é o mês anterior a period (AAAA-MM); vazio se inválido.
func previousMonth(period string) string {
	t, err := time.Parse("2006-01", period)
	if err != nil {
		return ""
	}
	return t.AddDate(0, -1, 0).Format("2006-01")
}

// ConsumptionPeriods devolve os meses consultáveis, o corrente primeiro.
func ConsumptionPeriods(now time.Time) []string {
	out := make([]string, 0, maxConsumptionMonths)
	p := monthOf(now)
	for i := 0; i < maxConsumptionMonths && p != ""; i++ {
		out = append(out, p)
		p = previousMonth(p)
	}
	return out
}
