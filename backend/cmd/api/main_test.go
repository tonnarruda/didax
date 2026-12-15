package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/shared/mongox/mongotest"
)

// lockedBuffer evita corrida entre o log do servidor e a leitura do teste.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func envOf(kv map[string]string) func(string) string { return func(k string) string { return kv[k] } }

func noEnvFile(t *testing.T) []string {
	return []string{"-env-file", filepath.Join(t.TempDir(), "sem-arquivo")}
}

// --- AC-11: o processo sai com código ≠ 0 citando BR-10 -----------------------------

// TestHelperProcess é o main de verdade, executado num processo filho por TestAC11.
func TestHelperProcess(t *testing.T) {
	if os.Getenv("DIDAX_HELPER_MAIN") != "1" {
		t.Skip("só roda como processo filho")
	}
	os.Args = []string{"api", "-env-file", os.Getenv("DIDAX_HELPER_ENV_FILE")}
	main()
}

func TestAC11ProductionWithDevAuthExits(t *testing.T) {
	cmd := exec.Command(os.Args[0], "-test.run=^TestHelperProcess$")
	cmd.Env = []string{
		"DIDAX_HELPER_MAIN=1",
		"DIDAX_HELPER_ENV_FILE=" + filepath.Join(t.TempDir(), "sem-arquivo"),
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + os.Getenv("HOME"),
		"ENV=production",
		"AUTH_MODE=dev",
		"MONGO_URI=mongodb://127.0.0.1:1",
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err := cmd.Run()
	exit, ok := err.(*exec.ExitError)
	if !ok {
		t.Fatalf("processo não saiu com erro: %v\nstderr: %s", err, stderr.String())
	}
	if exit.ExitCode() != exitConfig {
		t.Fatalf("código de saída %d, quero %d\nstderr: %s", exit.ExitCode(), exitConfig, stderr.String())
	}
	if !strings.Contains(stderr.String(), "BR-10") || !strings.Contains(stderr.String(), "AUTH_MODE=dev é proibido com ENV=production") {
		t.Fatalf("mensagem sem BR-10: %s", stderr.String())
	}
}

// --- configuração ----------------------------------------------------------------------

func TestRunConfigErrors(t *testing.T) {
	ctx := context.Background()
	var out lockedBuffer
	if code := run(ctx, []string{"-flag-inexistente"}, envOf(nil), &out, nil); code != exitConfig {
		t.Errorf("flag inválida: %d", code)
	}
	if code := run(ctx, noEnvFile(t), envOf(nil), &out, nil); code != exitConfig || !strings.Contains(out.String(), "ENV é obrigatória") {
		t.Errorf("sem ENV: %d %s", code, out.String())
	}

	bad := filepath.Join(t.TempDir(), "env")
	if err := os.WriteFile(bad, []byte("linha-sem-igual\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code := run(ctx, []string{"-env-file", bad}, envOf(nil), &out, nil); code != exitConfig {
		t.Errorf(".env mal formado: %d", code)
	}
}

// Trava de banco local: ENV=local apontando para a porta da Educbank não chega a conectar.
func TestRunLocalLockBlocksBoot(t *testing.T) {
	var out lockedBuffer
	env := map[string]string{"ENV": "local", "MONGO_URI": "mongodb://didax:didax-dev@localhost:27017/?authSource=admin"}
	start := time.Now()
	if code := run(context.Background(), noEnvFile(t), envOf(env), &out, nil); code != exitConfig {
		t.Fatalf("código %d: %s", code, out.String())
	}
	if !strings.Contains(out.String(), "localhost:27028") || strings.Contains(out.String(), "didax-dev") {
		t.Fatalf("mensagem: %s", out.String())
	}
	if time.Since(start) > 2*time.Second {
		t.Fatal("a trava deveria recusar antes de tentar conectar")
	}
}

// O .env é lido, e o ambiente vence o arquivo.
func TestRunReadsEnvFile(t *testing.T) {
	f := filepath.Join(t.TempDir(), "env")
	if err := os.WriteFile(f, []byte("ENV=production\nMONGO_URI=mongodb://127.0.0.1:1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out lockedBuffer
	// Do arquivo: ENV=production + AUTH_MODE padrão dev → BR-10.
	if code := run(context.Background(), []string{"-env-file", f}, envOf(nil), &out, nil); code != exitConfig || !strings.Contains(out.String(), "BR-10") {
		t.Fatalf("arquivo não lido: %d %s", code, out.String())
	}
}

func TestRunMongoUnreachable(t *testing.T) {
	var out lockedBuffer
	env := map[string]string{"ENV": "test", "MONGO_URI": "mongodb://127.0.0.1:1"}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	if code := run(ctx, noEnvFile(t), envOf(env), &out, nil); code != exitRuntime {
		t.Fatalf("código %d: %s", code, out.String())
	}
	if !strings.Contains(out.String(), "falha ao conectar no MongoDB") {
		t.Fatalf("log: %s", out.String())
	}
}

// --- integração -------------------------------------------------------------------------

func integrationEnv(t *testing.T) map[string]string {
	t.Helper()
	uri := mongotest.URI(t)
	db := mongotest.Database(t)
	return map[string]string{"ENV": "test", "MONGO_URI": uri, "MONGO_DB": db.Name(), "LOG_LEVEL": "warn"}
}

// -seed-only: grava o catálogo e sai; a 2ª vez não insere nada.
func TestIntegrationSeedOnly(t *testing.T) {
	env := integrationEnv(t)
	args := append([]string{"-seed-only"}, noEnvFile(t)...)
	for i, want := range []string{
		"17 séries, 15 disciplinas, 122 entradas de matriz, 1580 habilidades inseridas",
		"0 séries, 0 disciplinas, 0 entradas de matriz, 0 habilidades inseridas",
	} {
		var out lockedBuffer
		if code := run(context.Background(), args, envOf(env), &out, nil); code != exitOK {
			t.Fatalf("execução %d: código %d\n%s", i+1, code, out.String())
		}
		if !strings.Contains(out.String(), want) {
			t.Fatalf("execução %d: %s", i+1, out.String())
		}
	}
}

// API no ar: healthz, catálogo pela API, 401 sem cabeçalho e desligamento gracioso.
func TestIntegrationServeAndShutdown(t *testing.T) {
	env := integrationEnv(t)
	env["PORT"] = strconv.Itoa(freePort(t))
	env["LOG_LEVEL"] = "info" // o teste confere a linha "desligando", que é info

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	addrCh := make(chan string, 1)
	done := make(chan int, 1)
	var out lockedBuffer
	go func() { done <- run(ctx, noEnvFile(t), envOf(env), &out, func(a string) { addrCh <- a }) }()

	var base string
	select {
	case a := <-addrCh:
		base = "http://127.0.0.1:" + a[strings.LastIndex(a, ":")+1:]
	case code := <-done:
		t.Fatalf("API saiu antes de subir: %d\n%s", code, out.String())
	case <-time.After(60 * time.Second):
		t.Fatalf("API não subiu\n%s", out.String())
	}

	get := func(path string, user bool) (int, []byte) {
		req, _ := http.NewRequest("GET", base+path, nil)
		if user {
			req.Header.Set("X-Dev-User-Id", "u1")
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var b bytes.Buffer
		_, _ = b.ReadFrom(res.Body)
		return res.StatusCode, b.Bytes()
	}

	if code, body := get("/api/v1/healthz", false); code != 200 || strings.TrimSpace(string(body)) != `{"status":"ok"}` {
		t.Fatalf("healthz: %d %s", code, body)
	}
	code, body := get("/api/v1/curriculum/grade-levels", true)
	var list struct{ Items []json.RawMessage }
	if code != 200 || json.Unmarshal(body, &list) != nil || len(list.Items) != 17 {
		t.Fatalf("séries: %d %d itens", code, len(list.Items))
	}
	if code, _ := get("/api/v1/curriculum/grade-levels", false); code != 401 {
		t.Fatalf("sem cabeçalho: %d", code)
	}

	cancel()
	select {
	case code := <-done:
		if code != exitOK {
			t.Fatalf("desligamento: código %d\n%s", code, out.String())
		}
	case <-time.After(shutdownTimeout + 5*time.Second):
		t.Fatal("API não desligou")
	}
	if !strings.Contains(out.String(), "desligando") {
		t.Fatalf("log sem desligamento: %s", out.String())
	}
}

func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

// --- SPEC-002 AC-35: produção recusa configuração de autenticação incompleta -------

func edPEM(t *testing.T) string {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
}

func TestAC35ProductionAuthConfig(t *testing.T) {
	key := edPEM(t)
	base := map[string]string{
		"ENV": "production", "AUTH_MODE": "jwt", "MONGO_URI": "mongodb+srv://u:p@cluster0.example.net",
		"JWT_PRIVATE_KEY": key, "APP_BASE_URL": "https://didax-app.vercel.app",
	}
	cases := []struct {
		name string
		edit func(map[string]string)
		want string
	}{
		{"sem chave", func(e map[string]string) { delete(e, "JWT_PRIVATE_KEY") }, "JWT_PRIVATE_KEY"},
		{"chave inválida", func(e map[string]string) { e["JWT_PRIVATE_KEY"] = "nao-e-pem" }, "JWT_PRIVATE_KEY"},
		{"sem APP_BASE_URL", func(e map[string]string) { delete(e, "APP_BASE_URL") }, "APP_BASE_URL"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			env := map[string]string{}
			for k, v := range base {
				env[k] = v
			}
			c.edit(env)
			var out lockedBuffer
			start := time.Now()
			if code := run(context.Background(), noEnvFile(t), envOf(env), &out, nil); code != exitConfig {
				t.Fatalf("código %d: %s", code, out.String())
			}
			if !strings.Contains(out.String(), c.want) || strings.Contains(out.String(), "-----BEGIN") {
				t.Fatalf("mensagem: %s", out.String())
			}
			if time.Since(start) > 2*time.Second {
				t.Fatal("deveria recusar antes de conectar ao banco")
			}
		})
	}
}

// Até a T-11, AUTH_MODE=jwt válido recusa subir em vez de cair no autenticador por cabeçalhos.
func TestJWTModeNotYetMounted(t *testing.T) {
	env := map[string]string{"ENV": "local", "AUTH_MODE": "jwt", "JWT_PRIVATE_KEY": edPEM(t),
		"MONGO_URI": "mongodb://didax:didax-dev@localhost:27028/?authSource=admin"}
	var out lockedBuffer
	if code := run(context.Background(), noEnvFile(t), envOf(env), &out, nil); code != exitConfig || !strings.Contains(out.String(), "SPEC-002 T-11") {
		t.Fatalf("código %d: %s", code, out.String())
	}
}
