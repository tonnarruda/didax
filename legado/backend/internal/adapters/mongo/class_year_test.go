package mongo_test

import (
	"context"
	"os"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"

	mongoadapter "github.com/tonnarruda/didax/backend/internal/adapters/mongo"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
)

// F1-18: a turma gravada antes não tem ano; a subida da API grava o ano de
// criação no fuso da escola, sem mexer na que já tem; o ano e os elos da
// virada voltam iguais na leitura.
func TestClassYearMigrationAndRoundTrip(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	_, raw, err := mongoadapter.Connect(ctx, os.Getenv("MONGO_URI"), "didax_test_"+t.Name())
	if err != nil {
		t.Fatal(err)
	}
	coll := raw.Collection(mongoadapter.CollClasses)
	doc := func(id string, created time.Time, extra bson.M) bson.M {
		d := bson.M{"_id": id, "tenant_id": tenant, "name": id, "grade": "7º ano", "teachers": bson.A{},
			"students": bson.A{}, "created_at": created, "updated_at": created}
		for k, v := range extra {
			d[k] = v
		}
		return d
	}
	mar := time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC)
	// 01/01/2026 01:00 UTC é 31/12/2025 22:00 em São Paulo.
	edge := time.Date(2026, 1, 1, 1, 0, 0, 0, time.UTC)
	if _, err := coll.InsertMany(ctx, []any{
		doc("cls_2026", mar, nil),
		doc("cls_edge", edge, nil),
		doc("cls_set", mar, bson.M{"school_year": 2027}),
	}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ { // idempotente
		if err := repo.EnsureIndexes(ctx); err != nil {
			t.Fatal(err)
		}
	}
	want := map[string]int{"cls_2026": 2026, "cls_edge": 2025, "cls_set": 2027}
	for id, y := range want {
		var got struct {
			SchoolYear int `bson:"school_year"`
		}
		if err := coll.FindOne(ctx, bson.M{"_id": id}).Decode(&got); err != nil || got.SchoolYear != y {
			t.Errorf("%s: ano %d, quer %d (%v)", id, got.SchoolYear, y, err)
		}
	}

	old, err := repo.FindClassByID(ctx, tenant, "cls_2026")
	if err != nil {
		t.Fatal(err)
	}
	next, err := old.Promote("cls_2027", "8º A", "8º ano", 2027, classroom.PromoteOptions{}, mar.AddDate(0, 9, 0))
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertClass(ctx, next); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpdateClass(ctx, old); err != nil {
		t.Fatal(err)
	}
	a, _ := repo.FindClassByID(ctx, tenant, "cls_2026")
	b, _ := repo.FindClassByID(ctx, tenant, "cls_2027")
	if a.PromotedTo != "cls_2027" || a.Year() != 2026 || b.PromotedFrom != "cls_2026" || b.SchoolYear != 2027 {
		t.Fatalf("ida e volta: antiga %+v nova %+v", a, b)
	}
}
