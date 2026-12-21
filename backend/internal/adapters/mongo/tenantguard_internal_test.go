package mongo

import (
	"context"
	"testing"

	"go.mongodb.org/mongo-driver/bson"
)

func raw(t *testing.T, d bson.D) bson.Raw {
	t.Helper()
	b, err := bson.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestCheckCommand(t *testing.T) {
	cases := []struct {
		name    string
		cmdName string
		cmd     bson.D
		bad     bool
	}{
		{"find com tenant", "find", bson.D{{Key: "find", Value: CollClasses}, {Key: "filter", Value: bson.D{{Key: "_id", Value: "x"}, {Key: "tenant_id", Value: "sch_a"}}}}, false},
		{"find só por _id", "find", bson.D{{Key: "find", Value: CollClasses}, {Key: "filter", Value: bson.D{{Key: "_id", Value: "x"}}}}, true},
		{"find com tenant vazio", "find", bson.D{{Key: "find", Value: CollClasses}, {Key: "filter", Value: bson.D{{Key: "tenant_id", Value: ""}}}}, true},
		{"tenant dentro de $and", "find", bson.D{{Key: "find", Value: CollPlans}, {Key: "filter", Value: bson.D{{Key: "$and", Value: bson.A{bson.D{{Key: "tenant_id", Value: "sch_a"}}, bson.D{{Key: "status", Value: "x"}}}}}}}, false},
		{"$or com um ramo sem tenant", "find", bson.D{{Key: "find", Value: CollPlans}, {Key: "filter", Value: bson.D{{Key: "$or", Value: bson.A{bson.D{{Key: "tenant_id", Value: "sch_a"}}, bson.D{{Key: "owner_id", Value: "u"}}}}}}}, true},
		{"update sem tenant", "update", bson.D{{Key: "update", Value: CollAssessments}, {Key: "updates", Value: bson.A{bson.D{{Key: "q", Value: bson.D{{Key: "_id", Value: "a"}}}}}}}, true},
		{"delete com tenant", "delete", bson.D{{Key: "delete", Value: CollAssessments}, {Key: "deletes", Value: bson.A{bson.D{{Key: "q", Value: bson.D{{Key: "_id", Value: "a"}, {Key: "tenant_id", Value: "sch_a"}}}}}}}, false},
		{"aggregate sem $match de tenant", "aggregate", bson.D{{Key: "aggregate", Value: CollSubmissions}, {Key: "pipeline", Value: bson.A{bson.D{{Key: "$match", Value: bson.D{{Key: "status", Value: "graded"}}}}}}}, true},
		{"insert sem tenant", "insert", bson.D{{Key: "insert", Value: CollQuestions}, {Key: "documents", Value: bson.A{bson.D{{Key: "_id", Value: "q"}}}}}, true},
		{"insert com tenant", "insert", bson.D{{Key: "insert", Value: CollQuestions}, {Key: "documents", Value: bson.A{bson.D{{Key: "_id", Value: "q"}, {Key: "tenant_id", Value: "sch_a"}}}}}, false},
		{"coleção global", "find", bson.D{{Key: "find", Value: CollBNCC}, {Key: "filter", Value: bson.D{}}}, false},
		{"comando sem documentos (índices)", "createIndexes", bson.D{{Key: "createIndexes", Value: CollClasses}}, false},
		{"chave composta com a escola", "update", bson.D{{Key: "update", Value: CollLiteracyPackUses}, {Key: "updates", Value: bson.A{bson.D{{Key: "q", Value: bson.D{{Key: "_id", Value: "sch_a|lit:evaluate:v1"}}}}}}}, false},
		{"chave composta sem a escola", "update", bson.D{{Key: "update", Value: CollLiteracyPackUses}, {Key: "updates", Value: bson.A{bson.D{{Key: "q", Value: bson.D{{Key: "_id", Value: "lit:evaluate:v1"}}}}}}}, true},
		{"_id simples em coleção sem chave composta", "find", bson.D{{Key: "find", Value: CollLiteracyPacks}, {Key: "filter", Value: bson.D{{Key: "_id", Value: "sch_a|x"}}}}, true},
	}
	for _, c := range cases {
		if _, bad := checkCommand(c.cmdName, raw(t, c.cmd)); bad != c.bad {
			t.Errorf("%s: violação=%v, quer %v", c.name, bad, c.bad)
		}
	}
}

func TestCrossTenantContext(t *testing.T) {
	if isCrossTenant(context.Background()) {
		t.Fatal("contexto comum não é cross-tenant")
	}
	if !isCrossTenant(CrossTenant(context.Background(), "job de purga")) {
		t.Fatal("marcado com motivo é cross-tenant")
	}
	if isCrossTenant(CrossTenant(context.Background(), "  ")) {
		t.Fatal("sem motivo não vale")
	}
}
