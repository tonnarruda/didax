package backoffice

import (
	"context"
	"sort"
	"time"

	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Janelas do painel (BO-15).
const (
	ExpiringWindow     = 72 * time.Hour
	ActiveWindowDays   = 7
	AIChartDays        = 30
	LowActivationLimit = 0.5
)

// SchoolHealth é a linha de uma escola no painel.
type SchoolHealth struct {
	SchoolStats
	// CostMonth é o custo de IA do mês corrente (1e-6 US$) e MarginMonthCents
	// a receita mensal do contrato menos esse custo em reais (SPEC-024
	// EX-03); nil sem contrato.
	CostMonth        int64
	MarginMonthCents *int64
	ActivationRate   float64 // ativos / (ativos + aguardando senha); desativados ficam de fora
	Active7d         int     // usuários com acesso nos últimos 7 dias
	LastAccess       *time.Time
	AI7d             int
	AI30d            int
	AIByFeature      []AIFeatureUsage // últimos 30 dias
	Cost30d          int64            // custo estimado de IA em 30 dias, em 1e-6 US$
	Tokens30d        usage.Tokens     // tokens consumidos em 30 dias
	Unpriced30d      int              // chamadas de modelo sem preço (custo não somado)
	Users30d         []UserAIUsage    // quem usou IA em 30 dias, mais caro primeiro
}

// UserAIUsage é o consumo de IA de um usuário de uma escola nos últimos 30 dias.
type UserAIUsage struct {
	UserID       string // vazio: chamada sem usuário marcado
	Name         string // vazio quando o usuário não existe mais
	Role         lessonplan.Role
	Count        int
	Errors       int
	Tokens       usage.Tokens
	CostMicroUSD int64
	Unpriced     int
	ByFeature    []AIFeatureUsage
}

// AIFeatureUsage é o total de chamadas ao modelo de uma funcionalidade:
// responde "onde" a IA foi usada.
type AIFeatureUsage struct {
	Feature      usage.Feature
	Count        int
	Errors       int
	CostMicroUSD int64
	Models       []string // modelos usados, em ordem alfabética
}

// featureTally acumula chamadas por funcionalidade.
type featureTally map[usage.Feature]*featureAgg

type featureAgg struct {
	count, errors int
	cost          int64
	models        map[string]bool
}

func (t featureTally) add(u ports.AIUsageDay) {
	a := t[u.Feature]
	if a == nil {
		a = &featureAgg{models: map[string]bool{}}
		t[u.Feature] = a
	}
	a.count += u.Count
	a.errors += u.Errors
	a.cost += u.CostMicroUSD
	if u.Model != "" {
		a.models[u.Model] = true
	}
}

// list ordena por custo, depois por chamadas (maior primeiro) e, no empate, por funcionalidade.
func (t featureTally) list() []AIFeatureUsage {
	out := make([]AIFeatureUsage, 0, len(t))
	for f, a := range t {
		models := make([]string, 0, len(a.models))
		for m := range a.models {
			models = append(models, m)
		}
		sort.Strings(models)
		out = append(out, AIFeatureUsage{Feature: f, Count: a.count, Errors: a.errors, CostMicroUSD: a.cost, Models: models})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CostMicroUSD != out[j].CostMicroUSD {
			return out[i].CostMicroUSD > out[j].CostMicroUSD
		}
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Feature < out[j].Feature
	})
	return out
}

// ExpiringInvite é um convite que vence em breve sem ter sido usado.
type ExpiringInvite struct {
	UserID     string
	Name       string
	Login      string
	Role       lessonplan.Role
	SchoolID   string
	SchoolName string
	ExpiresAt  time.Time
}

// AIDay é o total de chamadas e custo de IA de todas as escolas num dia.
type AIDay struct {
	Day          string
	Count        int
	CostMicroUSD int64
}

// AIModelUsage é o consumo de um modelo nos últimos 30 dias.
type AIModelUsage struct {
	Model        string
	Count        int
	Errors       int
	Tokens       usage.Tokens
	CostMicroUSD int64
	Unpriced     int
}

// userTally acumula o consumo de cada usuário de uma escola.
type userTally map[string]*UserAIUsage

func (t userTally) add(u ports.AIUsageDay, features map[string]featureTally) {
	a := t[u.UserID]
	if a == nil {
		a = &UserAIUsage{UserID: u.UserID}
		t[u.UserID] = a
	}
	a.Count += u.Count
	a.Errors += u.Errors
	a.Tokens = a.Tokens.Add(u.Tokens)
	a.CostMicroUSD += u.CostMicroUSD
	a.Unpriced += u.Unpriced
	if features[u.UserID] == nil {
		features[u.UserID] = featureTally{}
	}
	features[u.UserID].add(u)
}

// Dashboard é o painel do operador (BO-15).
type Dashboard struct {
	GeneratedAt    time.Time
	Schools        int
	ActiveSchools  int
	Users          int
	ActiveUsers    int
	PendingUsers   int
	ActivationRate float64
	Active7d       int
	AI7d           int
	AI30d          int
	Cost30d        int64 // custo estimado de IA em 30 dias, todas as escolas, em 1e-6 US$
	Cost7d         int64 // últimos 7 dias (hoje incluso)
	CostPrev7d     int64 // os 7 dias anteriores a esses, para comparar
	// Mês corrente (horário de Brasília), do dia 1 até hoje.
	MonthStart    string // AAAA-MM-01
	CostMonth     int64
	AIMonth       int
	Unpriced30d   int
	AIByModel     []AIModelUsage   // últimos 30 dias, todas as escolas, mais caro primeiro
	AIByDay       []AIDay          // últimos 30 dias, com zero nos dias sem uso
	AIByFeature   []AIFeatureUsage // últimos 30 dias, todas as escolas
	PerSchool     []SchoolHealth
	Expiring      []ExpiringInvite
	LowActivation []SchoolHealth
	// Attention: escolas que pedem ação (SPEC-024 PO-01); Billing: totais
	// das cobranças (BL-06).
	Attention []AttentionItem
	Billing   BillingTotals
}

func rate(active, pending int) float64 {
	if active+pending == 0 {
		return 0
	}
	return float64(active) / float64(active+pending)
}

// Dashboard calcula os indicadores de onboarding e uso (BO-15).
func (s *Service) Dashboard(ctx context.Context) (*Dashboard, error) {
	now := s.clock.Now()
	stats, err := s.ListSchoolStats(ctx)
	if err != nil {
		return nil, err
	}
	d := &Dashboard{GeneratedAt: now, Schools: len(stats), MonthStart: usage.Day(now)[:8] + "01"}

	ai7 := map[string]int{}
	ai30 := map[string]int{}
	byDay := map[string]int{}
	costByDay := map[string]int64{}
	cost30 := map[string]int64{}
	unpriced30 := map[string]int{}
	tokens30 := map[string]usage.Tokens{}
	byModel := map[string]*AIModelUsage{}
	schoolUsers := map[string]userTally{}
	userFeatures := map[string]map[string]featureTally{} // escola -> usuário -> funcionalidade
	allFeatures := featureTally{}
	schoolFeatures := map[string]featureTally{}
	costMonth := map[string]int64{}
	if s.usage != nil {
		from7 := usage.DaysBack(now, ActiveWindowDays-1)
		fromPrev7 := usage.DaysBack(now, 2*ActiveWindowDays-1)
		from30 := usage.DaysBack(now, AIChartDays-1)
		// No dia 31 o mês começa antes da janela de 30 dias: busca desde o
		// que vier primeiro, e o resto do painel continua só nos 30 dias.
		since := from30
		if d.MonthStart < since {
			since = d.MonthStart
		}
		days, err := s.usage.AIUsageSince(ctx, since)
		if err != nil {
			return nil, err
		}
		for _, u := range days {
			if u.Day >= d.MonthStart {
				d.CostMonth += u.CostMicroUSD
				costMonth[u.TenantID] += u.CostMicroUSD
				d.AIMonth += u.Count
			}
			if u.Day < from30 {
				continue
			}
			ai30[u.TenantID] += u.Count
			byDay[u.Day] += u.Count
			costByDay[u.Day] += u.CostMicroUSD
			cost30[u.TenantID] += u.CostMicroUSD
			unpriced30[u.TenantID] += u.Unpriced
			tokens30[u.TenantID] = tokens30[u.TenantID].Add(u.Tokens)
			switch {
			case u.Day >= from7:
				d.Cost7d += u.CostMicroUSD
			case u.Day >= fromPrev7:
				d.CostPrev7d += u.CostMicroUSD
			}
			m := byModel[u.Model]
			if m == nil {
				m = &AIModelUsage{Model: u.Model}
				byModel[u.Model] = m
			}
			m.Count += u.Count
			m.Errors += u.Errors
			m.Tokens = m.Tokens.Add(u.Tokens)
			m.CostMicroUSD += u.CostMicroUSD
			m.Unpriced += u.Unpriced
			if schoolUsers[u.TenantID] == nil {
				schoolUsers[u.TenantID] = userTally{}
				userFeatures[u.TenantID] = map[string]featureTally{}
			}
			schoolUsers[u.TenantID].add(u, userFeatures[u.TenantID])
			allFeatures.add(u)
			if schoolFeatures[u.TenantID] == nil {
				schoolFeatures[u.TenantID] = featureTally{}
			}
			schoolFeatures[u.TenantID].add(u)
			if u.Day >= from7 {
				ai7[u.TenantID] += u.Count
			}
		}
	}
	for i := AIChartDays - 1; i >= 0; i-- {
		day := usage.DaysBack(now, i)
		d.AIByDay = append(d.AIByDay, AIDay{Day: day, Count: byDay[day], CostMicroUSD: costByDay[day]})
	}
	d.AIByFeature = allFeatures.list()
	for _, m := range byModel {
		d.AIByModel = append(d.AIByModel, *m)
	}
	sort.Slice(d.AIByModel, func(i, j int) bool {
		a, b := d.AIByModel[i], d.AIByModel[j]
		if a.CostMicroUSD != b.CostMicroUSD {
			return a.CostMicroUSD > b.CostMicroUSD
		}
		return a.Model < b.Model
	})

	activeSince := now.Add(-ActiveWindowDays * 24 * time.Hour)
	names := map[string]string{}
	for _, st := range stats {
		names[st.School.ID] = st.School.Name
		h := SchoolHealth{SchoolStats: st, ActivationRate: rate(st.Active, st.Pending), AI7d: ai7[st.School.ID], AI30d: ai30[st.School.ID]}
		h.AIByFeature = schoolFeatures[st.School.ID].list()
		h.Cost30d, h.Unpriced30d, h.Tokens30d = cost30[st.School.ID], unpriced30[st.School.ID], tokens30[st.School.ID]
		users, err := s.users.ListUsersByTenant(ctx, st.School.ID)
		if err != nil {
			return nil, err
		}
		h.Users30d = usersAIUsage(schoolUsers[st.School.ID], userFeatures[st.School.ID], users)
		for _, u := range users {
			if u.LastLoginAt == nil {
				continue
			}
			if !u.LastLoginAt.Before(activeSince) {
				h.Active7d++
			}
			if h.LastAccess == nil || u.LastLoginAt.After(*h.LastAccess) {
				t := *u.LastLoginAt
				h.LastAccess = &t
			}
		}
		d.PerSchool = append(d.PerSchool, h)
		if st.School.Active() {
			d.ActiveSchools++
			if st.Active+st.Pending > 0 && h.ActivationRate < LowActivationLimit {
				d.LowActivation = append(d.LowActivation, h)
			}
		}
		d.Users += st.Users
		d.ActiveUsers += st.Active
		d.PendingUsers += st.Pending
		d.Active7d += h.Active7d
		d.AI7d += h.AI7d
		d.AI30d += h.AI30d
		d.Cost30d += h.Cost30d
		d.Unpriced30d += h.Unpriced30d
	}
	d.ActivationRate = rate(d.ActiveUsers, d.PendingUsers)
	sort.SliceStable(d.LowActivation, func(i, j int) bool {
		return d.LowActivation[i].ActivationRate < d.LowActivation[j].ActivationRate
	})

	if s.expiring != nil {
		invites, err := s.expiring.ListUsableInvitesExpiring(ctx, now, now.Add(ExpiringWindow))
		if err != nil {
			return nil, err
		}
		for _, inv := range invites {
			u, err := s.users.FindUserByID(ctx, inv.UserID)
			if err != nil || u.Status.Effective() != domainid.StatusPending {
				continue // só quem ainda não definiu a senha
			}
			d.Expiring = append(d.Expiring, ExpiringInvite{
				UserID: u.ID, Name: u.Name, Login: u.Login(), Role: u.Role,
				SchoolID: u.TenantID, SchoolName: names[u.TenantID], ExpiresAt: inv.ExpiresAt,
			})
		}
	}
	if err := s.attention(ctx, d, costMonth); err != nil {
		return nil, err
	}
	return d, nil
}

// usersAIUsage dá nome e papel a cada usuário e ordena pelo custo (maior
// primeiro), depois por chamadas e por nome.
func usersAIUsage(t userTally, features map[string]featureTally, users []*domainid.User) []UserAIUsage {
	byID := make(map[string]*domainid.User, len(users))
	for _, u := range users {
		byID[u.ID] = u
	}
	out := make([]UserAIUsage, 0, len(t))
	for id, a := range t {
		row := *a
		if u, ok := byID[id]; ok {
			row.Name, row.Role = u.Name, u.Role
		}
		row.ByFeature = features[id].list()
		out = append(out, row)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.CostMicroUSD != b.CostMicroUSD {
			return a.CostMicroUSD > b.CostMicroUSD
		}
		if a.Count != b.Count {
			return a.Count > b.Count
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.UserID < b.UserID
	})
	return out
}
