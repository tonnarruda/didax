package main

import (
	"context"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/tonnarruda/didax/backend/services/identity"
	"github.com/tonnarruda/didax/backend/shared/mongox/mongotest"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

// SPEC-003 T-12, BR-15: a montagem cria os índices de todos os módulos. Os únicos
// sustentam regras (BR-37: uma assinatura por escola; D-23: um ano ativo); sem
// eles a API sobe e as regras ficam só no código.
func TestIntegrationComposeIndexes(t *testing.T) {
	db := mongotest.Database(t)
	app := compose(db, sys.SystemClock{}, identity.Config{AccessTTL: time.Minute, BcryptCost: 4}, 0)
	if err := app.ensureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	unique := map[string]string{
		"bill_subscriptions": "schoolId_1",
		"sch_schools":        "document_1",
		"sch_academic_years": "schoolId_1_activeYear",
		"sch_class_groups":   "schoolId_1_academicYearId_1_gradeLevelId_1_nameKey_1_shift_1",
		"id_memberships":     "userId_1_schoolId_1",
		"id_users":           "email_1",
	}
	for coll, name := range unique {
		cur, err := db.Collection(coll).Indexes().List(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		var specs []bson.M
		_ = cur.All(context.Background(), &specs)
		found := false
		for _, s := range specs {
			if s["name"] == name && s["unique"] == true {
				found = true
			}
		}
		if !found {
			t.Errorf("%s sem o índice único %s", coll, name)
		}
	}
	if len(app.modules()) != 4 {
		t.Fatalf("módulos = %d", len(app.modules()))
	}
}
