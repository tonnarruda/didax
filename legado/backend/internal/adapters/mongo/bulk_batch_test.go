package mongo_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"go.mongodb.org/mongo-driver/bson"

	mongoadapter "github.com/tonnarruda/didax/backend/internal/adapters/mongo"
	"github.com/tonnarruda/didax/backend/internal/pkg/dbstats"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// As leituras grandes dos indicadores vêm no menor número de idas: 3.000
// correções pequenas cabem num lote só. Com lote de 2.000, eram 2 idas aqui
// (e 6 em produção, a ~180 ms cada).
func TestLeiturasGrandesNumaIdaSo(t *testing.T) {
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		t.Skip("MONGO_URI não definida")
	}
	ctx := context.Background()
	client, db, err := mongoadapter.Connect(ctx, uri, "didax_test_"+t.Name(), mongoadapter.WithDBStats())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Drop(ctx); _ = client.Disconnect(ctx) })
	repo := mongoadapter.NewRepo(db)

	const n = 3000
	docs := make([]any, 0, n)
	for i := range n {
		docs = append(docs, bson.M{"_id": fmt.Sprintf("sub_%04d", i), "tenant_id": "sch_a", "assessment_id": "asm_1",
			"class_id": "cls_7a", "student_id": fmt.Sprintf("stu_%04d", i), "student_name": "Aluno", "status": "graded",
			"score": 7.0, "detail_version": 1, "item_scores": bson.A{bson.M{"item_index": 0, "points": 1.0, "max": 1.0,
				"question_id": "q_0", "skill_codes": bson.A{"EF07CI01"}}}})
	}
	if _, err := db.Collection(mongoadapter.CollSubmissions).InsertMany(ctx, docs); err != nil {
		t.Fatal(err)
	}

	st := &dbstats.Stats{}
	rows, err := repo.ListScores(dbstats.With(ctx, st), "sch_a", []string{"asm_1"})
	if err != nil || len(rows) != n {
		t.Fatalf("ListScores = %d linhas, %v", len(rows), err)
	}
	if cmds, _, _ := st.Totals(); cmds != 1 {
		t.Errorf("ListScores fez %d idas ao banco; quero 1", cmds)
	}

	st = &dbstats.Stats{}
	facts, err := repo.ListSkillFacts(dbstats.With(ctx, st), "sch_a", ports.SkillFactFilter{AssessmentIDs: []string{"asm_1"}})
	if err != nil || len(facts) != n {
		t.Fatalf("ListSkillFacts = %d fatos, %v", len(facts), err)
	}
	if cmds, _, _ := st.Totals(); cmds != 1 {
		t.Errorf("ListSkillFacts fez %d idas ao banco; quero 1", cmds)
	}
}
