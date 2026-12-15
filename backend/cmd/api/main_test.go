package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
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

	"go.mongodb.org/mongo-driver/v2/bson"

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
	return map[string]string{"ENV": "test", "MONGO_URI": uri, "MONGO_DB": db.Name(), "LOG_LEVEL": "warn", "BCRYPT_COST": "10"}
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
		"JWT_PRIVATE_KEY": key, "APP_BASE_URL": "https://didax-app.vercel.app", "ANTHROPIC_API_KEY": "sk-teste",
	}
	cases := []struct {
		name string
		edit func(map[string]string)
		want string
	}{
		{"sem chave", func(e map[string]string) { delete(e, "JWT_PRIVATE_KEY") }, "JWT_PRIVATE_KEY"},
		{"chave inválida", func(e map[string]string) { e["JWT_PRIVATE_KEY"] = "nao-e-pem" }, "JWT_PRIVATE_KEY"},
		{"sem APP_BASE_URL", func(e map[string]string) { delete(e, "APP_BASE_URL") }, "APP_BASE_URL"},
		{"sem chave da Anthropic (SPEC-004)", func(e map[string]string) { delete(e, "ANTHROPIC_API_KEY") }, "ANTHROPIC_API_KEY"},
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

// --- SPEC-002 T-11 ----------------------------------------------------------------------

const adminPw = "Senha-forte-do-admin-1"

func adminArgs(t *testing.T, extra ...string) []string {
	return append(append([]string{"-create-platform-admin", "-email", "ops@didax.com.br", "-name", "Ops Didax"}, noEnvFile(t)...), extra...)
}

// AC-33: o comando cria uma vez, depois só confirma; senha nunca na saída.
func TestIntegrationAC33CreatePlatformAdmin(t *testing.T) {
	env := integrationEnv(t)
	env["LOG_LEVEL"] = "debug"

	var noPw lockedBuffer
	if code := run(context.Background(), adminArgs(t), envOf(env), &noPw, nil); code != exitConfig || !strings.Contains(noPw.String(), "PASSWORD_BACKOFFICE") {
		t.Fatalf("sem a variável: %d %s", code, noPw.String())
	}
	env["PASSWORD_BACKOFFICE"] = "curta"
	var weak lockedBuffer
	if code := run(context.Background(), adminArgs(t), envOf(env), &weak, nil); code != exitConfig {
		t.Fatalf("senha fraca: %d %s", code, weak.String())
	}

	env["PASSWORD_BACKOFFICE"] = adminPw
	for i, want := range []string{"platform admin criado: usuário ops.didax", "platform admin atualizado: usuário ops.didax"} {
		var out lockedBuffer
		if code := run(context.Background(), adminArgs(t), envOf(env), &out, nil); code != exitOK || !strings.Contains(out.String(), want) {
			t.Fatalf("execução %d: %d %s", i+1, code, out.String())
		}
		if strings.Contains(out.String(), adminPw) || strings.Contains(out.String(), "ops@didax.com.br") {
			t.Fatalf("execução %d vazou senha ou e-mail completo: %s", i+1, out.String())
		}
	}
	// Outra variável pelo -password-env.
	env["OUTRA_SENHA"] = "Senha-da-outra-var-1"
	var other lockedBuffer
	if code := run(context.Background(), adminArgs(t, "-password-env", "OUTRA_SENHA", "-reset-password"), envOf(env), &other, nil); code != exitOK {
		t.Fatalf("-password-env: %d %s", code, other.String())
	}
}

// A API sobe em AUTH_MODE=jwt: login de verdade, Bearer no catálogo, X-Dev-* recusado.
func TestIntegrationServeJWT(t *testing.T) {
	env := integrationEnv(t)
	env["PASSWORD_BACKOFFICE"] = adminPw
	var setup lockedBuffer
	if code := run(context.Background(), adminArgs(t), envOf(env), &setup, nil); code != exitOK {
		t.Fatalf("criar admin: %s", setup.String())
	}
	env["AUTH_MODE"], env["JWT_PRIVATE_KEY"], env["PORT"] = "jwt", edPEM(t), strconv.Itoa(freePort(t))
	env["LOG_LEVEL"] = "info" // o teste confere a linha de boot, que é info

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	addrCh, done := make(chan string, 1), make(chan int, 1)
	var out lockedBuffer
	go func() { done <- run(ctx, noEnvFile(t), envOf(env), &out, func(a string) { addrCh <- a }) }()
	var base string
	select {
	case a := <-addrCh:
		base = "http://127.0.0.1:" + a[strings.LastIndex(a, ":")+1:]
	case code := <-done:
		t.Fatalf("API saiu: %d %s", code, out.String())
	case <-time.After(60 * time.Second):
		t.Fatal("API não subiu")
	}

	call := func(method, path, body string, headers map[string]string) (int, map[string]any) {
		var r io.Reader
		if body != "" {
			r = strings.NewReader(body)
		}
		req, _ := http.NewRequest(method, base+path, r)
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var m map[string]any
		_ = json.NewDecoder(res.Body).Decode(&m)
		return res.StatusCode, m
	}
	code, login := call("POST", "/api/v1/auth/login", `{"login":"ops.didax","password":"`+adminPw+`"}`, nil)
	if code != 200 {
		t.Fatalf("login: %d %v", code, login)
	}
	bearer := map[string]string{"Authorization": "Bearer " + login["token"].(string)}
	if code, me := call("GET", "/api/v1/auth/me", "", bearer); code != 200 || me["user"].(map[string]any)["isPlatformAdmin"] != true {
		t.Fatalf("me: %d %v", code, me)
	}
	if code, list := call("GET", "/api/v1/curriculum/grade-levels", "", bearer); code != 200 || len(list["items"].([]any)) != 17 {
		t.Fatalf("catálogo com Bearer: %d", code)
	}
	if code, _ := call("GET", "/api/v1/curriculum/grade-levels", "", map[string]string{"X-Dev-User-Id": "u1"}); code != 401 {
		t.Fatalf("X-Dev-* em modo jwt deveria ser recusado: %d", code)
	}
	if code, _ := call("GET", "/api/v1/schools/current/members", "", bearer); code != 422 {
		t.Fatalf("rota da escola sem X-School-Id: %d", code)
	}
	// Com o verificador ligado, escola sem vínculo dá 403 (sem ele, daria 422).
	school := map[string]string{"Authorization": bearer["Authorization"], "X-School-Id": "507f1f77bcf86cd799439011"}
	if code, _ := call("GET", "/api/v1/schools/current/members", "", school); code != 403 {
		t.Fatalf("escola sem vínculo em modo jwt: %d", code)
	}
	cancel()
	if code := <-done; code != exitOK {
		t.Fatalf("desligamento: %d", code)
	}
	if !strings.Contains(out.String(), `"auth_mode":"jwt"`) {
		t.Fatalf("log de boot sem auth_mode: %s", out.String())
	}
}

// SPEC-003 T-12: o processo de verdade monta escola e billing, publica no boot o
// SchoolCreated que ficou pendente (BR-36) e para o despachante junto com a API.
func TestIntegrationOutboxOnBootAndRoutes(t *testing.T) {
	uri := mongotest.URI(t)
	db := mongotest.Database(t)
	env := map[string]string{"ENV": "test", "MONGO_URI": uri, "MONGO_DB": db.Name(), "LOG_LEVEL": "info", "BCRYPT_COST": "10",
		"PORT": strconv.Itoa(freePort(t))}

	// Escola gravada com o evento pendente, como se a API tivesse caído antes de publicar.
	schoolID := bson.NewObjectID()
	payload := fmt.Sprintf(`{"schoolId":%q,"schoolName":"Escola X","createdByUserId":%q,"initialAcademicYear":2026,"teacherSeats":4,"planCode":"PADRAO"}`,
		schoolID.Hex(), bson.NewObjectID().Hex())
	now := time.Now().UTC()
	if _, err := db.Collection("sch_schools").InsertOne(context.Background(), bson.M{
		"_id": schoolID, "name": "Escola X", "searchName": "escola x", "status": "ACTIVE", "createdBy": "ops", "createdAt": now, "updatedAt": now,
		"outbox": bson.A{bson.M{"eventId": bson.NewObjectID().Hex(), "type": "SchoolCreated", "payload": payload, "createdAt": now, "pending": true, "attempts": 0}},
	}); err != nil {
		t.Fatal(err)
	}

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

	// O despachante roda no boot: a assinatura aparece sem nenhum pedido HTTP.
	deadline := time.Now().Add(10 * time.Second)
	for {
		n, err := db.Collection("bill_subscriptions").CountDocuments(context.Background(), bson.M{"schoolId": schoolID, "teacherSeats": 4})
		if err == nil && n == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("assinatura não criada no boot\n%s", out.String())
		}
		time.Sleep(50 * time.Millisecond)
	}

	// Rotas da escola e do billing montadas (modo dev, platform admin).
	get := func(path string) int {
		req, _ := http.NewRequest("GET", base+path, nil)
		req.Header.Set("X-Dev-User-Id", bson.NewObjectID().Hex())
		req.Header.Set("X-Dev-Platform-Admin", "true")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	if code := get("/api/v1/backoffice/schools"); code != 200 {
		t.Fatalf("listagem de escolas: %d", code)
	}
	if code := get("/api/v1/backoffice/schools/" + schoolID.Hex() + "/subscription"); code != 200 {
		t.Fatalf("assinatura: %d", code)
	}

	cancel()
	select {
	case code := <-done:
		if code != exitOK {
			t.Fatalf("desligamento: código %d\n%s", code, out.String())
		}
	case <-time.After(shutdownTimeout + 5*time.Second):
		t.Fatal("API não desligou (despachante preso?)")
	}
}

// Seed do backoffice no boot: cria na 1ª subida, não troca a senha depois,
// pula sem senha e recusa senha fraca; a senha nunca aparece na saída.
func TestIntegrationBootSeedsBackoffice(t *testing.T) {
	env := integrationEnv(t)
	env["LOG_LEVEL"] = "debug"
	args := append([]string{"-seed-only"}, noEnvFile(t)...)

	var skip lockedBuffer
	if code := run(context.Background(), args, envOf(env), &skip, nil); code != exitOK || !strings.Contains(skip.String(), "seed do backoffice pulado") {
		t.Fatalf("sem senha: %d %s", code, skip.String())
	}
	env["PASSWORD_BACKOFFICE"] = "curta"
	var weak lockedBuffer
	if code := run(context.Background(), args, envOf(env), &weak, nil); code != exitConfig {
		t.Fatalf("senha fraca: %d %s", code, weak.String())
	}
	env["PASSWORD_BACKOFFICE"] = adminPw
	for i, created := range []string{`"created":true`, `"created":false`} {
		var out lockedBuffer
		if code := run(context.Background(), args, envOf(env), &out, nil); code != exitOK ||
			!strings.Contains(out.String(), created) || !strings.Contains(out.String(), `"username":"operacao.didax"`) {
			t.Fatalf("execução %d: %d %s", i+1, code, out.String())
		}
		if strings.Contains(out.String(), adminPw) {
			t.Fatalf("execução %d vazou a senha", i+1)
		}
	}
	// Senha nova no ambiente não troca a de quem já existe: a antiga continua valendo.
	env["PASSWORD_BACKOFFICE"] = "Outra-senha-forte-2"
	var again lockedBuffer
	if code := run(context.Background(), args, envOf(env), &again, nil); code != exitOK || !strings.Contains(again.String(), `"created":false`) {
		t.Fatalf("senha trocada no ambiente: %d %s", code, again.String())
	}
}

// -env-file com lista: o ambiente vence, depois o 1º arquivo, depois o 2º; arquivo ausente é ignorado.
func TestRunReadsEnvFileList(t *testing.T) {
	dir := t.TempDir()
	first, second := filepath.Join(dir, "backend.env"), filepath.Join(dir, "raiz.env")
	if err := os.WriteFile(first, []byte("ENV=local\nPORT=notaport\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(second, []byte("PORT=9999\nMONGO_URI=mongodb://x:y@localhost:1/?authSource=admin\nLOG_LEVEL=bogus\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out lockedBuffer
	args := []string{"-env-file", first + "," + filepath.Join(dir, "nao-existe") + ", " + second}
	code := run(context.Background(), args, envOf(map[string]string{"LOG_LEVEL": "info"}), &out, nil)
	// PORT do 1º arquivo (inválida) vence a do 2º; LOG_LEVEL do ambiente vence o "bogus" do 2º.
	if code != exitConfig || !strings.Contains(out.String(), `PORT="notaport"`) || strings.Contains(out.String(), "LOG_LEVEL") {
		t.Fatalf("%d %s", code, out.String())
	}
}
