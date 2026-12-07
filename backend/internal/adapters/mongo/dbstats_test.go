package mongo_test

import (
	"context"
	"os"
	"testing"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"

	mongoadapter "github.com/tonnarruda/didax/backend/internal/adapters/mongo"
	"github.com/tonnarruda/didax/backend/internal/pkg/dbstats"
)

// Cada comando entra no Stats da requisição com a coleção certa (também o
// getMore), sem desligar o vigia de escola, que continua vendo os comandos.
func TestDBStatsContaPorColecao(t *testing.T) {
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		t.Skip("MONGO_URI não definida")
	}
	ctx := context.Background()
	guard := &mongoadapter.ViolationRecorder{}
	client, db, err := mongoadapter.Connect(ctx, uri, "didax_test_"+t.Name(),
		mongoadapter.WithTenantGuard(guard.Record), mongoadapter.WithDBStats())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Drop(ctx); _ = client.Disconnect(ctx) })

	coll := db.Collection("assessments")
	docs := make([]any, 5)
	for i := range docs {
		docs[i] = bson.M{"tenant_id": "sch_a", "n": i}
	}
	if _, err := coll.InsertMany(ctx, docs); err != nil {
		t.Fatal(err)
	}

	st := &dbstats.Stats{}
	rctx := dbstats.With(ctx, st)
	// Lote de 2 em 5 documentos: 1 find + 2 getMore.
	cur, err := coll.Find(rctx, bson.M{"tenant_id": "sch_a"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = cur.Close(rctx)
	cur, err = coll.Find(rctx, bson.M{"tenant_id": "sch_a"}, optsBatch(2))
	if err != nil {
		t.Fatal(err)
	}
	var all []bson.M
	if err := cur.All(rctx, &all); err != nil || len(all) != 5 {
		t.Fatalf("All = %d, %v", len(all), err)
	}
	// Sem tenant_id: o vigia precisa continuar acusando.
	_ = coll.FindOne(rctx, bson.M{"n": 1}).Err()

	cmds, _, bytes := st.Totals()
	colls := st.Colls()
	if len(colls) != 1 || colls[0].Name != "assessments" {
		t.Fatalf("coleções = %+v; quero só assessments", colls)
	}
	// find sem lote + find com lote 2 + 2 getMore + findOne (killCursors
	// também pode aparecer no Close do primeiro cursor).
	if colls[0].Cmds < 5 || cmds < 5 || bytes == 0 {
		t.Fatalf("cmds=%d (assessments %d) bytes=%d; quero ao menos 5 comandos e bytes", cmds, colls[0].Cmds, bytes)
	}
	if len(guard.List()) == 0 {
		t.Fatal("o vigia de escola deixou de ver os comandos")
	}
	if c, _, _ := (*dbstats.Stats)(nil).Totals(); c != 0 {
		t.Fatal("Stats nil precisa devolver zero")
	}
}

func optsBatch(n int32) *options.FindOptions { return options.Find().SetBatchSize(n) }
