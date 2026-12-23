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
// aluno, planejamento pela soma dos recursos (Core R$ 2,15; Gestão R$ 2,95)
// por professor, 1 professor a cada 20 alunos.
func TestAIReserveFromCOM001(t *testing.T) {
	p := backoffice.DefaultAIReserveParams()
	c := contract.Contract{Package: school.PackageCore, Students: 400, StartsOn: "2026-01-01", EndsOn: "2026-12-31"}
	r, ok := p.Reserve(c, 640)
	// 400 × 0,25 + 20 × 2,15 = 100 + 43 = R$ 143; ÷ 6,40 = US$ 22,34375.
	if !ok || r.TeachersEstimated != 20 || r.CorrectionCents != 10_000 || r.PlanningCents != 4_300 || r.MonthlyCents != 14_300 || r.MonthlyMicroUSD != 22_343_750 || r.TermMicroUSD != 12*22_343_750 {
		t.Fatalf("Core 400: %+v", r)
	}
	// Gestão, 1.000 alunos (grande do §6): 1.000 × 0,25 + 50 × 2,95 = R$ 397,50.
	// O §4.1 arredonda o professor para R$ 3,00; a soma dos recursos medidos dá 2,95.
	c.Package, c.Students = school.PackageGestao, 1_000
	if r, _ := p.Reserve(c, 640); r.MonthlyCents != 39_750 {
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

// DIDAX-COM-004: a reserva segue os recursos do contrato. Plano só de
// Letramento não tem reserva (o pacote paga); sem Correção, a correção por
// aluno não entra; recurso fora da IA do professor não custa.
func TestAIReserveFollowsModules(t *testing.T) {
	p := backoffice.DefaultAIReserveParams()
	c := contract.Contract{Students: 400, StartsOn: "2026-01-01", EndsOn: "2026-12-31"}
	cases := []struct {
		name       string
		mods       []school.Module
		correction int64
		planning   int64
	}{
		{"só Redação ENEM", []school.Module{school.ModuleRedacaoEnem}, 0, 0},
		{"Letramento inteiro", school.LetramentoModules(), 0, 0},
		{"só planos", []school.Module{school.ModulePlanejamento}, 0, 20 * 66},
		{"avaliações sem correção", []school.Module{school.ModuleAvaliacoes}, 0, 20 * 149},
		{"avaliações e correção", []school.Module{school.ModuleAvaliacoes, school.ModuleCorrecao}, 400 * 25, 20 * 149},
		{"Core + ENEM", append(school.CoreModules(), school.ModuleRedacaoEnem), 400 * 25, 20 * 215},
		{"materiais e família", []school.Module{school.ModuleMateriais, school.ModuleFamiliaBoletim}, 0, 20 * 24},
	}
	for _, tc := range cases {
		c.PlanModules = tc.mods
		r, ok := p.Reserve(c, 640)
		if !ok || r.CorrectionCents != tc.correction || r.PlanningCents != tc.planning || r.MonthlyCents != tc.correction+tc.planning {
			t.Errorf("%s: %+v", tc.name, r)
		}
	}
	// Valor fechado sem alunos: plano só de Letramento ainda tem reserva
	// (zero); plano com IA da franquia não dá para estimar.
	c.Students = 0
	c.PlanModules = []school.Module{school.ModuleRedacaoEnem}
	if r, ok := p.Reserve(c, 640); !ok || r.MonthlyCents != 0 {
		t.Fatalf("só ENEM, valor fechado: %+v %v", r, ok)
	}
	c.PlanModules = school.CoreModules()
	if _, ok := p.Reserve(c, 640); ok {
		t.Fatal("Core sem alunos estimado")
	}
	bad := p
	bad.ModuleCents = map[school.Module]int64{school.ModuleRedacaoEnem: 10}
	if err := bad.Validate(); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("custo de professor para o Letramento aceito: %v", err)
	}
}
