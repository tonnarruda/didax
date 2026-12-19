package contract

import (
	"testing"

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

func TestExpiry(t *testing.T) {
	c, _ := FromProposal(perTeacher(1), "sch_a", "2026-01-01", 0, "2026-01-01") // fim 2026-12-31
	if c.Expired("2026-12-31") || !c.Expired("2027-01-01") {
		t.Fatal("vencido")
	}
	if !c.Expiring("2026-12-01") || c.Expiring("2026-11-01") || c.Expiring("2027-01-02") {
		t.Fatal("vencendo em 30 dias")
	}
}
