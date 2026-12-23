package contract

import (
	"reflect"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/proposal"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// perStudent é uma proposta por aluno a R$ 24,00 por aluno, sem mínimo nem
// implantação: os valores das mensalidades ficam redondos nos testes.
func perStudent(students int) proposal.Proposal {
	return proposal.Proposal{ID: "prp_1", Status: proposal.StatusAccepted, Terms: proposal.Terms{
		Mode: proposal.ModePerStudent, Package: school.PackageCore, Students: students, StudentPriceCents: 2_400,
		Months: 12, ValidUntil: "2026-12-31",
	}}
}

func TestFromProposalCopiesTerms(t *testing.T) {
	c, err := FromProposal(perStudent(120), "sch_a", "2026-03-15", 0, "2026-03-01")
	if err != nil {
		t.Fatal(err)
	}
	if c.Students != 120 || c.MonthlyCents != 120*2_400 || c.BillingDay != DefaultBillingDay {
		t.Fatalf("contrato: %+v", c)
	}
	if c.EndsOn != "2027-03-14" || c.Version != 1 || c.Status != StatusCurrent {
		t.Fatalf("vigência/versão: %s v%d %s", c.EndsOn, c.Version, c.Status)
	}
	if got := c.Modules(); !reflect.DeepEqual(got, school.CoreModules()) {
		t.Fatalf("contrato antigo no Core = %v", got)
	}
	c, err = FromProposal(perStudent(1), "sch_a", "", 5, "2026-03-01")
	if err != nil || c.StartsOn != "2026-03-01" || c.BillingDay != 5 {
		t.Fatalf("início padrão: %+v %v", c, err)
	}
	if _, err := FromProposal(perStudent(1), "sch_a", "15/03/2026", 0, "2026-03-01"); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("data inválida devia dar 422: %v", err)
	}
}

func TestValidateLimits(t *testing.T) {
	ok, _ := FromProposal(perStudent(2), "sch_a", "2026-01-01", 0, "2026-01-01")
	cases := map[string]func(*Contract){
		"sem escola":     func(c *Contract) { c.SchoolID = "" },
		"zero alunos":    func(c *Contract) { c.Students = 0 },
		"vencimento 29":  func(c *Contract) { c.BillingDay = 29 },
		"fim antes":      func(c *Contract) { c.EndsOn = "2025-12-31" },
		"nível inválido": func(c *Contract) { c.Package = "ouro" },
		"piloto > 100%":  func(c *Contract) { c.PilotDiscountPct = 101 },
		"forma antiga":   func(c *Contract) { c.Mode = "por_professor" },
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

func TestApplyStudentsRecalculatesWithMinimum(t *testing.T) {
	p := perStudent(120)
	p.Terms.MinimumCents = 99_000
	c, _ := FromProposal(p, "sch_a", "2026-01-01", 0, "2026-01-01")
	thirty := 30
	n, err := c.Apply(Edit{Students: &thirty})
	if err != nil {
		t.Fatal(err)
	}
	// 30 × 24 = 720 < mínimo de 990.
	if n.Version != 2 || n.MonthlyCents != 99_000 || n.Students != 30 {
		t.Fatalf("versão nova: %+v", n)
	}
	if d := Diff(c, n); d == "sem alterações" {
		t.Fatal("diff vazio")
	}
	price := int64(100_000)
	n, _ = c.Apply(Edit{Students: &thirty, MonthlyCents: &price})
	if n.MonthlyCents != price {
		t.Fatalf("mensal explícito vence: %d", n.MonthlyCents)
	}
	zero := 0
	if _, err := c.Apply(Edit{Students: &zero}); err == nil {
		t.Fatal("zero alunos devia falhar")
	}
	if Diff(c, c) != "sem alterações" {
		t.Fatal("diff de iguais")
	}
}

// Piloto (DIDAX-COM-001 §5): implantação isenta e 3 meses a 50%. Sem piloto,
// a implantação entra na primeira mensalidade e só nela.
func TestScheduleAppliesPilotAndSetupFee(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	p := perStudent(100) // 2.400,00 por mês
	p.Terms.SetupFeeCents = 150_000
	c, err := FromProposal(p, "sch_a", "2026-01-01", 10, "2026-01-01")
	if err != nil {
		t.Fatal(err)
	}
	ch := c.Schedule(now)
	if len(ch) != 12 || ch[0].AmountCents != 240_000+150_000 || ch[1].AmountCents != 240_000 {
		t.Fatalf("implantação na primeira: %d %d", ch[0].AmountCents, ch[1].AmountCents)
	}
	p.Terms.Pilot, p.Terms.PilotMonths, p.Terms.PilotDiscountPct = true, 3, 50
	c, _ = FromProposal(p, "sch_a", "2026-01-01", 10, "2026-01-01")
	ch = c.Schedule(now)
	if c.SetupFeeCents != 0 || ch[0].AmountCents != 120_000 || ch[2].AmountCents != 120_000 || ch[3].AmountCents != 240_000 {
		t.Fatalf("piloto: implantação %d, meses %d %d %d", c.SetupFeeCents, ch[0].AmountCents, ch[2].AmountCents, ch[3].AmountCents)
	}
	var sum int64
	for _, x := range ch {
		sum += x.AmountCents
	}
	if sum != p.Terms.Compute().TotalCents {
		t.Fatalf("cronograma %d ≠ total da proposta %d", sum, p.Terms.Compute().TotalCents)
	}
	// Renovação não repete piloto nem implantação.
	c.ID = "ctr_1"
	n, err := c.Renew(RenewInput{})
	if err != nil {
		t.Fatal(err)
	}
	if first := n.Schedule(now)[0]; first.AmountCents != 240_000 {
		t.Fatalf("renovação: %d", first.AmountCents)
	}
}

// À vista: uma cobrança por ano, com o desconto.
func TestScheduleUpfront(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	p := perStudent(100)
	p.Terms.Upfront, p.Terms.UpfrontDiscountPct, p.Terms.SetupFeeCents = true, 8, 150_000
	c, err := FromProposal(p, "sch_a", "2026-01-01", 10, "2026-01-01")
	if err != nil {
		t.Fatal(err)
	}
	ch := c.Schedule(now)
	year := int64(240_000 * 12)
	if len(ch) != 1 || ch[0].AmountCents != year-year*8/100+150_000 {
		t.Fatalf("à vista: %d cobranças, %d", len(ch), ch[0].AmountCents)
	}
}

func TestExpiry(t *testing.T) {
	c, _ := FromProposal(perStudent(1), "sch_a", "2026-01-01", 0, "2026-01-01") // fim 2026-12-31
	if c.Expired("2026-12-31") || !c.Expired("2027-01-01") {
		t.Fatal("vencido")
	}
	if !c.Expiring("2026-12-01") || c.Expiring("2026-11-01") || c.Expiring("2027-01-02") {
		t.Fatal("vencendo em 30 dias")
	}
}

// Vários planos (2026-12-23): o valor fixo dos planos adicionais fica no
// contrato e entra no mensal quando os alunos mudam.
func TestPerStudentMonthlyKeepsAddonFixed(t *testing.T) {
	c := Contract{Mode: "por_aluno", Students: 100, StudentPriceCents: 640, MinimumCents: 0, AddonFixedCents: 50_000, MonthlyCents: 114_000, Version: 1}
	if got := c.PerStudentMonthly(200); got != 200*640+50_000 {
		t.Fatalf("mensal com 200 alunos = %d", got)
	}
	students := 300
	// O contrato deste teste não tem os campos de cadastro: só a conta importa.
	n, _ := c.Apply(Edit{Students: &students})
	if n.MonthlyCents != 300*640+50_000 || n.AddonFixedCents != 50_000 {
		t.Fatalf("editar alunos: %+v", n)
	}
}
