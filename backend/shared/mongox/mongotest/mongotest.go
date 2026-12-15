// Package mongotest dá a testes de integração um banco MongoDB descartável.
//
// Sem MONGO_TEST_URI o teste é pulado com t.Skip explícito (NF-04). Com ela,
// cada chamada cria um banco "didax_test_<nome>_<aleatório>" e o apaga ao fim
// do teste. Só bancos com esse prefixo são apagados: nunca o de desenvolvimento.
package mongotest

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/tonnarruda/didax/backend/shared/mongox"
)

// EnvURI é a variável que liga os testes de integração.
const EnvURI = "MONGO_TEST_URI"

// Prefix marca os bancos criados aqui; Database só apaga bancos com ele.
const Prefix = "didax_test_"

// Mongo limita nomes de banco a 63 bytes.
const maxDBName = 63

var unsafeChars = regexp.MustCompile(`[^a-zA-Z0-9_]+`)

// URI devolve MONGO_TEST_URI ou pula o teste quando ela não existe.
func URI(t testing.TB) string {
	t.Helper()
	uri := os.Getenv(EnvURI)
	if uri == "" {
		t.Skipf("teste de integração: defina %s (make test-integration)", EnvURI)
	}
	return uri
}

// Client conecta ao Mongo de teste e desconecta no fim do teste.
func Client(t testing.TB) *mongo.Client {
	t.Helper()
	uri := URI(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	client, err := mongox.Connect(ctx, uri)
	if err != nil {
		t.Fatalf("conectar ao Mongo de teste: %v", err)
	}
	t.Cleanup(func() { _ = client.Disconnect(context.Background()) })
	return client
}

// Database cria um banco descartável e o apaga no fim do teste.
func Database(t testing.TB) *mongo.Database {
	t.Helper()
	client := Client(t)
	name := DBName(t.Name())
	db := client.Database(name)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := drop(ctx, db); err != nil {
			t.Errorf("apagar banco de teste %s: %v", name, err)
		}
	})
	return db
}

// DBName monta um nome de banco único e válido a partir do nome do teste.
func DBName(testName string) string {
	slug := strings.Trim(unsafeChars.ReplaceAllString(testName, "_"), "_")
	suffix := "_" + randomHex(4)
	if room := maxDBName - len(Prefix) - len(suffix); len(slug) > room {
		slug = slug[:room]
	}
	return Prefix + slug + suffix
}

func drop(ctx context.Context, db *mongo.Database) error {
	if !strings.HasPrefix(db.Name(), Prefix) {
		// Defesa contra uso indevido: este pacote só apaga o que ele criou.
		panic("mongotest: recusando apagar banco sem prefixo " + Prefix + ": " + db.Name())
	}
	return db.Drop(ctx)
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}
