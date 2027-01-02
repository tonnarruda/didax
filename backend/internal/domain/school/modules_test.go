package school_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

var (
	core       = []school.Module{school.ModulePlanejamento, school.ModuleAvaliacoes, school.ModuleCorrecao, school.ModulePaineis}
	gestao     = []school.Module{school.ModuleRadar, school.ModuleMateriais, school.ModuleQuizAoVivo, school.ModuleFamiliaBoletim}
	letramento = []school.Module{school.ModuleProducaoTextual, school.ModuleRedacaoEnem}
	fluencia   = []school.Module{school.ModuleFluenciaLeitora}
	legacyAll  = slices.Concat(core, gestao, letramento)
	all        = slices.Concat(legacyAll, fluencia)
)

// DIDAX-COM-004: catálogo fixo de 11 recursos, em ordem, por grupo.
func TestCatalogFixedOrderAndCopy(t *testing.T) {
	if got := school.AllModules(); !reflect.DeepEqual(got, all) {
		t.Fatalf("AllModules = %v", got)
	}
	if !reflect.DeepEqual(school.CoreModules(), core) || !reflect.DeepEqual(school.GestaoModules(), gestao) || !reflect.DeepEqual(school.LetramentoModules(), letramento) {
		t.Fatal("grupos fora do catálogo")
	}
	got := school.AllModules()
	got[0] = "x"
	if school.AllModules()[0] != school.ModulePlanejamento {
		t.Fatal("AllModules devolveu a lista interna")
	}
	cat := school.Catalog()
	if len(cat) != len(all) {
		t.Fatalf("catálogo com %d itens", len(cat))
	}
	for _, c := range cat {
		if c.Label == "" || c.Description == "" || c.Group == "" {
			t.Fatalf("item incompleto: %+v", c)
		}
		for _, r := range c.Requires {
			if !r.Valid() {
				t.Fatalf("%s depende de %s, que não existe", c.Key, r)
			}
		}
	}
	for _, m := range []school.Module{"", "gestao", "fluencia", "engajamento", "familia", "vida_escolar", "Planejamento", "quiz"} {
		if m.Valid() {
			t.Fatalf("%q aceito como recurso", m)
		}
	}
}

// SPEC-022 MD-02: nil = todos; lista = só ela.
func TestHasModule(t *testing.T) {
	legacy := school.School{}
	enem := school.School{Modules: []school.Module{school.ModuleRedacaoEnem}}
	for _, m := range all {
		if !legacy.HasModule(m) {
			t.Fatalf("escola anterior sem %s", m)
		}
		if enem.HasModule(m) != (m == school.ModuleRedacaoEnem) {
			t.Fatalf("lista [redacao_enem] e %s = %v", m, enem.HasModule(m))
		}
	}
	if legacy.HasModule("quiz") {
		t.Fatal("recurso desconhecido ligado na escola anterior")
	}
	if !enem.HasLetramento() || !enem.HasAnyModule(school.ModuleMateriais, school.ModuleRedacaoEnem) || enem.HasAnyModule(core...) {
		t.Fatal("HasLetramento/HasAnyModule errado")
	}
	if got := legacy.EnabledModules(); !reflect.DeepEqual(got, all) {
		t.Fatalf("EnabledModules(nil) = %v", got)
	}
}

// Os níveis antigos viram listas: Core = 4 recursos; Gestão = Core + 4. O
// Letramento fica fora e se soma com WithFluency.
func TestPackages(t *testing.T) {
	c, ok := school.PackageModules(school.PackageCore)
	if !ok || !reflect.DeepEqual(c, core) {
		t.Fatalf("Core = %v", c)
	}
	g, _ := school.PackageModules(school.PackageGestao)
	if !reflect.DeepEqual(g, slices.Concat(core, gestao)) {
		t.Fatalf("Gestão = %v", g)
	}
	if got := school.WithFluency(g); !reflect.DeepEqual(got, legacyAll) {
		t.Fatalf("Gestão + Letramento = %v", got)
	}
	if len(g) != 8 {
		t.Fatalf("WithFluency mexeu na lista do nível: %v", g)
	}
	if _, ok := school.PackageModules("premium"); ok {
		t.Fatal("nível desconhecido aceito")
	}
	for old, want := range map[string]string{"essencial": school.PackageCore, "vida_escolar": school.PackageGestao, "engajamento": ""} {
		if got, _ := school.LegacyPackage(old); got != want {
			t.Fatalf("LegacyPackage(%s) = %q, quer %q", old, got, want)
		}
	}
	// ModulesOf: lista explícita manda; sem ela, nível + adicionais.
	if got := school.ModulesOf([]school.Module{school.ModuleRedacaoEnem}, school.PackageGestao, []string{"fluencia"}); !reflect.DeepEqual(got, []school.Module{school.ModuleRedacaoEnem}) {
		t.Fatalf("ModulesOf(lista) = %v", got)
	}
	if got := school.ModulesOf(nil, school.PackageCore, []string{"fluencia"}); !reflect.DeepEqual(got, slices.Concat(core, letramento)) {
		t.Fatalf("ModulesOf(core+fluencia) = %v", got)
	}
}

// MD-05: escola nova nasce no Core.
func TestNewSchoolStartsCore(t *testing.T) {
	s, err := school.New("sch_nova", "Nova", now)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(s.Modules, core) {
		t.Fatalf("Modules = %#v", s.Modules)
	}
}

func TestSetModulesNormalizesAndValidates(t *testing.T) {
	s, _ := school.New("sch_x", "X", now)
	if err := s.SetModules([]school.Module{school.ModuleProducaoTextual, school.ModulePlanejamento, school.ModuleProducaoTextual}); err != nil {
		t.Fatal(err)
	}
	if want := []school.Module{school.ModulePlanejamento, school.ModuleProducaoTextual}; !reflect.DeepEqual(s.Modules, want) {
		t.Fatalf("Modules = %v", s.Modules)
	}
	// Lista vazia seria lida como o "só o Core" antigo: recusada.
	if err := s.SetModules(nil); err == nil {
		t.Fatal("SetModules(nil) aceito")
	}
	if err := s.SetModules([]school.Module{}); err == nil {
		t.Fatal("SetModules([]) aceito")
	}
	if err := s.SetModules([]school.Module{"quiz"}); err == nil {
		t.Fatal("recurso desconhecido aceito")
	}
	s.Modules = []school.Module{"quiz"}
	if err := s.Validate(); err == nil {
		t.Fatal("Validate aceitou recurso desconhecido")
	}
}

// R-01/R-02: a escolha do backoffice precisa de ao menos um recurso
// conhecido; a combinação é livre, mesmo sem o par de que um recurso depende.
func TestValidateSelection(t *testing.T) {
	ok := [][]school.Module{
		{school.ModuleRedacaoEnem},
		{school.ModuleProducaoTextual},
		core,
		all,
		{school.ModuleAvaliacoes, school.ModuleCorrecao},
		// Combinação livre (2026-12-23): sem o par também vale; a tela avisa.
		{school.ModuleCorrecao},
		{school.ModuleAvaliacoes, school.ModuleRadar},
		{school.ModuleRadar},
	}
	for _, mods := range ok {
		if err := school.ValidateSelection(mods, "modules"); err != nil {
			t.Fatalf("%v recusado: %v", mods, err)
		}
	}
	bad := [][]school.Module{
		nil,
		{},
		{"quiz"},
	}
	for _, mods := range bad {
		if err := school.ValidateSelection(mods, "modules"); err == nil {
			t.Fatalf("%v aceito", mods)
		}
	}
	miss := school.MissingRequirements([]school.Module{school.ModuleRadar})
	if !reflect.DeepEqual(miss[school.ModuleRadar], []school.Module{school.ModuleCorrecao}) {
		t.Fatalf("MissingRequirements = %v", miss)
	}
}

// Formato antigo no banco: lista vazia era "só o Core"; gestao, fluencia e
// os nomes de antes (engajamento, familia, vida_escolar) se expandem.
func TestLegacyStoredLists(t *testing.T) {
	cases := []struct {
		in   []string
		want []school.Module
	}{
		{nil, nil},
		{[]string{}, core},
		{[]string{"fluencia"}, slices.Concat(core, letramento)},
		{[]string{"engajamento"}, slices.Concat(core, gestao)},
		{[]string{"gestao", "fluencia"}, legacyAll},
		{[]string{"engajamento", "familia", "vida_escolar", "fluencia"}, legacyAll},
		// Formato novo: a lista vale como está, sem o Core.
		{[]string{"redacao_enem"}, []school.Module{school.ModuleRedacaoEnem}},
		{[]string{"fluencia_leitora", "planejamento"}, []school.Module{school.ModulePlanejamento, school.ModuleFluenciaLeitora}},
		// Nome desconhecido não liga nada.
		{[]string{"quiz"}, []school.Module{}},
	}
	for _, c := range cases {
		if got := school.ModulesFromStored(c.in); !reflect.DeepEqual(got, c.want) {
			t.Fatalf("ModulesFromStored(%#v) = %#v, quer %#v", c.in, got, c.want)
		}
	}
	if !school.IsLegacyModules([]string{}) || !school.IsLegacyModules([]string{"fluencia", "familia"}) || school.IsLegacyModules([]string{"gestao", "redacao_enem"}) || school.IsLegacyModules(nil) {
		t.Fatal("IsLegacyModules errado")
	}
	var s school.School
	if err := s.SetModules([]school.Module{"engajamento", school.ModuleRedacaoEnem}); err != nil {
		t.Fatalf("nome antigo recusado: %v", err)
	}
	if want := slices.Concat(gestao, []school.Module{school.ModuleRedacaoEnem}); !reflect.DeepEqual(s.Modules, want) {
		t.Fatalf("SetModules(antigo) = %v", s.Modules)
	}
}

// Fluência Leitora voltou ao catálogo como recurso próprio, separado do Letramento.
func TestFluenciaLeitoraIsCatalogModule(t *testing.T) {
	if !school.ModuleFluenciaLeitora.Valid() {
		t.Fatal("fluencia_leitora deve estar no catálogo")
	}
	if school.ModuleFluenciaLeitora.Group() != school.GroupFluenciaLeitora {
		t.Fatalf("grupo = %s", school.ModuleFluenciaLeitora.Group())
	}
}

// O Radar juntou Diagnóstico e Intervenções. A lista gravada com um deles, ou
// com os dois, vale o Radar, e não ganha o Core de carona.
func TestRadarReplacesDiagnosisAndInterventions(t *testing.T) {
	radar := []school.Module{school.ModuleRadar}
	for _, in := range [][]string{{"diagnostico"}, {"intervencoes"}, {"diagnostico", "intervencoes"}, {"diagnostico", "radar"}} {
		if school.IsLegacyModules(in) {
			t.Fatalf("%v lido como formato antigo", in)
		}
		if got := school.ModulesFromStored(in); !reflect.DeepEqual(got, radar) {
			t.Fatalf("ModulesFromStored(%v) = %v", in, got)
		}
		mods := make([]school.Module, len(in))
		for i, m := range in {
			mods[i] = school.Module(m)
		}
		if got, err := school.NormalizeModules(mods); err != nil || !reflect.DeepEqual(got, radar) {
			t.Fatalf("NormalizeModules(%v) = %v, %v", in, got, err)
		}
		if got := school.ModulesOf(mods, school.PackageGestao, nil); !reflect.DeepEqual(got, radar) {
			t.Fatalf("ModulesOf(%v) = %v", in, got)
		}
	}
	for _, m := range school.RenamedModules() {
		if school.Module(m).Valid() {
			t.Fatalf("%s continua no catálogo", m)
		}
	}
}
