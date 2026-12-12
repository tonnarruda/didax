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
	domainsettings "github.com/tonnarruda/didax/backend/internal/domain/settings"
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

// newHarness monta uma escola com n professores ativos, a franquia mensal e o
// modo dados.
func newHarness(t *testing.T, teachers, monthly int, mode school.CreditsMode) *harness {
	t.Helper()
	h := &harness{repo: memrepo.New(), clock: &sys.FixedClock{T: t0}}
	sch, err := school.New(tenant, "Escola Alfa", t0)
	if err != nil {
		t.Fatal(err)
	}
	sch.CreditsMonthly, sch.CreditsMode = monthly, mode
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

// CR-04: a franquia é a contratada pela escola, não depende de quantos
// professores estão ativos.
func TestAllowanceIsSchoolMonthlyNotPerTeacher(t *testing.T) {
	h := newHarness(t, 3, 500, school.CreditsActive)
	h.addUser(t, "usr_novo", lessonplan.RoleProfessor, identity.StatusActive)
	b := h.balance(t)
	if b.Allowance != 500 || b.Available != 500 || b.Blocked {
		t.Fatalf("saldo = %+v", b)
	}
	// Mês novo: a mesma franquia, uso zerado.
	h.clock.T = time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)
	if b := h.balance(t); b.Period != "2026-12" || b.Allowance != 500 || b.Used != 0 {
		t.Fatalf("dezembro = %+v", b)
	}
}

// CR-04: mudar a franquia vale no mês corrente e preserva o que já foi gasto,
// para cima e para baixo.
func TestMonthlyChangeAppliesToCurrentPeriod(t *testing.T) {
	h := newHarness(t, 1, 100, school.CreditsActive)
	if _, err := h.reserve(t, usage.FeaturePlanGenerate, "k1"); err != nil {
		t.Fatal(err)
	}
	setMonthly := func(n int) {
		t.Helper()
		sch, err := h.repo.FindSchool(context.Background(), tenant)
		if err != nil {
			t.Fatal(err)
		}
		sch.CreditsMonthly = n
		if err := h.repo.UpdateSchool(context.Background(), sch); err != nil {
			t.Fatal(err)
		}
	}
	setMonthly(10)
	if b := h.balance(t); b.Allowance != 10 || b.Used != 6 || b.Available != 4 {
		t.Fatalf("depois de baixar para 10 = %+v", b)
	}
	setMonthly(5) // abaixo do gasto: sobra zero, sem saldo negativo
	if b := h.balance(t); b.Allowance != 5 || b.Used != 6 || b.Available != 0 || !b.Blocked {
		t.Fatalf("depois de baixar para 5 = %+v", b)
	}
	setMonthly(1000)
	if b := h.balance(t); b.Allowance != 1000 || b.Used != 6 || b.Available != 994 {
		t.Fatalf("depois de subir para 1000 = %+v", b)
	}
}

// CR-01, CR-06: o débito usa o peso da tabela e grava a versão.
func TestReserveDebitsWeightAndRecordsEntry(t *testing.T) {
	h := newHarness(t, 1, 100, school.CreditsActive)
	res, err := h.reserve(t, usage.FeaturePlanGenerate, "k1")
	if err != nil {
		t.Fatal(err)
	}
	if res.Credits != 6 || res.Source != credits.SourceAllowance || res.Period != "2026-11" || res.Overage {
		t.Fatalf("reserva = %+v", res)
	}
	if b := h.balance(t); b.Used != 6 || b.Available != 94 {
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
	if bal := h.balance(t); bal.Used != 1 {
		t.Fatalf("usado = %d", bal.Used)
	}
}

// A ação só passa se o saldo cobrir o custo inteiro; saldo menor que o custo
// recusa dizendo quanto há e quanto custa, e saldo zero é cota esgotada.
func TestAllowanceMustCoverWholeAction(t *testing.T) {
	h := newHarness(t, 1, 10, school.CreditsActive)
	if _, err := h.reserve(t, usage.FeaturePlanGenerate, "a"); err != nil { // 6 de 10
		t.Fatal(err)
	}
	_, err := h.reserve(t, usage.FeaturePlanGenerate, "b") // custa 6, sobram 4
	if lessonplan.CodeOf(err) != lessonplan.CodeAICreditsInsufficient ||
		!strings.Contains(err.Error(), "custa 6 créditos e você tem 4 créditos disponíveis") {
		t.Fatalf("segunda = %v", err)
	}
	if b := h.balance(t); b.Used != 6 || b.Available != 4 || b.Blocked {
		t.Fatalf("saldo depois da recusa = %+v", b)
	}
	for _, k := range []string{"c", "d", "e", "f"} { // 1 crédito cada: cabem exatamente
		if _, err := h.reserve(t, usage.FeaturePlanClarify, k); err != nil {
			t.Fatalf("esclarecimento %s = %v", k, err)
		}
	}
	if _, err := h.reserve(t, usage.FeaturePlanClarify, "g"); lessonplan.CodeOf(err) != lessonplan.CodeAIQuotaExhausted {
		t.Fatalf("sem saldo = %v", err)
	}
	if b := h.balance(t); b.Used != 10 || b.Available != 0 || !b.Blocked {
		t.Fatalf("saldo = %+v", b)
	}
}

// Pacote com saldo menor que o custo também recusa com o valor do pacote.
func TestGrantSmallerThanActionReportsInsufficient(t *testing.T) {
	h := newHarness(t, 0, 0, school.CreditsActive)
	h.grant(t, 1)
	_, err := h.reserve(t, usage.FeaturePlanGenerate, "g")
	if lessonplan.CodeOf(err) != lessonplan.CodeAICreditsInsufficient ||
		!strings.Contains(err.Error(), "custa 6 créditos e você tem 1 crédito disponível") {
		t.Fatalf("reserva = %v", err)
	}
	if b := h.balance(t); b.Available != 1 {
		t.Fatalf("saldo = %+v", b)
	}
}

// CR-05, CR-06: esgotada a franquia, o pacote que vence primeiro e cobre a ação inteira.
func TestGrantsUsedAfterAllowanceByExpiry(t *testing.T) {
	h := newHarness(t, 0, 0, school.CreditsActive) // franquia 0
	late := h.grant(t, 100)
	h.clock.T = t0.Add(-24 * time.Hour) // liberado um dia antes: vence antes
	early := h.grant(t, 2)
	h.clock.T = t0

	res, err := h.reserve(t, usage.FeaturePlanSequence, "r1") // 5 créditos: o pacote de 2 não cobre
	if err != nil || res.Source != credits.GrantSource(late.ID) {
		t.Fatalf("reserva = %+v %v", res, err)
	}
	res, err = h.reserve(t, usage.FeatureQuiz, "r2") // 2 créditos: cabe no que vence primeiro
	if err != nil || res.Source != credits.GrantSource(early.ID) {
		t.Fatalf("reserva = %+v %v", res, err)
	}
	if b := h.balance(t); b.Available != 95 || len(b.Grants) != 1 {
		t.Fatalf("saldo = %+v", b)
	}
}

// CR-05: pacote vencido não conta no saldo e não é gasto.
func TestExpiredGrantIgnored(t *testing.T) {
	h := newHarness(t, 0, 0, school.CreditsActive)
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
	h := newHarness(t, 0, 0, school.CreditsShadow)
	res, err := h.reserve(t, usage.FeaturePlanGenerate, "s1")
	if err != nil || !res.Overage || res.Source != credits.SourceOverage {
		t.Fatalf("reserva = %+v %v", res, err)
	}
	if b := h.balance(t); b.Blocked || b.Used != 0 {
		t.Fatalf("saldo = %+v", b)
	}
	entries, _ := h.svc.Entries(context.Background(), tenant, 10)
	if len(entries) != 1 || entries[0].Kind != credits.KindOverage || entries[0].Credits != 6 {
		t.Fatalf("extrato = %+v", entries)
	}
	// Devolução de overage não mexe em saldo nenhum.
	if err := h.svc.Refund(context.Background(), res, 6, ""); err != nil {
		t.Fatal(err)
	}
}

// Escola gravada antes da SPEC-018, ou nunca configurada, não ganha franquia
// do nada: zero, modo sombra.
func TestLegacySchoolGetsDefaults(t *testing.T) {
	h := newHarness(t, 2, 0, "")
	b := h.balance(t)
	if b.Mode != school.CreditsShadow || b.Allowance != 0 || b.Blocked {
		t.Fatalf("saldo = %+v", b)
	}
}

// CR-07: devolução volta à origem e é idempotente.
func TestRefundReturnsToSourceOnce(t *testing.T) {
	h := newHarness(t, 0, 0, school.CreditsActive)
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

// CR-06, CR-07: correção de 10 arquivos com 3 falhas = 14 créditos líquidos.
func TestScanGradeChargesPerBlock(t *testing.T) {
	h := newHarness(t, 1, 100, school.CreditsActive)
	ctx := context.Background()
	scan := func(key string, files int) appcredits.Reservation {
		t.Helper()
		res, err := h.svc.Reserve(ctx, appcredits.ReserveInput{
			TenantID: tenant, UserID: "usr_p1", Feature: usage.FeatureScanGrade, Units: files, Key: key,
		})
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	// 10 folhas = 3 blocos de 4 = 3 créditos (peso 1 por bloco).
	res := scan("scan1", 10)
	if res.Credits != 3 || res.BlockUses != 10 || res.BlockSize != 4 {
		t.Fatalf("reserva = %+v", res)
	}
	// 3 folhas falham: o contador volta a 7 e o terceiro bloco deixa de existir.
	back, err := h.svc.ReleaseBlockUses(ctx, res, 3)
	if err != nil || back != 1 {
		t.Fatalf("devolução = %d %v", back, err)
	}
	if err := h.svc.Refund(ctx, res, back, "falhas"); err != nil {
		t.Fatal(err)
	}
	if b := h.balance(t); b.Used != 2 {
		t.Fatalf("usado = %d", b.Used)
	}
	// A 8ª folha do mês cabe no segundo bloco, já pago: não cobra nem grava extrato.
	if free := scan("scan2", 1); free.Credits != 0 || free.BlockUses != 1 {
		t.Fatalf("folha no bloco aberto = %+v", free)
	}
	// A 9ª abre o terceiro bloco.
	if next := scan("scan3", 1); next.Credits != 1 {
		t.Fatalf("folha que abre bloco = %+v", next)
	}
	if b := h.balance(t); b.Used != 3 {
		t.Fatalf("usado no fim = %d", b.Used)
	}
	entries, _ := h.svc.Entries(ctx, tenant, 10)
	if len(entries) != 3 { // scan1, a devolução e scan3
		t.Fatalf("extrato = %+v", entries)
	}
}

// Ação por bloco recusada (sem saldo) não conta para o bloco.
func TestBlockUseNotCountedWhenRefused(t *testing.T) {
	h := newHarness(t, 1, 0, school.CreditsActive)
	ctx := context.Background()
	if _, err := h.svc.Reserve(ctx, appcredits.ReserveInput{TenantID: tenant, UserID: "usr_p1", Feature: usage.FeatureOpenGrade, Key: "a1"}); lessonplan.CodeOf(err) != lessonplan.CodeAIQuotaExhausted {
		t.Fatalf("sem saldo = %v", err)
	}
	h.grant(t, 10)
	res, err := h.svc.Reserve(ctx, appcredits.ReserveInput{TenantID: tenant, UserID: "usr_p1", Feature: usage.FeatureOpenGrade, Key: "a2"})
	if err != nil || res.Credits != 1 {
		t.Fatalf("primeira entrega depois do pacote abre o bloco = %+v %v", res, err)
	}
	for i := 0; i < 4; i++ { // as 4 seguintes cabem no bloco de 5
		r, err := h.svc.Reserve(ctx, appcredits.ReserveInput{TenantID: tenant, UserID: "usr_p1", Feature: usage.FeatureOpenGrade, Key: fmt.Sprintf("b%d", i)})
		if err != nil || r.Credits != 0 {
			t.Fatalf("entrega %d = %+v %v", i+2, r, err)
		}
	}
	if r, _ := h.svc.Reserve(ctx, appcredits.ReserveInput{TenantID: tenant, UserID: "usr_p1", Feature: usage.FeatureOpenGrade, Key: "c"}); r.Credits != 1 {
		t.Fatalf("sexta entrega abre outro bloco = %+v", r)
	}
}

// CR-06: 50 ações simultâneas não passam da franquia.
func TestConcurrentReserveNeverOverruns(t *testing.T) {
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
			} else if lessonplan.CodeOf(err) != lessonplan.CodeAICreditsInsufficient {
				t.Errorf("erro inesperado: %v", err)
			}
		}(i)
	}
	wg.Wait()
	b := h.balance(t)
	if okCount != 16 || b.Used != 96 { // 16×6 = 96; a 17ª não cabe nos 4 que sobram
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
	h := newHarness(t, 3, 3000, school.CreditsShadow) // usr_p1, usr_p2, usr_p3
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
	// Outubro: p1 usa 6, quem saiu usa 1.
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
		"usr_p1":   {7, 6, true, "plano_gerar=6,chat=1"},
		"usr_p2":   {4, 0, true, "prova=4"},
		"usr_p3":   {0, 0, true, ""}, // nunca usou: aparece mesmo assim
		"usr_saiu": {0, 1, false, ""},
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
	if len(got.Staff) != 1 || got.Staff[0].UserID != "usr_coord" || got.Staff[0].Credits != 1 || got.Staff[0].Role != lessonplan.RoleCoordinator {
		t.Fatalf("coordenação = %+v", got.Staff)
	}
	for _, tu := range got.ByTeacher {
		if tu.UserID == "usr_coord" {
			t.Fatal("coordenação misturada com professores")
		}
	}
}

// capsHarness liga o teto por professor (CR-18) no serviço do harness.
func (h *harness) withCaps() *appcredits.Service {
	h.svc = appcredits.New(h.repo, h.repo, h.repo, h.clock, &sys.SeqIDGen{}, nil).WithUsers(h.repo).WithTeacherCaps(h.repo)
	return h.svc
}

func (h *harness) reserveAs(svc *appcredits.Service, user string, f usage.Feature, key string) (appcredits.Reservation, error) {
	return svc.Reserve(context.Background(), appcredits.ReserveInput{TenantID: tenant, UserID: user, Feature: f, Key: key})
}

// CR-18: escola da regra antiga (cota automática) é migrada na primeira
// leitura: cada professor que dividia a franquia recebe a cota de hoje como
// liberação mensal, que bloqueia no modo ativo a ação que não cabe inteira.
func TestMigrationKeepsTodaysQuota(t *testing.T) {
	h := newHarness(t, 3, 100, school.CreditsActive) // 100 ÷ 3 = 33
	svc := h.withCaps()
	ctx := context.Background()
	u, err := svc.Usage(ctx, tenant)
	if err != nil {
		t.Fatal(err)
	}
	if u.Pool != 100 || u.Allocated != 99 || u.ActiveTeachers != 3 {
		t.Fatalf("saldo %d, liberado %d, professores %d", u.Pool, u.Allocated, u.ActiveTeachers)
	}
	for _, tu := range u.ByTeacher {
		if tu.Cap != 33 || tu.CapSource != credits.CapSourceReleased || tu.Extra != 0 {
			t.Errorf("%s: liberado %d %s extra %d", tu.UserID, tu.Cap, tu.CapSource, tu.Extra)
		}
	}
	for i, wantErr := range []bool{false, false, false, false, false, true} { // 6…30; a 6ª não cabe nos 3 que sobram
		_, err := h.reserveAs(svc, "usr_p1", usage.FeaturePlanGenerate, fmt.Sprintf("p1-%d", i))
		if wantErr != (err != nil) || (wantErr && lessonplan.CodeOf(err) != lessonplan.CodeAICreditsInsufficient) {
			t.Fatalf("reserva %d = %v", i, err)
		}
	}
	for _, k := range []string{"p1-c1", "p1-c2", "p1-c3"} { // 31, 32, 33 de 33
		if _, err := h.reserveAs(svc, "usr_p1", usage.FeaturePlanClarify, k); err != nil {
			t.Fatalf("esclarecimento que cabe = %v", err)
		}
	}
	if _, err := h.reserveAs(svc, "usr_p1", usage.FeaturePlanClarify, "p1-full"); lessonplan.CodeOf(err) != lessonplan.CodeAITeacherLimit {
		t.Fatalf("teto atingido = %v", err)
	}
	// A migração não se repete: mudar a franquia não redivide nada.
	sch, _ := h.repo.FindSchool(ctx, tenant)
	sch.CreditsMonthly = 300
	if err := h.repo.UpdateSchool(ctx, sch); err != nil {
		t.Fatal(err)
	}
	if u, _ := svc.Usage(ctx, tenant); u.Allocated != 99 || u.Pool != 300 {
		t.Fatalf("depois de subir a franquia: liberado %d, saldo %d", u.Allocated, u.Pool)
	}
	// Escola sem franquia: liberação zero bloqueia no modo ativo.
	z := newHarness(t, 2, 0, school.CreditsActive)
	if _, err := z.reserveAs(z.withCaps(), "usr_p1", usage.FeatureChat, "z"); lessonplan.CodeOf(err) != lessonplan.CodeAITeacherLimit {
		t.Fatalf("liberação zero = %v", err)
	}
}

// CR-18: a migração respeita a regra antiga: o limite menor vira a liberação
// e quem estava aguardando continua sem liberação.
func TestMigrationKeepsLimitsAndPending(t *testing.T) {
	h := newHarness(t, 2, 100, school.CreditsActive)
	svc := h.withCaps()
	ctx := context.Background()
	_ = h.repo.InitTeacherMembers(ctx, tenant, []string{"usr_p1", "usr_p2"})
	_ = h.repo.SetTeacherCap(ctx, tenant, "usr_p2", &credits.CapOverride{Value: 20}, "x", t0)
	h.addUser(t, "usr_novo", lessonplan.RoleProfessor, identity.StatusActive)
	u, err := svc.Usage(ctx, tenant)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][2]any{"usr_p1": {50, credits.CapSourceReleased}, "usr_p2": {20, credits.CapSourceReleased}, "usr_novo": {0, credits.CapSourcePending}}
	for _, tu := range u.ByTeacher {
		if w := want[tu.UserID]; tu.Cap != w[0] || tu.CapSource != w[1] {
			t.Errorf("%s: %d %s, quer %v", tu.UserID, tu.Cap, tu.CapSource, w)
		}
	}
	if u.Allocated != 70 {
		t.Fatalf("liberado = %d, quer 70", u.Allocated)
	}
}

// CR-18: no modo sombra (piloto) a liberação só registra: ninguém é bloqueado.
func TestShadowAllocationOnlyRecords(t *testing.T) {
	h := newHarness(t, 2, 20, school.CreditsShadow) // 10 cada
	svc := h.withCaps()
	ctx := context.Background()
	if err := svc.SetAllocations(ctx, tenant, "usr_coord", map[string]int{"usr_p2": 5}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ { // 18 > 5, nada bloqueia
		if _, err := h.reserveAs(svc, "usr_p2", usage.FeaturePlanGenerate, fmt.Sprintf("p2-%d", i)); err != nil {
			t.Fatalf("sombra, reserva %d = %v", i, err)
		}
	}
	st, _ := svc.TeacherStatus(ctx, tenant, "usr_p2")
	if st.Cap != nil || st.Base != 5 || st.Source != credits.CapSourceReleased || st.Blocked || st.Used != 18 {
		t.Fatalf("situação p2 = %+v", st)
	}
}

// CR-18: devolução desconta do uso do professor, que volta a ter teto livre.
func TestTeacherCapRefundFreesRoom(t *testing.T) {
	h := newHarness(t, 1, 6, school.CreditsActive) // cota 6: o plano ocupa tudo
	svc := h.withCaps()
	ctx := context.Background()
	res, err := h.reserveAs(svc, "usr_p1", usage.FeaturePlanGenerate, "a")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.reserveAs(svc, "usr_p1", usage.FeatureChat, "b"); lessonplan.CodeOf(err) != lessonplan.CodeAITeacherLimit {
		t.Fatalf("na cota = %v", err)
	}
	if err := svc.Refund(ctx, res, res.Credits, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := h.reserveAs(svc, "usr_p1", usage.FeatureChat, "c"); err != nil {
		t.Fatalf("depois da devolução = %v", err)
	}
}

// CR-18: escola sem saldo no modo ativo desfaz o débito do professor. A
// coordenação não tem cota e pode esgotar a franquia.
func TestSchoolExhaustedUndoesTeacherUsage(t *testing.T) {
	h := newHarness(t, 2, 12, school.CreditsActive) // cota 6; 2 planos da coordenação esgotam
	h.addUser(t, "usr_coord", lessonplan.RoleCoordinator, identity.StatusActive)
	svc := h.withCaps()
	ctx := context.Background()
	for _, k := range []string{"c1", "c2"} {
		if _, err := h.reserveAs(svc, "usr_coord", usage.FeaturePlanGenerate, k); err != nil {
			t.Fatalf("coordenação = %v", err)
		}
	}
	if _, err := h.reserveAs(svc, "usr_p1", usage.FeaturePlanGenerate, "p1"); lessonplan.CodeOf(err) != lessonplan.CodeAIQuotaExhausted {
		t.Fatalf("escola sem saldo = %v", err)
	}
	if st, _ := svc.TeacherStatus(ctx, tenant, "usr_p1"); st.Used != 0 {
		t.Fatalf("uso do professor = %d, quer 0 (o bloqueio da escola não conta)", st.Used)
	}
}

// CR-18: professor criado depois entra sem liberação e fica bloqueado até a
// coordenação liberar; liberar não mexe no que os outros têm.
func TestNewTeacherWaitsForRelease(t *testing.T) {
	h := newHarness(t, 2, 100, school.CreditsActive) // 50 cada
	svc := h.withCaps()
	ctx := context.Background()
	if _, err := svc.Usage(ctx, tenant); err != nil { // primeira leitura migra
		t.Fatal(err)
	}
	h.addUser(t, "usr_novo", lessonplan.RoleProfessor, identity.StatusActive)
	if _, err := h.reserveAs(svc, "usr_novo", usage.FeatureChat, "n1"); lessonplan.CodeOf(err) != lessonplan.CodeAITeacherLimit {
		t.Fatalf("professor novo sem liberação = %v", err)
	}
	// A franquia inteira já está liberada: não cabe mais nada.
	if err := svc.SetAllocations(ctx, tenant, "x", map[string]int{"usr_novo": 1}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("liberar acima do saldo = %v", err)
	}
	// Um pacote entra no mesmo saldo a liberar.
	h.grant(t, 20)
	if err := svc.SetAllocations(ctx, tenant, "x", map[string]int{"usr_novo": 20}); err != nil {
		t.Fatal(err)
	}
	u, _ := svc.Usage(ctx, tenant)
	if u.Pool != 120 || u.Allocated != 120 || u.ActiveTeachers != 3 {
		t.Fatalf("saldo %d, liberado %d, professores %d", u.Pool, u.Allocated, u.ActiveTeachers)
	}
	for _, tu := range u.ByTeacher {
		want := map[string]int{"usr_p1": 50, "usr_p2": 50, "usr_novo": 20}[tu.UserID]
		if tu.Cap != want || tu.CapSource != credits.CapSourceReleased {
			t.Errorf("%s: %d %s, quer %d", tu.UserID, tu.Cap, tu.CapSource, want)
		}
	}
	if _, err := h.reserveAs(svc, "usr_novo", usage.FeatureChat, "n2"); err != nil {
		t.Fatalf("novo liberado = %v", err)
	}
	// Zero é uma liberação: o professor continua liberado, sem crédito.
	if err := svc.SetAllocations(ctx, tenant, "x", map[string]int{"usr_novo": 0}); err != nil {
		t.Fatal(err)
	}
	if st, _ := svc.TeacherStatus(ctx, tenant, "usr_novo"); st.Base != 0 || st.Source != credits.CapSourceReleased || !st.Blocked {
		t.Fatalf("liberação zero = %+v", st)
	}
}

// CR-18: liberação em lote é tudo ou nada; a soma não passa do saldo, mas
// reduzir é sempre aceito, mesmo com a soma acima do saldo (franquia caiu).
func TestAllocationRules(t *testing.T) {
	h := newHarness(t, 3, 90, school.CreditsActive) // 30 cada
	h.addUser(t, "usr_coord", lessonplan.RoleCoordinator, identity.StatusActive)
	h.addUser(t, "usr_off", lessonplan.RoleProfessor, identity.StatusDisabled)
	svc := h.withCaps()
	ctx := context.Background()
	for _, c := range []struct {
		name  string
		alloc map[string]int
		want  lessonplan.Code
	}{
		{"vazio", map[string]int{}, lessonplan.CodeValidation},
		{"coordenação", map[string]int{"usr_coord": 5}, lessonplan.CodeValidation},
		{"de outra escola", map[string]int{"usr_de_outra": 5}, lessonplan.CodeNotFound},
		{"negativo", map[string]int{"usr_p1": -1}, lessonplan.CodeValidation},
		{"acima do máximo", map[string]int{"usr_p1": credits.MaxTeacherCap + 1}, lessonplan.CodeValidation},
		{"desativado", map[string]int{"usr_off": 1}, lessonplan.CodeValidation},
		{"lote acima do saldo", map[string]int{"usr_p1": 40, "usr_p2": 30}, lessonplan.CodeValidation},
		{"lote com um inválido", map[string]int{"usr_p1": 10, "usr_coord": 5}, lessonplan.CodeValidation},
	} {
		if err := svc.SetAllocations(ctx, tenant, "x", c.alloc); lessonplan.CodeOf(err) != c.want {
			t.Errorf("%s = %v, quer %s", c.name, err, c.want)
		}
	}
	if u, _ := svc.Usage(ctx, tenant); u.Allocated != 90 {
		t.Fatalf("lote recusado gravou algo: liberado %d", u.Allocated)
	}
	// Lote que tira de um e dá a outros, dentro do saldo.
	if err := svc.SetAllocations(ctx, tenant, "x", map[string]int{"usr_p1": 10, "usr_p2": 40, "usr_p3": 40}); err != nil {
		t.Fatal(err)
	}
	// A franquia caiu para 60: a soma (90) passa do saldo; subir é recusado, reduzir passa.
	sch, _ := h.repo.FindSchool(ctx, tenant)
	sch.CreditsMonthly = 60
	_ = h.repo.UpdateSchool(ctx, sch)
	if err := svc.SetAllocations(ctx, tenant, "x", map[string]int{"usr_p1": 11}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("subir com a soma acima do saldo = %v", err)
	}
	if err := svc.SetAllocations(ctx, tenant, "x", map[string]int{"usr_p2": 20}); err != nil {
		t.Fatalf("reduzir com a soma acima do saldo = %v", err)
	}
	if _, err := h.reserveAs(svc, "usr_coord", usage.FeatureChat, "c"); err != nil {
		t.Fatalf("coordenação não tem teto = %v", err)
	}
}

// CR-18: os pacotes entram no saldo a liberar. Quem recebeu além da franquia
// gasta da franquia enquanto houver e depois dos pacotes.
func TestAllocationBeyondFranchiseUsesPackages(t *testing.T) {
	h := newHarness(t, 2, 12, school.CreditsActive) // 6 cada
	svc := h.withCaps()
	ctx := context.Background()
	g := h.grant(t, 50)
	if err := svc.SetAllocations(ctx, tenant, "x", map[string]int{"usr_p1": 57}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("acima de franquia + pacotes = %v", err)
	}
	if err := svc.SetAllocations(ctx, tenant, "x", map[string]int{"usr_p1": 56}); err != nil {
		t.Fatal(err)
	}
	if res, err := h.reserveAs(svc, "usr_p1", usage.FeaturePlanGenerate, "a"); err != nil || res.Source != credits.SourceAllowance {
		t.Fatalf("primeiro uso = %+v %v", res, err)
	}
	if res, err := h.reserveAs(svc, "usr_p1", usage.FeaturePlanGenerate, "b"); err != nil || res.Source != credits.SourceAllowance {
		t.Fatalf("segundo uso, franquia ainda tem 6 = %+v %v", res, err)
	}
	if res, err := h.reserveAs(svc, "usr_p1", usage.FeaturePlanGenerate, "c"); err != nil || res.Source != credits.GrantSource(g.ID) {
		t.Fatalf("franquia esgotada, sai do pacote = %+v %v", res, err)
	}
}

// CR-18: o crédito extra da regra antiga não se cria mais, mas o que foi dado
// vale até o fim do mês, gasto só dos pacotes.
func TestLegacyExtraValidUntilMonthEnd(t *testing.T) {
	h := newHarness(t, 2, 12, school.CreditsActive) // 6 cada: um plano ocupa tudo
	svc := h.withCaps()
	ctx := context.Background()
	g := h.grant(t, 50)
	_ = h.repo.SetTeacherExtra(ctx, tenant, "usr_p1", &credits.Extra{Period: "2026-11", Credits: 6}, "x", t0)
	if res, err := h.reserveAs(svc, "usr_p1", usage.FeaturePlanGenerate, "a"); err != nil || res.Source != credits.SourceAllowance {
		t.Fatalf("dentro da liberação = %+v %v", res, err)
	}
	// Ainda há franquia (a do p2), mas o extra sai do pacote.
	if res, err := h.reserveAs(svc, "usr_p1", usage.FeaturePlanGenerate, "b"); err != nil || res.Source != credits.GrantSource(g.ID) {
		t.Fatalf("extra = %+v %v", res, err)
	}
	if st, _ := svc.TeacherStatus(ctx, tenant, "usr_p1"); st.Base != 6 || st.Extra != 6 || *st.Cap != 12 {
		t.Fatalf("situação = %+v", st)
	}
	h.clock.T = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	if st, _ := svc.TeacherStatus(ctx, tenant, "usr_p1"); st.Extra != 0 || *st.Cap != 6 {
		t.Fatalf("dezembro = %+v", st)
	}
}

// CR-18: duas liberações simultâneas não passam juntas do saldo.
func TestAllocationConcurrent(t *testing.T) {
	h := newHarness(t, 2, 100, school.CreditsActive)
	svc := h.withCaps()
	ctx := context.Background()
	if err := svc.SetAllocations(ctx, tenant, "x", map[string]int{"usr_p1": 0, "usr_p2": 0}); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for _, id := range []string{"usr_p1", "usr_p2", "usr_p1", "usr_p2"} {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			_ = svc.SetAllocations(ctx, tenant, "x", map[string]int{id: 80})
		}(id)
	}
	wg.Wait()
	if u, _ := svc.Usage(ctx, tenant); u.Allocated > 100 {
		t.Fatalf("liberado %d passou do saldo de 100", u.Allocated)
	}
}

// CR-18: 30 reservas simultâneas do mesmo professor passam do teto em no máximo uma ação.
func TestTeacherCapConcurrent(t *testing.T) {
	h := newHarness(t, 1, 10000, school.CreditsActive)
	svc := h.withCaps()
	ctx := context.Background()
	if err := svc.SetAllocations(ctx, tenant, "c", map[string]int{"usr_p1": 40}); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 30; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, _ = svc.Reserve(ctx, appcredits.ReserveInput{TenantID: tenant, UserID: "usr_p1", Feature: usage.FeaturePlanGenerate, Key: fmt.Sprintf("k%d", i)})
		}(i)
	}
	wg.Wait()
	st, _ := svc.TeacherStatus(ctx, tenant, "usr_p1")
	if st.Used != 36 || h.balance(t).Used != 36 { // 6 × 6 = 36, a 7ª já não cabe no teto de 40
		t.Fatalf("uso do professor = %d, franquia = %d", st.Used, h.balance(t).Used)
	}
}

// A coordenação vê o nome de exibição que o professor escolheu nas
// configurações; o backoffice do Didax continua vendo o nome do cadastro.
func TestUsageShowsDisplayNameToSchoolOnly(t *testing.T) {
	h := newHarness(t, 2, 100, school.CreditsActive)
	svc := h.withCaps().WithDisplayNames(h.repo)
	ctx := context.Background()
	if err := h.repo.UpsertSettings(ctx, domainsettings.New("usr_p1", tenant, "John", t0)); err != nil {
		t.Fatal(err)
	}
	if err := h.repo.UpsertSettings(ctx, domainsettings.New("usr_p2", tenant, "  ", t0)); err != nil {
		t.Fatal(err)
	}
	names := func(u appcredits.MonthUsage) map[string]string {
		out := map[string]string{}
		for _, tu := range u.ByTeacher {
			out[tu.UserID] = tu.Name
		}
		return out
	}
	school, err := svc.Usage(ctx, tenant)
	if err != nil {
		t.Fatal(err)
	}
	if got := names(school); got["usr_p1"] != "John" || got["usr_p2"] != "usr_p2" {
		t.Fatalf("escola vê %v", got)
	}
	ops, err := svc.UsageRegisteredNames(ctx, tenant)
	if err != nil {
		t.Fatal(err)
	}
	if got := names(ops); got["usr_p1"] != "usr_p1" {
		t.Fatalf("backoffice vê %v", got)
	}
}

// CR-19: a coordenação passa o que um professor não vai usar para outro, só no
// mês. Sai do que quem envia ainda não gastou; a liberação mensal não muda.
func TestTeacherTransfer(t *testing.T) {
	h := newHarness(t, 2, 24, school.CreditsActive) // cota 12
	h.addUser(t, "usr_coord", lessonplan.RoleCoordinator, identity.StatusActive)
	h.addUser(t, "usr_off", lessonplan.RoleProfessor, identity.StatusDisabled)
	svc := h.withCaps()
	ctx := context.Background()
	if _, err := h.reserveAs(svc, "usr_p1", usage.FeaturePlanGenerate, "a"); err != nil { // p1 usou 6
		t.Fatal(err)
	}
	for _, c := range []struct {
		name, from, to string
		amount         int
		want           lessonplan.Code
	}{
		{"acima da sobra", "usr_p1", "usr_p2", 7, lessonplan.CodeValidation},
		{"mesmo professor", "usr_p1", "usr_p1", 1, lessonplan.CodeValidation},
		{"zero", "usr_p1", "usr_p2", 0, lessonplan.CodeValidation},
		{"coordenação", "usr_coord", "usr_p2", 1, lessonplan.CodeValidation},
		{"desativado recebe", "usr_p1", "usr_off", 1, lessonplan.CodeValidation},
		{"de outra escola", "usr_p1", "usr_de_outra", 1, lessonplan.CodeNotFound},
	} {
		if err := svc.TransferTeacherCredits(ctx, tenant, "usr_coord", c.from, c.to, c.amount); lessonplan.CodeOf(err) != c.want {
			t.Errorf("%s = %v, quer %s", c.name, err, c.want)
		}
	}
	if err := svc.TransferTeacherCredits(ctx, tenant, "usr_coord", "usr_p1", "usr_p2", 6); err != nil {
		t.Fatal(err)
	}
	if st, _ := svc.TeacherStatus(ctx, tenant, "usr_p1"); st.Base != 12 || st.Moved != -6 || *st.Cap != 6 || !st.Blocked {
		t.Fatalf("quem enviou = %+v", st)
	}
	if _, err := h.reserveAs(svc, "usr_p1", usage.FeatureChat, "b"); lessonplan.CodeOf(err) != lessonplan.CodeAITeacherLimit {
		t.Fatalf("quem enviou tudo ainda gasta = %v", err)
	}
	if err := svc.TransferTeacherCredits(ctx, tenant, "usr_coord", "usr_p1", "usr_p2", 1); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("segunda transferência sem sobra = %v", err)
	}
	// Quem recebe gasta da franquia (não dos pacotes) até 12 + 6.
	for i, key := range []string{"c", "d", "e"} {
		res, err := h.reserveAs(svc, "usr_p2", usage.FeaturePlanGenerate, key)
		if err != nil || res.Source != credits.SourceAllowance {
			t.Fatalf("uso %d de quem recebeu = %+v %v", i+1, res, err)
		}
	}
	if _, err := h.reserveAs(svc, "usr_p2", usage.FeatureChat, "f"); lessonplan.CodeOf(err) != lessonplan.CodeAITeacherLimit {
		t.Fatalf("quem recebeu passou de 18 = %v", err)
	}
	if b := h.balance(t); b.Used != 24 {
		t.Fatalf("franquia usada = %d, quer 24", b.Used)
	}
	u, _ := svc.Usage(ctx, tenant)
	for _, tu := range u.ByTeacher {
		if tu.UserID == "usr_p2" && (tu.Cap != 12 || tu.Moved != 6 || !tu.CapReached) {
			t.Fatalf("p2 no uso = %+v", tu)
		}
	}
	// Histórico: só a transferência que passou, com os nomes.
	hist, err := svc.TransferHistory(ctx, tenant)
	if err != nil || len(hist) != 1 {
		t.Fatalf("histórico = %+v %v", hist, err)
	}
	if r := hist[0]; r.From != "usr_p1" || r.To != "usr_p2" || r.Credits != 6 || r.FromName != "usr_p1" || r.ByName != "usr_coord" || r.Period != "2026-11" {
		t.Fatalf("registro = %+v", r)
	}
	// Mês seguinte: a transferência não vale mais e o limite permanente não mudou.
	h.clock.T = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	for _, id := range []string{"usr_p1", "usr_p2"} {
		if st, _ := svc.TeacherStatus(ctx, tenant, id); st.Moved != 0 || *st.Cap != 12 || st.Source != credits.CapSourceReleased {
			t.Fatalf("%s em dezembro = %+v", id, st)
		}
	}
}

// CR-19: transferências simultâneas do mesmo professor não passam da sobra.
func TestTeacherTransferConcurrent(t *testing.T) {
	h := newHarness(t, 2, 32, school.CreditsActive) // cota 16, nada usado
	svc := h.withCaps()
	ctx := context.Background()
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = svc.TransferTeacherCredits(ctx, tenant, "c", "usr_p1", "usr_p2", 5)
		}()
	}
	wg.Wait()
	st, _ := svc.TeacherStatus(ctx, tenant, "usr_p1")
	if st.Moved < -16 || st.Moved > 0 {
		t.Fatalf("saldo de quem enviou = %d, não pode passar de −16", st.Moved)
	}
	st2, _ := svc.TeacherStatus(ctx, tenant, "usr_p2")
	if st.Moved+st2.Moved != 0 {
		t.Fatalf("transferência sem par: %d e %d", st.Moved, st2.Moved)
	}
}

// Professor desativado perde a liberação de IA: o crédito dele volta a ficar
// livre e a coordenação dá a outro professor. Reativado, volta a aguardar.
func TestDisabledTeacherAllocationGoesBackToSchool(t *testing.T) {
	h := newHarness(t, 3, 90, school.CreditsActive) // 30 cada
	svc := h.withCaps()
	ctx := context.Background()
	if u, err := svc.Usage(ctx, tenant); err != nil || u.Allocated != 90 {
		t.Fatalf("liberado = %d %v", u.Allocated, err)
	}
	// Saldo todo liberado: dar mais a usr_p1 é recusado.
	if err := svc.SetAllocations(ctx, tenant, "coord", map[string]int{"usr_p1": 60}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("sem saldo = %v", err)
	}
	// Professor ativo: ReleaseTeacher não mexe.
	if freed, err := svc.ReleaseTeacher(ctx, tenant, "usr_p2", "op"); err != nil || freed != 0 {
		t.Fatalf("ativo liberado = %d %v", freed, err)
	}

	setStatus := func(id string, st identity.Status) {
		t.Helper()
		u, _ := h.repo.FindUserByID(ctx, id)
		u.Status = st
		if err := h.repo.UpdateUser(ctx, u); err != nil {
			t.Fatal(err)
		}
	}
	setStatus("usr_p2", identity.StatusDisabled)
	freed, err := svc.ReleaseTeacher(ctx, tenant, "usr_p2", "op")
	if err != nil || freed != 30 {
		t.Fatalf("zerou = %d %v, quer 30", freed, err)
	}
	if caps, _ := h.repo.TeacherCaps(ctx, tenant); func() bool { _, ok := caps.Allocations["usr_p2"]; return ok }() {
		t.Fatal("liberação do desativado continua gravada")
	}
	// Os 30 dele vão para outro professor.
	if err := svc.SetAllocations(ctx, tenant, "coord", map[string]int{"usr_p1": 60}); err != nil {
		t.Fatalf("dar o crédito do desativado a outro = %v", err)
	}
	if st, _ := svc.TeacherStatus(ctx, tenant, "usr_p1"); st.Cap == nil || *st.Cap != 60 {
		t.Fatalf("usr_p1 = %+v", st)
	}
	// Segunda chamada não tem o que zerar.
	if freed, err := svc.ReleaseTeacher(ctx, tenant, "usr_p2", "op"); err != nil || freed != 0 {
		t.Fatalf("de novo = %d %v", freed, err)
	}
	// Reativado, aguarda liberação: não volta com os 30 antigos.
	setStatus("usr_p2", identity.StatusActive)
	if st, _ := svc.TeacherStatus(ctx, tenant, "usr_p2"); st.Source != credits.CapSourcePending || st.Cap == nil || *st.Cap != 0 {
		t.Fatalf("reativado = %+v", st)
	}
	if _, err := h.reserveAs(svc, "usr_p2", usage.FeatureChat, "r"); err == nil {
		t.Fatal("reativado usou IA sem liberação")
	}
}

// Quem foi desativado antes desta regra (ou por outro caminho) perde a
// liberação na primeira leitura dos créditos da escola.
func TestStaleAllocationClearedOnRead(t *testing.T) {
	h := newHarness(t, 2, 100, school.CreditsActive) // 50 cada
	svc := h.withCaps()
	ctx := context.Background()
	if _, err := svc.Usage(ctx, tenant); err != nil {
		t.Fatal(err)
	}
	u, _ := h.repo.FindUserByID(ctx, "usr_p2")
	u.Status = identity.StatusDisabled
	_ = h.repo.UpdateUser(ctx, u)

	usage, err := svc.Usage(ctx, tenant)
	if err != nil || usage.Allocated != 50 {
		t.Fatalf("liberado = %d %v", usage.Allocated, err)
	}
	for _, tu := range usage.ByTeacher {
		if tu.UserID == "usr_p2" && tu.Cap != 0 {
			t.Fatalf("desativado ainda mostra %d por mês", tu.Cap)
		}
	}
	caps, _ := h.repo.TeacherCaps(ctx, tenant)
	if _, ok := caps.Allocations["usr_p2"]; ok || caps.UpdatedBy != appcredits.StaleAllocationsBy {
		t.Fatalf("gravado = %+v", caps)
	}
	if err := svc.SetAllocations(ctx, tenant, "coord", map[string]int{"usr_p1": 100}); err != nil {
		t.Fatalf("dar os 50 livres a usr_p1 = %v", err)
	}
}

// Caso de prod: professor com 70 liberados gastou 8 e foi desativado. Neste
// mês só os 62 que sobraram voltam para liberar (os 8 já saíram da
// franquia); no mês seguinte, os 70.
func TestDisabledTeacherSpentStaysOutUntilNextMonth(t *testing.T) {
	h := newHarness(t, 2, 100, school.CreditsActive)
	svc := h.withCaps()
	ctx := context.Background()
	if err := svc.SetAllocations(ctx, tenant, "coord", map[string]int{"usr_p1": 30, "usr_p2": 70}); err != nil {
		t.Fatal(err)
	}
	for i, f := range []usage.Feature{usage.FeaturePlanGenerate, usage.FeatureChat, usage.FeatureChat} { // 6 + 1 + 1
		if _, err := h.reserveAs(svc, "usr_p2", f, fmt.Sprintf("k%d", i)); err != nil {
			t.Fatal(err)
		}
	}
	u, _ := h.repo.FindUserByID(ctx, "usr_p2")
	u.Status = identity.StatusDisabled
	_ = h.repo.UpdateUser(ctx, u)

	got, err := svc.Usage(ctx, tenant)
	if err != nil || got.Allocated != 30 || got.InactiveSpent != 8 || got.Pool != 100 {
		t.Fatalf("uso = liberado %d, gasto de inativos %d, saldo %d, %v", got.Allocated, got.InactiveSpent, got.Pool, err)
	}
	// Livre neste mês: 100 − 30 − 8 = 62.
	if err := svc.SetAllocations(ctx, tenant, "coord", map[string]int{"usr_p1": 93}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("dar 63 a mais = %v, quer recusa", err)
	}
	if err := svc.SetAllocations(ctx, tenant, "coord", map[string]int{"usr_p1": 92}); err != nil {
		t.Fatalf("dar os 62 a outro professor = %v", err)
	}
	// Mês novo: o gasto zera e os 8 voltam.
	h.clock.T = time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)
	if got, _ := svc.Usage(ctx, tenant); got.InactiveSpent != 0 {
		t.Fatalf("mês novo = %d", got.InactiveSpent)
	}
	if err := svc.SetAllocations(ctx, tenant, "coord", map[string]int{"usr_p1": 100}); err != nil {
		t.Fatalf("mês novo, os 70 inteiros = %v", err)
	}
}
