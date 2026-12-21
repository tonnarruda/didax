package backoffice

import (
	"context"
	"github.com/tonnarruda/didax/backend/internal/domain/modelprice"
	"sort"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Gastos de IA do mês, em reais: tudo o que foi consumido no modelo, aberto
// por funcionalidade, modelo, escola, pessoa e dia, com as falhas e os
// estornos. O custo vem das chamadas reais (preço de lista em US$) e é
// convertido pela cotação do cadastro de câmbio em vigor em cada dia. Os
// totais são a soma das linhas já convertidas, então batem.

// SpendLine é um recorte do gasto.
type SpendLine struct {
	Calls  int // chamadas ao modelo, com ou sem sucesso
	Errors int // das quais falharam
	Tokens usage.Tokens
	// CostMicroUSD e CostCents: custo total; ErrorCost*: a parte das
	// chamadas que falharam (fica com a Didax, a escola não paga).
	CostMicroUSD      int64
	CostCents         int64
	ErrorCostMicroUSD int64
	ErrorCostCents    int64
	// Unpriced: chamadas de modelo fora da tabela de preços (custo não somado).
	Unpriced int
}

func (l *SpendLine) add(d ports.AIUsageDay, rate int64) {
	l.Calls += d.Count
	l.Errors += d.Errors
	l.Tokens = l.Tokens.Add(d.Tokens)
	l.CostMicroUSD += d.CostMicroUSD
	l.CostCents += costCents(d.CostMicroUSD, rate)
	l.ErrorCostMicroUSD += d.ErrorCostMicroUSD
	l.ErrorCostCents += costCents(d.ErrorCostMicroUSD, rate)
	l.Unpriced += d.Unpriced
}

// FeatureSpend é o gasto de uma funcionalidade.
type FeatureSpend struct {
	Feature usage.Feature
	SpendLine
}

// ModelSpend é o gasto de um modelo, com o que o cache poupou.
type ModelSpend struct {
	Model string
	SpendLine
	CacheSavingMicroUSD int64
	CacheSavingCents    int64
}

// SchoolSpend é o gasto de uma escola, contra o valor do contrato.
type SchoolSpend struct {
	SchoolID   string
	SchoolName string
	SpendLine
	// RevenueCents é o valor mensal do contrato vigente (0 sem contrato).
	RevenueCents int64
	// SharePct é o custo de IA ÷ valor mensal do contrato, em %; 0 sem contrato.
	SharePct   int
	TopFeature usage.Feature
}

// PersonSpend é o gasto de uma pessoa da escola filtrada.
type PersonSpend struct {
	UserID string
	Name   string
	Role   string
	SpendLine
	TopFeature usage.Feature
}

// DaySpend é o gasto de um dia.
type DaySpend struct {
	Day       string
	Calls     int
	CostCents int64
}

// AISpend é a aba Gastos da página IA.
type AISpend struct {
	Period  string
	Current bool
	Periods []string
	// SchoolID filtra tudo por uma escola; vazio = todas.
	SchoolID   string
	SchoolName string
	// BRLPerUSDCents é a cotação do cadastro no fim do mês (ou hoje).
	BRLPerUSDCents int64
	Total          SpendLine
	// RevenueCents soma o valor mensal dos contratos das escolas no recorte.
	RevenueCents int64
	// ProjectionCents: no mês corrente, o custo projetado até o fim do mês
	// pelo ritmo dos dias já passados. 0 em mês fechado.
	ProjectionCents int64
	DaysElapsed     int
	DaysInMonth     int
	Features        []FeatureSpend
	Models          []ModelSpend
	Schools         []SchoolSpend
	People          []PersonSpend
	Days            []DaySpend
}

// AISpend monta os gastos do mês. period vazio é o corrente; schoolID vazio
// é todas as escolas.
func (s *Service) AISpend(ctx context.Context, period, schoolID string) (*AISpend, error) {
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
	out := &AISpend{Period: period, Current: period == periods[0], Periods: periods, SchoolID: schoolID,
		BRLPerUSDCents: defaultBRLPerUSDCents}
	// Câmbio do cadastro (§3.6): cada dia é convertido pela cotação em vigor
	// nele; dias antes da primeira cotação, pelo padrão.
	sched, err := s.fxSchedule(ctx)
	if err != nil {
		return nil, err
	}
	refDay := period + "-31"
	if out.Current {
		refDay = s.today()
	}
	if shown, ok := sched.On(refDay); ok {
		out.BRLPerUSDCents = shown.BRLPerUSDCents
	}

	list, err := s.schools.ListSchools(ctx)
	if err != nil {
		return nil, err
	}
	schools := map[string]*SchoolSpend{}
	for _, sc := range list {
		if schoolID != "" && sc.ID != schoolID {
			continue
		}
		line := &SchoolSpend{SchoolID: sc.ID, SchoolName: sc.Name}
		if s.contracts != nil {
			c, err := s.contracts.CurrentContract(ctx, sc.ID)
			switch {
			case err == nil:
				line.RevenueCents = c.MonthlyCents
			case lessonplan.CodeOf(err) != lessonplan.CodeNotFound:
				return nil, err
			}
		}
		schools[sc.ID] = line
		out.RevenueCents += line.RevenueCents
	}
	if schoolID != "" {
		sc, ok := schools[schoolID]
		if !ok {
			return nil, lessonplan.NotFound("escola não encontrada")
		}
		out.SchoolName = sc.SchoolName
	}
	// Escola que saiu da lista mas gastou no mês continua contando.
	school := func(id string) *SchoolSpend {
		l := schools[id]
		if l == nil {
			l = &SchoolSpend{SchoolID: id, SchoolName: id}
			schools[id] = l
		}
		return l
	}

	features := map[usage.Feature]*FeatureSpend{}
	feature := func(f usage.Feature) *FeatureSpend {
		if features[f] == nil {
			features[f] = &FeatureSpend{Feature: f}
		}
		return features[f]
	}
	models := map[string]*ModelSpend{}
	people := map[string]*PersonSpend{}
	person := func(id string) *PersonSpend {
		if people[id] == nil {
			people[id] = &PersonSpend{UserID: id}
		}
		return people[id]
	}
	days := map[string]*DaySpend{}
	schoolFeature := map[string]map[usage.Feature]int64{}
	personFeature := map[string]map[usage.Feature]int64{}
	bump := func(m map[string]map[usage.Feature]int64, k string, f usage.Feature, v int64) {
		if m[k] == nil {
			m[k] = map[usage.Feature]int64{}
		}
		m[k][f] += v
	}

	book, err := s.PriceBook(ctx)
	if err != nil {
		return nil, err
	}
	if s.usage != nil {
		rows, err := s.usage.AIUsageSince(ctx, period+"-01")
		if err != nil {
			return nil, err
		}
		for _, d := range rows {
			if !strings.HasPrefix(d.Day, period) || (schoolID != "" && d.TenantID != schoolID) {
				continue
			}
			sc := school(d.TenantID)
			r := rateOn(sched, d.Day, defaultBRLPerUSDCents)
			out.Total.add(d, r)
			sc.add(d, r)
			feature(d.Feature).add(d, r)
			m := models[d.Model]
			if m == nil {
				m = &ModelSpend{Model: d.Model}
				models[d.Model] = m
			}
			m.add(d, r)
			if saving, ok := cacheSaving(book, d); ok {
				m.CacheSavingMicroUSD += saving
				m.CacheSavingCents += costCents(saving, r)
			}
			day := days[d.Day]
			if day == nil {
				day = &DaySpend{Day: d.Day}
				days[d.Day] = day
			}
			day.Calls += d.Count
			day.CostCents += costCents(d.CostMicroUSD, r)
			bump(schoolFeature, d.TenantID, d.Feature, d.CostMicroUSD)
			if schoolID != "" {
				person(d.UserID).add(d, r)
				bump(personFeature, d.UserID, d.Feature, d.CostMicroUSD)
			}
		}
	}

	if schoolID != "" {
		users, err := s.users.ListUsersByTenant(ctx, schoolID)
		if err != nil {
			return nil, err
		}
		for _, u := range users {
			if p, ok := people[u.ID]; ok {
				p.Name, p.Role = u.Name, string(u.Role)
			}
		}
	}

	for _, f := range features {
		out.Features = append(out.Features, *f)
	}
	sort.Slice(out.Features, func(i, j int) bool {
		a, b := out.Features[i], out.Features[j]
		if a.CostMicroUSD != b.CostMicroUSD {
			return a.CostMicroUSD > b.CostMicroUSD
		}
		return a.Feature < b.Feature
	})
	for _, m := range models {
		out.Models = append(out.Models, *m)
	}
	sort.Slice(out.Models, func(i, j int) bool {
		a, b := out.Models[i], out.Models[j]
		if a.CostMicroUSD != b.CostMicroUSD {
			return a.CostMicroUSD > b.CostMicroUSD
		}
		return a.Model < b.Model
	})
	for id, sc := range schools {
		sc.TopFeature = topFeature(schoolFeature[id])
		sc.SharePct = sharePct(sc.CostCents, sc.RevenueCents)
		out.Schools = append(out.Schools, *sc)
	}
	sort.Slice(out.Schools, func(i, j int) bool {
		a, b := out.Schools[i], out.Schools[j]
		if a.CostMicroUSD != b.CostMicroUSD {
			return a.CostMicroUSD > b.CostMicroUSD
		}
		return a.SchoolName < b.SchoolName
	})
	for id, p := range people {
		p.TopFeature = topFeature(personFeature[id])
		out.People = append(out.People, *p)
	}
	sort.Slice(out.People, func(i, j int) bool {
		a, b := out.People[i], out.People[j]
		if a.CostMicroUSD != b.CostMicroUSD {
			return a.CostMicroUSD > b.CostMicroUSD
		}
		return a.Name < b.Name
	})
	for _, d := range days {
		out.Days = append(out.Days, *d)
	}
	sort.Slice(out.Days, func(i, j int) bool { return out.Days[i].Day < out.Days[j].Day })

	start, _ := time.ParseInLocation("2006-01", period, statementZone)
	out.DaysInMonth = start.AddDate(0, 1, -1).Day()
	if out.Current {
		out.DaysElapsed = now.In(statementZone).Day()
		out.ProjectionCents = out.Total.CostCents * int64(out.DaysInMonth) / int64(out.DaysElapsed)
	} else {
		out.DaysElapsed = out.DaysInMonth
	}
	return out, nil
}

// topFeature é a funcionalidade de maior custo; vazio sem custo.
func topFeature(m map[usage.Feature]int64) usage.Feature {
	var top usage.Feature
	var best int64
	for f, c := range m {
		if c > best || (c == best && c > 0 && f < top) {
			top, best = f, c
		}
	}
	return top
}

// cacheSaving é a economia do cache pelo preço do dia no cadastro; sem
// cadastro (testes), pela tabela do código.
func cacheSaving(book modelprice.Book, d ports.AIUsageDay) (int64, bool) {
	if book.Empty() {
		return usage.CacheSavingMicroUSD(d.Model, d.Tokens)
	}
	provider := d.Provider
	if provider == "" {
		provider = DefaultAIProvider
	}
	return book.CacheSaving(provider, d.Model, d.Day, d.Tokens)
}

// sharePct é cost ÷ revenue em %, arredondado; 0 sem receita.
func sharePct(cost, revenue int64) int {
	if revenue <= 0 {
		return 0
	}
	return int((cost*100 + revenue/2) / revenue)
}
