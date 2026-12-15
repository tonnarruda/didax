package compose

import (
	"context"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/tonnarruda/didax/backend/config"
	billingapi "github.com/tonnarruda/didax/backend/services/billing/api"
	"github.com/tonnarruda/didax/backend/services/identity"
	schoolapi "github.com/tonnarruda/didax/backend/services/school/api"
	"github.com/tonnarruda/didax/backend/shared/events"
	"github.com/tonnarruda/didax/backend/shared/mongox/mongotest"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

// SPEC-003 T-12, BR-15: a montagem cria os índices de todos os módulos. Os únicos
// sustentam regras (BR-37: uma assinatura por escola; D-23: um ano ativo); sem
// eles a API sobe e as regras ficam só no código.
func TestIntegrationComposeIndexes(t *testing.T) {
	db := mongotest.Database(t)
	app := New(db, sys.SystemClock{}, identity.Config{AccessTTL: time.Minute, BcryptCost: 4}, config.AI{}, 0)
	if err := app.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	unique := map[string]string{
		"bill_subscriptions": "schoolId_1",
		"sch_schools":        "document_1",
		"sch_academic_years": "schoolId_1_activeYear",
		"sch_class_groups":   "schoolId_1_academicYearId_1_gradeLevelId_1_nameKey_1_shift_1",
		"id_memberships":     "userId_1_schoolId_1",
		"id_users":           "email_1",
		"ai_wallets":         "schoolId_1",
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
	if len(app.Modules()) != 5 {
		t.Fatalf("módulos = %d", len(app.Modules()))
	}
}

// SPEC-004 T-13: a montagem liga o pedagogical-ai ao bus. SchoolCreated cria a
// carteira (FR-57) e SubscriptionUpdated muda a cota (FR-58).
func TestIntegrationComposeAIWallet(t *testing.T) {
	ctx := context.Background()
	db := mongotest.Database(t)
	app := New(db, sys.SystemClock{}, identity.Config{AccessTTL: time.Minute, BcryptCost: 4}, config.AI{}, 0)
	if err := app.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	school := bson.NewObjectID()
	if err := events.Publish(ctx, app.Bus, schoolapi.TopicSchoolCreated, bson.NewObjectID().Hex(),
		schoolapi.SchoolCreated{SchoolID: school.Hex(), AIMonthlyCredits: 40}); err != nil {
		t.Fatal(err)
	}
	if err := events.Publish(ctx, app.Bus, billingapi.TopicSubscriptionUpdated, bson.NewObjectID().Hex(),
		billingapi.SubscriptionUpdated{SchoolID: school.Hex(), AIMonthlyCredits: 50, Status: "ACTIVE"}); err != nil {
		t.Fatal(err)
	}
	var w bson.M
	if err := db.Collection("ai_wallets").FindOne(ctx, bson.M{"schoolId": school}).Decode(&w); err != nil {
		t.Fatalf("carteira não criada: %v", err)
	}
	if w["monthlyAllowance"] != int32(50) && w["monthlyAllowance"] != int64(50) {
		t.Fatalf("carteira = %v", w)
	}
	if app.AI.AIEnabled() {
		t.Fatal("IA ligada sem chave")
	}
}
