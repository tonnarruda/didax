package backoffice

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	appcredits "github.com/tonnarruda/didax/backend/internal/app/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Créditos de IA no backoffice (SPEC-018 CR-03, CR-10, CR-13, CR-14, CR-15).

// Ações auditadas dos créditos de IA.
const (
	ActionCreditsConfig  = operator.ActionCreditsConfig
	ActionCreditsGrant   = operator.ActionCreditsGrant
	ActionCreditsAdjust  = operator.ActionCreditsAdjust
	ActionTopup          = operator.ActionAnthropicTopup
	ActionBalanceCheck   = operator.ActionAnthropicCheck
	ActionCreditsWeights = operator.ActionCreditsWeights
)

// Limiar de "acima de 80%" e de calibração (CR-09, CR-15).
const (
	alertPercent        = 80
	calibrationHighUSD  = credits.MicroUSDPerCredit     // acima: peso baixo, prejuízo
	calibrationLowUSD   = credits.MicroUSDPerCredit / 2 // abaixo: peso alto, assento caro
	maxCalibrationMonth = 12
	maxTopupMicroUSD    = 100_000 * 1_000_000 // US$ 100 mil por aporte
	maxNoteLen          = 300
	schoolEntriesLimit  = 200
)

func (s *Service) needCredits() error {
	if s.credits == nil {
		return lessonplan.Internal("créditos de IA não configurados", nil)
	}
	return nil
}

// SchoolCredits é a aba "Créditos de IA" de uma escola (CR-13).
type SchoolCredits struct {
	Usage   appcredits.MonthUsage
	Grants  []credits.Grant // todos, inclusive vencidos e zerados
	Entries []credits.Entry // mais recentes primeiro
	// Margin é a margem da IA no mês (SPEC-024 EX-03); nil sem contrato.
	Margin *SchoolMargin
}

// SchoolCredits devolve configuração, saldo, pacotes e extrato da escola.
func (s *Service) SchoolCredits(ctx context.Context, schoolID string) (*SchoolCredits, error) {
	if err := s.needCredits(); err != nil {
		return nil, err
	}
	u, err := s.credits.UsageRegisteredNames(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	grants, err := s.credits.Grants(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	entries, err := s.credits.Entries(ctx, schoolID, schoolEntriesLimit)
	if err != nil {
		return nil, err
	}
	margin, err := s.schoolMargin(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	return &SchoolCredits{Usage: u, Grants: grants, Entries: entries, Margin: margin}, nil
}

// SetSchoolCredits muda a franquia mensal e o modo da escola (CR-03). É uma
// escrita só, no documento da escola, e vale já no mês corrente (CR-04).
// Mudar a franquia à mão cancela a redução que o contrato agendou para o mês
// seguinte (SPEC-024 CP-02): o ajuste manual é exceção ao contrato (CT-04) e
// não pode ser desfeito sozinho na virada do mês.
func (s *Service) SetSchoolCredits(ctx context.Context, schoolID string, monthly int, mode school.CreditsMode) (*school.School, error) {
	sc, err := s.schools.FindSchool(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	period := credits.Period(s.clock.Now())
	oldMonthly, oldMode := sc.CreditsAt(period)
	scheduled := sc.CreditsNextPeriod != "" && period < sc.CreditsNextPeriod
	sc.CreditsMonthly, sc.CreditsMode = monthly, mode
	if oldMonthly != monthly {
		sc.CreditsMonthlyNext, sc.CreditsNextPeriod = 0, ""
	}
	if err := sc.Validate(); err != nil {
		return nil, err
	}
	sc.UpdatedAt = s.clock.Now()
	if err := s.schools.UpdateSchool(ctx, sc); err != nil {
		return nil, err
	}
	var changes []string
	if oldMonthly != monthly {
		changes = append(changes, fmt.Sprintf("franquia mensal %d → %d", oldMonthly, monthly))
		if scheduled {
			changes = append(changes, "redução agendada pelo contrato cancelada")
		}
	}
	if oldMode != mode {
		changes = append(changes, fmt.Sprintf("modo %s → %s", oldMode, mode))
	}
	if len(changes) == 0 {
		return sc, nil
	}
	return sc, s.record(ctx, ActionCreditsConfig, sc.ID, sc.ID, strings.Join(changes, "; "))
}

// GrantCredits libera créditos para a escola (CR-10). pkg (P, M ou G) tem
// precedência sobre amount.
func (s *Service) GrantCredits(ctx context.Context, schoolID, pkg string, amount int, reason credits.Reason, note string) (credits.Grant, error) {
	if err := s.needCredits(); err != nil {
		return credits.Grant{}, err
	}
	if pkg = strings.ToUpper(strings.TrimSpace(pkg)); pkg != "" {
		n, ok := credits.Packages[pkg]
		if !ok {
			return credits.Grant{}, lessonplan.Invalid("pacote inválido: use P, M ou G",
				lessonplan.FieldError{Field: "package", Reason: "invalid"})
		}
		amount = n
	}
	if err := checkNote(note); err != nil {
		return credits.Grant{}, err
	}
	op := OperatorFrom(ctx)
	g, err := s.credits.Grant(ctx, appcredits.GrantInput{TenantID: schoolID, Credits: amount, Reason: reason, Note: note, OperatorID: op.ID})
	if err != nil {
		return credits.Grant{}, err
	}
	detail := fmt.Sprintf("%d créditos (%s)", g.Credits, g.Reason)
	if pkg != "" {
		detail = fmt.Sprintf("pacote %s: ", pkg) + detail
	}
	return g, s.record(ctx, ActionCreditsGrant, schoolID, g.ID, detail)
}

// AdjustCredits tira créditos de um pacote da escola, com motivo (CR-10).
func (s *Service) AdjustCredits(ctx context.Context, schoolID, grantID string, amount int, note string) (credits.Grant, error) {
	if err := s.needCredits(); err != nil {
		return credits.Grant{}, err
	}
	if err := checkNote(note); err != nil {
		return credits.Grant{}, err
	}
	g, err := s.credits.Adjust(ctx, appcredits.AdjustInput{TenantID: schoolID, GrantID: grantID, Credits: amount, Note: note, OperatorID: OperatorFrom(ctx).ID})
	if err != nil {
		return credits.Grant{}, err
	}
	return g, s.record(ctx, ActionCreditsAdjust, schoolID, g.ID, fmt.Sprintf("−%d créditos: %s", amount, strings.TrimSpace(note)))
}

func checkNote(note string) error {
	if len([]rune(note)) > maxNoteLen {
		return lessonplan.Invalid("observação muito longa (máx. 300 caracteres)",
			lessonplan.FieldError{Field: "note", Reason: "too_long"})
	}
	return nil
}

// AddTopup registra um aporte na Anthropic (CR-14).
func (s *Service) AddTopup(ctx context.Context, amountMicroUSD int64, note string) (ports.AnthropicTopup, error) {
	if s.topups == nil {
		return ports.AnthropicTopup{}, lessonplan.Internal("aportes da Anthropic não configurados", nil)
	}
	if amountMicroUSD < 1_000_000 || amountMicroUSD > maxTopupMicroUSD {
		return ports.AnthropicTopup{}, lessonplan.Invalid("valor do aporte deve ficar entre US$ 1 e US$ 100.000",
			lessonplan.FieldError{Field: "amount_usd", Reason: "out_of_range"})
	}
	if err := checkNote(note); err != nil {
		return ports.AnthropicTopup{}, err
	}
	t := ports.AnthropicTopup{
		ID: s.ids.NewID("top"), Kind: ports.TopupPurchase, AmountMicroUSD: amountMicroUSD, At: s.clock.Now(),
		Note: strings.TrimSpace(note), OperatorID: OperatorFrom(ctx).ID,
	}
	if err := s.topups.InsertAnthropicTopup(ctx, t); err != nil {
		return ports.AnthropicTopup{}, err
	}
	return t, s.record(ctx, ActionTopup, "", t.ID, fmt.Sprintf("US$ %.2f", float64(amountMicroUSD)/1e6))
}

// AddBalanceCheck registra o saldo lido agora no Console da Anthropic. A
// partir deste instante o disponível é esse saldo, mais os aportes seguintes,
// menos o gasto de cada chamada feita depois dele.
func (s *Service) AddBalanceCheck(ctx context.Context, balanceMicroUSD int64, note string) (ports.AnthropicTopup, error) {
	if s.topups == nil {
		return ports.AnthropicTopup{}, lessonplan.Internal("aportes da Anthropic não configurados", nil)
	}
	if balanceMicroUSD < 0 || balanceMicroUSD > maxTopupMicroUSD {
		return ports.AnthropicTopup{}, lessonplan.Invalid("saldo deve ficar entre US$ 0 e US$ 100.000",
			lessonplan.FieldError{Field: "balance_usd", Reason: "out_of_range"})
	}
	if err := checkNote(note); err != nil {
		return ports.AnthropicTopup{}, err
	}
	t := ports.AnthropicTopup{
		ID: s.ids.NewID("top"), Kind: ports.TopupBalanceCheck, AmountMicroUSD: balanceMicroUSD, At: s.clock.Now(),
		Note: strings.TrimSpace(note), OperatorID: OperatorFrom(ctx).ID,
	}
	if err := s.topups.InsertAnthropicTopup(ctx, t); err != nil {
		return ports.AnthropicTopup{}, err
	}
	return t, s.record(ctx, ActionBalanceCheck, "", t.ID, fmt.Sprintf("saldo no Console US$ %.2f", float64(balanceMicroUSD)/1e6))
}

// SchoolCreditLine é uma escola na visão geral de créditos.
type SchoolCreditLine struct {
	SchoolID   string
	SchoolName string
	Balance    appcredits.Balance
	// Percent é o uso da franquia do mês (0 com franquia zero).
	Percent int
}

// AnthropicBalance é o saldo pré-pago na Anthropic contra o comprometido (CR-14).
//
// Com uma conferência registrada, o disponível parte do saldo lido no Console
// naquele instante: conferido + aportes depois dele − gasto depois dele, pela
// hora de cada chamada. Sem conferência, vale o cálculo antigo por dia:
// comprado − gasto desde o dia do primeiro aporte.
type AnthropicBalance struct {
	Topups                []ports.AnthropicTopup // aportes e conferências, o mais antigo primeiro
	PurchasedMicroUSD     int64                  // soma dos aportes (conferências não entram)
	SpentMicroUSD         int64                  // gasto medido desde a base do saldo
	AvailableMicroUSD     int64
	CommittedUnspentMicro int64 // (franquias restantes + pacotes válidos) × US$ 0,009
	BelowCommitted        bool
	// SuggestedTopupMicro é quanto aportar na Anthropic para o disponível
	// cobrir o comprometido do mês: comprometido − disponível, nunca negativo.
	// A conta é uma só para todas as escolas.
	SuggestedTopupMicro int64
	SpentSince          string // dia (AAAA-MM-DD) do primeiro aporte; vazio sem aporte
	// Última conferência com o Console; nil sem conferência.
	Check               *ports.AnthropicTopup
	PurchasedAfterCheck int64 // aportes registrados depois da conferência
	SpentCalls          int   // chamadas desde a conferência
	SpentPartial        int   // dessas, interrompidas (saída estimada)
	SpentUnpriced       int   // dessas, sem preço na tabela (custo não somado)
}

// CreditsOverview é a página "Créditos de IA" do backoffice.
type CreditsOverview struct {
	Period    string
	Schools   []SchoolCreditLine // maior uso primeiro
	Above80   []SchoolCreditLine
	Anthropic AnthropicBalance
}

// CreditsOverview calcula o saldo de cada escola e o da Anthropic.
func (s *Service) CreditsOverview(ctx context.Context) (*CreditsOverview, error) {
	if err := s.needCredits(); err != nil {
		return nil, err
	}
	list, err := s.schools.ListSchools(ctx)
	if err != nil {
		return nil, err
	}
	out := &CreditsOverview{Period: credits.Period(s.clock.Now()), Schools: []SchoolCreditLine{}, Above80: []SchoolCreditLine{}}
	var committedCredits int64
	for _, sc := range list {
		b, err := s.credits.Balance(ctx, sc.ID)
		if err != nil {
			return nil, err
		}
		line := SchoolCreditLine{SchoolID: sc.ID, SchoolName: sc.Name, Balance: b}
		if b.Allowance > 0 {
			line.Percent = int(math.Round(float64(b.Used) * 100 / float64(b.Allowance)))
		}
		out.Schools = append(out.Schools, line)
		if b.Allowance > 0 && b.Used*100 >= b.Allowance*alertPercent {
			out.Above80 = append(out.Above80, line)
		}
		committedCredits += int64(b.Available)
	}
	sort.SliceStable(out.Schools, func(i, j int) bool { return out.Schools[i].Percent > out.Schools[j].Percent })
	sort.SliceStable(out.Above80, func(i, j int) bool { return out.Above80[i].Percent > out.Above80[j].Percent })

	a := &out.Anthropic
	a.Topups = []ports.AnthropicTopup{}
	a.CommittedUnspentMicro = committedCredits * credits.MicroUSDPerCredit
	if s.topups != nil {
		if a.Topups, err = s.topups.ListAnthropicTopups(ctx); err != nil {
			return nil, err
		}
	}
	var firstPurchase *ports.AnthropicTopup
	for i, t := range a.Topups {
		switch t.Kind {
		case ports.TopupBalanceCheck:
			a.Check = &a.Topups[i]
		default:
			a.PurchasedMicroUSD += t.AmountMicroUSD
			if firstPurchase == nil {
				firstPurchase = &a.Topups[i]
			}
		}
	}
	if a.Check != nil {
		for _, t := range a.Topups {
			if t.Kind != ports.TopupBalanceCheck && t.At.After(a.Check.At) {
				a.PurchasedAfterCheck += t.AmountMicroUSD
			}
		}
		if s.usage != nil {
			c, err := s.usage.AICostSince(ctx, a.Check.At)
			if err != nil {
				return nil, err
			}
			a.SpentMicroUSD, a.SpentCalls, a.SpentPartial, a.SpentUnpriced = c.CostMicroUSD, c.Calls, c.Partial, c.Unpriced
		}
		a.AvailableMicroUSD = a.Check.AmountMicroUSD + a.PurchasedAfterCheck - a.SpentMicroUSD
		a.BelowCommitted = a.AvailableMicroUSD < a.CommittedUnspentMicro
		a.SuggestedTopupMicro = max(a.CommittedUnspentMicro-a.AvailableMicroUSD, 0)
		return out, nil
	}
	if firstPurchase != nil && s.usage != nil {
		a.SpentSince = usage.Day(firstPurchase.At)
		days, err := s.usage.AIUsageSince(ctx, a.SpentSince)
		if err != nil {
			return nil, err
		}
		for _, d := range days {
			a.SpentMicroUSD += d.CostMicroUSD
		}
	}
	a.AvailableMicroUSD = a.PurchasedMicroUSD - a.SpentMicroUSD
	a.BelowCommitted = a.AvailableMicroUSD < a.CommittedUnspentMicro
	a.SuggestedTopupMicro = max(a.CommittedUnspentMicro-a.AvailableMicroUSD, 0)
	return out, nil
}

// CalibrationRow é uma funcionalidade num mês: créditos cobrados contra custo real (CR-15).
type CalibrationRow struct {
	Period       string
	Feature      usage.Feature
	Credits      int   // débitos e excedentes menos devoluções
	Calls        int   // chamadas reais ao modelo
	CostMicroUSD int64 // custo real de ai_calls, inclusive o das falhas
	// ErrorCostMicroUSD é a parte de CostMicroUSD gasta em chamadas que
	// falharam: a ação foi estornada e o custo ficou com a Didax. Fica fora do
	// custo por crédito e da sugestão de peso, e aparece à parte.
	ErrorCostMicroUSD int64
	MicroUSDPerCred   int64 // custo efetivo de 1 crédito, sem as falhas; 0 sem crédito cobrado
	// Flag: "prejuizo" (crédito custa mais que US$ 0,009), "folga" (menos que a metade,
	// US$ 0,0045), "sem_cobranca" (custo sem crédito) ou vazio.
	Flag    string
	Weight  int // peso atual da tabela
	Version string
	Errors  int // chamadas que falharam
}

// FeatureCalibration é uma funcionalidade somada no período, com o peso
// sugerido para o crédito custar a referência (CR-21).
type FeatureCalibration struct {
	Feature      usage.Feature
	Weight       int // peso em vigor
	Credits      int
	Calls        int
	CostMicroUSD int64
	// ErrorCostMicroUSD: custo das chamadas que falharam (estornadas), à parte.
	ErrorCostMicroUSD int64
	MicroUSDPerCred   int64
	Flag              string
	// Uses é quantas vezes a funcionalidade foi cobrada, já sem os estornos:
	// créditos de cada lançamento ÷ peso da versão daquele lançamento. Não
	// depende do peso de hoje, então mudar o peso não mexe na sugestão.
	Uses float64
	// Suggested é o menor peso inteiro com que o crédito não passa da
	// referência: ⌈custo sem falhas ÷ usos ÷ US$ 0,009⌉, de 1 a MaxWeight.
	Suggested int
	// Basis diz de onde veio a sugestão: "custo_por_uso", "custo_por_chamada"
	// (houve custo sem crédito cobrado) ou "sem_uso" (fica o peso atual).
	Basis string

	errors int // chamadas que falharam, para a sugestão por chamada
}

// CalibrationReport é a aba "Calibração de pesos".
type CalibrationReport struct {
	Rows     []CalibrationRow     // por mês e funcionalidade
	Features []FeatureCalibration // somado no período, todas as funcionalidades cobradas
	Table    credits.WeightTable  // tabela em vigor
}

// suggestWeight calcula o peso sugerido a partir do custo sem as falhas
// estornadas: por uso cobrado (usos = créditos ÷ peso da época de cada
// cobrança) ou, sem cobrança, por chamada bem-sucedida. O peso de hoje só é o
// resultado quando não houve uso.
func suggestWeight(weight int, uses float64, okCalls int, cost int64) (int, string) {
	ref := float64(credits.MicroUSDPerCredit)
	var n float64
	basis := "sem_uso"
	switch {
	case uses > 0 && cost > 0:
		n, basis = float64(cost)/(uses*ref), "custo_por_uso"
	case okCalls > 0 && cost > 0:
		n, basis = float64(cost)/(float64(okCalls)*ref), "custo_por_chamada"
	default:
		return weight, basis
	}
	// Folga de arredondamento: 3,0000000001 é 3, não 4.
	w := int(math.Ceil(n - 1e-9))
	return min(max(w, 1), credits.MaxWeight), basis
}

// weightOf devolve o peso que cobrou o lançamento e: o da tabela gravada no
// banco com a versão dele; se ela não tinha a funcionalidade, ou a versão nunca
// foi gravada, o do código daquela versão ou o que valia na data da cobrança
// (era o que a tabela herdava). Sem peso, 0.
func weightOf(tables map[string]credits.WeightTable, e credits.Entry) int {
	if t, ok := tables[e.WeightsVersion]; ok {
		if w := t.Weights[e.Feature]; w > 0 {
			return w
		}
	} else if w, ok := credits.CodeWeight(e.WeightsVersion, e.Feature); ok && w > 0 {
		return w
	}
	w, _ := credits.CodeWeightAt(e.At, e.Feature)
	return w
}

// Calibration cruza o extrato com o custo real dos últimos months meses.
func (s *Service) Calibration(ctx context.Context, months int) (*CalibrationReport, error) {
	if err := s.needCredits(); err != nil {
		return nil, err
	}
	table, err := s.credits.CurrentWeights(ctx)
	if err != nil {
		return nil, err
	}
	history, err := s.credits.WeightHistory(ctx)
	if err != nil {
		return nil, err
	}
	tables := map[string]credits.WeightTable{table.Version: table}
	for _, t := range history {
		tables[t.Version] = t
	}
	if months < 1 || months > maxCalibrationMonth {
		months = 3
	}
	now := s.clock.Now()
	first := time.Date(now.Year(), now.Month(), 1, 12, 0, 0, 0, time.UTC).AddDate(0, -(months - 1), 0)
	fromPeriod := credits.Period(first)
	entries, err := s.credits.EntriesSince(ctx, fromPeriod)
	if err != nil {
		return nil, err
	}
	type key struct {
		period  string
		feature usage.Feature
	}
	rows := map[key]*CalibrationRow{}
	uses := map[usage.Feature]float64{}
	get := func(k key) *CalibrationRow {
		r := rows[k]
		if r == nil {
			w, _ := table.Weight(k.feature)
			r = &CalibrationRow{Period: k.period, Feature: k.feature, Weight: w, Version: table.Version}
			rows[k] = r
		}
		return r
	}
	for _, e := range entries {
		switch e.Kind {
		case credits.KindDebit, credits.KindOverage:
			get(key{e.Period, e.Feature}).Credits += e.Credits
			if w := weightOf(tables, e); w > 0 {
				uses[e.Feature] += float64(e.Credits) / float64(w)
			}
		case credits.KindRefund:
			get(key{e.Period, e.Feature}).Credits -= e.Credits
			if w := weightOf(tables, e); w > 0 {
				uses[e.Feature] -= float64(e.Credits) / float64(w)
			}
		}
	}
	if s.usage != nil {
		days, err := s.usage.AIUsageSince(ctx, fromPeriod+"-01")
		if err != nil {
			return nil, err
		}
		for _, d := range days {
			r := get(key{d.Day[:7], d.Feature})
			r.Calls += d.Count
			r.Errors += d.Errors
			r.CostMicroUSD += d.CostMicroUSD
			r.ErrorCostMicroUSD += d.ErrorCostMicroUSD
		}
	}
	out := make([]CalibrationRow, 0, len(rows))
	byFeature := map[usage.Feature]*FeatureCalibration{}
	for _, f := range credits.Features() {
		w, _ := table.Weight(f)
		byFeature[f] = &FeatureCalibration{Feature: f, Weight: w}
	}
	for _, r := range rows {
		r.MicroUSDPerCred, r.Flag = calibrationFlag(r.Credits, r.CostMicroUSD-r.ErrorCostMicroUSD)
		out = append(out, *r)
		fc := byFeature[r.Feature]
		if fc == nil { // custo de funcionalidade fora da tabela (ex.: desconhecida)
			fc = &FeatureCalibration{Feature: r.Feature}
			byFeature[r.Feature] = fc
		}
		fc.Credits += r.Credits
		fc.Calls += r.Calls
		fc.errors += r.Errors
		fc.CostMicroUSD += r.CostMicroUSD
		fc.ErrorCostMicroUSD += r.ErrorCostMicroUSD
	}
	report := &CalibrationReport{Rows: out, Table: table, Features: make([]FeatureCalibration, 0, len(byFeature))}
	for _, fc := range byFeature {
		okCost := fc.CostMicroUSD - fc.ErrorCostMicroUSD
		fc.MicroUSDPerCred, fc.Flag = calibrationFlag(fc.Credits, okCost)
		fc.Uses = max(uses[fc.Feature], 0)
		if fc.Weight > 0 {
			fc.Suggested, fc.Basis = suggestWeight(fc.Weight, fc.Uses, fc.Calls-fc.errors, okCost)
		}
		report.Features = append(report.Features, *fc)
	}
	sort.Slice(report.Features, func(i, j int) bool {
		a, b := report.Features[i], report.Features[j]
		if a.CostMicroUSD != b.CostMicroUSD {
			return a.CostMicroUSD > b.CostMicroUSD
		}
		return a.Feature < b.Feature
	})
	sort.Slice(out, func(i, j int) bool {
		if out[i].Period != out[j].Period {
			return out[i].Period > out[j].Period
		}
		return out[i].CostMicroUSD > out[j].CostMicroUSD
	})
	report.Rows = out
	return report, nil
}

// calibrationFlag devolve o custo de 1 crédito e a leitura (CR-15).
func calibrationFlag(creditsCharged int, cost int64) (int64, string) {
	switch {
	case creditsCharged > 0:
		per := cost / int64(creditsCharged)
		if per > calibrationHighUSD {
			return per, "prejuizo"
		}
		if cost > 0 && per < calibrationLowUSD {
			return per, "folga"
		}
		return per, ""
	case cost > 0:
		return 0, "sem_cobranca"
	}
	return 0, ""
}

// CreditWeights devolve a tabela em vigor e o histórico de versões (CR-21).
func (s *Service) CreditWeights(ctx context.Context) (credits.WeightTable, []credits.WeightTable, error) {
	if err := s.needCredits(); err != nil {
		return credits.WeightTable{}, nil, err
	}
	cur, err := s.credits.CurrentWeights(ctx)
	if err != nil {
		return credits.WeightTable{}, nil, err
	}
	hist, err := s.credits.WeightHistory(ctx)
	return cur, hist, err
}

// SaveCreditWeights grava uma versão nova da tabela de pesos e audita o que
// mudou. Vale para todas as escolas e para a tela do professor.
func (s *Service) SaveCreditWeights(ctx context.Context, base string, weights map[usage.Feature]int, note string) (credits.WeightTable, error) {
	if err := s.needCredits(); err != nil {
		return credits.WeightTable{}, err
	}
	prev, err := s.credits.CurrentWeights(ctx)
	if err != nil {
		return credits.WeightTable{}, err
	}
	t, err := s.credits.SaveWeights(ctx, appcredits.SaveWeightsInput{BaseVersion: base, Weights: weights, Note: note, OperatorID: OperatorFrom(ctx).ID})
	if err != nil {
		return credits.WeightTable{}, err
	}
	var changes []string
	for _, f := range credits.Features() {
		if a, b := prev.Weights[f], t.Weights[f]; a != b {
			changes = append(changes, fmt.Sprintf("%s %d → %d", f, a, b))
		}
	}
	detail := fmt.Sprintf("versão %s → %s: %s (%s)", prev.Version, t.Version, strings.Join(changes, "; "), t.Note)
	return t, s.record(ctx, ActionCreditsWeights, "", t.Version, detail)
}

// SchoolStatement é o extrato de créditos da escola num mês, para enviar à
// escola (CR-13): devolve também o cadastro, para o cabeçalho do documento.
func (s *Service) SchoolStatement(ctx context.Context, schoolID, period string) (*school.School, appcredits.Statement, error) {
	if err := s.needCredits(); err != nil {
		return nil, appcredits.Statement{}, err
	}
	sc, err := s.schools.FindSchool(ctx, schoolID)
	if err != nil {
		return nil, appcredits.Statement{}, err
	}
	st, err := s.credits.Statement(ctx, schoolID, period)
	if err != nil {
		return nil, appcredits.Statement{}, err
	}
	return sc, st, nil
}
