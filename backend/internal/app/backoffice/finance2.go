package backoffice

import (
	"context"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/contract"
)

// Indicadores financeiros do 2.0 (RF-006, D-13). Valores em centavos.
type FinanceIndicators struct {
	// MRR: soma da mensalidade dos contratos vigentes e não vencidos hoje.
	MRRCents int64
	ARRCents int64
	// Inadimplência: saldo das mensalidades vencidas e não pagas.
	OverdueCents  int64
	OverdueCount  int
	OverdueSchool int
	// Ticket médio: MRR ÷ organizações pagantes.
	PayingOrgs   int
	TicketCents  int64
	ChurnPercent float64 // churn de receita do mês corrente, em %
	ChurnCents   int64
	// Mês corrente.
	BilledMonthCents   int64
	ReceivedMonthCents int64
	// A vencer nos próximos 30 dias.
	UpcomingCents int64
	UpcomingCount int
	// Contratos que vencem em 30 dias e já vencidos sem renovação.
	ExpiringContracts int
	ExpiredContracts  int
	// Series: MRR no último dia de cada um dos últimos 12 meses.
	Series []MonthValue
}

// MonthValue é um valor por mês (AAAA-MM).
type MonthValue struct {
	Month string
	Cents int64
}

// span é o intervalo em que uma versão de contrato valeu (dias AAAA-MM-DD,
// fim inclusive).
type span struct {
	school   string
	from, to string
	monthly  int64
}

// contractSpans calcula quando cada versão de contrato valeu: a versão v
// vale do início (ou do dia em que foi gravada, se substituiu outra) até o
// dia anterior à gravação da seguinte, ao encerramento ou ao fim.
func (s *Service) contractSpans(ctx context.Context) ([]span, error) {
	schools, err := s.schools.ListSchools(ctx)
	if err != nil {
		return nil, err
	}
	var out []span
	for _, sc := range schools {
		versions, err := s.contracts.ContractVersions(ctx, sc.ID)
		if err != nil {
			return nil, err
		}
		// ContractVersions vem do mais novo para o mais antigo; o "próximo"
		// de uma versão substituída é a gravada logo depois dela.
		for i, v := range versions {
			from := v.StartsOn
			if v.Version > 1 {
				if d := v.CreatedAt.In(statementZone).Format(time.DateOnly); d > from {
					from = d
				}
			}
			to := v.EndsOn
			switch v.Status {
			case contract.StatusReplaced:
				if i > 0 {
					to = dayBefore(versions[i-1].CreatedAt.In(statementZone).Format(time.DateOnly))
				}
			case contract.StatusEnded:
				if v.EndedOn != "" && v.EndedOn < to {
					to = v.EndedOn
				}
			}
			if to >= from {
				out = append(out, span{school: sc.ID, from: from, to: to, monthly: v.MonthlyCents})
			}
		}
	}
	return out, nil
}

func dayBefore(d string) string {
	t, err := time.Parse(time.DateOnly, d)
	if err != nil {
		return d
	}
	return t.AddDate(0, 0, -1).Format(time.DateOnly)
}

// mrrOn soma por escola a mensalidade vigente no dia (a versão mais nova que cobre o dia).
func mrrOn(spans []span, day string) map[string]int64 {
	out := map[string]int64{}
	for _, sp := range spans {
		if sp.from <= day && day <= sp.to {
			out[sp.school] = sp.monthly
		}
	}
	return out
}

func sum(m map[string]int64) int64 {
	var t int64
	for _, v := range m {
		t += v
	}
	return t
}

// FinanceOverview calcula os indicadores (D-13) de todas as escolas.
func (s *Service) FinanceOverview(ctx context.Context) (FinanceIndicators, error) {
	return s.FinanceOverviewFor(ctx, nil)
}

// FinanceOverviewFor calcula os indicadores só das escolas aceitas por
// include (nil = todas), para os filtros do dashboard.
func (s *Service) FinanceOverviewFor(ctx context.Context, include func(schoolID string) bool) (FinanceIndicators, error) {
	if include == nil {
		include = func(string) bool { return true }
	}
	var fi FinanceIndicators
	if err := s.contractStore(); err != nil {
		return fi, err
	}
	today := s.today()
	now, _ := time.ParseInLocation(time.DateOnly, today, statementZone)
	all, err := s.contractSpans(ctx)
	if err != nil {
		return fi, err
	}
	spans := all[:0:0]
	for _, sp := range all {
		if include(sp.school) {
			spans = append(spans, sp)
		}
	}
	current := mrrOn(spans, today)
	fi.MRRCents = sum(current)
	fi.ARRCents = fi.MRRCents * 12

	// Organizações pagantes: com ao menos uma escola com MRR > 0.
	orgOf, err := s.SchoolOrganizations(ctx)
	if err != nil {
		return fi, err
	}
	paying := map[string]bool{}
	for sid, v := range current {
		if v <= 0 {
			continue
		}
		key := orgOf[sid]
		if key == "" {
			key = "escola:" + sid
		}
		paying[key] = true
	}
	fi.PayingOrgs = len(paying)
	if fi.PayingOrgs > 0 {
		fi.TicketCents = fi.MRRCents / int64(fi.PayingOrgs)
	}

	// Churn de receita do mês: perda (cancelamento ou redução) sobre o MRR
	// do último dia do mês anterior.
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, statementZone)
	prevEnd := monthStart.AddDate(0, 0, -1).Format(time.DateOnly)
	before := mrrOn(spans, prevEnd)
	for sid, v := range before {
		if after := current[sid]; after < v {
			fi.ChurnCents += v - after
		}
	}
	if b := sum(before); b > 0 {
		fi.ChurnPercent = float64(fi.ChurnCents) * 100 / float64(b)
	}

	for i := 11; i >= 0; i-- {
		end := monthStart.AddDate(0, -i+1, -1)
		day := end.Format(time.DateOnly)
		if day > today {
			day = today
		}
		fi.Series = append(fi.Series, MonthValue{Month: end.Format("2006-01"), Cents: sum(mrrOn(spans, day))})
	}

	books, err := s.books(ctx)
	if err != nil {
		return fi, err
	}
	month := now.Format("2006-01")
	in30 := now.AddDate(0, 0, 30).Format(time.DateOnly)
	for sid, b := range books {
		if !include(sid) {
			continue
		}
		late := false
		for _, st := range b.States {
			if st.Cancelled() {
				continue
			}
			if st.Period == month {
				fi.BilledMonthCents += st.AmountCents - st.AdjustedCents
			}
			switch st.Status {
			case contract.ChargeOverdue:
				fi.OverdueCents += st.BalanceCents
				fi.OverdueCount++
				late = true
			case contract.ChargeDue:
				if st.DueOn <= in30 {
					fi.UpcomingCents += st.BalanceCents
					fi.UpcomingCount++
				}
			}
		}
		if late {
			fi.OverdueSchool++
		}
		for _, e := range b.Entries {
			if e.Kind == contract.EntryPayment && b.Active(e) && len(e.On) >= 7 && e.On[:7] == month {
				fi.ReceivedMonthCents += e.AmountCents
			}
		}
	}
	list, err := s.contracts.CurrentContracts(ctx)
	if err != nil {
		return fi, err
	}
	for _, c := range list {
		if !include(c.SchoolID) {
			continue
		}
		switch {
		case c.Expired(today):
			fi.ExpiredContracts++
		case c.Expiring(today):
			fi.ExpiringContracts++
		}
	}
	return fi, nil
}
