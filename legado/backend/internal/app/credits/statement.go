package credits

import (
	"context"
	"regexp"
	"sort"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

// statementMonths é quantos meses o extrato oferece para escolha.
const statementMonths = 24

var periodRe = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])$`)

// Statement é o extrato de créditos de uma escola num mês, para o backoffice
// entregar à escola: resumo, uso por pessoa e por funcionalidade e as
// movimentações. Só créditos: nenhum valor em dinheiro.
type Statement struct {
	Period    string
	Current   bool
	Allowance int // franquia do mês

	// Uso líquido do mês (usos menos devoluções), pela origem do crédito.
	Used          int
	FromAllowance int
	FromPackages  int
	Overage       int // modo sombra: uso registrado sem saldo
	Refunded      int
	Uses          int // quantidade de usos (linhas de uso), sem contar devoluções

	Granted  int // créditos liberados em pacotes no mês
	Adjusted int // ajustes do Didax no mês (saem dos pacotes)

	ByUser    []StatementUser
	ByFeature []StatementFeature
	Entries   []credits.Entry // em ordem cronológica
	Names     map[string]string

	// Periods são os meses que podem ser escolhidos, do mais recente ao mais antigo.
	Periods []string
}

// StatementUser é o uso de uma pessoa no mês.
type StatementUser struct {
	UserID  string
	Name    string
	Role    string
	Credits int
	Uses    int
}

// StatementFeature é o uso de uma funcionalidade no mês.
type StatementFeature struct {
	Feature usage.Feature
	Credits int
	Uses    int
}

// Statement monta o extrato da escola no mês (AAAA-MM; vazio = mês atual).
// Os nomes saem do cadastro, em qualquer mês, mesmo de quem saiu da escola.
func (s *Service) Statement(ctx context.Context, tenantID, period string) (Statement, error) {
	sch, err := s.schools.FindSchool(ctx, tenantID)
	if err != nil {
		return Statement{}, err
	}
	now := s.clock.Now()
	current := credits.Period(now)
	if period == "" {
		period = current
	}
	if !periodRe.MatchString(period) || period > current {
		return Statement{}, lessonplan.Invalid("mês inválido: use AAAA-MM, até o mês atual",
			lessonplan.FieldError{Field: "period", Reason: "invalid"})
	}
	out := Statement{Period: period, Current: period == current, Names: map[string]string{}}

	monthly, _ := sch.CreditsAt(current)
	if out.Current {
		p, err := s.syncPeriod(ctx, tenantID, monthly)
		if err != nil {
			return Statement{}, err
		}
		out.Allowance = p.Allowance
	} else {
		states, err := s.store.ListCreditPeriods(ctx, period)
		if err != nil {
			return Statement{}, err
		}
		for _, p := range states {
			if p.TenantID == tenantID {
				out.Allowance = p.Allowance
			}
		}
	}

	entries, err := s.store.ListCreditEntriesInPeriod(ctx, tenantID, period)
	if err != nil {
		return Statement{}, err
	}
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].At.Before(entries[j].At) })
	out.Entries = entries

	type agg struct{ credits, uses int }
	byUser := map[string]*agg{}
	byFeature := map[usage.Feature]*agg{}
	add := func(e credits.Entry, n, uses int) {
		if byUser[e.UserID] == nil {
			byUser[e.UserID] = &agg{}
		}
		byUser[e.UserID].credits += n
		byUser[e.UserID].uses += uses
		if byFeature[e.Feature] == nil {
			byFeature[e.Feature] = &agg{}
		}
		byFeature[e.Feature].credits += n
		byFeature[e.Feature].uses += uses
	}
	for _, e := range entries {
		switch e.Kind {
		case credits.KindDebit, credits.KindOverage:
			out.Used += e.Credits
			out.Uses++
			switch {
			case e.Kind == credits.KindOverage || e.Source == credits.SourceOverage:
				out.Overage += e.Credits
			case e.Source == credits.SourceAllowance || e.Source == "":
				out.FromAllowance += e.Credits
			default:
				out.FromPackages += e.Credits
			}
			add(e, e.Credits, 1)
		case credits.KindRefund:
			out.Used -= e.Credits
			out.Refunded += e.Credits
			switch {
			case e.Source == credits.SourceOverage:
				out.Overage -= e.Credits
			case e.Source == credits.SourceAllowance || e.Source == "":
				out.FromAllowance -= e.Credits
			default:
				out.FromPackages -= e.Credits
			}
			add(e, -e.Credits, 0)
		case credits.KindGrant:
			out.Granted += e.Credits
		case credits.KindAdjust:
			out.Adjusted += e.Credits
		}
	}

	roles := map[string]string{}
	if s.users != nil {
		if list, err := s.users.ListUsersByTenant(ctx, tenantID); err == nil {
			for _, u := range list {
				out.Names[u.ID] = u.Name
				roles[u.ID] = string(u.Role)
			}
		}
	}
	for id, a := range byUser {
		if a.credits == 0 && a.uses == 0 {
			continue
		}
		out.ByUser = append(out.ByUser, StatementUser{UserID: id, Name: out.Names[id], Role: roles[id], Credits: a.credits, Uses: a.uses})
	}
	sort.Slice(out.ByUser, func(i, j int) bool {
		if out.ByUser[i].Credits != out.ByUser[j].Credits {
			return out.ByUser[i].Credits > out.ByUser[j].Credits
		}
		return out.ByUser[i].Name < out.ByUser[j].Name
	})
	for f, a := range byFeature {
		if a.credits == 0 && a.uses == 0 {
			continue
		}
		out.ByFeature = append(out.ByFeature, StatementFeature{Feature: f, Credits: a.credits, Uses: a.uses})
	}
	sort.Slice(out.ByFeature, func(i, j int) bool {
		if out.ByFeature[i].Credits != out.ByFeature[j].Credits {
			return out.ByFeature[i].Credits > out.ByFeature[j].Credits
		}
		return out.ByFeature[i].Feature < out.ByFeature[j].Feature
	})

	out.Periods = statementPeriods(sch.CreatedAt, now)
	return out, nil
}

// statementPeriods lista os meses desde o cadastro da escola (no máximo
// statementMonths), do mais recente ao mais antigo.
func statementPeriods(created, now time.Time) []string {
	first := credits.Period(created)
	if created.IsZero() {
		first = ""
	}
	out := []string{}
	p := credits.Period(now)
	for i := 0; i < statementMonths && p >= first; i++ {
		out = append(out, p)
		p = credits.PreviousPeriod(p)
	}
	return out
}
