package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Trava de banco local (T-14): ENV=local só aceita o Mongo do Didax em localhost.
func TestLocalMongoLock(t *testing.T) {
	cases := []struct {
		uri, port string
		ok        bool
	}{
		{"mongodb://didax:didax-dev@localhost:27028/?authSource=admin", "", true},
		{"mongodb://127.0.0.1:27028", "", true},
		{"mongodb://[::1]:27028", "", true},
		{"mongodb://localhost:27028,127.0.0.1:27028/?replicaSet=rs", "", true},
		{"mongodb://didax:didax-dev@localhost:27017/?authSource=admin", "", false}, // Mongo da Educbank
		{"mongodb://localhost", "", false},                                         // sem porta = 27017
		{"mongodb+srv://user:pw@cluster0.ggtujfx.mongodb.net", "", false},          // Atlas
		{"mongodb://db.example.com:27028", "", false},
		{"mongodb://localhost:27028,db.example.com:27028", "", false},
		{"mongodb://localhost:27099", "27099", true}, // porta própria declarada
		{"mongodb://localhost:27028", "27099", false},
	}
	for _, c := range cases {
		env := with(minimal(), "MONGO_URI", c.uri)
		if c.port != "" {
			env["MONGO_LOCAL_PORT"] = c.port
		}
		_, err := Load(func(k string) string { return env[k] })
		if c.ok && err != nil {
			t.Errorf("%s (porta %s): %v", c.uri, c.port, err)
		}
		if !c.ok && (err == nil || !strings.Contains(err.Error(), "ENV=local")) {
			t.Errorf("%s (porta %s): erro = %v, quero recusa com ENV=local", c.uri, c.port, err)
		}
	}
	// A trava é só para ENV=local: test e production aceitam outros hosts.
	for _, e := range []string{"test"} {
		env := with(minimal(), "ENV", e, "MONGO_URI", "mongodb+srv://cluster0.example.net")
		if _, err := Load(func(k string) string { return env[k] }); err != nil {
			t.Errorf("ENV=%s com Atlas: %v", e, err)
		}
	}
	env := with(minimal(), "MONGO_LOCAL_PORT", "abc")
	if _, err := Load(func(k string) string { return env[k] }); err == nil || !strings.Contains(err.Error(), "MONGO_LOCAL_PORT") {
		t.Errorf("MONGO_LOCAL_PORT inválida: %v", err)
	}
}

func writeFile(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "arquivo-env")
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestWithDotEnv(t *testing.T) {
	path := writeFile(t, `# comentário
ENV=local

MONGO_URI = "mongodb://localhost:27028"
export PORT=9000
MONGO_DB='didax'
SEGREDO=abc=def
VAZIA=
`)
	process := map[string]string{"PORT": "8090", "MONGO_DB": ""}
	get, err := WithDotEnv(path, func(k string) string { return process[k] })
	if err != nil {
		t.Fatal(err)
	}
	for k, want := range map[string]string{
		"ENV":       "local",
		"MONGO_URI": "mongodb://localhost:27028", // aspas removidas, espaços em volta do = tolerados
		"PORT":      "8090",                      // o ambiente vence o arquivo
		"MONGO_DB":  "didax",                     // vazio no ambiente: vale o arquivo
		"SEGREDO":   "abc=def",                   // só o primeiro = separa
		"VAZIA":     "",
		"AUSENTE":   "",
	} {
		if got := get(k); got != want {
			t.Errorf("%s = %q, quero %q", k, got, want)
		}
	}
}

func TestWithDotEnvMissingFileIsEnvironment(t *testing.T) {
	get, err := WithDotEnv(filepath.Join(t.TempDir(), "nao-existe"), func(k string) string { return "do-ambiente" })
	if err != nil || get("X") != "do-ambiente" {
		t.Fatalf("get=%q err=%v", get("X"), err)
	}
}

// Linha mal formada: erro com o número da linha, nunca com o conteúdo (pode ser segredo).
func TestWithDotEnvBadLineHidesContent(t *testing.T) {
	path := writeFile(t, "OK=1\nsk-ant-chave-secreta\n")
	_, err := WithDotEnv(path, func(string) string { return "" })
	if err == nil || !strings.Contains(err.Error(), "linha 2") || strings.Contains(err.Error(), "secreta") {
		t.Fatalf("erro = %v", err)
	}
}

func TestWithDotEnvUnreadable(t *testing.T) {
	if _, err := WithDotEnv(t.TempDir(), func(string) string { return "" }); err == nil {
		t.Fatal("diretório no lugar do arquivo deveria falhar")
	}
}
