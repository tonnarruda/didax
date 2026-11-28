package credits_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	appcredits "github.com/tonnarruda/didax/backend/internal/app/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

const tenant = "sch_alfa"

// 10/11/2026 12:00 BRT.
var t0 = time.Date(2026, 11, 10, 15, 0, 0, 0, time.UTC)

type harness struct {
	repo  *memrepo.Repo
	clock *sys.FixedClock
	svc   *appcredits.Service
}

// newHarness monta uma escola com n professores ativos e a configuração dada.
func newHarness(t *testing.T, teachers, perTeacher int, mode school.CreditsMode) *harness {
	t.Helper()
	h := &harness{repo: memrepo.New(), clock: &sys.FixedClock{T: t0}}
	sch, err := school.New(tenant, "Escola Alfa", t0)
	if err != nil {
		t.Fatal(err)
	}
	sch.CreditsPerTeacher, sch.CreditsMode = perTeacher, mode
	if err := h.repo.InsertSchool(context.Background(), sch); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= teachers; i++ {
		h.addUser(t, fmt.Sprintf("usr_p%d", i), lessonplan.RoleProfessor, identity.StatusActive)
	}
	h.svc = appcredits.New(h.repo, h.repo, h.repo, h.clock, &sys.SeqIDGen{}, nil)
	return h
}

func (h *harness) addUser(t *testing.T, id string, role lessonplan.Role, status identity.Status) {
	t.Helper()
	u := &identity.User{ID: id, Username: id, Name: id, Role: role, TenantID: tenant, Status: status, CreatedAt: t0}
	if err := h.repo.InsertUser(context.Background(), u); err != nil {
		t.Fatal(err)
	}
}

func (h *harness) reserve(t *testing.T, f usage.Feature, key string) (appcredits.Reservation, error) {
	t.Helper()
	return h.svc.Reserve(context.Background(), appcredits.ReserveInput{TenantID: tenant, UserID: "usr_p1", Feature: f, Key: key})
}

func (h *harness) balance(t *testing.T) appcredits.Balance {
	t.Helper()
	b, err := h.svc.Balance(context.Background(), tenant)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func (h *harness) grant(t *testing.T, n int) credits.Grant {
	t.Helper()
	g, err := h.svc.Grant(context.Background(), appcredits.GrantInput{TenantID: tenant, Credits: n, Reason: credits.ReasonSold, OperatorID: "opr_1"})
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// CR-04: franquia = créditos por professor × professores ativos; coordenação,
// aluno, pendente e desativado não contam.
func TestAllowanceCountsOnlyActiveTeachers(t *testing.T) {
	h := newHarness(t, 3, 100, school.CreditsActive)
	h.addUser(t, "usr_coord", lessonplan.RoleCoordinator, identity.StatusActive)
	h.addUser(t, "usr_aluno", lessonplan.RoleStudent, identity.StatusActive)
	h.addUser(t, "usr_pend", lessonplan.RoleProfessor, identity.StatusPending)
	h.addUser(t, "usr_off", lessonplan.RoleProfessor, identity.StatusDisabled)
	h.addUser(t, "usr_antigo", lessonplan.RoleProfessor, "") // anterior à SPEC-015: ativo
	b := h.balance(t)
	if b.Teachers != 4 || b.Allowance != 400 || b.Available != 400 || b.Blocked {
		t.Fatalf("saldo = %+v", b)
	}
}

// CR-04, D5: professor que entra soma na hora; quem sai não desconta no mês.
func TestTeacherJoinAddsLeaveDoesNotSubtract(t *testing.T) {
	h := newHarness(t, 2, 100, school.CreditsActive)
	if b := h.balance(t); b.Allowance != 200 {
		t.Fatalf("início = %d", b.Allowance)
	}
	h.addUser(t, "usr_novo", lessonplan.RoleProfessor, identity.StatusActive)
	u, _ := h.repo.FindUserByID(context.Background(), "usr_p1")
	u.Status = identity.StatusDisabled
	if err := h.repo.UpdateUser(context.Background(), u); err != nil {
		t.Fatal(err)
	}
	if b := h.balance(t); b.Allowance != 300 || b.Teachers != 3 {
		t.Fatalf("depois de entrar e sair = %+v", b)
	}
	// Mês novo: só os ativos de agora.
	h.clock.T = time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)
	if b := h.balance(t); b.Period != "2026-12" || b.Allowance != 200 || b.Used != 0 {
		t.Fatalf("dezembro = %+v", b)
	}
}

// CR-01, CR-06: o débito usa o peso da tabela e grava a versão.
func TestReserveDebitsWeightAndRecordsEntry(t *testing.T) {
	h := newHarness(t, 1, 100, school.CreditsActive)
	res, err := h.reserve(t, usage.FeaturePlanGenerate, "k1")
	if err != nil {
		t.Fatal(err)
	}
	if res.Credits != 8 || res.Source != credits.SourceAllowance || res.Period != "2026-11" || res.Overage {
		t.Fatalf("reserva = %+v", res)
	}
	if b := h.balance(t); b.Used != 8 || b.Available != 92 {
		t.Fatalf("saldo = %+v", b)
	}
	entries, _ := h.svc.Entries(context.Background(), tenant, 10)
	if len(entries) != 1 || entries[0].Kind != credits.KindDebit || entries[0].WeightsVersion != credits.WeightsVersion ||
		entries[0].Feature != usage.FeaturePlanGenerate || entries[0].UserID != "usr_p1" {
		t.Fatalf("extrato = %+v", entries)
	}
}

// Princípio 4: a mesma chave nunca debita duas vezes.
func TestReserveIsIdempotentByKey(t *testing.T) {
	h := newHarness(t, 1, 100, school.CreditsActive)
	a, _ := h.reserve(t, usage.FeatureChat, "same")
	b, err := h.reserve(t, usage.FeatureChat, "same")
	if err != nil || a != b {
		t.Fatalf("segunda reserva = %+v %v (primeira %+v)", b, err, a)
	}
	if bal := h.balance(t); bal.Used != 5 {
		t.Fatalf("usado = %d", bal.Used)
	}
}

// D6: com algum saldo na franquia, a ação inteira sai dela (excesso de até uma ação).
func TestAllowanceOverrunsByAtMostOneAction(t *testing.T) {
	h := newHarness(t, 1, 10, school.CreditsActive)
	if _, err := h.reserve(t, usage.FeaturePlanGenerate, "a"); err != nil { // 8 de 10
		t.Fatal(err)
	}
	if _, err := h.reserve(t, usage.FeaturePlanGenerate, "b"); err != nil { // 16 de 10
		t.Fatal(err)
	}
	if _, err := h.reserve(t, usage.FeaturePlanClarify, "c"); lessonplan.CodeOf(err) != lessonplan.CodeAIQuotaExhausted {
		t.Fatalf("terceira = %v", err)
	}
	if b := h.balance(t); b.Used != 16 || b.Available != 0 || !b.Blocked {
		t.Fatalf("saldo = %+v", b)
	}
}

// CR-05, CR-06: esgotada a franquia, o pacote que vence primeiro e cobre a ação inteira.
func TestGrantsUsedAfterAllowanceByExpiry(t *testing.T) {
	h := newHarness(t, 0, 100, school.CreditsActive) // franquia 0
	late := h.grant(t, 100)
	h.clock.T = t0.Add(-24 * time.Hour) // liberado um dia antes: vence antes
	early := h.grant(t, 3)
	h.clock.T = t0

	res, err := h.reserve(t, usage.FeaturePlanTransform, "r1") // 4 créditos: o pacote de 3 não cobre
	if err != nil || res.Source != credits.GrantSource(late.ID) {
		t.Fatalf("reserva = %+v %v", res, err)
	}
	res, err = h.reserve(t, usage.FeatureAssessment, "r2") // 3 créditos: cabe no que vence primeiro
	if err != nil || res.Source != credits.GrantSource(early.ID) {
		t.Fatalf("reserva = %+v %v", res, err)
	}
	if b := h.balance(t); b.Available != 96 || len(b.Grants) != 1 {
		t.Fatalf("saldo = %+v", b)
	}
}

// CR-05: pacote vencido não conta no saldo e não é gasto.
func TestExpiredGrantIgnored(t *testing.T) {
	h := newHarness(t, 0, 100, school.CreditsActive)
	h.grant(t, 500)
	h.clock.T = t0.AddDate(1, 0, 0) // exatamente 12 meses depois
	if b := h.balance(t); b.Available != 0 || len(b.Grants) != 0 || !b.Blocked {
		t.Fatalf("saldo = %+v", b)
	}
	if _, err := h.reserve(t, usage.FeatureChat, "x"); lessonplan.CodeOf(err) != lessonplan.CodeAIQuotaExhausted {
		t.Fatalf("reserva = %v", err)
	}
}

// Princípio 6: modo sombra nunca bloqueia; a ação sem saldo vira "overage".
func TestShadowModeNeverBlocks(t *testing.T) {
	h := newHarness(t, 0, 100, school.CreditsShadow)
	res, err := h.reserve(t, usage.FeaturePlanGenerate, "s1")
	if err != nil || !res.Overage || res.Source != credits.SourceOverage {
		t.Fatalf("reserva = %+v %v", res, err)
	}
	if b := h.balance(t); b.Blocked || b.Used != 0 {
		t.Fatalf("saldo = %+v", b)
	}
	entries, _ := h.svc.Entries(context.Background(), tenant, 10)
	if len(entries) != 1 || entries[0].Kind != credits.KindOverage || entries[0].Credits != 8 {
		t.Fatalf("extrato = %+v", entries)
	}
	// Devolução de overage não mexe em saldo nenhum.
	if err := h.svc.Refund(context.Background(), res, 8, ""); err != nil {
		t.Fatal(err)
	}
}

// Escola gravada antes da SPEC-018 recebe os padrões: 100 por professor, sombra.
func TestLegacySchoolGetsDefaults(t *testing.T) {
	h := newHarness(t, 2, 0, "")
	b := h.balance(t)
	if b.Mode != school.CreditsShadow || b.PerTeacher != 100 || b.Allowance != 200 {
		t.Fatalf("saldo = %+v", b)
	}
}

// CR-07: devolução volta à origem e é idempotente.
func TestRefundReturnsToSourceOnce(t *testing.T) {
	h := newHarness(t, 0, 100, school.CreditsActive)
	g := h.grant(t, 50)
	res, err := h.reserve(t, usage.FeaturePlanGenerate, "f1")
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := h.svc.Refund(context.Background(), res, res.Credits, ""); err != nil {
			t.Fatal(err)
		}
	}
	grants, _ := h.repo.ListCreditGrants(context.Background(), tenant)
	if grants[0].ID != g.ID || grants[0].Remaining != 50 {
		t.Fatalf("pacote = %+v", grants[0])
	}
	if err := h.svc.Refund(context.Background(), res, res.Credits+1, "x"); err == nil {
		t.Fatal("devolver mais que o reservado deveria falhar")
	}
}

// CR-06, CR-07: correção de 10 arquivos com 3 falhas = 35 créditos líquidos.
func TestScanGradeRefundsPerFailedFile(t *testing.T) {
	h := newHarness(t, 1, 100, school.CreditsActive)
	res, err := h.svc.Reserve(context.Background(), appcredits.ReserveInput{
		TenantID: tenant, UserID: "usr_p1", Feature: usage.FeatureScanGrade, Units: 10, Key: "scan1",
	})
	if err != nil || res.Credits != 50 {
		t.Fatalf("reserva = %+v %v", res, err)
	}
	for _, idx := range []string{"2", "5", "7", "5"} { // o 5 repetido não devolve em dobro
		if err := h.svc.Refund(context.Background(), res, 5, idx); err != nil {
			t.Fatal(err)
		}
	}
	if b := h.balance(t); b.Used != 35 {
		t.Fatalf("usado = %d", b.Used)
	}
}

// CR-06: 50 ações simultâneas não passam da franquia em mais de uma ação.
func TestConcurrentReserveOverrunsAtMostOneAction(t *testing.T) {
	h := newHarness(t, 1, 100, school.CreditsActive)
	var wg sync.WaitGroup
	var mu sync.Mutex
	okCount := 0
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := h.svc.Reserve(context.Background(), appcredits.ReserveInput{
				TenantID: tenant, UserID: "usr_p1", Feature: usage.FeaturePlanGenerate, Key: fmt.Sprintf("c%d", i),
			})
			if err == nil {
				mu.Lock()
				okCount++
				mu.Unlock()
			} else if lessonplan.CodeOf(err) != lessonplan.CodeAIQuotaExhausted {
				t.Errorf("erro inesperado: %v", err)
			}
		}(i)
	}
	wg.Wait()
	b := h.balance(t)
	if okCount != 13 || b.Used != 104 { // 12×8 = 96 < 100 → a 13ª passa e para
		t.Fatalf("sucessos = %d, usado = %d", okCount, b.Used)
	}
}

// failingLedger recusa gravar no extrato para provar que o débito é desfeito.
type failingLedger struct{ ports.CreditStore }

func (failingLedger) InsertCreditEntry(context.Context, credits.Entry) error {
	return errors.New("banco fora")
}

// Seção 3: sem linha no extrato, o débito é desfeito e a ação não segue.
func TestLedgerFailureUndoesDebit(t *testing.T) {
	h := newHarness(t, 1, 100, school.CreditsActive)
	svc := appcredits.New(h.repo, h.repo, failingLedger{h.repo}, h.clock, &sys.SeqIDGen{}, nil)
	_, err := svc.Reserve(context.Background(), appcredits.ReserveInput{TenantID: tenant, Feature: usage.FeatureChat, Key: "z"})
	if lessonplan.CodeOf(err) != lessonplan.CodeAIUnavailable {
		t.Fatalf("erro = %v", err)
	}
	if b := h.balance(t); b.Used != 0 {
		t.Fatalf("usado = %d", b.Used)
	}
}

// CR-01: funcionalidade sem peso é erro, nunca cobrança zero.
func TestUnknownFeatureRefused(t *testing.T) {
	h := newHarness(t, 1, 100, school.CreditsActive)
	if _, err := h.reserve(t, usage.FeatureUnknown, "u"); lessonplan.CodeOf(err) != lessonplan.CodeInternal {
		t.Fatalf("erro = %v", err)
	}
	if b := h.balance(t); b.Used != 0 {
		t.Fatalf("usado = %d", b.Used)
	}
}

// CR-10: liberação validada e registrada no extrato.
func TestGrantValidatesAndRecords(t *testing.T) {
	h := newHarness(t, 1, 100, school.CreditsActive)
	if _, err := h.svc.Grant(context.Background(), appcredits.GrantInput{TenantID: tenant, Credits: 10, Reason: "brinde"}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("motivo inválido = %v", err)
	}
	if _, err := h.svc.Grant(context.Background(), appcredits.GrantInput{TenantID: "sch_nao", Credits: 10, Reason: credits.ReasonPilot}); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("escola inexistente = %v", err)
	}
	g := h.grant(t, 1500)
	entries, _ := h.svc.Entries(context.Background(), tenant, 10)
	if len(entries) != 1 || entries[0].Kind != credits.KindGrant || entries[0].Credits != 1500 ||
		entries[0].OperatorID != "opr_1" || entries[0].Source != credits.GrantSource(g.ID) {
		t.Fatalf("extrato = %+v", entries)
	}
}

// CR-11: a coordenação vê todos os professores (inclusive quem não usou), o
// mês anterior, o detalhe por funcionalidade de cada um e a coordenação à parte.
func TestUsageByTeacher(t *testing.T) {
	h := newHarness(t, 3, 1000, school.CreditsShadow) // usr_p1, usr_p2, usr_p3
	svc := appcredits.New(h.repo, h.repo, h.repo, h.clock, &sys.SeqIDGen{}, nil).WithUsers(h.repo)
	h.addUser(t, "usr_coord", lessonplan.RoleCoordinator, identity.StatusActive)
	h.addUser(t, "usr_saiu", lessonplan.RoleProfessor, identity.StatusActive)
	ctx := context.Background()
	reserve := func(user string, f usage.Feature, key string) appcredits.Reservation {
		t.Helper()
		r, err := svc.Reserve(ctx, appcredits.ReserveInput{TenantID: tenant, UserID: user, Feature: f, Key: key})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	// Outubro: p1 usa 8, quem saiu usa 5.
	h.clock.T = time.Date(2026, 10, 15, 15, 0, 0, 0, time.UTC)
	reserve("usr_p1", usage.FeaturePlanGenerate, "o1")
	reserve("usr_saiu", usage.FeatureChat, "o2")
	// Novembro: p1 usa plano + Tuco, p2 usa prova (com uma devolução), coordenação usa o Tuco.
	h.clock.T = t0
	reserve("usr_p1", usage.FeaturePlanGenerate, "n1")
	reserve("usr_p1", usage.FeatureChat, "n2")
	reserve("usr_p2", usage.FeatureAssessment, "n3")
	failed := reserve("usr_p2", usage.FeatureAssessment, "n4")
	if err := svc.Refund(ctx, failed, failed.Credits, ""); err != nil {
		t.Fatal(err)
	}
	reserve("usr_coord", usage.FeatureChat, "n5")
	// Quem usou em outubro foi desativado: continua na lista pelo mês anterior.
	u, _ := h.repo.FindUserByID(ctx, "usr_saiu")
	u.Status = identity.StatusDisabled
	_ = h.repo.UpdateUser(ctx, u)

	got, err := svc.Usage(ctx, tenant)
	if err != nil {
		t.Fatal(err)
	}
	if got.Period != "2026-11" || got.PrevPeriod != "2026-10" {
		t.Fatalf("períodos = %s / %s", got.Period, got.PrevPeriod)
	}
	type row struct {
		cur, prev int
		active    bool
		feats     string
	}
	rows := map[string]row{}
	for _, tu := range got.ByTeacher {
		var fs []string
		for _, f := range tu.ByFeature {
			fs = append(fs, fmt.Sprintf("%s=%d", f.Feature, f.Credits))
		}
		rows[tu.UserID] = row{tu.Credits, tu.PrevCredits, tu.Active, strings.Join(fs, ",")}
	}
	want := map[string]row{
		"usr_p1":   {13, 8, true, "plano_gerar=8,chat=5"},
		"usr_p2":   {3, 0, true, "prova=3"},
		"usr_p3":   {0, 0, true, ""}, // nunca usou: aparece mesmo assim
		"usr_saiu": {0, 5, false, ""},
	}
	if len(rows) != len(want) {
		t.Fatalf("professores = %+v", got.ByTeacher)
	}
	for id, w := range want {
		if rows[id] != w {
			t.Errorf("%s = %+v, quer %+v", id, rows[id], w)
		}
	}
	if got.ByTeacher[0].UserID != "usr_p1" || got.ByTeacher[len(got.ByTeacher)-1].Credits != 0 {
		t.Errorf("ordem: maior uso primeiro, zeros no fim: %+v", got.ByTeacher)
	}
	if len(got.Staff) != 1 || got.Staff[0].UserID != "usr_coord" || got.Staff[0].Credits != 5 || got.Staff[0].Role != lessonplan.RoleCoordinator {
		t.Fatalf("coordenação = %+v", got.Staff)
	}
	for _, tu := range got.ByTeacher {
		if tu.UserID == "usr_coord" {
			t.Fatal("coordenação misturada com professores")
		}
	}
}
