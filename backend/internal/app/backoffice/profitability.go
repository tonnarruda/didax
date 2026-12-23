package backoffice

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/contract"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Rentabilidade por escola (DIDAX-COM-005 §9, §10 e §12.4), no regime de
// competência: a receita é o faturado no mês (mensalidades do período, menos
// ajustes), e impostos, meio de pagamento e provisão de inadimplência saem
// dela pelas premissas das Configurações. A comissão é a do recebido no mês.
// Margem de contribuição não é lucro líquido: os custos fixos entram rateados
// no resultado operacional, e o pró-labore só no consolidado.

// ProfitParams são as premissas em vigor.
type ProfitParams struct {
	TaxPct, PaymentFeePct, DefaultPct int
	SupportCents, SetupCostCents      int64
	FixedCostsCents, ProLaboreCents   int64
}

func (s *Service) profitParams(ctx context.Context) ProfitParams {
	return ProfitParams{
		TaxPct: s.settingInt(ctx, SettingTaxPct), PaymentFeePct: s.settingInt(ctx, SettingPaymentFeePct),
		DefaultPct: s.settingInt(ctx, SettingDefaultPct), SupportCents: int64(s.settingInt(ctx, SettingSupportCents)),
		SetupCostCents: int64(s.settingInt(ctx, SettingSetupCostCents)), FixedCostsCents: int64(s.settingInt(ctx, SettingFixedCostsCents)),
		ProLaboreCents: int64(s.settingInt(ctx, SettingProLaboreCents)),
	}
}

// SchoolProfit é a conta de uma escola no mês.
type SchoolProfit struct {
	SchoolID   string
	SchoolName string
	PlanName   string
	// MRRCents: mensal do contrato vigente (0 sem contrato no mês).
	MRRCents int64
	// BilledCents: mensalidades do mês, menos ajustes (inclui a implantação).
	BilledCents int64
	// ReceivedCents: pagamentos com data no mês.
	ReceivedCents int64
	// LiteracyRevenueCents: pacotes do Letramento lançados no mês.
	LiteracyRevenueCents int64
	TaxCents             int64
	PaymentFeeCents      int64
	DefaultCents         int64
	// AICostCents: IA da licença (sem Letramento), pela cotação de cada dia.
	AICostCents int64
	// LiteracyAICostCents: IA do Letramento.
	LiteracyAICostCents int64
	SupportCents        int64
	CommissionCents     int64
	// SetupCostCents: custo da implantação, no mês de início do contrato novo.
	SetupCostCents int64
	// ContributionCents = receita − impostos − pagamento − inadimplência − IA − suporte − comissão − implantação.
	ContributionCents int64
	// ContributionPct sobre a receita (0 sem receita).
	ContributionPct int
	// FixedAllocatedCents: custos fixos rateados entre as escolas com contrato.
	FixedAllocatedCents int64
	// OperatingCents = ContributionCents − FixedAllocatedCents.
	OperatingCents int64
	// AISharePct: IA da licença sobre o mensal (alerta interno a 15%, §6.6).
	AISharePct int
}

// Revenue é a receita da escola no mês: faturado mais Letramento.
func (p SchoolProfit) Revenue() int64 { return p.BilledCents + p.LiteracyRevenueCents }

// ProfitReport é o mês inteiro.
type ProfitReport struct {
	Period  string
	Params  ProfitParams
	Schools []SchoolProfit
	Total   SchoolProfit
	// ResultAfterProLaboreCents: operacional consolidado menos o pró-labore.
	ResultAfterProLaboreCents int64
	// UnallocatedFixedCents: custos fixos sem escola para ratear (nenhum contrato no mês).
	UnallocatedFixedCents int64
}

// Profitability monta a rentabilidade do mês period (AAAA-MM; vazio = mês
// corrente).
func (s *Service) Profitability(ctx context.Context, period string) (*ProfitReport, error) {
	if err := s.contractStore(); err != nil {
		return nil, err
	}
	if period == "" {
		period = monthOf(s.clock.Now())
	}
	if _, err := time.Parse("2006-01", period); err != nil {
		return nil, invalidPeriod()
	}
	params := s.profitParams(ctx)
	rep := &ProfitReport{Period: period, Params: params, Schools: []SchoolProfit{}}
	books, err := s.books(ctx)
	if err != nil {
		return nil, err
	}
	contracts, err := s.allContracts(ctx)
	if err != nil {
		return nil, err
	}
	comm, err := s.Commissions(ctx, period)
	if err != nil {
		return nil, err
	}
	commBySchool := map[string]int64{}
	for _, l := range comm.Lines {
		commBySchool[l.SchoolID] += l.CommissionCents
	}
	ai, lit, err := s.aiCostByTenant(ctx, period)
	if err != nil {
		return nil, err
	}
	monthStartDay, monthEndDay := period+"-01", period+"-31"
	rows := map[string]*SchoolProfit{}
	get := func(id string) *SchoolProfit {
		if r, ok := rows[id]; ok {
			return r
		}
		r := &SchoolProfit{SchoolID: id}
		rows[id] = r
		return r
	}
	// Contrato com vigência no mês: mensal, suporte e implantação. O mensal
	// é o da versão que valia no mês, não o da mais nova (editar alunos em
	// janeiro não muda o MRR de dezembro).
	for _, c := range contracts {
		if c.StartsOn > monthEndDay || c.EndsOn < monthStartDay || (c.EndedOn != "" && c.EndedOn < monthStartDay) {
			continue
		}
		r := get(c.SchoolID)
		v, err := s.versionInMonth(ctx, c, books[c.SchoolID], period)
		if err != nil {
			return nil, err
		}
		if v.MonthlyCents > r.MRRCents {
			r.MRRCents, r.PlanName = v.MonthlyCents, v.PlanName
		}
		r.SupportCents = params.SupportCents
		if c.RenewedFrom == "" && strings.HasPrefix(c.StartsOn, period) {
			r.SetupCostCents = params.SetupCostCents
		}
	}
	for schoolID, book := range books {
		for _, st := range book.States {
			if st.Cancelled() || st.Period != period {
				continue
			}
			get(schoolID).BilledCents += st.AmountCents - st.AdjustedCents
		}
		for _, e := range book.Entries {
			if e.Kind == contract.EntryPayment && book.Active(e) && strings.HasPrefix(e.On, period) {
				get(schoolID).ReceivedCents += e.AmountCents
			}
		}
	}
	for id, v := range ai {
		get(id).AICostCents = v
	}
	for id, v := range lit {
		get(id).LiteracyAICostCents = v
	}
	if s.packs != nil {
		for id := range rows {
			b, err := s.packs.Balance(ctx, id)
			if err != nil {
				return nil, err
			}
			for _, p := range b.Packs {
				if monthOf(p.CreatedAt) == period {
					rows[id].LiteracyRevenueCents += p.PriceCents
				}
			}
		}
	}
	for id, v := range commBySchool {
		get(id).CommissionCents = v
	}
	withContract := 0
	for _, r := range rows {
		if r.MRRCents > 0 {
			withContract++
		}
	}
	var share int64
	if withContract > 0 {
		share = params.FixedCostsCents / int64(withContract)
	} else {
		rep.UnallocatedFixedCents = params.FixedCostsCents
	}
	for id, r := range rows {
		if r.MRRCents == 0 && r.Revenue() == 0 && r.ReceivedCents == 0 && r.AICostCents == 0 && r.LiteracyAICostCents == 0 {
			continue
		}
		if sc, err := s.schools.FindSchool(ctx, id); err == nil {
			r.SchoolName = sc.Name
		}
		rev := r.Revenue()
		r.TaxCents = pct(rev, params.TaxPct)
		r.PaymentFeeCents = pct(rev, params.PaymentFeePct)
		r.DefaultCents = pct(r.BilledCents, params.DefaultPct)
		r.ContributionCents = rev - r.TaxCents - r.PaymentFeeCents - r.DefaultCents - r.AICostCents - r.LiteracyAICostCents -
			r.SupportCents - r.CommissionCents - r.SetupCostCents
		if rev > 0 {
			r.ContributionPct = int(r.ContributionCents * 100 / rev)
		}
		if r.MRRCents > 0 {
			r.FixedAllocatedCents = share
			r.AISharePct = int(r.AICostCents * 100 / r.MRRCents)
		}
		r.OperatingCents = r.ContributionCents - r.FixedAllocatedCents
		rep.Schools = append(rep.Schools, *r)
		addProfit(&rep.Total, *r)
	}
	if rev := rep.Total.Revenue(); rev > 0 {
		rep.Total.ContributionPct = int(rep.Total.ContributionCents * 100 / rev)
	}
	if rep.Total.MRRCents > 0 {
		rep.Total.AISharePct = int(rep.Total.AICostCents * 100 / rep.Total.MRRCents)
	}
	rep.Total.OperatingCents -= rep.UnallocatedFixedCents
	rep.ResultAfterProLaboreCents = rep.Total.OperatingCents - params.ProLaboreCents
	sort.Slice(rep.Schools, func(i, j int) bool {
		if rep.Schools[i].ContributionCents != rep.Schools[j].ContributionCents {
			return rep.Schools[i].ContributionCents < rep.Schools[j].ContributionCents
		}
		return rep.Schools[i].SchoolName < rep.Schools[j].SchoolName
	})
	return rep, nil
}

// versionInMonth é a versão do contrato que valia no mês period: a que
// precificou a mensalidade do mês (cada mensalidade guarda a versão). Sem
// mensalidade no mês (anual à vista, ou fora do ciclo), a última versão
// criada até o fim do mês; sem nenhuma, a mais antiga.
func (s *Service) versionInMonth(ctx context.Context, c contract.Contract, book contract.Book, period string) (contract.Contract, error) {
	want := 0
	for _, st := range book.States {
		if st.ContractID == c.ID && st.Period == period && !st.Cancelled() {
			want = st.ContractVersion
			break
		}
	}
	if want == c.Version {
		return c, nil
	}
	versions, err := s.contracts.ContractVersions(ctx, c.SchoolID)
	if err != nil {
		return c, err
	}
	end, _ := time.Parse("2006-01", period)
	end = end.AddDate(0, 1, 0)
	var best, oldest *contract.Contract
	for i := range versions {
		v := &versions[i]
		if v.ID != c.ID {
			continue
		}
		if want > 0 && v.Version == want {
			return *v, nil
		}
		if oldest == nil || v.Version < oldest.Version {
			oldest = v
		}
		if v.CreatedAt.Before(end) && (best == nil || v.Version > best.Version) {
			best = v
		}
	}
	switch {
	case want == 0 && best != nil:
		return *best, nil
	case want == 0 && oldest != nil:
		return *oldest, nil
	}
	return c, nil
}

func addProfit(t *SchoolProfit, r SchoolProfit) {
	t.MRRCents += r.MRRCents
	t.BilledCents += r.BilledCents
	t.ReceivedCents += r.ReceivedCents
	t.LiteracyRevenueCents += r.LiteracyRevenueCents
	t.TaxCents += r.TaxCents
	t.PaymentFeeCents += r.PaymentFeeCents
	t.DefaultCents += r.DefaultCents
	t.AICostCents += r.AICostCents
	t.LiteracyAICostCents += r.LiteracyAICostCents
	t.SupportCents += r.SupportCents
	t.CommissionCents += r.CommissionCents
	t.SetupCostCents += r.SetupCostCents
	t.ContributionCents += r.ContributionCents
	t.FixedAllocatedCents += r.FixedAllocatedCents
	t.OperatingCents += r.OperatingCents
}

// aiCostByTenant é o custo de IA do mês por escola, em centavos pela cotação
// de cada dia: o da licença e o do Letramento, separados.
func (s *Service) aiCostByTenant(ctx context.Context, period string) (map[string]int64, map[string]int64, error) {
	ai, lit := map[string]int64{}, map[string]int64{}
	if s.usage == nil {
		return ai, lit, nil
	}
	sched, err := s.fxSchedule(ctx)
	if err != nil {
		return nil, nil, err
	}
	rows, err := s.usage.AIUsageSince(ctx, period+"-01")
	if err != nil {
		return nil, nil, err
	}
	for _, d := range rows {
		if !strings.HasPrefix(d.Day, period) || d.TenantID == "" {
			continue
		}
		c := costCents(d.CostMicroUSD, rateOn(sched, d.Day, defaultBRLPerUSDCents))
		if d.Feature.Literacy() {
			lit[d.TenantID] += c
		} else {
			ai[d.TenantID] += c
		}
	}
	return ai, lit, nil
}

func invalidPeriod() error {
	return lessonplan.Invalid("mês inválido: use AAAA-MM", lessonplan.FieldError{Field: "period", Reason: "invalid"})
}
