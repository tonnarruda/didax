package mongox_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/mongox"
	"github.com/tonnarruda/didax/backend/shared/mongox/mongotest"
)

// --- unidade ------------------------------------------------------------------

func TestTranslateUnit(t *testing.T) {
	dup := mongo.WriteException{WriteErrors: []mongo.WriteError{{Code: 11000, Message: "E11000 duplicate key curr_subjects"}}}
	domain := errs.NewInvalid("code", errs.ReasonInvalid)
	other := errors.New("socket fechado")

	cases := []struct {
		name string
		in   error
		kind errs.Kind
		same bool // deve devolver o próprio erro de entrada
	}{
		{"chave duplicada", dup, errs.Conflict, false},
		{"chave duplicada embrulhada", fmt.Errorf("upsert: %w", dup), errs.Conflict, false},
		{"sem documentos", mongo.ErrNoDocuments, errs.NotFound, false},
		{"sem documentos embrulhado", fmt.Errorf("find: %w", mongo.ErrNoDocuments), errs.NotFound, false},
		{"erro de domínio passa direto", domain, errs.Invalid, true},
		{"outro erro passa direto", other, errs.Internal, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := mongox.Translate(c.in)
			if k := errs.KindOf(got); k != c.kind {
				t.Fatalf("Kind = %v, quero %v (%v)", k, c.kind, got)
			}
			if c.same && got != c.in {
				t.Fatalf("Translate trocou o erro: %v", got)
			}
			if !c.same {
				// mongo.WriteException tem slice: não é comparável, então errors.Is
				// não serve; a causa é conferida pelo tipo.
				var we mongo.WriteException
				if !errors.Is(got, mongo.ErrNoDocuments) && !errors.As(got, &we) {
					t.Fatalf("causa perdida: %v", got)
				}
			}
		})
	}
	if mongox.Translate(nil) != nil {
		t.Fatal("Translate(nil) deveria ser nil")
	}
}

// BR-03: a mensagem do driver não vira mensagem do erro de domínio.
func TestTranslateKeepsDriverMessageOutOfMessage(t *testing.T) {
	dup := mongo.WriteException{WriteErrors: []mongo.WriteError{{Code: 11000, Message: "E11000 curr_subjects"}}}
	e, _ := errs.As(mongox.Translate(dup))
	if e.Message != "" {
		t.Fatalf("Message = %q, quero vazia (a causa fica só no log)", e.Message)
	}
}

func TestConnectEmptyURI(t *testing.T) {
	if _, err := mongox.Connect(context.Background(), ""); err == nil {
		t.Fatal("Connect com URI vazia deveria falhar")
	}
}

func TestConnectInvalidURI(t *testing.T) {
	if _, err := mongox.Connect(context.Background(), "http://não-é-mongo"); err == nil {
		t.Fatal("Connect com esquema inválido deveria falhar")
	}
}

func TestConnectUnreachableRespectsDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	start := time.Now()
	// Porta 1 em loopback: ninguém escuta.
	_, err := mongox.Connect(ctx, "mongodb://127.0.0.1:1/?connectTimeoutMS=200")
	if err == nil {
		t.Fatal("Connect deveria falhar sem servidor")
	}
	if d := time.Since(start); d > 3*time.Second {
		t.Fatalf("Connect ignorou o prazo do ctx: levou %v", d)
	}
}

// --- integração -----------------------------------------------------------------

func TestIntegrationConnectAndPing(t *testing.T) {
	client := mongotest.Client(t)
	if err := mongox.Ping(context.Background(), client, 2*time.Second); err != nil {
		t.Fatalf("Ping: %v", err)
	}
}

// T-05: inserção duplicada num índice único → errs.Conflict.
func TestIntegrationDuplicateKeyIsConflict(t *testing.T) {
	db := mongotest.Database(t)
	ctx := context.Background()
	coll := db.Collection("curr_subjects")

	unique := []mongo.IndexModel{{Keys: bson.D{{Key: "code", Value: 1}}, Options: options.Index().SetUnique(true)}}
	if err := mongox.EnsureIndexes(ctx, coll, unique); err != nil {
		t.Fatalf("EnsureIndexes: %v", err)
	}
	if _, err := coll.InsertOne(ctx, bson.M{"code": "MAT"}); err != nil {
		t.Fatalf("1ª inserção: %v", err)
	}
	_, err := coll.InsertOne(ctx, bson.M{"code": "MAT"})
	if got := mongox.Translate(err); !errs.Is(got, errs.Conflict) {
		t.Fatalf("2ª inserção: Translate = %v, quero Conflict", got)
	}

	// Upsert que colide no índice único também é conflito.
	if _, err := coll.InsertOne(ctx, bson.M{"code": "POR"}); err != nil {
		t.Fatal(err)
	}
	_, err = coll.UpdateOne(ctx, bson.M{"code": "POR"}, bson.M{"$set": bson.M{"code": "MAT"}})
	if got := mongox.Translate(err); !errs.Is(got, errs.Conflict) {
		t.Fatalf("update para código existente: Translate = %v, quero Conflict", got)
	}
}

// T-05: FindOne sem resultado → errs.NotFound.
func TestIntegrationFindOneEmptyIsNotFound(t *testing.T) {
	db := mongotest.Database(t)
	err := db.Collection("curr_subjects").FindOne(context.Background(), bson.M{"code": "XYZ"}).Err()
	if got := mongox.Translate(err); !errs.Is(got, errs.NotFound) {
		t.Fatalf("Translate = %v, quero NotFound", got)
	}
}

func TestIntegrationEnsureIndexesIsIdempotent(t *testing.T) {
	db := mongotest.Database(t)
	ctx := context.Background()
	coll := db.Collection("curr_grade_levels")
	models := []mongo.IndexModel{
		{Keys: bson.D{{Key: "code", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "isActive", Value: 1}, {Key: "sortOrder", Value: 1}}},
	}
	for i := range 3 {
		if err := mongox.EnsureIndexes(ctx, coll, models); err != nil {
			t.Fatalf("execução %d: %v", i+1, err)
		}
	}
	var specs []bson.M
	cur, err := coll.Indexes().List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := cur.All(ctx, &specs); err != nil {
		t.Fatal(err)
	}
	if len(specs) != 3 { // _id + 2
		t.Fatalf("%d índices, quero 3: %v", len(specs), specs)
	}
	if err := mongox.EnsureIndexes(ctx, coll, nil); err != nil {
		t.Fatalf("lista vazia: %v", err)
	}
}

// Índice existente com definição diferente faz o boot falhar.
func TestIntegrationEnsureIndexesConflictingDefinitionFails(t *testing.T) {
	db := mongotest.Database(t)
	ctx := context.Background()
	coll := db.Collection("curr_subjects")
	plain := []mongo.IndexModel{{Keys: bson.D{{Key: "code", Value: 1}}, Options: options.Index().SetName("code_1")}}
	if err := mongox.EnsureIndexes(ctx, coll, plain); err != nil {
		t.Fatal(err)
	}
	unique := []mongo.IndexModel{{Keys: bson.D{{Key: "code", Value: 1}}, Options: options.Index().SetName("code_1").SetUnique(true)}}
	if err := mongox.EnsureIndexes(ctx, coll, unique); err == nil {
		t.Fatal("deveria falhar: índice code_1 existe sem unique")
	}
}

func TestIntegrationEnsureIndexesRespectsDeadline(t *testing.T) {
	db := mongotest.Database(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	models := []mongo.IndexModel{{Keys: bson.D{{Key: "code", Value: 1}}}}
	if err := mongox.EnsureIndexes(ctx, db.Collection("curr_subjects"), models); err == nil {
		t.Fatal("deveria falhar com contexto cancelado")
	}
}
