package backoffice

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

// Uso justo de IA (SPEC-022 UJ-02, UJ-03): custo real por pessoa e por
// escola no mês, com alerta para quem passou do limite. Só informa: quem
// bloqueia é o modo de créditos da escola (UJ-01, piloto em sombra).

// FairUseFeature é o custo de uma funcionalidade para uma pessoa.
type FairUseFeature struct {
	Feature      usage.Feature
	Calls        int
	CostMicroUSD int64
}

// FairUsePerson é uma pessoa com uso de IA no mês.
type FairUsePerson struct {
	SchoolID, SchoolName string
	UserID, Name         string
	Role                 lessonplan.Role
	Calls, Unpriced      int
	CostMicroUSD         int64
	// Features vem do maior custo para o menor.
	Features []FairUseFeature
	// Over: passou do limite do alerta.
	Over bool
}

// FairUseSchool é o total de uma escola no mês.
type FairUseSchool struct {
	SchoolID, SchoolName string
	Calls                int
	CostMicroUSD         int64
	People, Over         int
}

// FairUseReport é a aba "Uso justo" do backoffice.
type FairUseReport struct {
	Period            string
	Current           bool
	Periods           []string
	ThresholdMicroUSD int64
	// People vem do maior custo para o menor; os acima do limite primeiro.
	People       []FairUsePerson
	Schools      []FairUseSchool
	CostMicroUSD int64
	Calls        int
}

// FairUseThreshold é o limite em vigor: o configurado ou o padrão.
func (s *Service) FairUseThreshold(ctx context.Context) (int64, error) {
	if s.fairUse == nil {
		return usage.DefaultFairUseMicroUSD, nil
	}
	v, err := s.fairUse.FairUseThreshold(ctx)
	if err != nil {
		return 0, err
	}
	if v <= 0 {
		return usage.DefaultFairUseMicroUSD, nil
	}
	return v, nil
}

// SetFairUseThreshold troca o limite do alerta, com auditoria (UJ-02).
func (s *Service) SetFairUseThreshold(ctx context.Context, microUSD int64) error {
	if s.fairUse == nil {
		return lessonplan.Internal("configuração de uso justo indisponível", nil)
	}
	if microUSD < 1_000_000 || microUSD > usage.MaxFairUseMicroUSD {
		return lessonplan.Invalid("o limite do alerta deve ficar entre US$ 1 e US$ 10.000 por mês",
			lessonplan.FieldError{Field: "threshold_usd", Reason: "out_of_range"})
	}
	before, err := s.FairUseThreshold(ctx)
	if err != nil {
		return err
	}
	if err := s.fairUse.SetFairUseThreshold(ctx, microUSD, s.clock.Now()); err != nil {
		return err
	}
	if before == microUSD {
		return nil
	}
	return s.record(ctx, operator.ActionFairUseLimit, "", "uso_justo",
		fmt.Sprintf("alerta de uso justo: %s → %s por mês", usdLabel(before), usdLabel(microUSD)))
}

func usdLabel(micro int64) string {
	return "US$ " + strings.Replace(fmt.Sprintf("%.2f", float64(micro)/1e6), ".", ",", 1)
}

// FairUse junta o custo real do mês por pessoa e por escola. period vazio é
// o mês corrente; vale a mesma janela de 12 meses do consumo.
func (s *Service) FairUse(ctx context.Context, period string) (*FairUseReport, error) {
	if s.usage == nil {
		return nil, lessonplan.Internal("uso de IA indisponível", nil)
	}
	periods := ConsumptionPeriods(s.clock.Now())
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
	threshold, err := s.FairUseThreshold(ctx)
	if err != nil {
		return nil, err
	}
	out := &FairUseReport{Period: period, Current: period == periods[0], Periods: periods, ThresholdMicroUSD: threshold,
		People: []FairUsePerson{}, Schools: []FairUseSchool{}}

	days, err := s.usage.AIUsageSince(ctx, period+"-01")
	if err != nil {
		return nil, err
	}
	people := map[fairUseKey]*FairUsePerson{}
	features := map[fairUseKey]map[usage.Feature]*FairUseFeature{}
	for _, d := range days {
		if !strings.HasPrefix(d.Day, period) {
			continue
		}
		k := fairUseKey{d.TenantID, d.UserID}
		p := people[k]
		if p == nil {
			p = &FairUsePerson{SchoolID: d.TenantID, UserID: d.UserID}
			people[k] = p
			features[k] = map[usage.Feature]*FairUseFeature{}
		}
		p.Calls += d.Count
		p.Unpriced += d.Unpriced
		p.CostMicroUSD += d.CostMicroUSD
		f := features[k][d.Feature]
		if f == nil {
			f = &FairUseFeature{Feature: d.Feature}
			features[k][d.Feature] = f
		}
		f.Calls += d.Count
		f.CostMicroUSD += d.CostMicroUSD
	}

	names, err := s.fairUseNames(ctx, people)
	if err != nil {
		return nil, err
	}
	schools := map[string]*FairUseSchool{}
	for k, p := range people {
		n := names[k.tenant]
		p.SchoolName = n.school
		if u, ok := n.users[k.user]; ok {
			p.Name, p.Role = u.name, u.role
		}
		switch {
		case p.Name != "":
		case k.user == "":
			p.Name = "Sem usuário marcado"
		default:
			p.Name = k.user
		}
		for _, f := range features[k] {
			p.Features = append(p.Features, *f)
		}
		sort.Slice(p.Features, func(i, j int) bool {
			if p.Features[i].CostMicroUSD != p.Features[j].CostMicroUSD {
				return p.Features[i].CostMicroUSD > p.Features[j].CostMicroUSD
			}
			return p.Features[i].Feature < p.Features[j].Feature
		})
		p.Over = p.CostMicroUSD > threshold
		sc := schools[k.tenant]
		if sc == nil {
			sc = &FairUseSchool{SchoolID: k.tenant, SchoolName: p.SchoolName}
			schools[k.tenant] = sc
		}
		sc.Calls += p.Calls
		sc.CostMicroUSD += p.CostMicroUSD
		sc.People++
		if p.Over {
			sc.Over++
		}
		out.Calls += p.Calls
		out.CostMicroUSD += p.CostMicroUSD
		out.People = append(out.People, *p)
	}
	sort.Slice(out.People, func(i, j int) bool {
		a, b := out.People[i], out.People[j]
		if a.CostMicroUSD != b.CostMicroUSD {
			return a.CostMicroUSD > b.CostMicroUSD
		}
		if a.SchoolName != b.SchoolName {
			return a.SchoolName < b.SchoolName
		}
		return a.Name < b.Name
	})
	for _, sc := range schools {
		out.Schools = append(out.Schools, *sc)
	}
	sort.Slice(out.Schools, func(i, j int) bool {
		if out.Schools[i].CostMicroUSD != out.Schools[j].CostMicroUSD {
			return out.Schools[i].CostMicroUSD > out.Schools[j].CostMicroUSD
		}
		return out.Schools[i].SchoolName < out.Schools[j].SchoolName
	})
	return out, nil
}

type fairUseKey struct{ tenant, user string }

type fairUseUser struct {
	name string
	role lessonplan.Role
}

type fairUseSchoolNames struct {
	school string
	users  map[string]fairUseUser
}

// fairUseNames lê o nome da escola e das pessoas com uso. Escola que sumiu do
// cadastro aparece pelo ID: o custo dela continua contando.
func (s *Service) fairUseNames(ctx context.Context, people map[fairUseKey]*FairUsePerson) (map[string]fairUseSchoolNames, error) {
	out := map[string]fairUseSchoolNames{}
	list, err := s.schools.ListSchools(ctx)
	if err != nil {
		return nil, err
	}
	known := map[string]string{}
	for _, sc := range list {
		known[sc.ID] = sc.Name
	}
	for k := range people {
		if _, done := out[k.tenant]; done {
			continue
		}
		n := fairUseSchoolNames{school: k.tenant, users: map[string]fairUseUser{}}
		if name, ok := known[k.tenant]; ok {
			n.school = name
		}
		if s.users != nil {
			users, err := s.users.ListUsersByTenant(ctx, k.tenant)
			if err != nil {
				return nil, err
			}
			for _, u := range users {
				n.users[u.ID] = fairUseUser{name: u.Name, role: u.Role}
			}
		}
		out[k.tenant] = n
	}
	return out, nil
}
