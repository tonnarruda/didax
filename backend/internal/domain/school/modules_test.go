package school_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

var all = []school.Module{school.ModuleGestao, school.ModuleFluencia}

// SPEC-022 MD-01: módulos conhecidos, em ordem fixa.
func TestAllModulesFixedOrderAndCopy(t *testing.T) {
	got := school.AllModules()
	if !reflect.DeepEqual(got, all) {
		t.Fatalf("AllModules = %v", got)
	}
	got[0] = "x"
	if school.AllModules()[0] != school.ModuleGestao {
		t.Fatal("AllModules devolveu a lista interna")
	}
	for _, m := range all {
		if !m.Valid() {
			t.Fatalf("%s inválido", m)
		}
	}
	for _, m := range []school.Module{"", "essencial", "engajamento", "familia", "vida_escolar", "Gestao", "quiz"} {
		if m.Valid() {
			t.Fatalf("%q aceito", m)
		}
	}
}

// SPEC-022 MD-02: nil = todos; [] = só o Core; lista = só ela.
func TestHasModule(t *testing.T) {
	legacy := school.School{}
	essencial := school.School{Modules: []school.Module{}}
	some := school.School{Modules: []school.Module{school.ModuleGestao}}
	for _, m := range all {
		if !legacy.HasModule(m) {
			t.Fatalf("escola anterior sem %s", m)
		}
		if essencial.HasModule(m) {
			t.Fatalf("Essencial com %s", m)
		}
		if some.HasModule(m) != (m == school.ModuleGestao) {
			t.Fatalf("lista [gestao] e %s = %v", m, some.HasModule(m))
		}
	}
	if legacy.HasModule("quiz") {
		t.Fatal("módulo desconhecido ligado na escola anterior")
	}
	if got := legacy.EnabledModules(); !reflect.DeepEqual(got, all) {
		t.Fatalf("EnabledModules(nil) = %v", got)
	}
	if got := essencial.EnabledModules(); got == nil || len(got) != 0 {
		t.Fatalf("EnabledModules([]) = %#v", got)
	}
}

// SPEC-022 MD-03, apresentação comercial de dez/2026: Core → Gestão (um
// módulo só); cada nível inclui o anterior. O
// Letramento fica fora da escada e se soma a qualquer nível.
func TestPackages(t *testing.T) {
	want := map[string][]school.Module{
		school.PackageCore:   {},
		school.PackageGestao: {school.ModuleGestao},
	}
	for _, name := range school.PackageNames() {
		mods, _ := school.PackageModules(name)
		if slices.Contains(mods, school.ModuleFluencia) {
			t.Fatalf("nível %s traz Fluência, que é vendida à parte", name)
		}
	}
	if got := school.WithFluency([]school.Module{}); !reflect.DeepEqual(got, []school.Module{school.ModuleFluencia}) {
		t.Fatalf("Core + Fluência = %v", got)
	}
	vida, _ := school.PackageModules(school.PackageGestao)
	if got := school.WithFluency(vida); !reflect.DeepEqual(got, all) {
		t.Fatalf("Gestão + Fluência = %v", got)
	}
	if len(vida) != 1 {
		t.Fatalf("WithFluency mexeu na lista do nível: %v", vida)
	}
	names := school.PackageNames()
	for i := 1; i < len(names); i++ {
		prev, _ := school.PackageModules(names[i-1])
		cur, _ := school.PackageModules(names[i])
		for _, m := range prev {
			if !slices.Contains(cur, m) {
				t.Fatalf("%s não inclui %s de %s", names[i], m, names[i-1])
			}
		}
	}
	for _, name := range school.PackageNames() {
		got, ok := school.PackageModules(name)
		if !ok || got == nil || !reflect.DeepEqual(got, want[name]) {
			t.Fatalf("pacote %s = %#v %v", name, got, ok)
		}
	}
	if len(school.PackageNames()) != len(want) {
		t.Fatalf("pacotes = %v", school.PackageNames())
	}
	if _, ok := school.PackageModules("premium"); ok {
		t.Fatal("pacote desconhecido aceito")
	}
	// A escada antiga não vale mais como nível, mas tem tradução.
	for old, want := range map[string]string{"essencial": school.PackageCore, "vida_escolar": school.PackageGestao, "engajamento": ""} {
		if _, ok := school.PackageModules(old); ok {
			t.Fatalf("nível antigo %s aceito", old)
		}
		if got, _ := school.LegacyPackage(old); got != want {
			t.Fatalf("LegacyPackage(%s) = %q, quer %q", old, got, want)
		}
	}
}

// SPEC-022 MD-05: escola nova nasce com [] e não com nil.
func TestNewSchoolStartsEssencial(t *testing.T) {
	s, err := school.New("sch_nova", "Nova", now)
	if err != nil {
		t.Fatal(err)
	}
	if s.Modules == nil || len(s.Modules) != 0 {
		t.Fatalf("Modules = %#v", s.Modules)
	}
}

func TestSetModulesNormalizesAndValidates(t *testing.T) {
	s, _ := school.New("sch_x", "X", now)
	if err := s.SetModules([]school.Module{school.ModuleFluencia, school.ModuleGestao, school.ModuleFluencia}); err != nil {
		t.Fatal(err)
	}
	if want := []school.Module{school.ModuleGestao, school.ModuleFluencia}; !reflect.DeepEqual(s.Modules, want) {
		t.Fatalf("Modules = %v", s.Modules)
	}
	if err := s.SetModules(nil); err != nil || s.Modules == nil || len(s.Modules) != 0 {
		t.Fatalf("SetModules(nil) = %#v %v", s.Modules, err)
	}
	if err := s.SetModules([]school.Module{"quiz"}); err == nil {
		t.Fatal("módulo desconhecido aceito")
	}
	s.Modules = []school.Module{"quiz"}
	if err := s.Validate(); err == nil {
		t.Fatal("Validate aceitou módulo desconhecido")
	}
}

// Dez/2026: engajamento, familia e vida_escolar viraram o Gestão. O banco e
// uma aba antiga do backoffice ainda podem trazer os nomes antigos.
func TestLegacyModulesBecomeGestao(t *testing.T) {
	cases := []struct {
		in   []string
		want []school.Module
	}{
		{nil, nil},
		{[]string{}, []school.Module{}},
		{[]string{"fluencia"}, []school.Module{school.ModuleFluencia}},
		{[]string{"engajamento"}, []school.Module{school.ModuleGestao}},
		{[]string{"engajamento", "familia", "vida_escolar", "fluencia"}, []school.Module{school.ModuleGestao, school.ModuleFluencia}},
		{[]string{"fluencia", "vida_escolar", "gestao"}, []school.Module{school.ModuleGestao, school.ModuleFluencia}},
		// Nome desconhecido não liga nada.
		{[]string{"quiz"}, []school.Module{}},
	}
	for _, c := range cases {
		got := school.ModulesFromStored(c.in)
		if !reflect.DeepEqual(got, c.want) {
			t.Fatalf("ModulesFromStored(%#v) = %#v, quer %#v", c.in, got, c.want)
		}
	}
	if !school.IsLegacyModules([]string{"fluencia", "familia"}) || school.IsLegacyModules([]string{"gestao", "fluencia"}) {
		t.Fatal("IsLegacyModules errado")
	}
	var s school.School
	if err := s.SetModules([]school.Module{"engajamento", "fluencia"}); err != nil {
		t.Fatalf("nome antigo recusado: %v", err)
	}
	if want := []school.Module{school.ModuleGestao, school.ModuleFluencia}; !reflect.DeepEqual(s.Modules, want) {
		t.Fatalf("SetModules(antigo) = %v", s.Modules)
	}
	if err := s.SetModules([]school.Module{"quiz"}); err == nil {
		t.Fatal("módulo desconhecido aceito")
	}
}
