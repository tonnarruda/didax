package backoffice

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/proposal"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Consumo de IA do 2.0 (RF-007, D-14): visões por organização, escola,
// professor, provedor/modelo, funcionalidade e dia, num período livre.

// UsageLine é um recorte do consumo.
type UsageLine struct {
	Key          string
	Label        string
	Extra        string // escola do professor, provedor do modelo…
	Operations   int
	Errors       int
	InputTokens  int64
	OutputTokens int64
	CostMicroUSD int64
	CostCents    int64
	// Features distintas usadas no recorte.
	Features int
	featSet  map[usage.Feature]bool
}

func (l *UsageLine) add(d ports.AIUsageDay, rate int64) {
	l.Operations += d.Count
	l.Errors += d.Errors
	l.InputTokens += d.Tokens.Input + d.Tokens.CacheRead + d.Tokens.CacheWrite
	l.OutputTokens += d.Tokens.Output
	l.CostMicroUSD += d.CostMicroUSD
	l.CostCents += costCents(d.CostMicroUSD, rate)
	if l.featSet == nil {
		l.featSet = map[usage.Feature]bool{}
	}
	l.featSet[d.Feature] = true
	l.Features = len(l.featSet)
}

// AvgCostCents é o custo médio por operação.
func (l UsageLine) AvgCostCents() int64 {
	if l.Operations == 0 {
		return 0
	}
	return l.CostCents / int64(l.Operations)
}

// SuccessRate é a taxa de sucesso em % (100 sem operação).
func (l UsageLine) SuccessRate() float64 {
	if l.Operations == 0 {
		return 100
	}
	return float64(l.Operations-l.Errors) * 100 / float64(l.Operations)
}

// AIConsumption é o consumo num período.
type AIConsumption struct {
	From, To       string
	BRLPerUSDCents int64
	Total          UsageLine
	ByOrganization []UsageLine
	BySchool       []UsageLine
	ByTeacher      []UsageLine
	ByModel        []UsageLine
	ByFeature      []UsageLine
	ByDay          []UsageLine
	ByMonth        []UsageLine
}

// ConsumptionFilter recorta o consumo.
type ConsumptionFilter struct {
	From, To       string // AAAA-MM-DD; vazio = últimos 30 dias
	OrganizationID string
	SchoolID       string
}

func (s *Service) consumptionRange(f ConsumptionFilter) (string, string, error) {
	today := s.today()
	to := f.To
	if to == "" || to > today {
		to = today
	}
	from := f.From
	if from == "" {
		t, _ := time.Parse(time.DateOnly, to)
		from = t.AddDate(0, 0, -29).Format(time.DateOnly)
	}
	if _, err := time.Parse(time.DateOnly, from); err != nil {
		return "", "", lessonplan.Invalid("data inicial inválida", lessonplan.FieldError{Field: "from", Reason: "invalid"})
	}
	if _, err := time.Parse(time.DateOnly, to); err != nil || to < from {
		return "", "", lessonplan.Invalid("data final inválida", lessonplan.FieldError{Field: "to", Reason: "invalid"})
	}
	fromT, _ := time.Parse(time.DateOnly, from)
	toT, _ := time.Parse(time.DateOnly, to)
	if toT.Sub(fromT) > 400*24*time.Hour {
		return "", "", lessonplan.Invalid("período máximo de 400 dias", lessonplan.FieldError{Field: "from", Reason: "out_of_range"})
	}
	return from, to, nil
}

// fxConverter devolve o câmbio de cada dia (cadastro; antes dele, a tabela).
func (s *Service) fxConverter(ctx context.Context) (func(day string) int64, int64, error) {
	fallback := int64(proposal.DefaultBRLPerUSDCents)
	if s.proposals != nil {
		t, err := s.proposals.PriceTable(ctx)
		if err != nil {
			return nil, 0, err
		}
		if c := t.Current(); c.BRLPerUSDCents > 0 {
			fallback = c.BRLPerUSDCents
		}
	}
	sched, err := s.fxSchedule(ctx)
	if err != nil {
		return nil, 0, err
	}
	shown := fallback
	if r, ok := sched.On(s.today()); ok {
		shown = r.BRLPerUSDCents
	}
	return func(day string) int64 { return rateOn(sched, day, fallback) }, shown, nil
}

// usageRows lê os totais diários do período.
func (s *Service) usageRows(ctx context.Context, from, to string) ([]ports.AIUsageDay, error) {
	if s.usage == nil {
		return nil, nil
	}
	rows, err := s.usage.AIUsageSince(ctx, from)
	if err != nil {
		return nil, err
	}
	out := rows[:0:0]
	for _, r := range rows {
		if r.Day <= to {
			out = append(out, r)
		}
	}
	return out, nil
}

// AIConsumption agrega o consumo (RF-007 visões de consumo).
func (s *Service) AIConsumption(ctx context.Context, f ConsumptionFilter) (*AIConsumption, error) {
	from, to, err := s.consumptionRange(f)
	if err != nil {
		return nil, err
	}
	rateFor, shown, err := s.fxConverter(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.usageRows(ctx, from, to)
	if err != nil {
		return nil, err
	}
	orgOf, err := s.SchoolOrganizations(ctx)
	if err != nil {
		return nil, err
	}
	orgNames, err := s.OrganizationNames(ctx)
	if err != nil {
		return nil, err
	}
	schoolNames := map[string]string{}
	if list, err := s.schools.ListSchools(ctx); err == nil {
		for _, sc := range list {
			schoolNames[sc.ID] = sc.Name
		}
	}
	userNames := map[string]string{}
	userSchool := map[string]string{}

	out := &AIConsumption{From: from, To: to, BRLPerUSDCents: shown}
	byOrg, bySchool, byTeacher, byModel, byFeat, byDay, byMonth := map[string]*UsageLine{}, map[string]*UsageLine{}, map[string]*UsageLine{}, map[string]*UsageLine{}, map[string]*UsageLine{}, map[string]*UsageLine{}, map[string]*UsageLine{}
	get := func(m map[string]*UsageLine, key string) *UsageLine {
		l, ok := m[key]
		if !ok {
			l = &UsageLine{Key: key}
			m[key] = l
		}
		return l
	}
	for _, d := range rows {
		org := orgOf[d.TenantID]
		if f.OrganizationID != "" && org != f.OrganizationID {
			continue
		}
		if f.SchoolID != "" && d.TenantID != f.SchoolID {
			continue
		}
		rate := rateFor(d.Day)
		out.Total.add(d, rate)
		get(byOrg, org).add(d, rate)
		get(bySchool, d.TenantID).add(d, rate)
		if d.UserID != "" {
			get(byTeacher, d.UserID).add(d, rate)
			userSchool[d.UserID] = d.TenantID
		}
		provider := d.Provider
		if provider == "" {
			provider = "anthropic"
		}
		get(byModel, provider+"/"+d.Model).add(d, rate)
		get(byFeat, string(d.Feature)).add(d, rate)
		get(byDay, d.Day).add(d, rate)
		get(byMonth, d.Day[:7]).add(d, rate)
	}
	for id := range byTeacher {
		if u, err := s.users.FindUserByID(ctx, id); err == nil {
			userNames[id] = u.Name
		}
	}
	flat := func(m map[string]*UsageLine, label func(string) (string, string), byKey bool) []UsageLine {
		list := make([]UsageLine, 0, len(m))
		for k, l := range m {
			l.Label, l.Extra = label(k)
			list = append(list, *l)
		}
		sort.Slice(list, func(i, j int) bool {
			if byKey {
				return list[i].Key < list[j].Key
			}
			if list[i].CostMicroUSD != list[j].CostMicroUSD {
				return list[i].CostMicroUSD > list[j].CostMicroUSD
			}
			return list[i].Operations > list[j].Operations
		})
		return list
	}
	out.ByOrganization = flat(byOrg, func(k string) (string, string) {
		if k == "" {
			return "Sem organização", ""
		}
		return orNameOr(orgNames[k], k), ""
	}, false)
	out.BySchool = flat(bySchool, func(k string) (string, string) { return orNameOr(schoolNames[k], k), orgNames[orgOf[k]] }, false)
	out.ByTeacher = flat(byTeacher, func(k string) (string, string) {
		return orNameOr(userNames[k], k), schoolNames[userSchool[k]]
	}, false)
	out.ByModel = flat(byModel, func(k string) (string, string) {
		p, m, _ := strings.Cut(k, "/")
		return m, p
	}, false)
	out.ByFeature = flat(byFeat, func(k string) (string, string) { return FeatureLabel(usage.Feature(k)), "" }, false)
	out.ByDay = flat(byDay, func(k string) (string, string) { return k, "" }, true)
	out.ByMonth = flat(byMonth, func(k string) (string, string) { return k, "" }, true)
	return out, nil
}

func orNameOr(name, id string) string {
	if name == "" {
		return id
	}
	return name
}

// featureLabels são os nomes das funcionalidades monitoradas (RF-007).
var featureLabels = map[usage.Feature]string{
	usage.FeaturePlanGenerate: "Plano de aula", usage.FeaturePlanTransform: "Revisão de plano", usage.FeaturePlanAnnual: "Plano anual",
	usage.FeaturePlanSequence: "Sequência didática", usage.FeaturePlanClarify: "Perguntas do plano",
	usage.FeatureQuestions: "Geração de questões", usage.FeatureAssessment: "Criação de avaliações", usage.FeatureMaterial: "Materiais e adaptação",
	usage.FeatureRecovery: "Recuperação", usage.FeatureScanGrade: "Correção objetiva", usage.FeatureOpenGrade: "Correção discursiva",
	usage.FeatureOpenGradeBatch: "Correção discursiva em lote", usage.FeatureTranscription: "Transcrição de respostas",
	usage.FeatureFeedback: "Análise de desempenho", usage.FeatureChat: "Assistente", usage.FeatureQuiz: "Quiz", usage.FeatureQuizEdit: "Edição de quiz",
	usage.FeatureLiteracyPrompt: "Letramento: proposta", usage.FeatureLiteracyTranscribe: "Letramento: transcrição",
	usage.FeatureLiteracyEvaluate: "Correção de redações", usage.FeatureLiteracyEnem: "Redação ENEM", usage.FeatureUnknown: "Não identificada",
}

// FeatureLabel é o nome da funcionalidade para a tela.
func FeatureLabel(f usage.Feature) string {
	if l, ok := featureLabels[f]; ok {
		return l
	}
	return string(f)
}

// MonitoredFeatures lista as funcionalidades com nome, para filtros e políticas.
func MonitoredFeatures() []usage.Feature {
	out := append([]usage.Feature(nil), usage.Features()...)
	return append(out, usage.FeatureLiteracyPrompt, usage.FeatureLiteracyTranscribe, usage.FeatureLiteracyEvaluate, usage.FeatureLiteracyEnem)
}

// ---------------------------------------------------------------- política --

// Política de uso de IA (RF-007 gestão de limites, D-15). Nesta versão a
// política alerta; não bloqueia.
const (
	KindAIPolicies      = "ai_usage_policies"
	ActionAIPolicy      = "ia.limite"
	ScopeGlobal         = "global"      // vale para cada escola
	ScopePlan           = "plano"       // vale para cada escola do plano
	ScopeOrganization   = "organizacao" // soma as escolas da organização
	DefaultAlertPercent = 80
	maxPolicyNotes      = 500
)

// AIPolicy é um limite mensal de IA.
type AIPolicy struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Scope          string    `json:"scope"`
	PlanID         string    `json:"plan_id,omitempty"`
	OrganizationID string    `json:"organization_id,omitempty"`
	Feature        string    `json:"feature,omitempty"` // vazio = todas
	MonthlyOps     int       `json:"monthly_ops"`       // 0 = sem limite
	MonthlyCents   int64     `json:"monthly_cents"`     // custo em centavos; 0 = sem limite
	AlertPercent   int       `json:"alert_percent"`
	Active         bool      `json:"active"`
	Notes          string    `json:"notes,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	UpdatedBy      string    `json:"updated_by"`
}

func (p *AIPolicy) normalizeValidate(s *Service, ctx context.Context) error {
	p.Name = strings.TrimSpace(p.Name)
	p.Notes = strings.TrimSpace(p.Notes)
	if p.AlertPercent == 0 {
		p.AlertPercent = DefaultAlertPercent
	}
	var fe []lessonplan.FieldError
	add := func(f, r string) { fe = append(fe, lessonplan.FieldError{Field: f, Reason: r}) }
	if p.Name == "" || utf8.RuneCountInString(p.Name) > 120 {
		add("name", "invalid")
	}
	switch p.Scope {
	case ScopeGlobal:
		p.PlanID, p.OrganizationID = "", ""
	case ScopePlan:
		p.OrganizationID = ""
		if _, err := s.FindPlan(ctx, p.PlanID); err != nil {
			add("plan_id", "invalid")
		}
	case ScopeOrganization:
		p.PlanID = ""
		if _, err := s.FindOrganization(ctx, p.OrganizationID); err != nil {
			add("organization_id", "invalid")
		}
	default:
		add("scope", "invalid")
	}
	if p.Feature != "" {
		ok := false
		for _, f := range MonitoredFeatures() {
			ok = ok || string(f) == p.Feature
		}
		if !ok {
			add("feature", "invalid")
		}
	}
	if p.MonthlyOps < 0 || p.MonthlyCents < 0 || (p.MonthlyOps == 0 && p.MonthlyCents == 0) {
		add("monthly_ops", "required")
	}
	if p.AlertPercent < 1 || p.AlertPercent > 100 {
		add("alert_percent", "out_of_range")
	}
	if utf8.RuneCountInString(p.Notes) > maxPolicyNotes {
		add("notes", "too_long")
	}
	if len(fe) > 0 {
		return lessonplan.Invalid("confira os campos do limite", fe...)
	}
	return nil
}

func (p AIPolicy) describe() string {
	var parts []string
	parts = append(parts, p.Scope)
	if p.Feature != "" {
		parts = append(parts, "funcionalidade "+p.Feature)
	}
	if p.MonthlyOps > 0 {
		parts = append(parts, fmt.Sprintf("%d operações/mês", p.MonthlyOps))
	}
	if p.MonthlyCents > 0 {
		parts = append(parts, fmt.Sprintf("%d centavos/mês", p.MonthlyCents))
	}
	parts = append(parts, fmt.Sprintf("alerta em %d%%", p.AlertPercent))
	if !p.Active {
		parts = append(parts, "inativo")
	}
	return strings.Join(parts, ", ")
}

// ListAIPolicies lista os limites.
func (s *Service) ListAIPolicies(ctx context.Context) ([]AIPolicy, error) {
	if err := s.needRecords(); err != nil {
		return nil, err
	}
	var list []AIPolicy
	if err := s.records.ListRecords(ctx, KindAIPolicies, &list); err != nil {
		return nil, err
	}
	return list, nil
}

// SaveAIPolicy cria (ID vazio) ou altera um limite; auditado com antes → depois.
func (s *Service) SaveAIPolicy(ctx context.Context, p AIPolicy) (*AIPolicy, error) {
	if err := s.needRecords(); err != nil {
		return nil, err
	}
	if err := p.normalizeValidate(s, ctx); err != nil {
		return nil, err
	}
	now := s.clock.Now()
	p.UpdatedAt, p.UpdatedBy = now, s.actor(ctx)
	before := "novo"
	if p.ID == "" {
		p.ID = s.ids.NewID("pol")
		p.CreatedAt = now
	} else {
		var cur AIPolicy
		if err := s.records.GetRecord(ctx, KindAIPolicies, p.ID, &cur); err != nil {
			if isNotFound(err) {
				return nil, lessonplan.NotFound("limite não encontrado")
			}
			return nil, err
		}
		p.CreatedAt = cur.CreatedAt
		before = cur.describe()
	}
	if err := s.records.PutRecord(ctx, KindAIPolicies, p.ID, p); err != nil {
		return nil, err
	}
	return &p, s.record(ctx, ActionAIPolicy, "", p.ID, fmt.Sprintf("%s: %s → %s", p.Name, before, p.describe()))
}

// DeleteAIPolicy remove o limite (auditado).
func (s *Service) DeleteAIPolicy(ctx context.Context, id string) error {
	if err := s.needRecords(); err != nil {
		return err
	}
	var cur AIPolicy
	if err := s.records.GetRecord(ctx, KindAIPolicies, id, &cur); err != nil {
		if isNotFound(err) {
			return lessonplan.NotFound("limite não encontrado")
		}
		return err
	}
	if err := s.records.DeleteRecord(ctx, KindAIPolicies, id); err != nil {
		return err
	}
	return s.record(ctx, ActionAIPolicy, "", id, fmt.Sprintf("%s: %s → removido", cur.Name, cur.describe()))
}

// PolicyStatus é a situação de um limite para um sujeito no mês corrente.
type PolicyStatus struct {
	Policy      AIPolicy
	SubjectType string // escola ou organizacao
	SubjectID   string
	SubjectName string
	UsedOps     int
	UsedCents   int64
	// Percent é o maior percentual entre operações e custo.
	Percent int
	Level   string // ok, alerta, excedido
}

// Níveis da política.
const (
	LevelOK       = "ok"
	LevelAlert    = "alerta"
	LevelExceeded = "excedido"
)

// AIPolicyStatus avalia os limites ativos no mês corrente (D-15).
func (s *Service) AIPolicyStatus(ctx context.Context) ([]PolicyStatus, error) {
	policies, err := s.ListAIPolicies(ctx)
	if err != nil {
		return nil, err
	}
	month := s.today()[:7]
	rateFor, _, err := s.fxConverter(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.usageRows(ctx, month+"-01", s.today())
	if err != nil {
		return nil, err
	}
	orgOf, err := s.SchoolOrganizations(ctx)
	if err != nil {
		return nil, err
	}
	orgNames, err := s.OrganizationNames(ctx)
	if err != nil {
		return nil, err
	}
	schools, err := s.schools.ListSchools(ctx)
	if err != nil {
		return nil, err
	}
	planOf := map[string]string{}
	for _, sc := range schools {
		if t, err := s.SchoolTerms(ctx, sc.ID); err == nil {
			planOf[sc.ID] = t.PlanID
		}
	}
	type tally struct {
		ops   int
		cents int64
	}
	// uso[escola][funcionalidade]
	use := map[string]map[string]*tally{}
	for _, d := range rows {
		m := use[d.TenantID]
		if m == nil {
			m = map[string]*tally{}
			use[d.TenantID] = m
		}
		for _, key := range []string{"", string(d.Feature)} {
			t := m[key]
			if t == nil {
				t = &tally{}
				m[key] = t
			}
			t.ops += d.Count
			t.cents += costCents(d.CostMicroUSD, rateFor(d.Day))
		}
	}
	eval := func(p AIPolicy, kind, id, name string, ops int, cents int64) PolicyStatus {
		st := PolicyStatus{Policy: p, SubjectType: kind, SubjectID: id, SubjectName: name, UsedOps: ops, UsedCents: cents, Level: LevelOK}
		if p.MonthlyOps > 0 {
			st.Percent = ops * 100 / p.MonthlyOps
		}
		if p.MonthlyCents > 0 {
			if pc := int(cents * 100 / p.MonthlyCents); pc > st.Percent {
				st.Percent = pc
			}
		}
		switch {
		case st.Percent >= 100:
			st.Level = LevelExceeded
		case st.Percent >= p.AlertPercent:
			st.Level = LevelAlert
		}
		return st
	}
	var out []PolicyStatus
	for _, p := range policies {
		if !p.Active {
			continue
		}
		switch p.Scope {
		case ScopeOrganization:
			var ops int
			var cents int64
			for sid, m := range use {
				if orgOf[sid] != p.OrganizationID {
					continue
				}
				if t := m[p.Feature]; t != nil {
					ops += t.ops
					cents += t.cents
				}
			}
			out = append(out, eval(p, "organizacao", p.OrganizationID, orgNames[p.OrganizationID], ops, cents))
		default:
			for _, sc := range schools {
				if p.Scope == ScopePlan && planOf[sc.ID] != p.PlanID {
					continue
				}
				var ops int
				var cents int64
				if t := use[sc.ID][p.Feature]; t != nil {
					ops, cents = t.ops, t.cents
				}
				out = append(out, eval(p, "escola", sc.ID, sc.Name, ops, cents))
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Percent > out[j].Percent })
	return out, nil
}
