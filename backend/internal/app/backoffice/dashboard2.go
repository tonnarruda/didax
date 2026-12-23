package backoffice

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/aibudget"
	"github.com/tonnarruda/didax/backend/internal/domain/organization"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Dashboard geral do 2.0 (RF-001). Os números saem dos mesmos cálculos das
// telas detalhadas; o resultado fica 60 s em cache por filtro (D-26).

// OverviewFilter são os filtros do dashboard.
type OverviewFilter struct {
	Days           int
	OrganizationID string
	SchoolID       string
	SchoolStatus   string
	PlanID         string
}

// Alert é um alerta operacional.
type Alert struct {
	Kind     string // sem_uso, vencimento, atraso, consumo_atipico, limite_ia, licenca
	Severity string // info, aviso, critico
	Title    string
	Detail   string
	SchoolID string
	OrgID    string
	Link     string // área da tela para o detalhe
}

// Overview é o dashboard geral.
type Overview struct {
	Filter       OverviewFilter
	From, To     string
	GeneratedAt  time.Time
	OrgsActive   int
	SchoolsTotal int
	// Escolas por situação.
	SchoolsActive      int
	SchoolsOnboarding  int
	SchoolsSuspended   int
	TeachersRegistered int
	TeachersActive     int
	StudentsRegistered int
	MRRCents           int64
	AICostCents        int64
	AIOperations       int
	// MarginCents = MRR − custo de IA dos últimos 30 dias (D-25).
	MarginCents int64
	AICost30d   int64
	// Gráficos (12 meses).
	OrgsSeries    []MonthValue
	SchoolsSeries []MonthValue
	MRRSeries     []MonthValue
	AICostSeries  []MonthValue
	Features      []UsageLine
	Alerts        []Alert
}

type overviewCache struct {
	mu   sync.Mutex
	data map[OverviewFilter]cachedOverview
}

type cachedOverview struct {
	at time.Time
	ov *Overview
}

var dashCache = &overviewCache{data: map[OverviewFilter]cachedOverview{}}

// overviewTTL é quanto o dashboard fica em cache.
const overviewTTL = 60 * time.Second

// ResetOverviewCache limpa o cache (testes e alterações relevantes).
func ResetOverviewCache() {
	dashCache.mu.Lock()
	dashCache.data = map[OverviewFilter]cachedOverview{}
	dashCache.mu.Unlock()
}

// Overview monta o dashboard.
func (s *Service) Overview(ctx context.Context, f OverviewFilter) (*Overview, error) {
	if f.Days <= 0 {
		f.Days = 30
	}
	if f.Days > 365 {
		f.Days = 365
	}
	now := s.clock.Now()
	dashCache.mu.Lock()
	if c, ok := dashCache.data[f]; ok && now.Sub(c.at) < overviewTTL && now.Sub(c.at) >= 0 {
		dashCache.mu.Unlock()
		return c.ov, nil
	}
	dashCache.mu.Unlock()
	ov, err := s.buildOverview(ctx, f)
	if err != nil {
		return nil, err
	}
	dashCache.mu.Lock()
	dashCache.data[f] = cachedOverview{at: now, ov: ov}
	dashCache.mu.Unlock()
	return ov, nil
}

func (s *Service) buildOverview(ctx context.Context, f OverviewFilter) (*Overview, error) {
	today := s.today()
	end, _ := time.Parse(time.DateOnly, today)
	ov := &Overview{Filter: f, To: today, From: end.AddDate(0, 0, -(f.Days - 1)).Format(time.DateOnly), GeneratedAt: s.clock.Now()}

	stats, err := s.ListSchoolStats(ctx)
	if err != nil {
		return nil, err
	}
	orgOf, err := s.SchoolOrganizations(ctx)
	if err != nil {
		return nil, err
	}
	var orgs []organization.Organization
	if s.records != nil {
		if orgs, err = s.loadOrganizations(ctx); err != nil {
			return nil, err
		}
	}
	planOf := map[string]string{}
	licensed := map[string]int{}
	if s.records != nil {
		for _, st := range stats {
			if t, err := s.SchoolTerms(ctx, st.School.ID); err == nil {
				planOf[st.School.ID] = t.PlanID
				licensed[st.School.ID] = t.LicensedStudents
			}
		}
	}
	include := func(id string) bool {
		if f.SchoolID != "" && id != f.SchoolID {
			return false
		}
		if f.OrganizationID != "" && orgOf[id] != f.OrganizationID {
			return false
		}
		if f.PlanID != "" && planOf[id] != f.PlanID {
			return false
		}
		return true
	}
	var included []SchoolStats
	for _, st := range stats {
		if !include(st.School.ID) {
			continue
		}
		if f.SchoolStatus != "" && string(st.School.Status) != f.SchoolStatus &&
			!(f.SchoolStatus == "onboarding" && st.Onboarding != OnboardingInUse) {
			continue
		}
		included = append(included, st)
	}
	inSet := map[string]bool{}
	for _, st := range included {
		inSet[st.School.ID] = true
		ov.SchoolsTotal++
		switch {
		case st.School.Status == school.StatusSuspended:
			ov.SchoolsSuspended++
		case st.Onboarding != OnboardingInUse:
			ov.SchoolsOnboarding++
			ov.SchoolsActive++
		default:
			ov.SchoolsActive++
		}
	}
	scoped := func(id string) bool { return inSet[id] }
	orgSeen := map[string]bool{}
	for _, o := range orgs {
		if o.Status != organization.StatusActive {
			continue
		}
		if f.OrganizationID != "" && o.ID != f.OrganizationID {
			continue
		}
		if f.SchoolID != "" || f.PlanID != "" || f.SchoolStatus != "" {
			has := false
			for sid, oid := range orgOf {
				has = has || (oid == o.ID && inSet[sid])
			}
			if !has {
				continue
			}
		}
		orgSeen[o.ID] = true
		ov.OrgsActive++
	}

	// Adoção (professores, alunos, funcionalidades) do período.
	an, err := s.Analytics(ctx, f.Days, f.OrganizationID)
	if err != nil {
		return nil, err
	}
	for _, h := range an.Schools {
		if !inSet[h.SchoolID] {
			continue
		}
		ov.TeachersRegistered += h.TeachersTotal
		ov.TeachersActive += h.TeachersActive
		ov.StudentsRegistered += h.Students
	}
	ov.Features = an.FeatureRanking

	// IA no período e nos últimos 12 meses.
	monthStart := time.Date(end.Year(), end.Month(), 1, 0, 0, 0, 0, time.UTC)
	yearFrom := monthStart.AddDate(0, -11, 0).Format(time.DateOnly)
	cons, err := s.AIConsumption(ctx, ConsumptionFilter{From: yearFrom, To: today, OrganizationID: f.OrganizationID, SchoolID: f.SchoolID})
	if err != nil {
		return nil, err
	}
	cut30 := end.AddDate(0, 0, -29).Format(time.DateOnly)
	rateFor, _, err := s.fxConverter(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.usageRows(ctx, minDay(ov.From, cut30), today)
	if err != nil {
		return nil, err
	}
	for _, d := range rows {
		if !scoped(d.TenantID) {
			continue
		}
		c := costCents(d.CostMicroUSD, rateFor(d.Day))
		if d.Day >= ov.From {
			ov.AICostCents += c
			ov.AIOperations += d.Count
		}
		if d.Day >= cut30 {
			ov.AICost30d += c
		}
	}
	byMonth := map[string]int64{}
	for _, m := range cons.ByMonth {
		byMonth[m.Key] = m.CostCents
	}

	fin, err := s.FinanceOverviewFor(ctx, scoped)
	if err != nil && s.contracts != nil {
		return nil, err
	}
	ov.MRRCents = fin.MRRCents
	ov.MarginCents = fin.MRRCents - ov.AICost30d
	ov.MRRSeries = fin.Series

	for i := 11; i >= 0; i-- {
		mEnd := monthStart.AddDate(0, -i+1, 0).Add(-time.Nanosecond)
		key := mEnd.Format("2006-01")
		ns, no := 0, 0
		for _, st := range included {
			if !st.School.CreatedAt.After(mEnd) {
				ns++
			}
		}
		for _, o := range orgs {
			if o.Status == organization.StatusActive && !o.CreatedAt.After(mEnd) && (len(orgSeen) == 0 && f.OrganizationID == "" || orgSeen[o.ID]) {
				no++
			}
		}
		ov.SchoolsSeries = append(ov.SchoolsSeries, MonthValue{Month: key, Cents: int64(ns)})
		ov.OrgsSeries = append(ov.OrgsSeries, MonthValue{Month: key, Cents: int64(no)})
		ov.AICostSeries = append(ov.AICostSeries, MonthValue{Month: key, Cents: byMonth[key]})
	}

	ov.Alerts = s.businessAlerts(ctx, included, an, licensed, rows, rateFor, today)
	return ov, nil
}

func minDay(a, b string) string {
	if a < b {
		return a
	}
	return b
}

// businessAlerts são os alertas de negócio (RF-001): sem uso recente,
// contrato vencendo, atraso, consumo atípico, limite de IA e licença.
func (s *Service) businessAlerts(ctx context.Context, included []SchoolStats, an *AnalyticsOverview, licensed map[string]int, rows []ports.AIUsageDay, rateFor func(string) int64, today string) []Alert {
	var out []Alert
	end, _ := time.Parse(time.DateOnly, today)
	inactiveDays := s.settingInt(ctx, SettingInactiveDays)
	expiringDays := s.settingInt(ctx, SettingExpiringDays)
	growthPct := s.settingInt(ctx, SettingAIGrowthPercent)
	growthMin := int64(s.settingInt(ctx, SettingAIGrowthMinCost))
	lastUse := map[string]string{}
	for _, h := range an.Schools {
		lastUse[h.SchoolID] = h.LastActivityDay
	}
	limitDay := end.AddDate(0, 0, -inactiveDays).Format(time.DateOnly)
	expLimit := end.AddDate(0, 0, expiringDays).Format(time.DateOnly)
	for _, st := range included {
		sc := st.School
		if sc.Status == school.StatusSuspended {
			continue
		}
		if st.Onboarding == OnboardingInUse && (lastUse[sc.ID] == "" || lastUse[sc.ID] < limitDay) {
			detail := fmt.Sprintf("nenhuma operação de IA há mais de %d dias", inactiveDays)
			if lastUse[sc.ID] != "" {
				detail = "último uso em " + lastUse[sc.ID]
			}
			out = append(out, Alert{Kind: "sem_uso", Severity: "aviso", Title: sc.Name + " sem utilização recente", Detail: detail, SchoolID: sc.ID, Link: "analytics"})
		}
		if b := st.Billing; b != nil {
			if b.OverdueCents > 0 {
				out = append(out, Alert{Kind: "atraso", Severity: "critico", Title: sc.Name + " com pagamento atrasado", Detail: fmt.Sprintf("%s vencidos", brl(b.OverdueCents)), SchoolID: sc.ID, Link: "financeiro"})
			}
			if !b.Expired && b.EndsOn != "" && b.EndsOn <= expLimit {
				out = append(out, Alert{Kind: "vencimento", Severity: "aviso", Title: "Contrato de " + sc.Name + " vence em " + b.EndsOn, SchoolID: sc.ID, Link: "contratos"})
			}
			if b.Expired {
				out = append(out, Alert{Kind: "vencimento", Severity: "critico", Title: "Contrato de " + sc.Name + " venceu em " + b.EndsOn, Detail: "sem renovação registrada", SchoolID: sc.ID, Link: "contratos"})
			}
		}
		if s.aiBudget != nil {
			if bs, err := s.aiBudget.Status(ctx, sc.ID); err == nil && bs.Configured && bs.Level != aibudget.LevelOK {
				sev, title := "aviso", fmt.Sprintf("%s: franquia de IA em %d%%", sc.Name, bs.Percent)
				if bs.Exhausted() {
					sev, title = "critico", sc.Name+": franquia de IA esgotada, IA parada"
				}
				out = append(out, Alert{Kind: "franquia_ia", Severity: sev, Title: title,
					Detail: fmt.Sprintf("%s de %s no mês", brl(bs.SpentCents), brl(bs.LimitCents)), SchoolID: sc.ID, Link: "contratos"})
			}
		}
		if lic := licensed[sc.ID]; lic > 0 {
			l := s.schoolLicensing(ctx, sc.ID, lic, st.Students)
			if l.Over {
				out = append(out, Alert{Kind: "licenca", Severity: "aviso", Title: sc.Name + " passou da licença", Detail: fmt.Sprintf("%d alunos cadastrados para %d licenciados", l.Registered, l.Licensed), SchoolID: sc.ID, Link: "contratos"})
			}
		}
	}
	// Consumo atípico: custo dos últimos 7 dias contra a média semanal das 4 anteriores.
	last7 := end.AddDate(0, 0, -6).Format(time.DateOnly)
	prevFrom := end.AddDate(0, 0, -34).Format(time.DateOnly)
	recent, base := map[string]int64{}, map[string]int64{}
	for _, d := range rows {
		c := costCents(d.CostMicroUSD, rateFor(d.Day))
		switch {
		case d.Day >= last7:
			recent[d.TenantID] += c
		case d.Day >= prevFrom:
			base[d.TenantID] += c
		}
	}
	names := map[string]string{}
	for _, st := range included {
		names[st.School.ID] = st.School.Name
	}
	for sid, c := range recent {
		name, ok := names[sid]
		if !ok || c < growthMin {
			continue
		}
		avg := base[sid] / 4
		if avg > 0 && c*100 > avg*int64(100+growthPct) {
			out = append(out, Alert{Kind: "consumo_atipico", Severity: "aviso", Title: "Consumo de IA atípico em " + name,
				Detail: fmt.Sprintf("%s nos últimos 7 dias; média semanal anterior %s", brl(c), brl(avg)), SchoolID: sid, Link: "ia"})
		}
	}
	if st, err := s.AIPolicyStatus(ctx); err == nil {
		for _, p := range st {
			if p.Level == LevelOK {
				continue
			}
			if p.SubjectType == "escola" {
				if _, ok := names[p.SubjectID]; !ok {
					continue
				}
			}
			sev := "aviso"
			if p.Level == LevelExceeded {
				sev = "critico"
			}
			out = append(out, Alert{Kind: "limite_ia", Severity: sev, Title: fmt.Sprintf("%s: %d%% do limite \"%s\"", p.SubjectName, p.Percent, p.Policy.Name), Link: "ia"})
		}
	}
	out = append(out, s.monetizationAlerts(ctx, names)...)
	rank := map[string]int{"critico": 0, "aviso": 1, "info": 2}
	sort.SliceStable(out, func(i, j int) bool { return rank[out[i].Severity] < rank[out[j].Severity] })
	return out
}

// monetizationAlerts são os alertas do DIDAX-COM-005: contagem de alunos
// faturáveis esperando decisão (§3.1) e saldo pré-pago na Anthropic abaixo
// da reserva do próximo mês (§6.6, "saldo Anthropic insuficiente"). names
// são as escolas do filtro; o saldo é da Didax e aparece em qualquer filtro.
func (s *Service) monetizationAlerts(ctx context.Context, names map[string]string) []Alert {
	var out []Alert
	if s.records != nil {
		if list, err := s.BillableCounts(ctx, ""); err == nil {
			for _, b := range list {
				name, ok := names[b.SchoolID]
				if !ok || !b.Pending() {
					continue
				}
				out = append(out, Alert{Kind: "alunos_faturaveis", Severity: "aviso",
					Title:  fmt.Sprintf("%s: %d alunos ativos em %s, contrato com %d", name, b.Students, b.Period, b.ContractStudents),
					Detail: "aplique a contagem ao contrato ou mantenha os alunos contratados", SchoolID: b.SchoolID, Link: "contratos"})
			}
		}
	}
	if s.topups != nil {
		if pb, err := s.ProviderBalance(ctx); err == nil && pb.SpentSince != "" && pb.SuggestedTopupMicroUSD > 0 {
			out = append(out, Alert{Kind: "saldo_provedor", Severity: "critico", Title: "Saldo na Anthropic abaixo da reserva do próximo mês",
				Detail: fmt.Sprintf("aporte sugerido: US$ %.2f", float64(pb.SuggestedTopupMicroUSD)/1e6), Link: "financeiro"})
		}
	}
	return out
}
