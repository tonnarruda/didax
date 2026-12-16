package contract

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/proposal"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

func perTeacher(teachers int) proposal.Proposal {
	return proposal.Proposal{ID: "prp_1", Status: proposal.StatusAccepted, Terms: proposal.Terms{
		Mode: proposal.ModePerTeacher, Package: school.PackageCore, Teachers: teachers, LevelPriceCents: 24_000,
		CreditsPerTeacher: 200, BRLPerUSDCents: 600, Months: 12, ValidUntil: "2026-12-31",
	}}
}

func TestFromProposalCopiesTermsAndFranchise(t *testing.T) {
	c, err := FromProposal(perTeacher(12), "sch_a", "2026-03-15", 0, "2026-03-01")
	if err != nil {
		t.Fatal(err)
	}
	if c.Franchise() != 2400 || c.MonthlyCents != 12*24_000 || c.BillingDay != DefaultBillingDay {
		t.Fatalf("contrato: %+v", c)
	}
	if c.EndsOn != "2027-03-14" || c.Version != 1 || c.Status != StatusCurrent {
		t.Fatalf("vigência/versão: %s v%d %s", c.EndsOn, c.Version, c.Status)
	}
	if got := c.Modules(); len(got) != 0 {
		t.Fatalf("Core sem módulos pagos, veio %v", got)
	}
	// Sem início: hoje.
	c, err = FromProposal(perTeacher(1), "sch_a", "", 5, "2026-03-01")
	if err != nil || c.StartsOn != "2026-03-01" || c.BillingDay != 5 {
		t.Fatalf("início padrão: %+v %v", c, err)
	}
	if _, err := FromProposal(perTeacher(1), "sch_a", "15/03/2026", 0, "2026-03-01"); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("data inválida devia dar 422: %v", err)
	}
}

func TestValidateLimits(t *testing.T) {
	ok, _ := FromProposal(perTeacher(2), "sch_a", "2026-01-01", 0, "2026-01-01")
	cases := map[string]func(*Contract){
		"sem escola":        func(c *Contract) { c.SchoolID = "" },
		"zero vagas":        func(c *Contract) { c.Teachers = 0 },
		"vencimento 29":     func(c *Contract) { c.BillingDay = 29 },
		"fim antes":         func(c *Contract) { c.EndsOn = "2025-12-31" },
		"créditos demais":   func(c *Contract) { c.CreditsPerTeacher = proposal.MaxCredits + 1 },
		"franquia > máximo": func(c *Contract) { c.Teachers = 5_000; c.CreditsPerTeacher = 10_000 },
		"nível inválido":    func(c *Contract) { c.Package = "ouro" },
	}
	for name, mut := range cases {
		c := ok
		mut(&c)
		if lessonplan.CodeOf(c.Validate()) != lessonplan.CodeValidation {
			t.Errorf("%s: devia ser inválido", name)
		}
	}
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestApplyNewVersionRecalculatesPerTeacherPrice(t *testing.T) {
	c, _ := FromProposal(perTeacher(12), "sch_a", "2026-01-01", 0, "2026-01-01")
	ten := 10
	n, err := c.Apply(Edit{Teachers: &ten})
	if err != nil {
		t.Fatal(err)
	}
	if n.Version != 2 || n.MonthlyCents != 10*24_000 || n.Franchise() != 2000 {
		t.Fatalf("versão nova: %+v", n)
	}
	if d := Diff(c, n); d == "sem alterações" {
		t.Fatal("diff vazio")
	}
	price := int64(100_000)
	n, _ = c.Apply(Edit{Teachers: &ten, MonthlyCents: &price})
	if n.MonthlyCents != price {
		t.Fatalf("mensal explícito vence: %d", n.MonthlyCents)
	}
	zero := 0
	if _, err := c.Apply(Edit{Teachers: &zero}); err == nil {
		t.Fatal("zero vagas devia falhar")
	}
	if Diff(c, c) != "sem alterações" {
		t.Fatal("diff de iguais")
	}
}

func TestDueChargesMonthly(t *testing.T) {
	c, _ := FromProposal(perTeacher(1), "sch_a", "2026-01-20", 10, "2026-01-20")
	now := time.Date(2026, 3, 5, 0, 0, 0, 0, time.UTC)
	ch := c.DueCharges("ctr_1", "2026-03-05", now)
	if len(ch) != 3 {
		t.Fatalf("jan, fev e mar: %d", len(ch))
	}
	// Começou dia 20, vencimento dia 10: a primeira vence no dia 20, não antes do início.
	if ch[0].ID != "ctr_1:2026-01" || ch[0].DueOn != "2026-01-20" || ch[1].DueOn != "2026-02-10" || ch[2].Period != "2026-03" || ch[0].AmountCents != 24_000 {
		t.Fatalf("cobranças: %+v", ch)
	}
	if ch[0].Status("2026-03-05") != ChargeOverdue || ch[2].Status("2026-03-05") != ChargeOpen {
		t.Fatal("situação")
	}
	if Finance(true, ch, "2026-03-05") != FinanceOverdue {
		t.Fatal("devia estar em atraso")
	}
	ch[0].PaidOn, ch[1].PaidOn = "2026-02-01", "2026-03-01"
	if ch[0].Status("2026-03-05") != ChargePaid || Finance(true, ch, "2026-03-05") != FinanceOK {
		t.Fatal("pagas: em dia")
	}
	if Finance(false, nil, "2026-03-05") != FinanceNoContract {
		t.Fatal("sem contrato")
	}
	// Antes do início: nada.
	if got := c.DueCharges("ctr_1", "2025-12-31", now); len(got) != 0 {
		t.Fatalf("antes do início: %d", len(got))
	}
	// Não passa do fim.
	c.EndsOn = "2026-02-28"
	if got := c.DueCharges("ctr_1", "2026-06-01", now); len(got) != 2 {
		t.Fatalf("até o fim: %d", len(got))
	}
}

func TestDueChargesAnnual(t *testing.T) {
	p := perTeacher(1)
	p.Terms.Mode, p.Terms.FixedPeriod, p.Terms.FixedCents, p.Terms.Months = proposal.ModeFixed, proposal.PeriodYear, 1_200_000, 24
	c, err := FromProposal(p, "sch_a", "2026-01-01", 0, "2026-01-01")
	if err != nil {
		t.Fatal(err)
	}
	ch := c.DueCharges("ctr_1", "2027-02-01", time.Now())
	if len(ch) != 2 || ch[0].Period != "2026-01" || ch[1].Period != "2027-01" || ch[0].AmountCents != 1_200_000 {
		t.Fatalf("anual: %+v", ch)
	}
}

func TestExpiry(t *testing.T) {
	c, _ := FromProposal(perTeacher(1), "sch_a", "2026-01-01", 0, "2026-01-01") // fim 2026-12-31
	if c.Expired("2026-12-31") || !c.Expired("2027-01-01") {
		t.Fatal("vencido")
	}
	if !c.Expiring("2026-12-01") || c.Expiring("2026-11-01") || c.Expiring("2027-01-02") {
		t.Fatal("vencendo em 30 dias")
	}
}

func TestValidPaid(t *testing.T) {
	if ValidPaid("2026-01-01", "boleto 1") != nil {
		t.Fatal("válido")
	}
	if ValidPaid("01/01/2026", "") == nil {
		t.Fatal("data inválida")
	}
	long := make([]rune, MaxPaidNote+1)
	for i := range long {
		long[i] = 'a'
	}
	if ValidPaid("2026-01-01", string(long)) == nil {
		t.Fatal("observação longa")
	}
}

// Achado do QA: contrato que começa hoje, depois do dia de vencimento, não
// nasce com a cobrança vencida.
func TestFirstChargeNotOverdueOnStartDay(t *testing.T) {
	c, _ := FromProposal(perTeacher(1), "sch_a", "2026-12-15", 10, "2026-12-15")
	ch := c.DueCharges("ctr_1", "2026-12-15", time.Now())
	if len(ch) != 1 || ch[0].DueOn != "2026-12-15" || ch[0].Status("2026-12-15") != ChargeOpen {
		t.Fatalf("primeira cobrança: %+v", ch)
	}
	if Finance(true, ch, "2026-12-15") != FinanceOK {
		t.Fatal("contrato recém-criado não pode estar em atraso")
	}
}
