package backoffice_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	appidentity "github.com/tonnarruda/didax/backend/internal/app/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/edjwt"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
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
	for i := 0; i < 5; i++ {
		_ = repo.RecordAIUsage(ctx, "sch_a", clock.T)
	}
	_ = repo.RecordAIUsage(ctx, "sch_a", clock.T.AddDate(0, 0, -20))
	_ = repo.RecordAIUsage(ctx, "sch_a", clock.T.AddDate(0, 0, -20))
	_ = repo.RecordAIUsage(ctx, "sch_b", clock.T)
	_ = repo.RecordAIUsage(ctx, "sch_a", clock.T.AddDate(0, 0, -40))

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

func mustImport(t *testing.T, svc *backoffice.Service, schoolID, users string, ttl time.Duration) *backoffice.ImportReport {
	t.Helper()
	in := parseInput(t, "", users)
	in.SchoolID = schoolID
	in.InviteTTL = ttl
	rep, err := svc.Import(context.Background(), in)
	if err != nil || rep.HasErrors() {
		t.Fatalf("import %s: %v %v", schoolID, err, rep)
	}
	return rep
}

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
