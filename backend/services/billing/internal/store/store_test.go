package store

import (
	"context"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/tonnarruda/didax/backend/services/billing/api"
	"github.com/tonnarruda/didax/backend/services/billing/internal/domain"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/mongox/mongotest"
)

var t0 = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

func newRepo(t *testing.T) (*Repo, *mongo.Database) {
	t.Helper()
	db := mongotest.Database(t)
	r := New(db)
	if err := r.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := r.EnsureIndexes(context.Background()); err != nil {
		t.Fatalf("2ª execução: %v", err)
	}
	return r, db
}

func sub(schoolID string, seats int) domain.Subscription {
	s, _ := domain.NewSubscription("", domain.SchoolCreatedData{SchoolID: schoolID, CreatedByUserID: "ops", TeacherSeats: seats}, t0)
	return s
}

func TestIntegrationIndexes(t *testing.T) {
	_, db := newRepo(t)
	cur, err := db.Collection(CollSubscriptions).Indexes().List(context.Background())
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
		got[name] = true
	}
	for _, w := range []string{"schoolId_1 unique", "status_1"} {
		if !got[w] {
			t.Errorf("falta %q (tem %v)", w, got)
		}
	}
}

// FR-48, BR-37, AC-42: a segunda entrega não cria outra assinatura nem muda a primeira.
func TestIntegrationCreateIfAbsent(t *testing.T) {
	r, db := newRepo(t)
	ctx := context.Background()
	school := bson.NewObjectID().Hex()
	created, err := r.CreateIfAbsent(ctx, sub(school, 10))
	if err != nil || !created {
		t.Fatalf("1ª: %v, %v", created, err)
	}
	created, err = r.CreateIfAbsent(ctx, sub(school, 99))
	if err != nil || created {
		t.Fatalf("2ª: %v, %v", created, err)
	}
	if n, _ := db.Collection(CollSubscriptions).CountDocuments(ctx, bson.M{}); n != 1 {
		t.Fatalf("%d assinaturas", n)
	}
	got, err := r.BySchool(ctx, school)
	if err != nil || got.TeacherSeats != 10 || got.Status != api.StatusActive || got.PlanCode != api.DefaultPlanCode ||
		!got.CurrentPeriodStart.Equal(t0) || !got.CurrentPeriodEnd.IsZero() || got.UpdatedBy != "ops" {
		t.Fatalf("= %+v, %v", got, err)
	}

	if _, err := r.CreateIfAbsent(ctx, domain.Subscription{SchoolID: "x"}); !errs.Is(err, errs.Invalid) {
		t.Fatalf("schoolId mal formado: %v", err)
	}
	if _, err := r.CreateIfAbsent(ctx, domain.Subscription{ID: "x", SchoolID: school}); !errs.Is(err, errs.Invalid) {
		t.Fatalf("id mal formado: %v", err)
	}
}

// BR-37: entregas simultâneas do mesmo evento criam uma assinatura só.
func TestIntegrationCreateIfAbsentRace(t *testing.T) {
	r, db := newRepo(t)
	ctx := context.Background()
	school := bson.NewObjectID().Hex()
	var wg sync.WaitGroup
	var mu sync.Mutex
	createdCount := 0
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			created, err := r.CreateIfAbsent(ctx, sub(school, 10))
			if err != nil {
				t.Error(err)
			}
			if created {
				mu.Lock()
				createdCount++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if n, _ := db.Collection(CollSubscriptions).CountDocuments(ctx, bson.M{}); n != 1 || createdCount != 1 {
		t.Fatalf("documentos=%d criados=%d", n, createdCount)
	}
}

// FR-49.
func TestIntegrationUpdate(t *testing.T) {
	r, _ := newRepo(t)
	ctx := context.Background()
	school := bson.NewObjectID().Hex()
	_, _ = r.CreateIfAbsent(ctx, sub(school, 10))
	s, _ := r.BySchool(ctx, school)

	end := t0.Add(30 * 24 * time.Hour)
	seats, status := 3, api.StatusSuspended
	if _, err := s.Apply(domain.SubscriptionChange{TeacherSeats: &seats, Status: &status, CurrentPeriodEnd: &end}, "ops2", t0.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := r.Update(ctx, s); err != nil {
		t.Fatal(err)
	}
	got, _ := r.BySchool(ctx, school)
	if got != s {
		t.Fatalf("= %+v\nquero %+v", got, s)
	}
	// Apagar o fim do período.
	if _, err := s.Apply(domain.SubscriptionChange{ClearPeriodEnd: true}, "ops2", t0.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	_ = r.Update(ctx, s)
	if got, _ := r.BySchool(ctx, school); !got.CurrentPeriodEnd.IsZero() {
		t.Fatalf("fim não apagado: %+v", got)
	}

	for _, id := range []string{bson.NewObjectID().Hex(), "x"} {
		if err := r.Update(ctx, domain.Subscription{SchoolID: id}); !errs.Is(err, errs.NotFound) {
			t.Fatalf("Update(%s): %v", id, err)
		}
		_, err := r.BySchool(ctx, id)
		if e, ok := errs.As(err); !ok || e.Kind != errs.NotFound || e.Message != MsgNotFound {
			t.Fatalf("BySchool(%s): %v", id, err)
		}
	}
}

// FR-50: lote de escolas, uma consulta; sem assinatura fica de fora.
func TestIntegrationBySchools(t *testing.T) {
	r, _ := newRepo(t)
	ctx := context.Background()
	a, b, c := bson.NewObjectID().Hex(), bson.NewObjectID().Hex(), bson.NewObjectID().Hex()
	_, _ = r.CreateIfAbsent(ctx, sub(a, 1))
	_, _ = r.CreateIfAbsent(ctx, sub(b, 2))
	got, err := r.BySchools(ctx, []string{a, b, c, "x"})
	if err != nil || len(got) != 2 || got[a].TeacherSeats != 1 || got[b].TeacherSeats != 2 {
		t.Fatalf("= %+v, %v", got, err)
	}
	if got, err := r.BySchools(ctx, nil); err != nil || len(got) != 0 {
		t.Fatal(got, err)
	}
	if _, err := r.BySchools(ctx, make([]string, domain.MaxSubscriptionBatch+1)); !errs.Is(err, errs.Invalid) {
		t.Fatalf("501: %v", err)
	}
}
