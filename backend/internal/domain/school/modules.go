package school

import (
	"sort"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Module é um recurso que a escola contrata (DIDAX-COM-004). O backoffice
// monta os planos combinando os recursos deste catálogo; cada recurso tem o
// seu bloqueio no código, por isso o catálogo não é editável. Cadastro de
// turmas, alunos e professores, calendário e configurações não são recurso:
// valem para qualquer escola.
type Module string

// Grupos do catálogo, para a tela e para os pacotes antigos.
const (
	GroupCore            = "core"
	GroupGestao          = "gestao"
	GroupLetramento      = "letramento"
	GroupFluenciaLeitora = "fluencia_leitora"
)

// Recursos do Core.
const (
	ModulePlanejamento Module = "planejamento"
	ModuleAvaliacoes   Module = "avaliacoes"
	ModuleCorrecao     Module = "correcao"
	ModulePaineis      Module = "paineis"
)

// Recursos do Gestão.
const (
	ModuleRadar          Module = "radar"
	ModuleMateriais      Module = "materiais"
	ModuleQuizAoVivo     Module = "quiz_ao_vivo"
	ModuleFamiliaBoletim Module = "familia_boletim"
)

// Partes do Letramento.
const (
	ModuleProducaoTextual Module = "producao_textual"
	ModuleRedacaoEnem     Module = "redacao_enem"
	ModuleFluenciaLeitora Module = "fluencia_leitora"
)

// CatalogItem descreve um recurso para o backoffice.
type CatalogItem struct {
	Key         Module   `json:"key"`
	Group       string   `json:"group"`
	Label       string   `json:"label"`
	Description string   `json:"description"`
	Requires    []Module `json:"requires"`
}

var catalog = []CatalogItem{
	{ModulePlanejamento, GroupCore, "Planos de aula", "Planos de aula com IA: geração, revisão, sequência e plano anual.", nil},
	{ModuleAvaliacoes, GroupCore, "Questões e avaliações", "Banco de questões e avaliações com IA.", nil},
	{ModuleCorrecao, GroupCore, "Correção de provas", "Caderno com QR, bolhas e discursivas corrigidas pela IA.", []Module{ModuleAvaliacoes}},
	{ModulePaineis, GroupCore, "Painéis e relatórios", "Painéis da coordenação e da direção, relatórios e cobertura BNCC.", nil},
	{ModuleRadar, GroupGestao, "Radar pedagógico", "Diagnóstico por habilidade BNCC, investigação de dificuldades e intervenções com atividade de recuperação.", []Module{ModuleCorrecao}},
	{ModuleMateriais, GroupGestao, "Materiais", "Slides e fichas com IA.", nil},
	{ModuleQuizAoVivo, GroupGestao, "Quiz ao vivo", "Quiz ao vivo com telão.", nil},
	{ModuleFamiliaBoletim, GroupGestao, "Família e boletim", "Portal dos responsáveis, frequência e boletim.", nil},
	{ModuleProducaoTextual, GroupLetramento, "Produção textual", "Produção textual corrigida pela IA com rubrica da escola.", nil},
	{ModuleRedacaoEnem, GroupLetramento, "Redação ENEM", "Redação corrigida pela IA na matriz ENEM, com banco de temas.", nil},
	{ModuleFluenciaLeitora, GroupFluenciaLeitora, "Fluência Leitora", "Leitura em voz alta do 1º ao 5º ano, com evidência por palavra e revisão do professor.", nil},
}

// Catalog devolve o catálogo na ordem fixa. A lista é nova a cada chamada.
func Catalog() []CatalogItem {
	out := make([]CatalogItem, len(catalog))
	for i, c := range catalog {
		c.Requires = append([]Module{}, c.Requires...)
		out[i] = c
	}
	return out
}

// Item devolve o recurso do catálogo.
func (m Module) Item() (CatalogItem, bool) {
	for _, c := range catalog {
		if c.Key == m {
			return c, true
		}
	}
	return CatalogItem{}, false
}

// Label é o nome do recurso para pessoas; a chave, se desconhecido.
func (m Module) Label() string {
	if c, ok := m.Item(); ok {
		return c.Label
	}
	return string(m)
}

// Group é o grupo do recurso; vazio, se desconhecido.
func (m Module) Group() string {
	c, _ := m.Item()
	return c.Group
}

// Valid indica se o recurso é conhecido.
func (m Module) Valid() bool {
	_, ok := m.Item()
	return ok
}

// AllModules devolve todos os recursos em ordem fixa. A lista é nova a cada chamada.
func AllModules() []Module { return groupModules("") }

// CoreModules, GestaoModules e LetramentoModules devolvem os recursos de
// cada grupo, em ordem fixa.
func CoreModules() []Module       { return groupModules(GroupCore) }
func GestaoModules() []Module     { return groupModules(GroupGestao) }
func LetramentoModules() []Module { return groupModules(GroupLetramento) }

func groupModules(group string) []Module {
	out := []Module{}
	for _, c := range catalog {
		if group == "" || c.Group == group {
			out = append(out, c.Key)
		}
	}
	return out
}

// Nomes antigos (até dez/2026): a escola guardava módulos, não recursos.
const (
	legacyGestao   = "gestao"
	legacyFluencia = "fluencia"
)

// retiredModules são recursos que saíram do catálogo. Plano, proposta,
// contrato e escola gravados com eles continuam valendo para o resto: a
// chave é ignorada, não recusada.
var retiredModules = map[Module]bool{}

// renamedModules são recursos que mudaram de nome um a um: o Radar juntou o
// Diagnóstico e as Intervenções (dez/2026), e quem tinha qualquer um dos dois
// tem o Radar. Fica fora de LegacyModule de propósito: lá, a lista só com nomes
// antigos ganha o Core inteiro, e uma escola só com o Diagnóstico não o tem.
var renamedModules = map[Module]Module{
	"diagnostico":  ModuleRadar,
	"intervencoes": ModuleRadar,
}

// RenamedModules devolve os nomes trocados, para a regravação do banco.
func RenamedModules() []string {
	out := make([]string, 0, len(renamedModules))
	for old := range renamedModules {
		out = append(out, string(old))
	}
	sort.Strings(out)
	return out
}

// FromNames lê uma lista gravada com os nomes de hoje no lugar dos trocados,
// sem repetição e sem expandir os níveis antigos (quem lê decide isso).
func FromNames(names []string) []Module {
	out := make([]Module, 0, len(names))
	seen := map[Module]bool{}
	for _, n := range names {
		if m := Module(n).current(); !seen[m] {
			seen[m] = true
			out = append(out, m)
		}
	}
	return out
}

// current traduz o nome trocado para o de hoje.
func (m Module) current() Module {
	if n, ok := renamedModules[m]; ok {
		return n
	}
	return m
}

// LegacyModule traduz um nome antigo para os recursos de hoje: gestao (e
// engajamento, familia, vida_escolar, da divisão anterior) viram o Gestão;
// fluencia vira as partes do Letramento. ok falso: não é nome antigo.
func LegacyModule(name string) ([]Module, bool) {
	switch name {
	case legacyGestao, "engajamento", "familia", "vida_escolar":
		return GestaoModules(), true
	case legacyFluencia:
		return LetramentoModules(), true
	}
	return nil, false
}

// IsLegacyModules diz se a lista gravada é do formato antigo: vazia (era "só
// o Core") ou só com nomes antigos. nil não é: escola anterior à SPEC-022.
func IsLegacyModules(names []string) bool {
	if names == nil {
		return false
	}
	for _, n := range names {
		if _, ok := LegacyModule(n); !ok {
			return false
		}
	}
	return true
}

// ModulesFromStored lê a lista gravada no banco. No formato antigo, a lista
// vale o Core mais a expansão de cada nome. Nome desconhecido fica de fora
// (escola não ganha recurso por engano). nil continua nil.
func ModulesFromStored(names []string) []Module {
	if names == nil {
		return nil
	}
	out := []Module{}
	if IsLegacyModules(names) {
		out = append(out, CoreModules()...)
	}
	for _, n := range names {
		if legacy, ok := LegacyModule(n); ok {
			out = append(out, legacy...)
			continue
		}
		if m := Module(n).current(); m.Valid() {
			out = append(out, m)
		}
	}
	norm, _ := NormalizeModules(out)
	return norm
}

// Níveis da escada antiga (MD-03): o plano comercial guardava um nível e o
// Letramento como adicional. Plano, proposta e contrato sem lista de
// recursos ainda são lidos assim.
const (
	PackageCore   = "core"
	PackageGestao = "gestao"
)

// PackageNames devolve os níveis do menor para o maior.
func PackageNames() []string {
	return []string{PackageCore, PackageGestao}
}

// PackageModules devolve os recursos de um nível, sem o Letramento. ok é
// falso para nível desconhecido.
func PackageModules(name string) (mods []Module, ok bool) {
	switch name {
	case PackageCore:
		return CoreModules(), true
	case PackageGestao:
		return append(CoreModules(), GestaoModules()...), true
	}
	return nil, false
}

// LegacyPackage traduz o nome de um nível da escada antiga (Essencial,
// Engajamento, Vida escolar) para o atual. ok falso: nome atual, ou nível
// antigo sem equivalente (Engajamento sozinho não é mais vendido).
func LegacyPackage(name string) (current string, ok bool) {
	switch name {
	case "essencial":
		return PackageCore, true
	case "vida_escolar":
		return PackageGestao, true
	}
	return "", false
}

// WithFluency soma o Letramento inteiro aos recursos de um nível. A lista
// volta nova e na ordem do catálogo.
func WithFluency(mods []Module) []Module {
	out := append(append([]Module{}, mods...), LetramentoModules()...)
	norm, _ := NormalizeModules(out)
	return norm
}

// ModulesOf monta os recursos de um registro antigo (nível + adicionais) ou
// novo (lista). A lista explícita vale quando existe.
func ModulesOf(list []Module, pkg string, addons []string) []Module {
	if len(list) > 0 {
		norm, _ := NormalizeModules(list)
		return norm
	}
	mods, _ := PackageModules(pkg)
	for _, a := range addons {
		if legacy, ok := LegacyModule(a); ok {
			mods = append(mods, legacy...)
		} else {
			mods = append(mods, Module(a))
		}
	}
	norm, _ := NormalizeModules(mods)
	return norm
}

// NormalizeModules confere e ordena a lista na ordem do catálogo, sem
// repetição. Recurso retirado do catálogo é ignorado. Nome antigo vira os recursos dele: aba do backoffice aberta
// antes da troca ainda salva. nil continua nil (escola anterior à
// SPEC-022); qualquer outra lista, inclusive vazia, volta não nil.
func NormalizeModules(mods []Module) ([]Module, error) {
	if mods == nil {
		return nil, nil
	}
	seen := make(map[Module]bool, len(mods))
	out := make([]Module, 0, len(mods))
	push := func(m Module) error {
		if !m.Valid() {
			return lessonplan.Invalid("recurso desconhecido: "+string(m),
				lessonplan.FieldError{Field: "modules", Reason: "invalid"})
		}
		if !seen[m] {
			seen[m] = true
			out = append(out, m)
		}
		return nil
	}
	for _, m := range mods {
		if retiredModules[m] {
			continue
		}
		if legacy, ok := LegacyModule(string(m)); ok {
			for _, x := range legacy {
				_ = push(x)
			}
			continue
		}
		if err := push(m.current()); err != nil {
			return nil, err
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return moduleRank(out[i]) < moduleRank(out[j]) })
	return out, nil
}

func moduleRank(m Module) int {
	for i, c := range catalog {
		if m == c.Key {
			return i
		}
	}
	return len(catalog)
}

// MissingRequirements lista, para cada recurso da lista, os recursos com que
// ele funciona e que ficaram de fora (ex.: correção sem avaliações: o
// professor não cria a prova). Não bloqueia: serve ao aviso da tela.
func MissingRequirements(mods []Module) map[Module][]Module {
	has := map[Module]bool{}
	for _, m := range mods {
		has[m] = true
	}
	out := map[Module][]Module{}
	for _, m := range mods {
		c, _ := m.Item()
		for _, r := range c.Requires {
			if !has[r] {
				out[m] = append(out[m], r)
			}
		}
	}
	return out
}

// ValidateSelection confere uma lista escolhida no backoffice: ao menos um
// recurso e todos conhecidos. A combinação é livre (decisão do Ton,
// 2026-12-23): recurso sem o par de que depende é aceito, e a tela avisa
// (MissingRequirements).
func ValidateSelection(mods []Module, field string) error {
	norm, err := NormalizeModules(mods)
	if err != nil {
		return lessonplan.Invalid("recurso desconhecido", lessonplan.FieldError{Field: field, Reason: "invalid"})
	}
	if len(norm) == 0 {
		return lessonplan.Invalid("escolha ao menos um recurso", lessonplan.FieldError{Field: field, Reason: "required"})
	}
	return nil
}

// HasModule diz se o recurso está ligado (MD-02). Lista nil = escola gravada
// antes da SPEC-022 = todos ligados.
func (s School) HasModule(m Module) bool {
	if s.Modules == nil {
		return m.Valid()
	}
	for _, x := range s.Modules {
		if x == m {
			return true
		}
	}
	return false
}

// HasAnyModule diz se algum dos recursos está ligado.
func (s School) HasAnyModule(mods ...Module) bool {
	for _, m := range mods {
		if s.HasModule(m) {
			return true
		}
	}
	return false
}

// HasLetramento diz se alguma parte do Letramento está ligada.
func (s School) HasLetramento() bool { return s.HasAnyModule(LetramentoModules()...) }

// EnabledModules devolve a lista explícita dos recursos ligados: nil vira
// AllModules. Para a sessão e para o backoffice, que nunca mostram "ausente".
func (s School) EnabledModules() []Module {
	if s.Modules == nil {
		return AllModules()
	}
	return append([]Module{}, s.Modules...)
}

// SetModules troca a lista de recursos. Precisa de ao menos um: a lista
// vazia seria lida como o "só o Core" do formato antigo.
func (s *School) SetModules(mods []Module) error {
	norm, err := NormalizeModules(mods)
	if err != nil {
		return err
	}
	if len(norm) == 0 {
		return lessonplan.Invalid("a escola precisa de ao menos um recurso",
			lessonplan.FieldError{Field: "modules", Reason: "required"})
	}
	s.Modules = norm
	return nil
}
