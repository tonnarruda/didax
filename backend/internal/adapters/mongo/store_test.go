package mongo

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/auth"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"go.mongodb.org/mongo-driver/bson"
)

func testStore(t *testing.T) *Store {
	t.Helper()
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		uri = "mongodb://didax:didax-dev@127.0.0.1:27017/?authSource=admin"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	store, err := Connect(ctx, uri, "didax_v2_test")
	if err != nil {
		t.Fatalf("mongo indisponível: %v", err)
	}
	t.Cleanup(func() {
		_ = store.Drop(context.Background())
		_ = store.Close(context.Background())
	})
	if err := store.Drop(ctx); err != nil {
		t.Fatal(err)
	}
	if err := store.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	return store
}

func TestIndexesAreNamedAndUnique(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()

	want := map[string][]string{
		"schools":   {"schools_slug_unique"},
		"users":     {"users_tenant_email_unique", "users_tenant_username_unique", "users_tenant_role"},
		"invites":   {"invites_token_hash_unique"},
		"operators": {"operators_email_unique"},
		"sessions":  {"sessions_expires_ttl", "sessions_host_expires"},
	}
	for coll, names := range want {
		got, err := store.IndexNames(ctx, coll)
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range names {
			if !contains(got, name) {
				t.Fatalf("%s sem índice %s: %v", coll, name, got)
			}
		}
	}
}

func TestSchoolSlugIsUnique(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()

	if err := store.InsertSchool(ctx, school.School{
		ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Slug: "Demo", Name: "Escola Demo", Status: school.StatusActive,
	}); err != nil {
		t.Fatal(err)
	}
	got, err := store.FindSchoolBySlug(ctx, "demo")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11" || got.Slug != "demo" {
		t.Fatalf("escola = %+v", got)
	}
	err = store.InsertSchool(ctx, school.School{
		ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a99", Slug: "demo", Name: "Duplicada", Status: school.StatusActive,
	})
	if err == nil {
		t.Fatal("slug duplicado deve falhar")
	}
}

func TestSameEmailCanExistInTwoSchools(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()

	a := identity.User{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a01", TenantID: "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a01", Email: "Ana@Escola.Didax", Name: "Ana A", Role: identity.RoleProfessor, Status: identity.StatusActive}
	b := identity.User{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a02", TenantID: "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a02", Email: "ana@escola.didax", Name: "Ana B", Role: identity.RoleProfessor, Status: identity.StatusActive}
	if err := store.InsertUser(ctx, a); err != nil {
		t.Fatal(err)
	}
	if err := store.InsertUser(ctx, b); err != nil {
		t.Fatal(err)
	}

	gotA, err := store.FindUserByTenantEmail(ctx, "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a01", "ana@escola.didax")
	if err != nil {
		t.Fatal(err)
	}
	gotB, err := store.FindUserByTenantEmail(ctx, "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a02", "ANA@ESCOLA.DIDAX")
	if err != nil {
		t.Fatal(err)
	}
	if gotA.ID != "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a01" || gotB.ID != "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a02" {
		t.Fatalf("e-mail por tenant: %s %s", gotA.ID, gotB.ID)
	}

	if _, err := store.FindUserInTenant(ctx, "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a02", "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a01"); err == nil {
		t.Fatal("usuário da escola A não pode ser lido no tenant B")
	}
	inA, err := store.FindUserInTenant(ctx, "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a01", "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a01")
	if err != nil || inA.ID != "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a01" {
		t.Fatalf("usuário no tenant = %+v %v", inA, err)
	}

	dup := a
	dup.ID = "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a99"
	if err := store.InsertUser(ctx, dup); err == nil {
		t.Fatal("e-mail repetido na mesma escola deve falhar")
	}
}

func TestSessionTTLAndHostIndex(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()

	sess := auth.Session{
		Token: "tok_1", Kind: auth.KindSchool, HostKey: "school:demo",
		TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", UserID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a01", Role: identity.RoleProfessor,
		ExpiresAt: time.Now().Add(time.Hour).UTC(),
	}
	if err := store.InsertSession(ctx, sess); err != nil {
		t.Fatal(err)
	}
	got, err := store.FindSession(ctx, "tok_1")
	if err != nil || got.HostKey != "school:demo" {
		t.Fatalf("sessão = %+v %v", got, err)
	}

	var ttl bson.M
	cur, err := store.sessions.Indexes().List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer cur.Close(ctx)
	foundTTL := false
	for cur.Next(ctx) {
		if err := cur.Decode(&ttl); err != nil {
			t.Fatal(err)
		}
		if ttl["name"] == "sessions_expires_ttl" {
			foundTTL = true
			if ttl["expireAfterSeconds"] != int32(0) && ttl["expireAfterSeconds"] != int64(0) && ttl["expireAfterSeconds"] != 0 {
				t.Fatalf("ttl = %v", ttl["expireAfterSeconds"])
			}
		}
	}
	if !foundTTL {
		t.Fatal("índice TTL da sessão ausente")
	}
}

func TestInviteRoundTrip(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	inv := identity.Invite{
		TokenHash: "hash-demo", UserID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a01",
		TenantID: "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a01",
	}
	if err := store.InsertInvite(ctx, inv); err != nil {
		t.Fatal(err)
	}
	got, err := store.FindInviteByHash(ctx, "hash-demo")
	if err != nil || got.UserID != inv.UserID {
		t.Fatalf("convite = %+v %v", got, err)
	}
	used := time.Now().UTC()
	got.UsedAt = &used
	if err := store.UpdateInvite(ctx, got); err != nil {
		t.Fatal(err)
	}
	updated, err := store.FindInviteByHash(ctx, "hash-demo")
	if err != nil || updated.UsedAt == nil {
		t.Fatalf("convite usado = %+v %v", updated, err)
	}
}

func contains(items []string, want string) bool {
	for _, item := range items {
		if item == want {
			return true
		}
	}
	return false
}
