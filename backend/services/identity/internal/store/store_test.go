package store

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/tonnarruda/didax/backend/services/identity/internal/domain"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/mongox/mongotest"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

var t0 = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

func newRepo(t *testing.T) (*Repo, *mongo.Database) {
	t.Helper()
	db := mongotest.Database(t)
	r := New(db)
	if err := r.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	return r, db
}

func user(t *testing.T, r *Repo, email, username string) domain.User {
	t.Helper()
	u, err := r.CreateUser(context.Background(), domain.User{
		Name: "Pessoa " + username, Email: email, Username: username, PasswordHash: "hash", IsActive: true, CreatedAt: t0, UpdatedAt: t0,
	})
	if err != nil {
		t.Fatal(err)
	}
	return u
}

var school = bson.NewObjectID().Hex()

func member(t *testing.T, r *Repo, userID string, role reqctx.Role, status domain.Status) domain.Membership {
	t.Helper()
	m, err := r.InsertMembership(context.Background(), domain.Membership{UserID: userID, SchoolID: school, Role: role, Status: status, UpdatedAt: t0})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// --- índices (§5) -------------------------------------------------------------------------

func TestIntegrationIndexes(t *testing.T) {
	r, db := newRepo(t)
	if err := r.EnsureIndexes(context.Background()); err != nil {
		t.Fatalf("2ª execução: %v", err)
	}
	want := map[string][]string{
		CollUsers:       {"email_1 unique", "username_1 unique"},
		CollMemberships: {"userId_1_schoolId_1 unique", "schoolId_1_status_1_role_1"},
		CollSessions:    {"tokenHash_1 unique", "userId_1", "expiresAt_1 ttl=0"},
		CollInvites:     {"tokenHash_1 unique", "schoolId_1_createdAt_-1", "membershipId_1"},
	}
	for coll, idx := range want {
		cur, err := db.Collection(coll).Indexes().List(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		var specs []bson.M
		_ = cur.All(context.Background(), &specs)
		got := map[string]bool{}
		for _, s := range specs {
			name := s["name"].(string)
			if u, _ := s["unique"].(bool); u {
				name += " unique"
			}
			if ttl, ok := s["expireAfterSeconds"]; ok {
				name += fmt.Sprintf(" ttl=%v", ttl)
			}
			got[name] = true
		}
		for _, w := range idx {
			if !got[w] {
				t.Errorf("%s: falta %q (tem %v)", coll, w, got)
			}
		}
	}
}

// --- usuários ----------------------------------------------------------------------------

func TestIntegrationUsers(t *testing.T) {
	r, db := newRepo(t)
	ctx := context.Background()
	u := user(t, r, "ana@x.io", "ana.lima")

	for _, dup := range []domain.User{
		{Name: "Outra", Email: "ana@x.io", Username: "outra", CreatedAt: t0},
		{Name: "Outra", Email: "outra@x.io", Username: "ana.lima", CreatedAt: t0},
	} {
		if _, err := r.CreateUser(ctx, dup); !errs.Is(err, errs.Conflict) {
			t.Errorf("duplicado %+v: %v", dup, err)
		}
	}
	for name, get := range map[string]func() (domain.User, error){
		"id":      func() (domain.User, error) { return r.UserByID(ctx, u.ID) },
		"e-mail":  func() (domain.User, error) { return r.UserByEmail(ctx, "ana@x.io") },
		"usuário": func() (domain.User, error) { return r.UserByUsername(ctx, "ana.lima") },
	} {
		got, err := get()
		if err != nil || got.ID != u.ID || got.Username != "ana.lima" || !got.CreatedAt.Equal(t0) {
			t.Errorf("por %s: %+v %v", name, got, err)
		}
	}
	if _, err := r.UserByEmail(ctx, "nao@x.io"); !errs.Is(err, errs.NotFound) {
		t.Errorf("e-mail inexistente: %v", err)
	}
	if _, err := r.UserByID(ctx, "x"); !errs.Is(err, errs.Invalid) {
		t.Errorf("ID mal formado: %v", err)
	}
	if taken, _ := r.UsernameTaken(ctx, "ana.lima"); !taken {
		t.Error("ana.lima deveria estar em uso")
	}
	if taken, _ := r.UsernameTaken(ctx, "ana.lima2"); taken {
		t.Error("ana.lima2 deveria estar livre")
	}

	// Datas zeradas não são gravadas.
	var raw bson.M
	_ = db.Collection(CollUsers).FindOne(ctx, bson.M{"email": "ana@x.io"}).Decode(&raw)
	for _, k := range []string{"lockedUntil", "lastLoginAt", "passwordChangedAt"} {
		if _, ok := raw[k]; ok {
			t.Errorf("%s gravado vazio", k)
		}
	}

	other := user(t, r, "bia@x.io", "bia.souza")
	got, err := r.UsersByIDs(ctx, []string{u.ID, other.ID, u.ID, "lixo", bson.NewObjectID().Hex()})
	if err != nil || len(got) != 2 || got[other.ID].Email != "bia@x.io" {
		t.Fatalf("UsersByIDs: %v %v", got, err)
	}
	many := make([]string, MaxBatchIDs+1)
	for i := range many {
		many[i] = bson.NewObjectID().Hex()
	}
	if _, err := r.UsersByIDs(ctx, many); !errs.Is(err, errs.Invalid) {
		t.Errorf("501 IDs: %v", err)
	}
}

func TestIntegrationUserUpdates(t *testing.T) {
	r, _ := newRepo(t)
	ctx := context.Background()
	u := user(t, r, "ana@x.io", "ana.lima")
	t1 := t0.Add(time.Hour)
	if err := r.SetPassword(ctx, u.ID, "novo", t1); err != nil {
		t.Fatal(err)
	}
	if err := r.SetPlatformAdmin(ctx, u.ID, true, t1); err != nil {
		t.Fatal(err)
	}
	if err := r.SetActive(ctx, u.ID, false, t1); err != nil {
		t.Fatal(err)
	}
	got, _ := r.UserByID(ctx, u.ID)
	if got.PasswordHash != "novo" || !got.PasswordChangedAt.Equal(t1) || !got.IsPlatformAdmin || got.IsActive || !got.UpdatedAt.Equal(t1) {
		t.Fatalf("usuário = %+v", got)
	}
	ghost := bson.NewObjectID().Hex()
	for name, err := range map[string]error{
		"SetPassword": r.SetPassword(ctx, ghost, "h", t1), "SetActive": r.SetActive(ctx, ghost, true, t1),
		"SetPlatformAdmin": r.SetPlatformAdmin(ctx, ghost, true, t1), "RecordLoginSuccess": r.RecordLoginSuccess(ctx, ghost, t1),
	} {
		if !errs.Is(err, errs.NotFound) {
			t.Errorf("%s em usuário inexistente: %v", name, err)
		}
	}
}

// FR-24: só um aceite define a senha, mesmo em paralelo.
func TestIntegrationSetPasswordIfEmpty(t *testing.T) {
	r, _ := newRepo(t)
	ctx := context.Background()
	u, err := r.CreateUser(ctx, domain.User{Name: "Nova Pessoa", Email: "nova@x.io", Username: "nova.pessoa", IsActive: true, CreatedAt: t0})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	results := make(chan error, 10)
	for i := range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- r.SetPasswordIfEmpty(ctx, u.ID, fmt.Sprintf("hash-%d", i), "Nome Definido", t0)
		}()
	}
	wg.Wait()
	close(results)
	ok := 0
	for err := range results {
		switch {
		case err == nil:
			ok++
		case !errs.Is(err, errs.Conflict):
			t.Errorf("erro inesperado: %v", err)
		}
	}
	got, _ := r.UserByID(ctx, u.ID)
	if ok != 1 || !strings.HasPrefix(got.PasswordHash, "hash-") || got.Name != "Nome Definido" {
		t.Fatalf("%d aceites venceram; usuário %+v", ok, got)
	}
}

// FR-19: contagem e bloqueio atômicos.
func TestIntegrationLoginFailures(t *testing.T) {
	r, _ := newRepo(t)
	ctx := context.Background()
	u := user(t, r, "ana@x.io", "ana.lima")
	for i := 1; i <= 9; i++ {
		got, err := r.RecordLoginFailure(ctx, u.ID, t0)
		if err != nil || got.FailedLogins != i || !got.LockedUntil.IsZero() {
			t.Fatalf("falha %d: %+v %v", i, got, err)
		}
	}
	got, _ := r.RecordLoginFailure(ctx, u.ID, t0)
	if got.FailedLogins != 0 || !got.LockedUntil.Equal(t0.Add(15*time.Minute)) {
		t.Fatalf("10ª falha: %+v", got)
	}
	if err := r.RecordLoginSuccess(ctx, u.ID, t0.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	got, _ = r.UserByID(ctx, u.ID)
	if got.FailedLogins != 0 || !got.LockedUntil.IsZero() || !got.LastLoginAt.Equal(t0.Add(time.Hour)) {
		t.Fatalf("depois do sucesso: %+v", got)
	}
	if _, err := r.RecordLoginFailure(ctx, bson.NewObjectID().Hex(), t0); !errs.Is(err, errs.NotFound) {
		t.Fatalf("usuário inexistente: %v", err)
	}
}

// 15 falhas simultâneas: exatamente um bloqueio e 5 falhas contadas depois dele.
func TestIntegrationLoginFailuresConcurrent(t *testing.T) {
	r, _ := newRepo(t)
	ctx := context.Background()
	u := user(t, r, "ana@x.io", "ana.lima")
	var wg sync.WaitGroup
	for range 15 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := r.RecordLoginFailure(ctx, u.ID, t0); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	got, _ := r.UserByID(ctx, u.ID)
	if got.FailedLogins != 5 || !got.LockedUntil.Equal(t0.Add(15*time.Minute)) {
		t.Fatalf("depois de 15 falhas simultâneas: falhas=%d bloqueio=%v", got.FailedLogins, got.LockedUntil)
	}
}

// --- vínculos ----------------------------------------------------------------------------

func TestIntegrationMemberships(t *testing.T) {
	r, _ := newRepo(t)
	ctx := context.Background()
	ana := user(t, r, "ana@x.io", "ana.lima")
	bia := user(t, r, "bia@x.io", "bia.souza")
	cid := user(t, r, "cid@x.io", "cid.melo")
	m := member(t, r, ana.ID, reqctx.RoleTeacher, domain.StatusActive)
	member(t, r, bia.ID, reqctx.RoleCoordinator, domain.StatusInvited)
	member(t, r, cid.ID, reqctx.RoleTeacher, domain.StatusSuspended)

	if _, err := r.InsertMembership(ctx, domain.Membership{UserID: ana.ID, SchoolID: school, Role: reqctx.RoleTeacher, Status: domain.StatusActive}); !errs.Is(err, errs.Conflict) {
		t.Errorf("vínculo repetido: %v", err)
	}
	if got, err := r.Membership(ctx, ana.ID, school); err != nil || got.ID != m.ID {
		t.Errorf("Membership: %+v %v", got, err)
	}
	if got, err := r.MembershipByID(ctx, m.ID); err != nil || got.UserID != ana.ID {
		t.Errorf("MembershipByID: %+v %v", got, err)
	}
	if _, err := r.Membership(ctx, ana.ID, bson.NewObjectID().Hex()); !errs.Is(err, errs.NotFound) {
		t.Errorf("outra escola: %v", err)
	}

	// BR-26: só ACTIVE dá papel; o resto é Forbidden.
	if role, err := r.ActiveRole(ctx, ana.ID, school); err != nil || role != reqctx.RoleTeacher {
		t.Errorf("ativo: %q %v", role, err)
	}
	for name, uid := range map[string]string{"convidado": bia.ID, "suspenso": cid.ID, "sem vínculo": bson.NewObjectID().Hex(), "ID mal formado": "x"} {
		if _, err := r.ActiveRole(ctx, uid, school); !errs.Is(err, errs.Forbidden) {
			t.Errorf("%s: %v", name, err)
		}
	}

	all, _ := r.MembershipsOfSchool(ctx, school, MemberFilter{})
	teachers, _ := r.MembershipsOfSchool(ctx, school, MemberFilter{Role: reqctx.RoleTeacher})
	active, _ := r.MembershipsOfSchool(ctx, school, MemberFilter{Status: domain.StatusActive})
	if len(all) != 3 || len(teachers) != 2 || len(active) != 1 {
		t.Errorf("filtros: %d %d %d", len(all), len(teachers), len(active))
	}
	if got, _ := r.ActiveMembershipsOf(ctx, bia.ID); len(got) != 0 {
		t.Errorf("convidado não é ativo: %v", got)
	}
	if got, _ := r.ActiveMembershipsOf(ctx, ana.ID); len(got) != 1 {
		t.Errorf("ativos da ana: %v", got)
	}
}

// Compare-and-swap do vínculo.
func TestIntegrationSaveMembership(t *testing.T) {
	r, _ := newRepo(t)
	ctx := context.Background()
	ana := user(t, r, "ana@x.io", "ana.lima")
	m := member(t, r, ana.ID, reqctx.RoleTeacher, domain.StatusInvited)
	if err := m.Activate(t0); err != nil {
		t.Fatal(err)
	}
	if err := r.SaveMembership(ctx, m, domain.StatusInvited); err != nil {
		t.Fatal(err)
	}
	if err := r.SaveMembership(ctx, m, domain.StatusInvited); !errs.Is(err, errs.Conflict) {
		t.Fatalf("2º salvamento com status antigo: %v", err)
	}
	got, _ := r.Membership(ctx, ana.ID, school)
	if got.Status != domain.StatusActive || !got.ActivatedAt.Equal(t0) {
		t.Fatalf("vínculo = %+v", got)
	}
}

// NF-06: a conferência da escola ativa usa o índice {userId, schoolId}.
func TestIntegrationNF06ActiveRoleUsesIndex(t *testing.T) {
	r, db := newRepo(t)
	ana := user(t, r, "ana@x.io", "ana.lima")
	member(t, r, ana.ID, reqctx.RoleTeacher, domain.StatusActive)
	uid, _ := bson.ObjectIDFromHex(ana.ID)
	sid, _ := bson.ObjectIDFromHex(school)
	cmd := bson.D{
		{Key: "explain", Value: bson.D{
			{Key: "find", Value: CollMemberships},
			{Key: "filter", Value: bson.M{"userId": uid, "schoolId": sid}},
			{Key: "projection", Value: bson.M{"_id": 0, "role": 1, "status": 1}},
			{Key: "hint", Value: MembershipIndex},
		}},
		{Key: "verbosity", Value: "queryPlanner"},
	}
	var res bson.M
	if err := db.RunCommand(context.Background(), cmd).Decode(&res); err != nil {
		t.Fatal(err)
	}
	plan, _ := bson.MarshalExtJSON(res["queryPlanner"], false, false)
	p := string(plan)
	if !strings.Contains(p, "IXSCAN") || !strings.Contains(p, "userId_1_schoolId_1") || strings.Contains(p, "COLLSCAN") {
		t.Fatalf("plano: %s", p)
	}
}

// --- sessões -----------------------------------------------------------------------------

func TestIntegrationSessions(t *testing.T) {
	r, _ := newRepo(t)
	ctx := context.Background()
	ana := user(t, r, "ana@x.io", "ana.lima")
	s1, err := r.InsertSession(ctx, domain.Session{UserID: ana.ID, TokenHash: "h1", CreatedAt: t0, ExpiresAt: t0.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	if got, err := r.SessionByHash(ctx, "h1"); err != nil || got.ID != s1.ID {
		t.Fatalf("SessionByHash: %+v %v", got, err)
	}
	if _, err := r.SessionByHash(ctx, "nao"); !errs.Is(err, errs.NotFound) {
		t.Fatalf("inexistente: %v", err)
	}

	t1 := t0.Add(time.Minute)
	s2, err := r.RotateSession(ctx, s1.ID, domain.Session{UserID: ana.ID, TokenHash: "h2", CreatedAt: t1, ExpiresAt: t1.Add(time.Hour)}, t1)
	if err != nil {
		t.Fatal(err)
	}
	old, _ := r.SessionByHash(ctx, "h1")
	if !old.RotatedAt.Equal(t1) || old.ReplacedBy != s2.ID {
		t.Fatalf("antiga depois da rotação: %+v", old)
	}
	if _, err := r.RotateSession(ctx, s1.ID, domain.Session{UserID: ana.ID, TokenHash: "h3", CreatedAt: t1, ExpiresAt: t1}, t1); !errs.Is(err, errs.Conflict) {
		t.Fatalf("rotacionar de novo: %v", err)
	}
	if _, err := r.SessionByHash(ctx, "h3"); !errs.Is(err, errs.NotFound) {
		t.Fatal("a rotação recusada não pode criar sessão")
	}

	s3, _ := r.InsertSession(ctx, domain.Session{UserID: ana.ID, TokenHash: "h4", CreatedAt: t0, ExpiresAt: t0.Add(time.Hour)})
	n, err := r.RevokeUserSessions(ctx, ana.ID, s3.ID, t1)
	if err != nil || n != 2 { // h1 (rotacionada) e h2
		t.Fatalf("revogar as outras: %d %v", n, err)
	}
	if got, _ := r.SessionByHash(ctx, "h4"); !got.RevokedAt.IsZero() {
		t.Fatal("a sessão poupada foi revogada")
	}
	if err := r.RevokeSession(ctx, s3.ID, t1); err != nil {
		t.Fatal(err)
	}
	if got, _ := r.SessionByHash(ctx, "h4"); !got.RevokedAt.Equal(t1) {
		t.Fatal("logout não revogou")
	}
	if n, _ := r.RevokeUserSessions(ctx, ana.ID, "", t1); n != 0 {
		t.Fatalf("todas já revogadas, revogou %d", n)
	}
}

// FR-13: dois refresh simultâneos com o mesmo token, só um vence.
func TestIntegrationRotateSessionConcurrent(t *testing.T) {
	r, _ := newRepo(t)
	ctx := context.Background()
	ana := user(t, r, "ana@x.io", "ana.lima")
	s, _ := r.InsertSession(ctx, domain.Session{UserID: ana.ID, TokenHash: "h0", CreatedAt: t0, ExpiresAt: t0.Add(time.Hour)})
	var wg sync.WaitGroup
	results := make(chan error, 8)
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := r.RotateSession(ctx, s.ID, domain.Session{UserID: ana.ID, TokenHash: fmt.Sprintf("n%d", i), CreatedAt: t0, ExpiresAt: t0.Add(time.Hour)}, t0)
			results <- err
		}()
	}
	wg.Wait()
	close(results)
	won := 0
	for err := range results {
		if err == nil {
			won++
		} else if !errs.Is(err, errs.Conflict) {
			t.Errorf("erro inesperado: %v", err)
		}
	}
	if won != 1 {
		t.Fatalf("%d rotações venceram, quero 1", won)
	}
}

// --- convites ------------------------------------------------------------------------------

func TestIntegrationInvites(t *testing.T) {
	r, _ := newRepo(t)
	ctx := context.Background()
	ana := user(t, r, "ana@x.io", "ana.lima")
	m := member(t, r, ana.ID, reqctx.RoleTeacher, domain.StatusInvited)
	mk := func(hash string, created time.Time, ttl time.Duration) domain.Invite {
		i, err := r.InsertInvite(ctx, domain.Invite{SchoolID: school, UserID: ana.ID, MembershipID: m.ID, Role: reqctx.RoleTeacher,
			TokenHash: hash, CreatedBy: "coord", CreatedAt: created, ExpiresAt: created.Add(ttl)})
		if err != nil {
			t.Fatal(err)
		}
		return i
	}
	a := mk("ha", t0, time.Hour)
	b := mk("hb", t0.Add(time.Minute), time.Hour)
	mk("hc", t0.Add(-2*time.Hour), time.Hour) // já expirado em t0

	pend, _ := r.PendingInvitesOfSchool(ctx, school, t0)
	if len(pend) != 2 || pend[0].ID != b.ID || pend[1].ID != a.ID {
		t.Fatalf("pendentes (mais novo primeiro, sem o expirado): %+v", pend)
	}
	if got, err := r.InviteByHash(ctx, "ha"); err != nil || got.ID != a.ID || got.Role != reqctx.RoleTeacher {
		t.Fatalf("InviteByHash: %+v %v", got, err)
	}
	if got, err := r.InviteByID(ctx, b.ID); err != nil || got.TokenHash != "hb" {
		t.Fatalf("InviteByID: %+v %v", got, err)
	}

	// Compare-and-swap do aceite: o mesmo convite não é usado duas vezes.
	if err := r.MarkInviteUsed(ctx, a.ID, t0); err != nil {
		t.Fatal(err)
	}
	if err := r.MarkInviteUsed(ctx, a.ID, t0); !errs.Is(err, errs.NotFound) {
		t.Fatalf("2º uso: %v", err)
	}
	if err := r.MarkInviteUsed(ctx, b.ID, t0.Add(2*time.Hour)); !errs.Is(err, errs.NotFound) {
		t.Fatalf("uso depois de expirar: %v", err)
	}

	if n, err := r.RevokePendingInvitesOf(ctx, m.ID, t0); err != nil || n != 1 { // só b: a foi usado, c expirou
		t.Fatalf("revogar pendentes do vínculo: %d %v", n, err)
	}
	if err := r.RevokeInvite(ctx, b.ID, t0); !errs.Is(err, errs.NotFound) {
		t.Fatalf("revogar já revogado: %v", err)
	}
	c := mk("hd", t0, time.Hour)
	if err := r.RevokeInvite(ctx, c.ID, t0); err != nil {
		t.Fatal(err)
	}
	if pend, _ := r.PendingInvitesOfSchool(ctx, school, t0); len(pend) != 0 {
		t.Fatalf("sobrou pendente: %+v", pend)
	}
}

// SPEC-003 FR-51: vagas = TEACHER ACTIVE ou INVITED com convite pendente.
func TestIntegrationCountTeacherSeats(t *testing.T) {
	r, _ := newRepo(t)
	ctx := context.Background()
	other := bson.NewObjectID().Hex()
	ativo := member(t, r, user(t, r, "a@x.io", "a.a").ID, reqctx.RoleTeacher, domain.StatusActive)
	_ = ativo
	convPend := member(t, r, user(t, r, "b@x.io", "b.b").ID, reqctx.RoleTeacher, domain.StatusInvited)
	convVenc := member(t, r, user(t, r, "c@x.io", "c.c").ID, reqctx.RoleTeacher, domain.StatusInvited)
	convRev := member(t, r, user(t, r, "d@x.io", "d.d").ID, reqctx.RoleTeacher, domain.StatusInvited)
	member(t, r, user(t, r, "e@x.io", "e.e").ID, reqctx.RoleTeacher, domain.StatusSuspended)
	member(t, r, user(t, r, "f@x.io", "f.f").ID, reqctx.RoleCoordinator, domain.StatusActive)
	coordConv := member(t, r, user(t, r, "g@x.io", "g.g").ID, reqctx.RoleCoordinator, domain.StatusInvited)
	inv := func(m domain.Membership, hash string, expires time.Time) domain.Invite {
		i, err := r.InsertInvite(ctx, domain.Invite{SchoolID: school, UserID: m.UserID, MembershipID: m.ID, Role: m.Role, TokenHash: hash, CreatedAt: t0, ExpiresAt: expires})
		if err != nil {
			t.Fatal(err)
		}
		return i
	}
	inv(convPend, "h1", t0.Add(time.Hour))
	inv(convVenc, "h2", t0.Add(-time.Minute))
	rev := inv(convRev, "h3", t0.Add(time.Hour))
	_ = r.RevokeInvite(ctx, rev.ID, t0)
	inv(coordConv, "h4", t0.Add(time.Hour))
	if _, err := r.InsertMembership(ctx, domain.Membership{UserID: user(t, r, "h@x.io", "h.h").ID, SchoolID: other, Role: reqctx.RoleTeacher, Status: domain.StatusActive, UpdatedAt: t0}); err != nil {
		t.Fatal(err)
	}

	got, err := r.CountTeacherSeats(ctx, []string{school, other, bson.NewObjectID().Hex()}, t0)
	if err != nil || len(got) != 2 || got[school] != 2 || got[other] != 1 {
		t.Fatalf("= %v %v", got, err)
	}
	// Uma hora depois o convite pendente venceu.
	if got, _ := r.CountTeacherSeats(ctx, []string{school}, t0.Add(2*time.Hour)); got[school] != 1 {
		t.Fatalf("depois de vencer = %v", got)
	}
	for m, want := range map[string]bool{convPend.ID: true, convVenc.ID: false, convRev.ID: false} {
		if ok, err := r.HasPendingInvite(ctx, m, t0); err != nil || ok != want {
			t.Errorf("HasPendingInvite(%s) = %v %v", m, ok, err)
		}
	}
	if _, err := r.HasPendingInvite(ctx, "x", t0); !errs.Is(err, errs.Invalid) {
		t.Fatal(err)
	}
	if _, err := r.CountTeacherSeats(ctx, []string{"x"}, t0); !errs.Is(err, errs.Invalid) {
		t.Fatal(err)
	}
}
