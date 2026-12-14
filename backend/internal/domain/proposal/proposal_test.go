package proposal

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

func draft() *Proposal {
	return &Proposal{
		Status:   StatusDraft,
		Customer: Customer{Name: "Colégio Exemplo"},
		Terms: Terms{
			Mode: ModePerTeacher, Package: school.PackageGestao, Teachers: 30,
			LevelPriceCents: 8_000, CreditsPerTeacher: 100, BRLPerUSDCents: 600,
			Months: 12, ValidUntil: "2026-12-31",
		},
	}
}

// Exemplo de prd/cobranca-ia.md: 30 professores a R$ 80 = R$ 2.400 por mês;
// 3.000 créditos × US$ 0,02 × R$ 6 = R$ 360 de IA, 15% do valor.
func TestComputePerTeacher(t *testing.T) {
	got := draft().Terms.Compute()
	if got.MonthlyCents != 240_000 || got.TotalCents != 2_880_000 {
		t.Fatalf("mensal %d, total %d", got.MonthlyCents, got.TotalCents)
	}
	if got.MonthlyCredits != 3_000 || got.AICostCents != 36_000 || got.AISharePct != 15 {
		t.Fatalf("créditos %d, IA %d, %d%%", got.MonthlyCredits, got.AICostCents, got.AISharePct)
	}
}

func TestComputeLetramentoAndDiscount(t *testing.T) {
	p := draft()
	p.Terms.Fluency, p.Terms.LetramentoPriceCents, p.Terms.DiscountPct = true, 2_000, 10
	// Sem o número (proposta antiga): Letramento para todos. 80 × 30 + 20 × 30 = 3.000; 10% = 300.
	got := p.Terms.Compute()
	if got.LetramentoCents != 60_000 || got.GrossCents != 300_000 || got.DiscountCents != 30_000 || got.MonthlyCents != 270_000 {
		t.Fatalf("%+v", got)
	}
	// Só os 8 de Português: 80 × 30 + 20 × 8 = 2.560; 10% = 256.
	p.Terms.LetramentoTeachers = 8
	got = p.Terms.Compute()
	if got.LetramentoCents != 16_000 || got.GrossCents != 256_000 || got.MonthlyCents != 230_400 {
		t.Fatalf("8 professores: %+v", got)
	}
}

func TestComputeFixedIgnoresTeacherPrice(t *testing.T) {
	p := draft()
	p.Terms.Mode, p.Terms.FixedCents = ModeFixed, 541_667
	p.Normalize()
	got := p.Terms.Compute()
	if got.MonthlyCents != 541_667 || got.UnitCents != 0 || got.DiscountCents != 0 {
		t.Fatalf("%+v", got)
	}
}

func TestValidateFields(t *testing.T) {
	p := draft()
	p.Customer.Name, p.Customer.UF, p.Customer.ContactEmail = "", "XX", "não é e-mail"
	p.Terms.Teachers, p.Terms.Months, p.Terms.ValidUntil = 0, 61, "31/12/2026"
	err := p.Validate()
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("err = %v", err)
	}
	fields := map[string]bool{}
	for _, f := range err.(*lessonplan.Error).Fields {
		fields[f.Field] = true
	}
	for _, want := range []string{"customer.name", "customer.uf", "customer.contact_email", "terms.teachers", "terms.months", "terms.valid_until"} {
		if !fields[want] {
			t.Errorf("faltou %s em %v", want, fields)
		}
	}
	if err := draft().Validate(); err != nil {
		t.Fatalf("rascunho válido recusado: %v", err)
	}
}

func TestTransitions(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	p := draft()
	p.Terms.LevelPriceCents = 0
	if err := p.Transition(StatusSent, now); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("enviar sem preço: %v", err)
	}
	p.Terms.LevelPriceCents = 8_000
	if err := p.Transition(StatusAccepted, now); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("aceitar rascunho: %v", err)
	}
	if err := p.Transition(StatusSent, now); err != nil || p.Editable() {
		t.Fatalf("enviar: %v, editável %v", err, p.Editable())
	}
	if !p.Expired("2027-01-01") || p.Expired("2026-12-31") {
		t.Fatal("validade")
	}
	if err := p.Transition(StatusAccepted, now); err != nil || p.Expired("2027-01-01") {
		t.Fatalf("aceitar: %v", err)
	}
	if err := p.Transition(StatusDeclined, now); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("recusar aceita: %v", err)
	}
}

func TestFeaturesFollowLadder(t *testing.T) {
	base := len(Features(school.PackageCore, false))
	gestao := Features(school.PackageGestao, false)
	if len(gestao) != base+7 || gestao[len(gestao)-1] != "Boletim e fechamento de bimestre" {
		t.Fatalf("gestão: %v", gestao)
	}
	if f := Features(school.PackageCore, true); f[len(f)-1] != "Evolução em leitura e escrita" {
		t.Fatalf("letramento: %v", f)
	}
}

// A tabela gravada na escada antiga continua valendo: Essencial vira Core,
// Vida escolar vira Gestão, e o Engajamento sozinho sai. Nível novo vence.
func TestTableCurrentMigratesLegacyLevels(t *testing.T) {
	old := DefaultTable()
	old.Levels = map[string]int64{"essencial": 6_000, "engajamento": 8_000, "vida_escolar": 9_500}
	got := old.Current().Levels
	if len(got) != 2 || got[school.PackageCore] != 6_000 || got[school.PackageGestao] != 9_500 {
		t.Fatalf("migrada = %v", got)
	}
	if len(old.Levels) != 3 {
		t.Fatalf("Current mexeu na tabela original: %v", old.Levels)
	}
	mixed := PriceTable{Levels: map[string]int64{"essencial": 6_000, school.PackageCore: 7_000}}
	if got := mixed.Current().Levels[school.PackageCore]; got != 7_000 {
		t.Fatalf("nível novo deveria vencer: %d", got)
	}
	if err := old.Current().Validate(); err != nil {
		t.Fatalf("tabela migrada inválida: %v", err)
	}
}

func TestTableValidate(t *testing.T) {
	tb := DefaultTable()
	tb.Levels["premium"] = 10
	tb.Letramento = -1
	if err := tb.Validate(); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("err = %v", err)
	}
	if err := DefaultTable().Validate(); err != nil {
		t.Fatal(err)
	}
}

// Prefeitura: R$ 65 mil por ano em 12 meses dá R$ 65 mil no total, sem o
// centavo que sobraria de 5.416,67 × 12.
func TestComputeFixedAnnual(t *testing.T) {
	p := draft()
	p.Terms.Mode, p.Terms.FixedCents, p.Terms.FixedPeriod, p.Terms.Teachers = ModeFixed, 6_500_000, PeriodYear, 120
	p.Normalize()
	got := p.Terms.Compute()
	if got.TotalCents != 6_500_000 || got.AnnualCents != 6_500_000 || got.MonthlyCents != 541_667 {
		t.Fatalf("%+v", got)
	}
	p.Terms.Months = 24
	if got := p.Terms.Compute(); got.TotalCents != 13_000_000 {
		t.Fatalf("24 meses: %d", got.TotalCents)
	}
	p.Terms.Months = 6
	if got := p.Terms.Compute(); got.TotalCents != 3_250_000 {
		t.Fatalf("6 meses: %d", got.TotalCents)
	}
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	p.Terms.FixedPeriod = "semestre"
	if err := p.Validate(); err == nil {
		t.Fatal("período inválido aceito")
	}
}

func TestNormalizeFixedPeriod(t *testing.T) {
	p := draft()
	p.Terms.Mode = ModeFixed
	p.Normalize()
	if p.Terms.FixedPeriod != PeriodMonth {
		t.Fatalf("padrão = %q", p.Terms.FixedPeriod)
	}
	p.Terms.Mode = ModePerTeacher
	p.Normalize()
	if p.Terms.FixedPeriod != "" || p.Terms.FixedCents != 0 {
		t.Fatal("por professor guardou valor fechado")
	}
}

func TestValidateLetramentoTeachers(t *testing.T) {
	p := draft()
	p.Terms.Fluency = true
	for _, n := range []int{0, 31} {
		p.Terms.LetramentoTeachers = n
		if err := p.Validate(); err == nil {
			t.Errorf("%d professores com Letramento aceito (de 30)", n)
		}
	}
	p.Terms.LetramentoTeachers = 30
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	p.Terms.Fluency = false
	p.Normalize()
	if p.Terms.LetramentoTeachers != 0 {
		t.Fatal("sem Letramento guardou o número")
	}
}
