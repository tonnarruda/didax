package backoffice_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	appidentity "github.com/tonnarruda/didax/backend/internal/app/identity"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/pkg/edjwt"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// BO-15: indicadores de onboarding e uso a partir dos dados gravados.
func TestDashboard(t *testing.T) {
	priv, _, _ := edjwt.GenerateKey()
	clock := &sys.FixedClock{T: time.Date(2026, 11, 10, 15, 0, 0, 0, time.UTC)}
	repo := memrepo.New()
	ids := &sys.SeqIDGen{}
	idsvc := appidentity.New(appidentity.Deps{
		Users: repo, Sessions: repo, Invites: repo, Schools: repo,
		Signer: appidentity.NewSigner(priv, "didax", "didax-api", 15*time.Minute, clock, ids),
		Hasher: appidentity.NewHasher(appidentity.MinCost), Clock: clock, IDs: ids,
	})
	svc := backoffice.New(backoffice.Deps{
		Users: repo, Schools: repo, Classes: repo, Invites: repo, Identity: idsvc, Clock: clock, IDs: ids,
		Usage: repo, Expiring: repo,
	})
	seedIdentity = idsvc
	ctx := context.Background()
	_, _ = svc.CreateSchool(ctx, "sch_a", testProfile("Escola A", 1))
	_, _ = svc.CreateSchool(ctx, "sch_b", testProfile("Escola B", 2))
	_, _ = svc.CreateSchool(ctx, "sch_c", testProfile("Escola C", 3))

	// Escola A: 4 usuários, 3 ativam (75%). Escola B: 4 usuários, 1 ativa (25%), convites com 2 dias.
	repA := mustImport(t, svc, "sch_a", "papel;nome;email\nprofessor;A1;a1@x.com\nprofessor;A2;a2@x.com\nprofessor;A3;a3@x.com\nprofessor;A4;a4@x.com\n", 14*24*time.Hour)
	repB := mustImport(t, svc, "sch_b", "papel;nome;email\nprofessor;B1;b1@x.com\nprofessor;B2;b2@x.com\nprofessor;B3;b3@x.com\nprofessor;B4;b4@x.com\n", 48*time.Hour)
	for _, i := range []int{0, 1, 2} {
		if err := idsvc.AcceptInvite(ctx, repA.Users[i].InviteToken, "senha-forte-1"); err != nil {
			t.Fatal(err)
		}
	}
	if err := idsvc.AcceptInvite(ctx, repB.Users[0].InviteToken, "senha-forte-1"); err != nil {
		t.Fatal(err)
	}

	// Acessos: A1 há 2 dias, A2 há 10 dias (fora da janela de 7), B1 agora.
	login := func(email string, ago time.Duration) {
		saved := clock.T
		clock.T = saved.Add(-ago)
		if _, err := idsvc.Login(ctx, appidentity.Credentials{Login: email, Password: "senha-forte-1"}); err != nil {
			t.Fatal(err)
		}
		clock.T = saved
	}
	login("a1@x.com", 48*time.Hour)
	login("a2@x.com", 240*time.Hour)
	login("b1@x.com", 0)

	// IA: A usa 5 hoje e 2 há 20 dias; B usa 1 hoje; 40 dias atrás não conta.
	// A hoje: 3 planos (1 com erro) + 2 chats; há 20 dias: 2 questões em outro modelo.
	call := func(tenant string, feature usage.Feature, model string, at time.Time, ok bool) {
		_ = repo.RecordAICall(ctx, ports.AICall{TenantID: tenant, Feature: feature, Model: model, OK: ok, At: at})
	}
	for i := 0; i < 3; i++ {
		call("sch_a", usage.FeaturePlanGenerate, "claude-sonnet-5", clock.T, i != 0)
	}
	call("sch_a", usage.FeatureChat, "claude-haiku-5-5", clock.T, true)
	call("sch_a", usage.FeatureChat, "claude-haiku-5-5", clock.T, true)
	call("sch_a", usage.FeatureQuestions, "claude-sonnet-5", clock.T.AddDate(0, 0, -20), true)
	call("sch_a", usage.FeatureQuestions, "claude-opus-5-5", clock.T.AddDate(0, 0, -20), true)
	call("sch_b", usage.FeaturePlanGenerate, "claude-sonnet-5", clock.T, true)
	call("sch_a", usage.FeaturePlanGenerate, "claude-sonnet-5", clock.T.AddDate(0, 0, -40), true)

	// Escola C suspensa e vazia: não entra em "baixa ativação".
	_, _ = svc.SetSchoolStatus(ctx, "sch_c", school.StatusSuspended)

	d, err := svc.Dashboard(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if d.Schools != 3 || d.ActiveSchools != 2 || d.Users != 8 || d.ActiveUsers != 4 || d.PendingUsers != 4 {
		t.Fatalf("totais = %+v", d)
	}
	if d.ActivationRate != 0.5 || d.Active7d != 2 || d.AI7d != 6 || d.AI30d != 8 {
		t.Fatalf("taxa/uso = %v ativos7=%d ia7=%d ia30=%d", d.ActivationRate, d.Active7d, d.AI7d, d.AI30d)
	}
	if len(d.AIByDay) != 30 || d.AIByDay[29].Count != 6 || d.AIByDay[9].Count != 2 || d.AIByDay[0].Day != "2026-10-12" {
		t.Fatalf("série = primeiro %+v último %+v [9]=%+v", d.AIByDay[0], d.AIByDay[29], d.AIByDay[9])
	}
	a := d.PerSchool[0]
	if a.School.ID != "sch_a" || a.ActivationRate != 0.75 || a.Active7d != 1 || a.AI7d != 5 || a.AI30d != 7 {
		t.Fatalf("escola A = %+v", a)
	}
	// "Onde": por funcionalidade, maior primeiro; plano de A soma só os 30 dias.
	if len(a.AIByFeature) != 3 {
		t.Fatalf("funcionalidades de A = %+v", a.AIByFeature)
	}
	if f := a.AIByFeature[0]; f.Feature != usage.FeaturePlanGenerate || f.Count != 3 || f.Errors != 1 {
		t.Fatalf("plano de A = %+v", f)
	}
	if f := a.AIByFeature[2]; f.Feature != usage.FeatureQuestions || f.Count != 2 || len(f.Models) != 2 || f.Models[0] != "claude-opus-5-5" {
		t.Fatalf("questões de A = %+v", f)
	}
	if len(d.AIByFeature) != 3 || d.AIByFeature[0].Feature != usage.FeaturePlanGenerate || d.AIByFeature[0].Count != 4 {
		t.Fatalf("funcionalidades gerais = %+v", d.AIByFeature)
	}
	if a.LastAccess == nil || !a.LastAccess.Equal(clock.T.Add(-48*time.Hour)) {
		t.Fatalf("último acesso A = %v", a.LastAccess)
	}
	if len(d.LowActivation) != 1 || d.LowActivation[0].School.ID != "sch_b" {
		t.Fatalf("baixa ativação = %+v", d.LowActivation)
	}
	// Convites que vencem em 72h: os 3 pendentes da B (o de B1 foi usado). A vence em 14 dias.
	if len(d.Expiring) != 3 {
		t.Fatalf("vencendo = %+v", d.Expiring)
	}
	for _, e := range d.Expiring {
		if e.SchoolID != "sch_b" || e.SchoolName != "Escola B" || e.Login == "b1@x.com" {
			t.Fatalf("convite vencendo = %+v", e)
		}
	}
}

// mustImport cria professores pendentes com convite de validade ttl (a
// importação saiu na SPEC-025; o painel só precisa de pessoas e convites).
type seeded struct {
	Users []struct{ InviteToken string }
}

func mustImport(t *testing.T, svc *backoffice.Service, schoolID, users string, ttl time.Duration) *seeded {
	t.Helper()
	_ = svc
	if seedIdentity == nil {
		t.Fatal("seedIdentity não configurado")
	}
	out := &seeded{}
	for i, line := range strings.Split(strings.TrimSpace(users), "\n") {
		if i == 0 {
			continue
		}
		f := strings.Split(line, ";")
		id := "usr_" + strings.ToLower(f[1]) + "_" + schoolID
		if _, err := seedIdentity.CreatePendingUser(context.Background(), domainid.User{ID: id, Name: f[1], Email: f[2],
			Username: strings.ToLower(f[1]) + "." + schoolID, Role: lessonplan.Role(f[0]), TenantID: schoolID}); err != nil {
			t.Fatal(err)
		}
		inv, err := seedIdentity.IssueInvite(context.Background(), id, ttl)
		if err != nil {
			t.Fatal(err)
		}
		out.Users = append(out.Users, struct{ InviteToken string }{inv.Token})
	}
	return out
}

// seedIdentity é o serviço de identidade do teste em curso (mustImport).
var seedIdentity *appidentity.Service

// Sem contador e sem leitor de convites, o painel funciona com zeros.
func TestDashboardWithoutUsageSources(t *testing.T) {
	e := newEnv(t)
	d, err := e.svc.Dashboard(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if d.AI30d != 0 || len(d.AIByDay) != 30 || len(d.Expiring) != 0 || d.Schools != 1 {
		t.Fatalf("painel sem fontes = %+v", d)
	}
}

// Gasto de IA por escola e por usuário: custo e tokens somados, usuários do
// mais caro para o mais barato, com nome e papel; chamada de modelo sem preço
// fica contada à parte.
func TestDashboardAICostPerUser(t *testing.T) {
	priv, _, _ := edjwt.GenerateKey()
	clock := &sys.FixedClock{T: time.Date(2026, 11, 10, 15, 0, 0, 0, time.UTC)}
	repo := memrepo.New()
	ids := &sys.SeqIDGen{}
	idsvc := appidentity.New(appidentity.Deps{
		Users: repo, Sessions: repo, Invites: repo, Schools: repo,
		Signer: appidentity.NewSigner(priv, "didax", "didax-api", 15*time.Minute, clock, ids),
		Hasher: appidentity.NewHasher(appidentity.MinCost), Clock: clock, IDs: ids,
	})
	svc := backoffice.New(backoffice.Deps{
		Users: repo, Schools: repo, Classes: repo, Invites: repo, Identity: idsvc, Clock: clock, IDs: ids,
		Usage: repo, Expiring: repo,
	})
	seedIdentity = idsvc
	ctx := context.Background()
	_, _ = svc.CreateSchool(ctx, "sch_a", testProfile("Escola A", 1))
	_, _ = svc.CreateSchool(ctx, "sch_b", testProfile("Escola B", 2))
	mustImport(t, svc, "sch_a", "papel;nome;email\nprofessor;Ana;ana@x.com\nprofessor;Bruno;bruno@x.com\n", 14*24*time.Hour)
	users, _ := repo.ListUsersByTenant(ctx, "sch_a")
	id := map[string]string{}
	for _, u := range users {
		id[u.Name] = u.ID
	}

	call := func(tenant, user string, feature usage.Feature, model string, cost int64, tokens usage.Tokens, at time.Time) {
		_ = repo.RecordAICall(ctx, ports.AICall{
			TenantID: tenant, UserID: user, Feature: feature, Model: model, OK: true, At: at,
			Tokens: tokens, CostMicroUSD: cost, Priced: model != "sem-preco",
		})
	}
	// Ana: 1 plano caro. Bruno: 3 chats baratos e 1 chamada sem preço. Fora da janela não conta.
	call("sch_a", id["Ana"], usage.FeaturePlanGenerate, "claude-sonnet-5", 50_000, usage.Tokens{Input: 5000, Output: 4000}, clock.T)
	for i := 0; i < 3; i++ {
		call("sch_a", id["Bruno"], usage.FeatureChat, "claude-haiku-5-5", 1_000, usage.Tokens{Input: 2000, Output: 1000}, clock.T)
	}
	call("sch_a", id["Bruno"], usage.FeatureChat, "sem-preco", 0, usage.Tokens{Input: 10, Output: 10}, clock.T)
	call("sch_a", id["Ana"], usage.FeaturePlanGenerate, "claude-sonnet-5", 999_999, usage.Tokens{}, clock.T.AddDate(0, 0, -40))
	call("sch_b", "usr_removido", usage.FeatureQuestions, "claude-sonnet-5", 7_000, usage.Tokens{Input: 1000, Output: 500}, clock.T.AddDate(0, 0, -3))
	call("sch_b", "usr_removido", usage.FeatureQuestions, "claude-sonnet-5", 2_000, usage.Tokens{Input: 100, Output: 50}, clock.T.AddDate(0, 0, -10))

	d, err := svc.Dashboard(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if d.Cost30d != 62_000 || d.Unpriced30d != 1 {
		t.Fatalf("custo geral = %d, sem preço = %d", d.Cost30d, d.Unpriced30d)
	}
	// Semana atual: hoje (53.000) + B há 3 dias (7.000). A anterior: B há 10 dias (2.000).
	if d.Cost7d != 60_000 || d.CostPrev7d != 2_000 {
		t.Fatalf("7 dias = %d, anteriores = %d", d.Cost7d, d.CostPrev7d)
	}
	// Mês corrente (novembro, dia 1 a 10): hoje (53.000) + B no dia 7 (7.000); o
	// de 31/10 (2.000) é do mês anterior. Chamadas: 5 de hoje + 1 do dia 7.
	if d.MonthStart != "2026-11-01" || d.CostMonth != 60_000 || d.AIMonth != 6 {
		t.Fatalf("mês = %s, custo = %d, chamadas = %d", d.MonthStart, d.CostMonth, d.AIMonth)
	}
	// Por modelo, mais caro primeiro: sonnet (50.000 + 7.000 + 2.000), haiku (3.000), sem preço (0, 1 chamada).
	if len(d.AIByModel) != 3 || d.AIByModel[0].Model != "claude-sonnet-5" || d.AIByModel[0].CostMicroUSD != 59_000 ||
		d.AIByModel[1].Model != "claude-haiku-5-5" || d.AIByModel[1].Count != 3 || d.AIByModel[2].Unpriced != 1 {
		t.Fatalf("por modelo = %+v", d.AIByModel)
	}
	if d.AIByDay[29].CostMicroUSD != 53_000 {
		t.Fatalf("custo de hoje = %+v", d.AIByDay[29])
	}
	a := d.PerSchool[0]
	// Tokens da escola = soma das pessoas dentro da janela (o de 40 dias fica fora).
	if a.Tokens30d != (usage.Tokens{Input: 5000 + 3*2000 + 10, Output: 4000 + 3*1000 + 10}) {
		t.Fatalf("tokens da escola A = %+v", a.Tokens30d)
	}
	if a.School.ID != "sch_a" || a.Cost30d != 53_000 || a.Unpriced30d != 1 || len(a.Users30d) != 2 {
		t.Fatalf("escola A = custo %d sem preço %d usuários %+v", a.Cost30d, a.Unpriced30d, a.Users30d)
	}
	ana, bruno := a.Users30d[0], a.Users30d[1]
	if ana.Name != "Ana" || ana.Role != "professor" || ana.CostMicroUSD != 50_000 || ana.Count != 1 ||
		ana.Tokens != (usage.Tokens{Input: 5000, Output: 4000}) {
		t.Fatalf("Ana = %+v", ana)
	}
	if bruno.Name != "Bruno" || bruno.CostMicroUSD != 3_000 || bruno.Count != 4 || bruno.Unpriced != 1 ||
		len(bruno.ByFeature) != 1 || bruno.ByFeature[0].Feature != usage.FeatureChat || bruno.ByFeature[0].CostMicroUSD != 3_000 {
		t.Fatalf("Bruno = %+v", bruno)
	}
	// Plano (50.000) vem antes do chat (3.000) mesmo com menos chamadas: ordena por custo.
	if a.AIByFeature[0].Feature != usage.FeaturePlanGenerate || a.AIByFeature[0].CostMicroUSD != 50_000 {
		t.Fatalf("funcionalidades de A = %+v", a.AIByFeature)
	}
	// Usuário que não existe mais na escola aparece sem nome, mas o custo não some.
	b := d.PerSchool[1]
	if b.Cost30d != 9_000 || len(b.Users30d) != 1 || b.Users30d[0].Name != "" || b.Users30d[0].UserID != "usr_removido" {
		t.Fatalf("escola B = %+v", b.Users30d)
	}
}

// No dia 31 o mês começa antes da janela de 30 dias: o gasto do dia 1 entra
// no mês sem entrar nos 30 dias, e o dia vira à meia-noite de Brasília.
func TestDashboardAICostMonthBeyond30Days(t *testing.T) {
	clock := &sys.FixedClock{T: time.Date(2026, 12, 31, 15, 0, 0, 0, time.UTC)}
	repo := memrepo.New()
	svc := backoffice.New(backoffice.Deps{
		Users: repo, Schools: repo, Classes: repo, Invites: repo, Clock: clock, IDs: &sys.SeqIDGen{},
		Usage: repo, Expiring: repo,
	})
	ctx := context.Background()
	call := func(cost int64, at time.Time) {
		_ = repo.RecordAICall(ctx, ports.AICall{TenantID: "sch_a", UserID: "usr_1", Feature: usage.FeatureChat,
			Model: "claude-haiku-5-5", OK: true, At: at, CostMicroUSD: cost, Priced: true})
	}
	call(1_000, clock.T)                                        // 31/12: mês e 30 dias
	call(20_000, time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)) // 01/12: só mês (30 dias começam em 02/12)
	call(300_000, time.Date(2026, 12, 1, 2, 0, 0, 0, time.UTC)) // 30/11 23h em Brasília: fora dos dois

	d, err := svc.Dashboard(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if d.MonthStart != "2026-12-01" || d.CostMonth != 21_000 || d.AIMonth != 2 {
		t.Fatalf("mês = %s, custo = %d, chamadas = %d", d.MonthStart, d.CostMonth, d.AIMonth)
	}
	var chart int64
	for _, day := range d.AIByDay {
		chart += day.CostMicroUSD
	}
	if chart != 1_000 || d.AIByDay[0].Day != "2026-12-02" {
		t.Fatalf("gráfico de 30 dias = %d, primeiro dia = %s", chart, d.AIByDay[0].Day)
	}
}
