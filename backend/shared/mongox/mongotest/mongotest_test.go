package mongotest

import (
	"context"
	"regexp"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var validName = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

func TestDBName(t *testing.T) {
	cases := []string{
		"TestX",
		"TestSeed/roda_3_vezes",
		"TestÁcento com espaço/sub.teste-1",
		strings.Repeat("TestMuitoLongo", 20),
	}
	seen := map[string]bool{}
	for _, in := range cases {
		name := DBName(in)
		if !strings.HasPrefix(name, Prefix) {
			t.Errorf("%q sem prefixo", name)
		}
		if len(name) > maxDBName {
			t.Errorf("%q tem %d bytes, máximo %d", name, len(name), maxDBName)
		}
		if !validName.MatchString(name) {
			t.Errorf("%q tem caractere inválido para nome de banco", name)
		}
		if seen[name] {
			t.Errorf("%q repetido", name)
		}
		seen[name] = true
	}
	if DBName("TestX") == DBName("TestX") {
		t.Error("o mesmo teste deveria ganhar bancos distintos")
	}
}

func TestDropRefusesForeignDatabase(t *testing.T) {
	// mongo.Connect não abre conexão até a primeira operação: roda sem Mongo.
	client, err := mongo.Connect(options.Client().ApplyURI("mongodb://127.0.0.1:1"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Disconnect(context.Background()) }()
	defer func() {
		if recover() == nil {
			t.Fatal("drop deveria recusar banco sem prefixo")
		}
	}()
	_ = drop(context.Background(), client.Database("didax_v3"))
}

func TestIntegrationDatabaseIsDroppedAfterTest(t *testing.T) {
	client := Client(t)
	ctx := context.Background()
	var name string

	t.Run("cria", func(t *testing.T) {
		db := Database(t)
		name = db.Name()
		if _, err := db.Collection("x").InsertOne(ctx, bson.M{"a": 1}); err != nil {
			t.Fatal(err)
		}
	})

	names, err := client.ListDatabaseNames(ctx, bson.M{"name": name})
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 0 {
		t.Fatalf("banco %s continua existindo depois do teste", name)
	}
}
