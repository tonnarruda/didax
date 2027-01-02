package proposal

import (
	"strings"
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
			Mode: ModePerStudent, Package: school.PackageCore, Students: 400,
			StudentPriceCents: 490, MinimumCents: 99_000, SetupFeeCents: 150_000,
			Months: 12, ValidUntil: "2026-12-31",
		},
	}
}

// Escola média no Core (DIDAX-COM-001 §6): 400 × R$ 4,90 = R$ 1.960 por mês,
// mais R$ 1.500 de implantação.
func TestComputePerStudent(t *testing.T) {
	got := draft().Terms.Compute()
	if got.GrossCents != 196_000 || got.MonthlyCents != 196_000 || got.MinimumApplied {
		t.Fatalf("mensal %+v", got)
	}
	if got.SetupFeeCents != 150_000 || got.TotalCents != 196_000*12+150_000 {
		t.Fatalf("total %d", got.TotalCents)
	}
}

// Escola pequena: 150 × R$ 4,90 = R$ 735, abaixo do mínimo de R$ 990.
func TestComputeMinimum(t *testing.T) {
	p := draft()
	p.Terms.Students = 150
	got := p.Terms.Compute()
	if got.GrossCents != 73_500 || got.MonthlyCents != 99_000 || !got.MinimumApplied {
		t.Fatalf("%+v", got)
	}
}

func TestComputeUpfrontAndPilot(t *testing.T) {
	p := draft()
	p.Terms.Upfront, p.Terms.UpfrontDiscountPct = true, 8
	got := p.Terms.Compute()
	year := int64(196_000 * 12)
	if got.AnnualCents != year-188_160 || got.UpfrontDiscountCents != 188_160 || got.TotalCents != got.AnnualCents+150_000 {
		t.Fatalf("à vista: %+v", got)
	}
	p = draft()
	p.Terms.Pilot, p.Terms.PilotMonths, p.Terms.PilotDiscountPct = true, 3, 50
	got = p.Terms.Compute()
	if got.SetupFeeCents != 0 || got.PilotMonths != 3 || got.PilotDiscountCents != 3*98_000 || got.TotalCents != 196_000*12-3*98_000 {
		t.Fatalf("piloto: %+v", got)
	}
	p.Terms.Upfront = true
	if err := p.Validate(); err == nil {
		t.Fatal("piloto com pagamento à vista aceito")
	}
	p = draft()
	p.Terms.Upfront, p.Terms.Months = true, 18
	if err := p.Validate(); err == nil {
		t.Fatal("à vista com 18 meses aceito")
	}
}

func TestComputeFixedIgnoresStudentPrice(t *testing.T) {
	p := draft()
	p.Terms.Mode, p.Terms.FixedCents = ModeFixed, 541_667
	p.Normalize()
	got := p.Terms.Compute()
	if got.MonthlyCents != 541_667 || got.GrossCents != 0 || p.Terms.StudentPriceCents != 0 {
		t.Fatalf("%+v", got)
	}
}

func TestApplyPricesCopiesPlanAndConditions(t *testing.T) {
	p := draft()
	p.Terms.StudentPriceCents, p.Terms.MinimumCents, p.Terms.SetupFeeCents = 0, 0, 0
	p.Terms.Pilot = true
	p.ApplyPrices(DefaultTable(), []PlanPrice{{PlanID: "plan_core", PlanVersion: 2, StudentPriceCents: 490, MinimumCents: 99_000, PerStudent: true, Principal: true}})
	t2 := p.Terms
	if t2.PlanID != "plan_core" || t2.PlanVersion != 2 || t2.StudentPriceCents != 490 || t2.MinimumCents != 99_000 {
		t.Fatalf("plano: %+v", t2)
	}
	if t2.SetupFeeCents != DefaultSetupFeeCents || t2.PilotMonths != DefaultPilotMonths || t2.PilotDiscountPct != DefaultPilotDiscountPct {
		t.Fatalf("condições: %+v", t2)
	}
	p.ApplyPrices(DefaultTable(), nil)
	if p.Terms.StudentPriceCents != 0 || p.ReadyToSend() == nil {
		t.Fatal("sem plano ativo não pode enviar")
	}
}

// Vários planos (2026-12-23): por aluno e mínimo somam; plano de valor fixo
// soma ao mensal; recursos são a união; o principal vira o PlanID.
func TestApplyPricesSumsPlans(t *testing.T) {
	p := draft()
	p.Terms.Mode, p.Terms.Students, p.Terms.Pilot, p.Terms.Upfront = ModePerStudent, 100, false, false
	p.ApplyPrices(DefaultTable(), []PlanPrice{
		{PlanID: "plan_enem", PlanVersion: 1, PlanName: "Redação ENEM", PerStudent: false, FixedCents: 50_000, Modules: []school.Module{school.ModuleRedacaoEnem}},
		{PlanID: "plan_core", PlanVersion: 3, PlanName: "Core", PerStudent: true, Principal: true, StudentPriceCents: 490, MinimumCents: 99_000, Modules: school.CoreModules()},
		{PlanID: "plan_txt", PlanVersion: 1, PlanName: "Produção textual", PerStudent: true, StudentPriceCents: 150, MinimumCents: 10_000, Modules: []school.Module{school.ModuleProducaoTextual}},
	})
	tr := p.Terms
	if tr.PlanID != "plan_core" || tr.PlanVersion != 3 || tr.StudentPriceCents != 640 || tr.MinimumCents != 109_000 || tr.AddonFixedCents != 50_000 {
		t.Fatalf("soma: %+v", tr)
	}
	if tr.PlanName != "Redação ENEM + Core + Produção textual" || len(tr.Plans) != 3 || len(tr.Modules) != 6 {
		t.Fatalf("nome/planos/recursos: %q %v %v", tr.PlanName, tr.Plans, tr.Modules)
	}
	// 100 × 6,40 = 640 < mínimo 1.090 → 1.090 + 500 fixo = R$ 1.590.
	if tot := tr.Compute(); tot.MonthlyCents != 159_000 || !tot.MinimumApplied {
		t.Fatalf("mensal: %+v", tot)
	}
	// Sem implantação: não entra no total.
	tr.NoSetupFee = true
	if tot := tr.Compute(); tot.SetupFeeCents != 0 {
		t.Fatalf("implantação cobrada com NoSetupFee: %+v", tot)
	}
	tr.NoSetupFee = false
	if tot := tr.Compute(); tot.SetupFeeCents != DefaultSetupFeeCents {
		t.Fatalf("implantação: %+v", tot)
	}
	// Só planos de valor fixo na cobrança por aluno: dá para enviar.
	p.ApplyPrices(DefaultTable(), []PlanPrice{{PlanID: "plan_enem", PlanName: "Redação ENEM", FixedCents: 50_000}})
	if err := p.ReadyToSend(); err != nil {
		t.Fatalf("só valor fixo: %v", err)
	}
}

func TestValidateFields(t *testing.T) {
	p := draft()
	p.Customer.Name, p.Customer.UF, p.Customer.ContactEmail = "", "XX", "não é e-mail"
	p.Terms.Students, p.Terms.Months, p.Terms.ValidUntil = 0, 61, "31/12/2026"
	err := p.Validate()
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("err = %v", err)
	}
	fields := map[string]bool{}
	for _, f := range err.(*lessonplan.Error).Fields {
		fields[f.Field] = true
	}
	for _, want := range []string{"customer.name", "customer.uf", "customer.contact_email", "terms.students", "terms.months", "terms.valid_until"} {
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
	p.Terms.StudentPriceCents = 0
	if err := p.Transition(StatusSent, now); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("enviar sem preço: %v", err)
	}
	p.Terms.StudentPriceCents = 490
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

func TestFeaturesListModules(t *testing.T) {
	base := len(Features(nil))
	enem := Features([]school.Module{school.ModuleRedacaoEnem})
	if len(enem) != base+1 || !strings.HasPrefix(enem[len(enem)-1], "Redação ENEM:") {
		t.Fatalf("só ENEM: %v", enem)
	}
	if got := Features(school.AllModules()); len(got) != base+len(school.AllModules()) {
		t.Fatalf("tudo: %v", got)
	}
}

func TestTableValidate(t *testing.T) {
	tb := DefaultTable()
	tb.PilotDiscountPct = 101
	tb.SetupFeeCents = -1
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
	p.Terms.Mode, p.Terms.FixedCents, p.Terms.FixedPeriod, p.Terms.SetupFeeCents = ModeFixed, 6_500_000, PeriodYear, 0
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
	p.Terms.Mode = ModePerStudent
	p.Normalize()
	if p.Terms.FixedPeriod != "" || p.Terms.FixedCents != 0 {
		t.Fatal("por aluno guardou valor fechado")
	}
}
