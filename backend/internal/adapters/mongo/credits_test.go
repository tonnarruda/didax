package mongo_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	appcredits "github.com/tonnarruda/didax/backend/internal/app/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	domainsettings "github.com/tonnarruda/didax/backend/internal/domain/settings"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
	"go.mongodb.org/mongo-driver/bson"

	mongoadapter "github.com/tonnarruda/didax/backend/internal/adapters/mongo"
)

// SPEC-018 CR-03: a configuração de créditos sobrevive ao Mongo; documento
// antigo sem credits_mode recebe os padrões.
func TestSchoolCreditsConfigMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	sc, _ := school.New("sch_cfg", "Escola", t0)
	sc.CreditsMonthly, sc.CreditsMode = 2500, school.CreditsActive
	if err := repo.InsertSchool(ctx, sc); err != nil {
		t.Fatal(err)
	}
	got, err := repo.FindSchool(ctx, "sch_cfg")
	if err != nil || got.CreditsMonthly != 2500 || got.CreditsMode != school.CreditsActive {
		t.Fatalf("escola = %+v %v", got, err)
	}
	legacy := &school.School{ID: "sch_old", Name: "Antiga", Status: school.StatusActive, CreatedAt: t0, UpdatedAt: t0}
	if err := repo.InsertSchool(ctx, legacy); err != nil {
		t.Fatal(err)
	}
	old, _ := repo.FindSchool(ctx, "sch_old")
	if monthly, mode := old.Credits(); monthly != 0 || mode != school.CreditsShadow {
		t.Fatalf("padrões = %d %s", monthly, mode)
	}
}

// SPEC-018 CR-04: período idempotente; a franquia acompanha a escola no mês
// corrente sem perder o que já foi gasto.
func TestCreditPeriodMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	p, err := repo.SyncCreditPeriod(ctx, tenant, "2026-11", 200, t0)
	if err != nil || p.Allowance != 200 || p.Used != 0 {
		t.Fatalf("criação = %+v %v", p, err)
	}
	if ok, err := repo.DebitAllowance(ctx, tenant, "2026-11", 8); !ok || err != nil {
		t.Fatalf("débito = %v %v", ok, err)
	}
	// Backoffice mudou a franquia no meio do mês: vale já, used preservado.
	p, err = repo.SyncCreditPeriod(ctx, tenant, "2026-11", 10, t0.Add(time.Hour))
	if err != nil || p.Allowance != 10 || p.Used != 8 || !p.CreatedAt.Equal(t0) {
		t.Fatalf("sincronia = %+v %v", p, err)
	}
	// Sobram 2: débito de 3 não cabe inteiro e é recusado; de 2 cabe exato.
	if ok, err := repo.DebitAllowance(ctx, tenant, "2026-11", 3); ok || err != nil {
		t.Fatalf("débito maior que a sobra = %v %v", ok, err)
	}
	if ok, err := repo.DebitAllowance(ctx, tenant, "2026-11", 2); !ok || err != nil {
		t.Fatalf("débito exato = %v %v", ok, err)
	}
	if err := repo.CreditAllowance(ctx, tenant, "2026-11", 10); err != nil {
		t.Fatal(err)
	}
	// Franquia zero: nenhum débito.
	if _, err := repo.SyncCreditPeriod(ctx, other, "2026-11", 0, t0); err != nil {
		t.Fatal(err)
	}
	if ok, _ := repo.DebitAllowance(ctx, other, "2026-11", 1); ok {
		t.Fatal("franquia zero aceitou débito")
	}
	if ok, err := repo.DebitAllowance(ctx, tenant, "2026-11", 8); !ok || err != nil {
		t.Fatalf("débito = %v %v", ok, err)
	}
	if err := repo.CreditAllowance(ctx, tenant, "2026-11", 8); err != nil {
		t.Fatal(err)
	}
	if err := repo.CreditAllowance(ctx, tenant, "2099-01", 8); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("período inexistente = %v", err)
	}
}

// SPEC-018 CR-05: pacote por vencimento, débito só com saldo e validade.
func TestCreditGrantsMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	late, _ := credits.NewGrant("grt_late", tenant, 100, credits.ReasonSold, "M", "opr_1", t0)
	early, _ := credits.NewGrant("grt_early", tenant, 3, credits.ReasonPilot, "", "", t0.Add(-time.Hour))
	for _, g := range []credits.Grant{late, early} {
		if err := repo.InsertCreditGrant(ctx, g); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.InsertCreditGrant(ctx, late); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("duplicado = %v", err)
	}
	list, err := repo.ListCreditGrants(ctx, tenant)
	if err != nil || len(list) != 2 || list[0].ID != "grt_early" || list[1].Note != "M" || list[1].Reason != credits.ReasonSold {
		t.Fatalf("lista = %+v %v", list, err)
	}
	if ok, _ := repo.DebitGrant(ctx, tenant, "grt_early", 4, t0); ok {
		t.Fatal("débito acima do saldo")
	}
	if ok, _ := repo.DebitGrant(ctx, tenant, "grt_late", 5, late.ExpiresAt); ok {
		t.Fatal("débito no instante do vencimento")
	}
	if ok, err := repo.DebitGrant(ctx, tenant, "grt_late", 5, t0); !ok || err != nil {
		t.Fatalf("débito = %v %v", ok, err)
	}
	// F0-04: com o ID certo e a escola errada, o pacote não é achado.
	if ok, _ := repo.DebitGrant(ctx, "sch_outra", "grt_late", 1, t0); ok {
		t.Fatal("débito em pacote de outra escola")
	}
	if err := repo.CreditGrant(ctx, "sch_outra", "grt_late", 1); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("crédito em pacote de outra escola: err=%v, quer not_found", err)
	}
	if err := repo.CreditGrant(ctx, tenant, "grt_late", 2); err != nil {
		t.Fatal(err)
	}
	list, _ = repo.ListCreditGrants(ctx, tenant)
	if list[1].Remaining != 97 {
		t.Fatalf("saldo = %d", list[1].Remaining)
	}
}

// SPEC-018 princípio 4: extrato com ID único e ordem decrescente.
func TestCreditLedgerMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	e1 := credits.Entry{ID: "k1", TenantID: tenant, UserID: "u1", Period: "2026-11", Kind: credits.KindDebit,
		Feature: usage.FeaturePlanGenerate, Credits: 8, Source: credits.SourceAllowance, WeightsVersion: credits.WeightsVersion, At: t0}
	e2 := e1
	e2.ID, e2.Kind, e2.At = "k1:refund", credits.KindRefund, t0.Add(time.Minute)
	for _, e := range []credits.Entry{e1, e2} {
		if err := repo.InsertCreditEntry(ctx, e); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.InsertCreditEntry(ctx, e1); !errors.Is(err, ports.ErrCreditEntryExists) {
		t.Fatalf("duplicado = %v", err)
	}
	// F0-04: a linha existe, mas pedida por outra escola não é achada.
	if _, err := repo.FindCreditEntry(ctx, "sch_outra", "k1"); err == nil {
		t.Fatal("linha do extrato de outra escola foi achada")
	}
	got, err := repo.FindCreditEntry(ctx, tenant, "k1")
	if err != nil || *got != e1 {
		t.Fatalf("busca = %+v %v", got, err)
	}
	if _, err := repo.FindCreditEntry(ctx, tenant, "nada"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("inexistente = %v", err)
	}
	list, _ := repo.ListCreditEntries(ctx, tenant, 1)
	if len(list) != 1 || list[0].ID != "k1:refund" {
		t.Fatalf("extrato = %+v", list)
	}
}

// SPEC-018 CR-04: só professor ativo (ou sem status, anterior à SPEC-015).
func TestActiveTeacherIDsMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	users := []*identity.User{
		{ID: "u_ativo", Username: "a", Role: lessonplan.RoleProfessor, Status: identity.StatusActive},
		{ID: "u_antigo", Username: "b", Role: lessonplan.RoleProfessor},
		{ID: "u_pend", Username: "c", Role: lessonplan.RoleProfessor, Status: identity.StatusPending},
		{ID: "u_off", Username: "d", Role: lessonplan.RoleProfessor, Status: identity.StatusDisabled},
		{ID: "u_coord", Username: "e", Role: lessonplan.RoleCoordinator, Status: identity.StatusActive},
	}
	for _, u := range users {
		u.Name, u.TenantID, u.CreatedAt = u.ID, tenant, t0
		if err := repo.InsertUser(ctx, u); err != nil {
			t.Fatal(err)
		}
	}
	ids, err := repo.ActiveTeacherIDs(ctx, tenant)
	if err != nil || fmt.Sprint(ids) != "[u_antigo u_ativo]" {
		t.Fatalf("professores = %v %v", ids, err)
	}
}

// SPEC-018 CR-06: 50 reservas simultâneas no Mongo real passam da franquia em
// no máximo uma ação.
func TestCreditsConcurrentReserveMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	sc, _ := school.New(tenant, "Escola", t0)
	sc.CreditsMonthly, sc.CreditsMode = 100, school.CreditsActive
	if err := repo.InsertSchool(ctx, sc); err != nil {
		t.Fatal(err)
	}
	u := &identity.User{ID: "u_p1", Username: "p1", Name: "P1", Role: lessonplan.RoleProfessor, TenantID: tenant, Status: identity.StatusActive, CreatedAt: t0}
	if err := repo.InsertUser(ctx, u); err != nil {
		t.Fatal(err)
	}
	svc := appcredits.New(repo, repo, repo, &sys.FixedClock{T: t0}, sys.NewIDGen(), nil)
	var wg sync.WaitGroup
	var mu sync.Mutex
	okCount := 0
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := svc.Reserve(ctx, appcredits.ReserveInput{TenantID: tenant, UserID: "u_p1", Feature: usage.FeaturePlanGenerate, Key: fmt.Sprintf("c%d", i)})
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
	b, err := svc.Balance(ctx, tenant)
	if err != nil {
		t.Fatal(err)
	}
	if okCount != 16 || b.Used != 96 || b.Available != 4 || b.Blocked { // 16 × 6; a 17ª não cabe nos 4 que sobram
		t.Fatalf("sucessos = %d, saldo = %+v", okCount, b)
	}
	entries, _ := svc.Entries(ctx, tenant, 100)
	if len(entries) != 16 {
		t.Fatalf("linhas no extrato = %d", len(entries))
	}
}

// SPEC-018 CR-10, CR-14, CR-15: ajuste de pacote, extrato entre escolas e aportes.
func TestCreditsBackofficeQueriesMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	g, _ := credits.NewGrant("grt_a", tenant, 10, credits.ReasonSold, "", "", t0)
	if err := repo.InsertCreditGrant(ctx, g); err != nil {
		t.Fatal(err)
	}
	// Vencido também pode ser ajustado; nunca fica negativo.
	if ok, _ := repo.AdjustCreditGrant(ctx, tenant, "grt_a", 11); ok {
		t.Fatal("ajuste acima do saldo")
	}
	if ok, err := repo.AdjustCreditGrant(ctx, tenant, "grt_a", 10); !ok || err != nil {
		t.Fatalf("ajuste = %v %v", ok, err)
	}
	for i, p := range []string{"2026-09", "2026-10", "2026-11"} {
		e := credits.Entry{ID: fmt.Sprintf("e%d", i), TenantID: []string{tenant, other}[i%2], Period: p, Kind: credits.KindDebit, Credits: 1, At: t0.Add(time.Duration(i) * time.Hour)}
		if err := repo.InsertCreditEntry(ctx, e); err != nil {
			t.Fatal(err)
		}
	}
	got, err := repo.ListCreditEntriesSince(ctx, "2026-10")
	if err != nil || len(got) != 2 || got[0].Period != "2026-10" || got[1].TenantID != tenant {
		t.Fatalf("desde 2026-10 = %+v %v", got, err)
	}
	for i, amount := range []int64{50_000_000, 20_000_000} {
		top := ports.AnthropicTopup{ID: fmt.Sprintf("top_%d", i), AmountMicroUSD: amount, At: t0.Add(-time.Duration(i) * time.Hour), OperatorID: "opr_1"}
		if err := repo.InsertAnthropicTopup(ctx, top); err != nil {
			t.Fatal(err)
		}
	}
	tops, err := repo.ListAnthropicTopups(ctx)
	if err != nil || len(tops) != 2 || tops[0].ID != "top_1" || tops[1].AmountMicroUSD != 50_000_000 {
		t.Fatalf("aportes = %+v %v", tops, err)
	}
}

// SPEC-018 CR-18: tetos por professor e contador de uso no Mongo real.
func TestTeacherCapsMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	empty, err := repo.TeacherCaps(ctx, tenant)
	if err != nil || len(empty.Overrides) != 0 || len(empty.Extras) != 0 {
		t.Fatalf("sem configuração = %+v %v", empty, err)
	}
	// Documento da regra antiga: limites, extras, "sem limite" (-1) e
	// default_cap; os dois últimos são ignorados.
	client, db, err := mongoadapter.Connect(ctx, os.Getenv("MONGO_URI"), "didax_test_"+t.Name())
	if err != nil {
		t.Fatal(err)
	}
	defer client.Disconnect(ctx)
	if _, err := db.Collection(mongoadapter.CollTeacherCaps).InsertOne(ctx, bson.M{"_id": tenant,
		"caps": bson.M{"u1": 20, "u_old": -1}, "default_cap": 8, "updated_by": "usr_coord", "updated_at": t0,
		"extras": bson.M{"u1": bson.M{"period": "2026-11", "credits": 30}}}); err != nil {
		t.Fatal(err)
	}
	c, _ := repo.TeacherCaps(ctx, tenant)
	if c.Overrides["u1"].Value != 20 || len(c.Overrides) != 1 || c.UpdatedBy != "usr_coord" ||
		c.Extras["u1"] != (credits.Extra{Period: "2026-11", Credits: 30}) || len(c.Extras) != 1 {
		t.Fatalf("tetos = %+v", c)
	}

	// CR-19: transferência condicionada ao saldo lido de quem envia.
	tr := credits.Transfer{Period: "2026-11", From: "u1", To: "u2", Credits: 7, By: "usr_coord", At: t0}
	if ok, err := repo.TransferTeacherCredits(ctx, tenant, tr, 0); !ok || err != nil {
		t.Fatalf("primeira transferência = %v %v", ok, err)
	}
	if ok, err := repo.TransferTeacherCredits(ctx, tenant, tr, 0); ok || err != nil {
		t.Fatalf("transferência com saldo desatualizado = %v %v", ok, err)
	}
	if ok, _ := repo.TransferTeacherCredits(ctx, tenant, tr, -7); !ok {
		t.Fatal("segunda transferência com saldo certo recusada")
	}
	c, _ = repo.TeacherCaps(ctx, tenant)
	if c.Moved("u1", "2026-11") != -14 || c.Moved("u2", "2026-11") != 14 || c.Moved("u1", "2026-12") != 0 {
		t.Fatalf("transferências = %+v", c.Transfers)
	}
	hist, err := repo.TeacherTransfers(ctx, tenant, 1)
	if err != nil || len(hist) != 1 || hist[0].Credits != 7 || hist[0].At.IsZero() {
		t.Fatalf("última transferência = %+v %v", hist, err)
	}
	if empty, err := repo.TeacherTransfers(ctx, "sch_sem_doc", 5); err != nil || len(empty) != 0 {
		t.Fatalf("escola sem documento = %+v %v", empty, err)
	}
	var raw struct {
		Log []bson.M `bson:"transfer_log"`
	}
	_ = db.Collection(mongoadapter.CollTeacherCaps).FindOne(ctx, bson.M{"_id": tenant}).Decode(&raw)
	if len(raw.Log) != 2 || raw.Log[0]["by"] != "usr_coord" {
		t.Fatalf("histórico = %v", raw.Log)
	}

	zero := 0
	if ok, _, _ := repo.DebitUserPeriod(ctx, tenant, "2026-11", "u9", 5, &zero); ok {
		t.Fatal("teto 0 aceitou débito")
	}
	// 30 débitos simultâneos de 8 com teto 44: param em 40 (o 6º não cabe nos 4).
	cap := 44
	var wg sync.WaitGroup
	for i := 0; i < 30; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, _, err := repo.DebitUserPeriod(ctx, tenant, "2026-11", "u1", 8, &cap); err != nil {
				t.Errorf("débito: %v", err)
			}
		}()
	}
	wg.Wait()
	if used, _ := repo.UserPeriodUsed(ctx, tenant, "2026-11", "u1"); used != 40 {
		t.Fatalf("uso = %d", used)
	}
	_ = repo.CreditUserPeriod(ctx, tenant, "2026-11", "u1", 8)
	if used, _ := repo.UserPeriodUsed(ctx, tenant, "2026-11", "u1"); used != 32 {
		t.Fatalf("depois da devolução = %d", used)
	}
	if ok, used, _ := repo.DebitUserPeriod(ctx, tenant, "2026-11", "u2", 8, nil); !ok || used != 8 {
		t.Fatal("sem teto recusou")
	}
	if used, _ := repo.UserPeriodUsed(ctx, tenant, "2026-12", "u1"); used != 0 {
		t.Fatalf("mês novo = %d", used)
	}
}

// Cobrança por bloco: o contador mora no documento do uso do professor no mês,
// é atômico e não mexe no uso em créditos.
func TestBlockUsesMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	if ok, _, err := repo.DebitUserPeriod(ctx, tenant, "2026-11", "u1", 6, nil); !ok || err != nil {
		t.Fatalf("débito = %v %v", ok, err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := repo.AddBlockUses(ctx, tenant, "2026-11", "u1", usage.FeatureScanGrade, 1); err != nil {
				t.Errorf("uso: %v", err)
			}
		}()
	}
	wg.Wait()
	if after, err := repo.AddBlockUses(ctx, tenant, "2026-11", "u1", usage.FeatureScanGrade, -3); err != nil || after != 17 {
		t.Fatalf("depois de devolver 3 = %d %v", after, err)
	}
	if after, _ := repo.AddBlockUses(ctx, tenant, "2026-11", "u1", usage.FeatureOpenGrade, 1); after != 1 {
		t.Fatalf("outra funcionalidade = %d", after)
	}
	if after, _ := repo.AddBlockUses(ctx, tenant, "2026-12", "u1", usage.FeatureScanGrade, 1); after != 1 {
		t.Fatalf("mês novo = %d", after)
	}
	if used, _ := repo.UserPeriodUsed(ctx, tenant, "2026-11", "u1"); used != 6 {
		t.Fatalf("uso em créditos mudou = %d", used)
	}
}

// CR-18: a migração grava as liberações uma vez só (não sobrescreve), e a
// gravação da coordenação é condicionada à revisão lida.
func TestTeacherAllocationsMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	got, err := repo.TeacherCaps(ctx, tenant)
	if err != nil || got.AllocationsSet || got.MembersSet {
		t.Fatalf("sem documento = %+v %v", got, err)
	}
	// Documento da regra antiga com a lista de quem dividia: a migração grava.
	client, db, err := mongoadapter.Connect(ctx, os.Getenv("MONGO_URI"), "didax_test_"+t.Name())
	if err != nil {
		t.Fatal(err)
	}
	defer client.Disconnect(ctx)
	if _, err := db.Collection(mongoadapter.CollTeacherCaps).InsertOne(ctx, bson.M{"_id": tenant, "members": bson.A{"u_a", "u_b"}}); err != nil {
		t.Fatal(err)
	}
	got, _ = repo.TeacherCaps(ctx, tenant)
	if !got.MembersSet || !got.Members["u_a"] || got.AllocationsSet {
		t.Fatalf("regra antiga = %+v", got)
	}
	if err := repo.InitTeacherAllocations(ctx, tenant, map[string]int{"u_a": 50, "u_b": 50}); err != nil {
		t.Fatal(err)
	}
	if err := repo.InitTeacherAllocations(ctx, tenant, map[string]int{"u_a": 1}); err != nil {
		t.Fatal(err)
	}
	got, _ = repo.TeacherCaps(ctx, tenant)
	if !got.AllocationsSet || got.Allocations["u_a"] != 50 || got.Allocations["u_b"] != 50 || got.AllocRev != 0 {
		t.Fatalf("depois de migrar = %+v", got)
	}
	// Gravação condicionada à revisão.
	if ok, err := repo.SetTeacherAllocations(ctx, tenant, map[string]int{"u_a": 30, "u_novo": 20}, 0, "x", t0); !ok || err != nil {
		t.Fatalf("primeira gravação = %v %v", ok, err)
	}
	if ok, err := repo.SetTeacherAllocations(ctx, tenant, map[string]int{"u_a": 99}, 0, "x", t0); ok || err != nil {
		t.Fatalf("gravação com revisão velha = %v %v", ok, err)
	}
	got, _ = repo.TeacherCaps(ctx, tenant)
	if got.Allocations["u_a"] != 30 || got.Allocations["u_b"] != 50 || got.Allocations["u_novo"] != 20 || got.AllocRev != 1 || got.UpdatedBy != "x" {
		t.Fatalf("depois de gravar = %+v", got)
	}
	// Professor desativado: a liberação é apagada, condicionada à revisão.
	if ok, err := repo.ClearTeacherAllocations(ctx, tenant, []string{"u_b"}, 0, "sistema", t0); ok || err != nil {
		t.Fatalf("apagar com revisão velha = %v %v", ok, err)
	}
	if ok, err := repo.ClearTeacherAllocations(ctx, tenant, []string{"u_b"}, 1, "sistema", t0); !ok || err != nil {
		t.Fatalf("apagar = %v %v", ok, err)
	}
	got, _ = repo.TeacherCaps(ctx, tenant)
	if _, still := got.Allocations["u_b"]; still || got.Allocations["u_a"] != 30 || got.AllocRev != 2 || got.UpdatedBy != "sistema" {
		t.Fatalf("depois de apagar = %+v", got)
	}
	// Escola sem documento nem professor: liberações vazias, mas gravadas.
	if err := repo.InitTeacherAllocations(ctx, "sch_vazia", nil); err != nil {
		t.Fatal(err)
	}
	if got, _ := repo.TeacherCaps(ctx, "sch_vazia"); !got.AllocationsSet || len(got.Allocations) != 0 {
		t.Fatalf("escola vazia = %+v", got)
	}
}

// Nome de exibição das configurações: vazio ou só espaços não conta, e cada
// escola só vê os seus.
func TestDisplayNamesMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	for _, s := range []*domainsettings.Settings{
		domainsettings.New("u_joao", tenant, "John", t0),
		domainsettings.New("u_vazio", tenant, "x", t0),
		domainsettings.New("u_outra", "sch_outra", "Outro", t0),
	} {
		if err := repo.UpsertSettings(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	blank := domainsettings.New("u_vazio", tenant, "x", t0)
	blank.DisplayName = "   "
	if err := repo.UpsertSettings(ctx, blank); err != nil {
		t.Fatal(err)
	}
	if n, err := repo.DisplayName(ctx, tenant, "u_joao"); err != nil || n != "John" {
		t.Fatalf("John = %q %v", n, err)
	}
	if n, err := repo.DisplayName(ctx, tenant, "u_sem_config"); err != nil || n != "" {
		t.Fatalf("sem configuração = %q %v", n, err)
	}
	got, err := repo.DisplayNames(ctx, tenant)
	if err != nil || len(got) != 1 || got["u_joao"] != "John" {
		t.Fatalf("nomes da escola = %v %v", got, err)
	}
}

// Configuração antiga com cópia do nome cadastrado é limpa (passa a seguir o
// cadastro); nome escolhido pelo usuário fica. Rodar de novo não muda nada.
func TestClearCopiedDisplayNamesMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	for _, u := range []*identity.User{
		{ID: "u_copia", Username: "a", Name: "Joao Sales"},
		{ID: "u_escolheu", Username: "b", Name: "Maria Souza"},
	} {
		u.TenantID, u.Role, u.Status, u.CreatedAt = tenant, lessonplan.RoleProfessor, identity.StatusActive, t0
		if err := repo.InsertUser(ctx, u); err != nil {
			t.Fatal(err)
		}
	}
	for _, s := range []*domainsettings.Settings{
		domainsettings.New("u_copia", tenant, "Joao Sales", t0),
		domainsettings.New("u_escolheu", tenant, "Mari", t0),
		domainsettings.New("u_sem_cadastro", tenant, "Fantasma", t0),
	} {
		if err := repo.UpsertSettings(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	n, err := repo.ClearCopiedDisplayNames(ctx)
	if err != nil || n != 1 {
		t.Fatalf("limpos = %d %v", n, err)
	}
	got, _ := repo.DisplayNames(ctx, tenant)
	if _, ok := got["u_copia"]; ok || got["u_escolheu"] != "Mari" || got["u_sem_cadastro"] != "Fantasma" {
		t.Fatalf("depois da limpeza = %v", got)
	}
	if n, err := repo.ClearCopiedDisplayNames(ctx); err != nil || n != 0 {
		t.Fatalf("segunda rodada = %d %v", n, err)
	}
}
