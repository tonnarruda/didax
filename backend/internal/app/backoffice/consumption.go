package backoffice

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

// Consumo por escola num mês: créditos cobrados contra o custo real na
// Anthropic (complementa CR-13 e CR-15, que só cruzam por funcionalidade).

// maxConsumptionMonths é quantos meses para trás o operador pode consultar.
const maxConsumptionMonths = 12

// SchoolConsumption é uma escola no mês.
type SchoolConsumption struct {
	SchoolID   string
	SchoolName string
	Mode       school.CreditsMode
	Allowance  int // franquia do mês (0: sem franquia ou período não criado)
	Used       int // gasto da franquia
	// Available é o que a escola ainda pode gastar no mês corrente (sobra da
	// franquia + pacotes válidos), a parte dela no comprometido do saldo da
	// Anthropic. 0 em mês fechado.
	Available int
	// Créditos extras: pacotes válidos no mês corrente (0 em mês fechado).
	// ExtraCredits é o total concedido; ExtraRemaining, o que ainda resta.
	ExtraCredits   int
	ExtraRemaining int
	// Credits é o cobrado no mês de qualquer origem (franquia, pacotes e
	// excedente do modo sombra), já descontadas as devoluções.
	Credits      int
	FromPackages int // parte de Credits que saiu de pacotes
	Overage      int // parte de Credits registrada como excedente (modo sombra)
	Percent      int // Used ÷ Allowance (0 sem franquia)
	Calls        int
	CostMicroUSD int64 // custo real em ai_calls
	Unpriced     int   // chamadas sem preço na tabela (custo não somado)
	// MicroUSDPerCred é o custo real de 1 crédito; 0 sem crédito cobrado.
	MicroUSDPerCred int64
	// Flag igual à calibração: "prejuizo", "folga", "sem_cobranca" ou vazio.
	Flag       string
	TopFeature usage.Feature // funcionalidade de maior custo; vazio sem custo
	TopCost    int64
}

// CreditsConsumption é a aba "Consumo por escola" do backoffice.
type CreditsConsumption struct {
	Period       string
	Current      bool // o mês consultado é o corrente
	Periods      []string
	Schools      []SchoolConsumption // maior custo primeiro
	CostMicroUSD int64
	Credits      int
	Calls        int
	Unpriced     int
	// Spent7dMicroUSD é o gasto dos últimos 7 dias até hoje (todas as
	// escolas, qualquer que seja o mês consultado), base da previsão de
	// esgotamento do saldo da Anthropic.
	Spent7dMicroUSD int64
}

// ConsumptionPeriods devolve os meses consultáveis, o corrente primeiro.
func ConsumptionPeriods(now time.Time) []string {
	out := make([]string, 0, maxConsumptionMonths)
	p := credits.Period(now)
	for i := 0; i < maxConsumptionMonths && p != ""; i++ {
		out = append(out, p)
		p = credits.PreviousPeriod(p)
	}
	return out
}

// CreditsConsumption cruza, por escola, os créditos cobrados no mês com o
// custo real das chamadas. period vazio é o mês corrente.
func (s *Service) CreditsConsumption(ctx context.Context, period string) (*CreditsConsumption, error) {
	if err := s.needCredits(); err != nil {
		return nil, err
	}
	now := s.clock.Now()
	periods := ConsumptionPeriods(now)
	period = strings.TrimSpace(period)
	if period == "" {
		period = periods[0]
	}
	valid := false
	for _, p := range periods {
		valid = valid || p == period
	}
	if !valid {
		return nil, lessonplan.Invalid("mês inválido: use AAAA-MM dos últimos 12 meses",
			lessonplan.FieldError{Field: "period", Reason: "invalid"})
	}
	out := &CreditsConsumption{Period: period, Current: period == periods[0], Periods: periods, Schools: []SchoolConsumption{}}

	list, err := s.schools.ListSchools(ctx)
	if err != nil {
		return nil, err
	}
	lines := make(map[string]*SchoolConsumption, len(list))
	order := make([]string, 0, len(list))
	for _, sc := range list {
		_, mode := sc.Credits()
		lines[sc.ID] = &SchoolConsumption{SchoolID: sc.ID, SchoolName: sc.Name, Mode: mode}
		order = append(order, sc.ID)
	}
	// Escola que sumiu da lista mas tem uso no mês continua contando.
	get := func(id string) *SchoolConsumption {
		l := lines[id]
		if l == nil {
			l = &SchoolConsumption{SchoolID: id, SchoolName: id}
			lines[id] = l
			order = append(order, id)
		}
		return l
	}

	if out.Current {
		// O mês corrente sincroniza o período (franquia atual da escola),
		// como o saldo de cada escola faz.
		for _, sc := range list {
			b, err := s.credits.Balance(ctx, sc.ID)
			if err != nil {
				return nil, err
			}
			l := lines[sc.ID]
			l.Allowance, l.Used, l.Available = b.Allowance, b.Used, b.Available
			for _, g := range b.Grants {
				l.ExtraCredits += g.Credits
				l.ExtraRemaining += g.Remaining
			}
		}
	} else {
		states, err := s.credits.Periods(ctx, period)
		if err != nil {
			return nil, err
		}
		for _, p := range states {
			l := get(p.TenantID)
			l.Allowance, l.Used = p.Allowance, p.Used
		}
	}

	entries, err := s.credits.EntriesSince(ctx, period)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if e.Period != period {
			continue
		}
		sign := 0
		switch e.Kind {
		case credits.KindDebit, credits.KindOverage:
			sign = 1
		case credits.KindRefund:
			sign = -1
		default:
			continue
		}
		l := get(e.TenantID)
		n := sign * e.Credits
		l.Credits += n
		switch {
		case e.Kind == credits.KindOverage || e.Source == credits.SourceOverage:
			l.Overage += n
		case e.Source != credits.SourceAllowance && e.Source != "":
			l.FromPackages += n
		}
	}

	features := map[string]map[usage.Feature]int64{}
	if s.usage != nil {
		// O ritmo dos últimos 7 dias é sempre o de hoje (a previsão é sobre o
		// saldo atual), qualquer que seja o mês consultado.
		since := period + "-01"
		from7 := usage.DaysBack(now, 6)
		if from7 < since {
			since = from7
		}
		days, err := s.usage.AIUsageSince(ctx, since)
		if err != nil {
			return nil, err
		}
		for _, d := range days {
			if d.Day >= from7 {
				out.Spent7dMicroUSD += d.CostMicroUSD
			}
			if !strings.HasPrefix(d.Day, period) {
				continue
			}
			l := get(d.TenantID)
			l.Calls += d.Count
			l.CostMicroUSD += d.CostMicroUSD
			l.Unpriced += d.Unpriced
			if features[d.TenantID] == nil {
				features[d.TenantID] = map[usage.Feature]int64{}
			}
			features[d.TenantID][d.Feature] += d.CostMicroUSD
		}
	}

	for _, id := range order {
		l := lines[id]
		if l.Allowance > 0 {
			l.Percent = percentOf(l.Used, l.Allowance)
		}
		for f, c := range features[id] {
			if c > l.TopCost || (c == l.TopCost && c > 0 && f < l.TopFeature) {
				l.TopFeature, l.TopCost = f, c
			}
		}
		l.MicroUSDPerCred, l.Flag = calibrationFlag(l.Credits, l.CostMicroUSD)
		out.CostMicroUSD += l.CostMicroUSD
		out.Credits += l.Credits
		out.Calls += l.Calls
		out.Unpriced += l.Unpriced
		out.Schools = append(out.Schools, *l)
	}
	sort.SliceStable(out.Schools, func(i, j int) bool {
		a, b := out.Schools[i], out.Schools[j]
		if a.CostMicroUSD != b.CostMicroUSD {
			return a.CostMicroUSD > b.CostMicroUSD
		}
		if a.Percent != b.Percent {
			return a.Percent > b.Percent
		}
		return a.SchoolName < b.SchoolName
	})
	return out, nil
}

func percentOf(used, allowance int) int {
	return int((int64(used)*100 + int64(allowance)/2) / int64(allowance))
}
