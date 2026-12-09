package mongo_test

import (
	"context"
	"os"
	"reflect"
	"testing"

	"go.mongodb.org/mongo-driver/bson"

	mongoadapter "github.com/tonnarruda/didax/backend/internal/adapters/mongo"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// SPEC-022 MD-06: [] relê [] e não nil; documento antigo sem o campo relê
// nil. MD-04: a migração grava só onde falta e roda duas vezes sem efeito.
func TestSchoolModulesMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()

	essencial, _ := school.New("sch_ess", "Essencial", t0)
	some, _ := school.New("sch_some", "Algumas", t0)
	_ = some.SetModules([]school.Module{school.ModuleFluencia, school.ModuleFamilia})
	for _, s := range []*school.School{essencial, some} {
		if err := repo.InsertSchool(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	got, err := repo.FindSchool(ctx, "sch_ess")
	if err != nil || got.Modules == nil || len(got.Modules) != 0 {
		t.Fatalf("Essencial relido = %#v %v", got.Modules, err)
	}
	for _, m := range school.AllModules() {
		if got.HasModule(m) {
			t.Fatalf("Essencial com %s", m)
		}
	}
	got, _ = repo.FindSchool(ctx, "sch_some")
	if want := []school.Module{school.ModuleFamilia, school.ModuleFluencia}; !reflect.DeepEqual(got.Modules, want) {
		t.Fatalf("lista relida = %v", got.Modules)
	}

	// Documento gravado antes da SPEC-022 (sem o campo) e um com null.
	client, db, err := mongoadapter.Connect(ctx, os.Getenv("MONGO_URI"), "didax_test_"+t.Name())
	if err != nil {
		t.Fatal(err)
	}
	defer client.Disconnect(ctx)
	coll := db.Collection(mongoadapter.CollSchools)
	if _, err := coll.InsertMany(ctx, []any{
		bson.M{"_id": "sch_old", "name": "Antiga", "status": "active", "credits_monthly": 0, "created_at": t0, "updated_at": t0},
		bson.M{"_id": "sch_null", "name": "Nula", "status": "active", "credits_monthly": 0, "modules": nil, "created_at": t0, "updated_at": t0},
	}); err != nil {
		t.Fatal(err)
	}
	old, err := repo.FindSchool(ctx, "sch_old")
	if err != nil || old.Modules != nil {
		t.Fatalf("antiga relida = %#v %v", old.Modules, err)
	}
	for _, m := range school.AllModules() {
		if !old.HasModule(m) {
			t.Fatalf("antiga sem %s", m)
		}
	}

	migrated, err := repo.BackfillSchoolModules(ctx, school.AllModules())
	if err != nil || !reflect.DeepEqual(migrated, []string{"sch_null", "sch_old"}) {
		t.Fatalf("migradas = %v %v", migrated, err)
	}
	for _, id := range migrated {
		s, _ := repo.FindSchool(ctx, id)
		if !reflect.DeepEqual(s.Modules, school.AllModules()) {
			t.Fatalf("%s depois da migração = %v", id, s.Modules)
		}
	}
	got, _ = repo.FindSchool(ctx, "sch_ess")
	if got.Modules == nil || len(got.Modules) != 0 {
		t.Fatalf("a migração mexeu no Essencial: %#v", got.Modules)
	}
	again, err := repo.BackfillSchoolModules(ctx, school.AllModules())
	if err != nil || len(again) != 0 {
		t.Fatalf("segunda execução = %v %v", again, err)
	}
}
