package backoffice

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Configurações globais e feature flags (RF-012, D-04, D-20).
const (
	KindSettings     = "settings"
	KindFeatureFlags = "feature_flags"
	ActionSetting    = "configuracao.alterar"
	ActionFlag       = "feature_flag.alterar"
)

// Tipos de valor.
const (
	SettingText    = "texto"
	SettingNumber  = "numero"
	SettingBool    = "booleano"
	SettingWeights = "pesos"
)

// SettingDef é uma configuração conhecida, com o valor padrão.
type SettingDef struct {
	Key         string
	Category    string
	Label       string
	Description string
	Type        string
	Default     any
	// Technical: o Admin Técnico pode alterar (D-04).
	Technical bool
	Min, Max  float64
	// Secret nunca é guardada aqui (RF-012: segredos em mecanismo seguro).
}

// Chaves usadas pelo código.
const (
	SettingHealthWeights   = "analytics.health_pesos"
	SettingInactiveDays    = "analytics.escola_sem_uso_dias"
	SettingNewSchoolDays   = "analytics.escola_nova_dias"
	SettingExpiringDays    = "comercial.alerta_vencimento_dias"
	SettingLicenseOverflow = "comercial.excesso_licenca"
	SettingAIGrowthPercent = "ia.alerta_crescimento_pct"
	SettingAIGrowthMinCost = "ia.alerta_crescimento_min_centavos"
	// SettingAIWeeklyPerClass: ações de IA por turma por semana (D-21).
	SettingAIWeeklyPerClass = "ia.acoes_por_turma_semana"
	// Premissas de rentabilidade (DIDAX-COM-005 §9 e §7.3).
	SettingTaxPct          = "rentabilidade.impostos_pct"
	SettingPaymentFeePct   = "rentabilidade.pagamentos_pct"
	SettingDefaultPct      = "rentabilidade.inadimplencia_pct"
	SettingSupportCents    = "rentabilidade.suporte_escola_centavos"
	SettingSetupCostCents  = "rentabilidade.implantacao_custo_centavos"
	SettingFixedCostsCents = "rentabilidade.custos_fixos_centavos"
	SettingProLaboreCents  = "rentabilidade.pro_labore_centavos"
	SettingLiteracyMargin  = "letramento.margem_alvo_pct"
)

// DefaultAIWeeklyPerClass: 5 por turma por dia × 7 dias, numa janela semanal
// para o professor poder planejar a semana de uma vez (decisão do Ton).
const DefaultAIWeeklyPerClass = 35

// HealthWeights são os pesos do Health Score (RF-008), em %.
type HealthWeights struct {
	Teachers  int `json:"professores"`
	Frequency int `json:"frequencia"`
	Diversity int `json:"diversidade"`
	Growth    int `json:"evolucao"`
}

var settingDefs = []SettingDef{
	{Key: "geral.nome_plataforma", Category: "geral", Label: "Nome da plataforma", Type: SettingText, Default: "DIDAX"},
	{Key: "geral.email_suporte", Category: "geral", Label: "E-mail de suporte", Description: "Mostrado às escolas nas mensagens de erro.", Type: SettingText, Default: "suporte@didax.com.br"},
	{Key: SettingExpiringDays, Category: "comercial", Label: "Alerta de vencimento de contrato (dias)", Type: SettingNumber, Default: 30, Min: 1, Max: 180},
	{Key: SettingLicenseOverflow, Category: "comercial", Label: "Excesso de alunos sobre a licença", Description: "Hoje só alerta. O bloqueio ou a cobrança adicional depende da política comercial.", Type: SettingText, Default: "alertar"},
	{Key: SettingHealthWeights, Category: "analytics", Label: "Pesos do Health Score", Description: "Professores ativos, frequência, diversidade e evolução. A soma precisa dar 100.", Type: SettingWeights, Default: HealthWeights{Teachers: 35, Frequency: 30, Diversity: 20, Growth: 15}},
	{Key: SettingInactiveDays, Category: "analytics", Label: "Escola sem utilização (dias)", Description: "Dias sem nenhuma operação de IA para entrar no alerta.", Type: SettingNumber, Default: 14, Min: 1, Max: 120},
	{Key: SettingNewSchoolDays, Category: "analytics", Label: "Escola recém-implantada (dias)", Description: "Até quantos dias do cadastro a escola fica sem nota de saúde.", Type: SettingNumber, Default: 30, Min: 0, Max: 180},
	{Key: SettingAIGrowthPercent, Category: "ia", Label: "Crescimento atípico de consumo (%)", Description: "Alerta quando o custo dos últimos 7 dias passa a média semanal das 4 anteriores em mais que este percentual.", Type: SettingNumber, Default: 100, Min: 10, Max: 1000, Technical: true},
	{Key: SettingAIGrowthMinCost, Category: "ia", Label: "Custo mínimo para o alerta de crescimento (centavos)", Type: SettingNumber, Default: 2000, Min: 0, Max: 10_000_000, Technical: true},
	{Key: SettingAIWeeklyPerClass, Category: "ia", Label: "Ações de IA por turma por semana", Description: "Limite de uso da IA de cada pessoa: este número × turmas do professor (quem não tem turma conta como 1). Renova na segunda-feira. A correção de provas não conta.", Type: SettingNumber, Default: DefaultAIWeeklyPerClass, Min: 1, Max: 10_000},
	{Key: SettingTaxPct, Category: "rentabilidade", Label: "Impostos sobre a receita (%)", Description: "Premissa de planejamento do DIDAX-COM-005 §9.3. Confirmar com a contabilidade conforme o enquadramento tributário.", Type: SettingNumber, Default: 16, Min: 0, Max: 50},
	{Key: SettingPaymentFeePct, Category: "rentabilidade", Label: "Custo dos meios de pagamento (%)", Type: SettingNumber, Default: 2, Min: 0, Max: 20},
	{Key: SettingDefaultPct, Category: "rentabilidade", Label: "Provisão de inadimplência (%)", Description: "Sobre o valor faturado no mês.", Type: SettingNumber, Default: 3, Min: 0, Max: 50},
	{Key: SettingSupportCents, Category: "rentabilidade", Label: "Custo de suporte por escola (centavos/mês)", Description: "Uma pessoa a R$ 7.000 com encargos atende 40 escolas: R$ 175 por escola (§9.2).", Type: SettingNumber, Default: 17500, Min: 0, Max: 10_000_000},
	{Key: SettingSetupCostCents, Category: "rentabilidade", Label: "Custo operacional da implantação (centavos)", Description: "Entra no mês de início do contrato novo, mesmo com a implantação isenta (§4).", Type: SettingNumber, Default: 60000, Min: 0, Max: 10_000_000},
	{Key: SettingFixedCostsCents, Category: "rentabilidade", Label: "Custos fixos mensais (centavos)", Description: "Infraestrutura, contabilidade, ferramentas, jurídico e LGPD (§9.1). Rateados igualmente entre as escolas com contrato.", Type: SettingNumber, Default: 301200, Min: 0, Max: 1_000_000_000},
	{Key: SettingProLaboreCents, Category: "rentabilidade", Label: "Pró-labore dos sócios (centavos/mês)", Description: "Cenário separado do §9.4: descontado só no resultado consolidado.", Type: SettingNumber, Default: 0, Min: 0, Max: 1_000_000_000},
	{Key: SettingLiteracyMargin, Category: "rentabilidade", Label: "Margem alvo do Letramento (%)", Description: "Preço mínimo do pacote = custo medido ÷ (1 − margem), §7.3.", Type: SettingNumber, Default: 60, Min: 0, Max: 95},
	{Key: "tecnica.retencao_auditoria_dias", Category: "tecnica", Label: "Retenção da auditoria (dias)", Description: "Política de retenção (RF-011). A limpeza automática ainda não roda.", Type: SettingNumber, Default: 1825, Min: 365, Max: 3650, Technical: true},
	{Key: "tecnica.retencao_logs_dias", Category: "tecnica", Label: "Retenção dos logs técnicos (dias)", Type: SettingNumber, Default: 90, Min: 7, Max: 730, Technical: true},
	{Key: "notificacoes.email_alertas", Category: "notificacoes", Label: "E-mail para alertas operacionais", Description: "O envio ainda não está ligado; fica registrado para quando estiver.", Type: SettingText, Default: ""},
}

// storedSetting é o valor gravado (só as alteradas) e o histórico.
type storedSetting struct {
	Key       string          `json:"key"`
	Value     string          `json:"value"` // JSON
	Version   int             `json:"version"`
	UpdatedAt time.Time       `json:"updated_at"`
	UpdatedBy string          `json:"updated_by"`
	History   []SettingChange `json:"history"`
}

// SettingChange é uma alteração da configuração.
type SettingChange struct {
	At     time.Time `json:"at"`
	By     string    `json:"by"`
	Before string    `json:"before"`
	After  string    `json:"after"`
}

// Setting é a configuração com o valor em vigor.
type Setting struct {
	SettingDef
	Value     any
	Changed   bool
	Version   int
	UpdatedAt time.Time
	UpdatedBy string
	History   []SettingChange
}

func findDef(key string) (SettingDef, bool) {
	for _, d := range settingDefs {
		if d.Key == key {
			return d, true
		}
	}
	return SettingDef{}, false
}

func (s *Service) storedSettings(ctx context.Context) (map[string]storedSetting, error) {
	out := map[string]storedSetting{}
	if s.records == nil {
		return out, nil
	}
	var list []storedSetting
	if err := s.records.ListRecords(ctx, KindSettings, &list); err != nil {
		return nil, err
	}
	for _, st := range list {
		out[st.Key] = st
	}
	return out, nil
}

// ListSettings devolve todas as configurações com o valor em vigor.
func (s *Service) ListSettings(ctx context.Context) ([]Setting, error) {
	stored, err := s.storedSettings(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Setting, 0, len(settingDefs))
	for _, d := range settingDefs {
		st := Setting{SettingDef: d, Value: d.Default, History: []SettingChange{}}
		if v, ok := stored[d.Key]; ok {
			var val any
			if json.Unmarshal([]byte(v.Value), &val) == nil {
				st.Value, st.Changed = val, true
			}
			st.Version, st.UpdatedAt, st.UpdatedBy = v.Version, v.UpdatedAt, v.UpdatedBy
			if v.History != nil {
				st.History = v.History
			}
		}
		out = append(out, st)
	}
	return out, nil
}

// settingInto lê a configuração em out; sem valor gravado, usa o padrão.
func (s *Service) settingInto(ctx context.Context, key string, out any) {
	d, ok := findDef(key)
	if !ok {
		return
	}
	raw, _ := json.Marshal(d.Default)
	if stored, err := s.storedSettings(ctx); err == nil {
		if v, ok := stored[key]; ok {
			raw = []byte(v.Value)
		}
	}
	if json.Unmarshal(raw, out) != nil {
		def, _ := json.Marshal(d.Default)
		_ = json.Unmarshal(def, out)
	}
}

func (s *Service) settingInt(ctx context.Context, key string) int {
	var f float64
	s.settingInto(ctx, key, &f)
	return int(f)
}

// HealthWeightsSetting devolve os pesos em vigor.
func (s *Service) HealthWeightsSetting(ctx context.Context) HealthWeights {
	var w HealthWeights
	s.settingInto(ctx, SettingHealthWeights, &w)
	return w
}

// SetSetting altera uma configuração. technicalOnly: o perfil só pode
// alterar as técnicas (D-04). A alteração não muda registros passados.
func (s *Service) SetSetting(ctx context.Context, key string, value json.RawMessage, technicalOnly bool) (*Setting, error) {
	if err := s.needRecords(); err != nil {
		return nil, err
	}
	d, ok := findDef(key)
	if !ok {
		return nil, lessonplan.NotFound("configuração desconhecida")
	}
	if technicalOnly && !d.Technical {
		return nil, lessonplan.Forbidden("seu perfil só altera configurações técnicas")
	}
	norm, err := validateSetting(d, value)
	if err != nil {
		return nil, err
	}
	stored, err := s.storedSettings(ctx)
	if err != nil {
		return nil, err
	}
	cur, had := stored[key]
	before, _ := json.Marshal(d.Default)
	if had {
		before = []byte(cur.Value)
	}
	if string(before) == norm {
		list, _ := s.ListSettings(ctx)
		for i := range list {
			if list[i].Key == key {
				return &list[i], nil
			}
		}
	}
	now := s.clock.Now()
	next := storedSetting{Key: key, Value: norm, Version: cur.Version + 1, UpdatedAt: now, UpdatedBy: s.actor(ctx)}
	next.History = append([]SettingChange{{At: now, By: next.UpdatedBy, Before: string(before), After: norm}}, cur.History...)
	if len(next.History) > 50 {
		next.History = next.History[:50]
	}
	if err := s.records.PutRecord(ctx, KindSettings, key, next); err != nil {
		return nil, err
	}
	if err := s.record(ctx, ActionSetting, "", key, fmt.Sprintf("%s: %s → %s", d.Label, before, norm)); err != nil {
		return nil, err
	}
	list, err := s.ListSettings(ctx)
	if err != nil {
		return nil, err
	}
	for i := range list {
		if list[i].Key == key {
			return &list[i], nil
		}
	}
	return nil, lessonplan.NotFound("configuração desconhecida")
}

func validateSetting(d SettingDef, raw json.RawMessage) (string, error) {
	bad := func() (string, error) {
		return "", lessonplan.Invalid("valor inválido para "+d.Label, lessonplan.FieldError{Field: "value", Reason: "invalid"})
	}
	switch d.Type {
	case SettingText:
		var v string
		if json.Unmarshal(raw, &v) != nil || utf8.RuneCountInString(v) > 500 {
			return bad()
		}
		out, _ := json.Marshal(strings.TrimSpace(v))
		return string(out), nil
	case SettingNumber:
		var v float64
		if json.Unmarshal(raw, &v) != nil || v < d.Min || v > d.Max {
			return bad()
		}
		out, _ := json.Marshal(v)
		return string(out), nil
	case SettingBool:
		var v bool
		if json.Unmarshal(raw, &v) != nil {
			return bad()
		}
		out, _ := json.Marshal(v)
		return string(out), nil
	case SettingWeights:
		var w HealthWeights
		if json.Unmarshal(raw, &w) != nil || w.Teachers < 0 || w.Frequency < 0 || w.Diversity < 0 || w.Growth < 0 ||
			w.Teachers+w.Frequency+w.Diversity+w.Growth != 100 {
			return "", lessonplan.Invalid("os pesos precisam somar 100", lessonplan.FieldError{Field: "value", Reason: "sum_100"})
		}
		out, _ := json.Marshal(w)
		return string(out), nil
	}
	return bad()
}

// Modos da feature flag.
const (
	FlagOff  = "desligado"
	FlagAll  = "todos"
	FlagOrgs = "organizacoes"
)

// FeatureFlag controla uma funcionalidade (RF-012). Nesta versão é cadastro:
// o app da escola não lê nenhuma (D-20).
type FeatureFlag struct {
	Key           string    `json:"key"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	Mode          string    `json:"mode"`
	Organizations []string  `json:"organizations"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	UpdatedBy     string    `json:"updated_by"`
}

// ListFeatureFlags lista as flags por chave.
func (s *Service) ListFeatureFlags(ctx context.Context) ([]FeatureFlag, error) {
	if err := s.needRecords(); err != nil {
		return nil, err
	}
	var list []FeatureFlag
	if err := s.records.ListRecords(ctx, KindFeatureFlags, &list); err != nil {
		return nil, err
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Key < list[j].Key })
	return list, nil
}

func validFlagKey(k string) bool {
	if k == "" || len(k) > 60 {
		return false
	}
	for _, r := range k {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '_' || r == '.' || r == '-') {
			return false
		}
	}
	return true
}

// SaveFeatureFlag cria ou altera a flag.
func (s *Service) SaveFeatureFlag(ctx context.Context, f FeatureFlag) (*FeatureFlag, error) {
	if err := s.needRecords(); err != nil {
		return nil, err
	}
	f.Key = strings.TrimSpace(strings.ToLower(f.Key))
	f.Name = strings.TrimSpace(f.Name)
	f.Description = strings.TrimSpace(f.Description)
	var fe []lessonplan.FieldError
	if !validFlagKey(f.Key) {
		fe = append(fe, lessonplan.FieldError{Field: "key", Reason: "invalid"})
	}
	if f.Name == "" || utf8.RuneCountInString(f.Name) > 120 {
		fe = append(fe, lessonplan.FieldError{Field: "name", Reason: "invalid"})
	}
	if utf8.RuneCountInString(f.Description) > 500 {
		fe = append(fe, lessonplan.FieldError{Field: "description", Reason: "too_long"})
	}
	if f.Mode != FlagOff && f.Mode != FlagAll && f.Mode != FlagOrgs {
		fe = append(fe, lessonplan.FieldError{Field: "mode", Reason: "invalid"})
	}
	orgs := []string{}
	if f.Mode == FlagOrgs {
		for _, id := range f.Organizations {
			if _, err := s.FindOrganization(ctx, id); err != nil {
				fe = append(fe, lessonplan.FieldError{Field: "organizations", Reason: "invalid"})
				break
			}
			orgs = append(orgs, id)
		}
		if len(orgs) == 0 {
			fe = append(fe, lessonplan.FieldError{Field: "organizations", Reason: "required"})
		}
	}
	if len(fe) > 0 {
		return nil, lessonplan.Invalid("confira os campos da feature flag", fe...)
	}
	f.Organizations = orgs
	now := s.clock.Now()
	var cur FeatureFlag
	before := "nova"
	if err := s.records.GetRecord(ctx, KindFeatureFlags, f.Key, &cur); err == nil {
		f.CreatedAt = cur.CreatedAt
		before = flagState(cur)
	} else if !isNotFound(err) {
		return nil, err
	} else {
		f.CreatedAt = now
	}
	f.UpdatedAt, f.UpdatedBy = now, s.actor(ctx)
	if err := s.records.PutRecord(ctx, KindFeatureFlags, f.Key, f); err != nil {
		return nil, err
	}
	return &f, s.record(ctx, ActionFlag, "", f.Key, fmt.Sprintf("%s: %s → %s", f.Key, before, flagState(f)))
}

func flagState(f FeatureFlag) string {
	if f.Mode == FlagOrgs {
		return fmt.Sprintf("%s (%d)", f.Mode, len(f.Organizations))
	}
	return f.Mode
}

// AIWeeklyPerClass é o limite de ações de IA por turma por semana em vigor.
func (s *Service) AIWeeklyPerClass(ctx context.Context) int {
	if v := s.settingInt(ctx, SettingAIWeeklyPerClass); v > 0 {
		return v
	}
	return DefaultAIWeeklyPerClass
}
