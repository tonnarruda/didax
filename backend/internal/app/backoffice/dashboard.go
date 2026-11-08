package backoffice

import (
	"context"
	"sort"
	"time"

	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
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
	ActivationRate float64 // ativos / (ativos + aguardando senha); desativados ficam de fora
	Active7d       int     // usuários com acesso nos últimos 7 dias
	LastAccess     *time.Time
	AI7d           int
	AI30d          int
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

// AIDay é o total de chamadas de IA de todas as escolas num dia.
type AIDay struct {
	Day   string
	Count int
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
	AIByDay        []AIDay // últimos 30 dias, com zero nos dias sem uso
	PerSchool      []SchoolHealth
	Expiring       []ExpiringInvite
	LowActivation  []SchoolHealth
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
	d := &Dashboard{GeneratedAt: now, Schools: len(stats)}

	ai7 := map[string]int{}
	ai30 := map[string]int{}
	byDay := map[string]int{}
	if s.usage != nil {
		from7 := usage.DaysBack(now, ActiveWindowDays-1)
		days, err := s.usage.AIUsageSince(ctx, usage.DaysBack(now, AIChartDays-1))
		if err != nil {
			return nil, err
		}
		for _, u := range days {
			ai30[u.TenantID] += u.Count
			byDay[u.Day] += u.Count
			if u.Day >= from7 {
				ai7[u.TenantID] += u.Count
			}
		}
	}
	for i := AIChartDays - 1; i >= 0; i-- {
		day := usage.DaysBack(now, i)
		d.AIByDay = append(d.AIByDay, AIDay{Day: day, Count: byDay[day]})
	}

	activeSince := now.Add(-ActiveWindowDays * 24 * time.Hour)
	names := map[string]string{}
	for _, st := range stats {
		names[st.School.ID] = st.School.Name
		h := SchoolHealth{SchoolStats: st, ActivationRate: rate(st.Active, st.Pending), AI7d: ai7[st.School.ID], AI30d: ai30[st.School.ID]}
		users, err := s.users.ListUsersByTenant(ctx, st.School.ID)
		if err != nil {
			return nil, err
		}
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
	return d, nil
}
