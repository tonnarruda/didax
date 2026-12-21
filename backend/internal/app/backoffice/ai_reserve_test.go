package backoffice_test

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	"github.com/tonnarruda/didax/backend/internal/domain/contract"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// DIDAX-COM-001 §4.1 com o professor de uso alto: correção R$ 0,25 por
// aluno, planejamento R$ 2,15 (Core) ou R$ 3,00 (Gestão) por professor, 1
// professor a cada 20 alunos.
func TestAIReserveFromCOM001(t *testing.T) {
	p := backoffice.DefaultAIReserveParams()
	c := contract.Contract{Package: school.PackageCore, Students: 400, StartsOn: "2026-01-01", EndsOn: "2026-12-31"}
	r, ok := p.Reserve(c, 640)
	// 400 × 0,25 + 20 × 2,15 = 100 + 43 = R$ 143; ÷ 6,40 = US$ 22,34375.
	if !ok || r.TeachersEstimated != 20 || r.CorrectionCents != 10_000 || r.PlanningCents != 4_300 || r.MonthlyCents != 14_300 || r.MonthlyMicroUSD != 22_343_750 || r.TermMicroUSD != 12*22_343_750 {
		t.Fatalf("Core 400: %+v", r)
	}
	// Gestão, 1.000 alunos (grande do §6): 1.000 × 0,25 + 50 × 3,00 = R$ 400.
	c.Package, c.Students = school.PackageGestao, 1_000
	if r, _ := p.Reserve(c, 640); r.MonthlyCents != 40_000 {
		t.Fatalf("Gestão 1.000: %+v", r)
	}
	// Monteiro Lobato: Core, 600 alunos → 600 × 0,25 + 30 × 2,15 = R$ 214,50.
	c.Package, c.Students = school.PackageCore, 600
	if r, _ := p.Reserve(c, 640); r.MonthlyCents != 21_450 || r.TeachersEstimated != 30 {
		t.Fatalf("Core 600: %+v", r)
	}
	// Professores arredondam para cima: 150 alunos = 8 professores (escola pequena do §6).
	c.Students = 150
	if r, _ := p.Reserve(c, 640); r.TeachersEstimated != 8 {
		t.Fatalf("150 alunos: %+v", r)
	}
	// Valor fechado sem alunos: não estima.
	c.Students = 0
	if _, ok := p.Reserve(c, 640); ok {
		t.Fatal("contrato sem alunos estimado")
	}
}

// A reserva aparece no contrato da escola e soma no saldo do provedor, com o
// aporte sugerido; os parâmetros são editáveis e auditados.
func TestAIReserveInContractAndBalance(t *testing.T) {
	h := newContractHarness(t, time.Date(2026, 3, 5, 12, 0, 0, 0, time.UTC))
	p := h.acceptedProposal(t, 600, nil)
	v, err := h.svc.ApplyProposal(h.ctx, p.ID, p.Version, "sch_a", "2026-03-01", 10)
	if err != nil {
		t.Fatal(err)
	}
	// Sem cotação cadastrada: R$ 6,00. R$ 214,50 ÷ 6,00 = US$ 35,75.
	if v.AIReserve == nil || v.AIReserve.MonthlyCents != 21_450 || v.AIReserve.MonthlyMicroUSD != 35_750_000 {
		t.Fatalf("reserva do contrato: %+v", v.AIReserve)
	}
	b, err := h.svc.ProviderBalance(h.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if b.Reserve == nil || len(b.Reserve.Schools) != 1 || b.Reserve.MonthlyMicroUSD != 35_750_000 || b.SuggestedTopupMicroUSD != 35_750_000 {
		t.Fatalf("saldo: %+v %+v", b.Reserve, b.SuggestedTopupMicroUSD)
	}
	params := backoffice.DefaultAIReserveParams()
	params.StudentsPerTeacher = 0
	if _, err := h.svc.SaveAIReserveParams(h.ctx, params); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("parâmetro inválido aceito: %v", err)
	}
	params.StudentsPerTeacher, params.CorrectionPerStudentCents = 30, 50
	if _, err := h.svc.SaveAIReserveParams(h.ctx, params); err != nil {
		t.Fatal(err)
	}
	v, _ = h.svc.SchoolContract(h.ctx, "sch_a")
	// 600 × 0,50 + 20 × 2,15 = 300 + 43 = R$ 343.
	if v.AIReserve.MonthlyCents != 34_300 || h.audit(t, "ia.reserva") != 1 {
		t.Fatalf("depois de editar: %+v", v.AIReserve)
	}
}
