package main

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/analytics"
	"github.com/tonnarruda/didax/backend/internal/adapters/localstore"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	appfluency "github.com/tonnarruda/didax/backend/internal/app/fluency"
	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/config"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/edjwt"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func testLog() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestBuildAIRequiresClaude(t *testing.T) {
	_, err := buildAI(config.Config{AIProvider: "fake"}, testLog())
	if err == nil || !strings.Contains(err.Error(), "claude") {
		t.Fatalf("err = %v", err)
	}
	got, err := buildAI(config.Config{
		AIProvider: config.AIClaude, AIModel: "m", AIEffort: "low",
		AIMaxTokens: 2048, AITimeout: time.Second, AnthropicAPIKey: "sk-test",
	}, testLog())
	if err != nil || got == nil {
		t.Fatalf("buildAI claude = %v, %v", got, err)
	}
}

func TestBuildAuthModes(t *testing.T) {
	clock := &sys.FixedClock{T: time.Now()}
	dev, err := buildAuth(config.Config{AuthMode: config.AuthDev}, clock, testLog(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := dev.(*httpapi.DevAuth); !ok {
		t.Fatalf("dev auth type %T", dev)
	}
	_, pub, err := edjwt.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	jwt, err := buildAuth(config.Config{AuthMode: config.AuthJWT, JWTIssuer: "didax", JWTAudience: "didax-api"}, clock, testLog(), pub, nil)
	if err != nil {
		t.Fatal(err)
	}
	if jwt == nil {
		t.Fatal("jwt nil")
	}
	if _, err := buildAuth(config.Config{AuthMode: "x"}, clock, testLog(), nil, nil); err == nil {
		t.Fatal("modo inválido deveria falhar")
	}
}

func TestLoadJWTPrivateKey(t *testing.T) {
	priv, _, err := edjwt.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	pem, err := edjwt.MarshalPrivatePEM(priv)
	if err != nil {
		t.Fatal(err)
	}
	got, err := loadJWTPrivateKey(config.Config{JWTPrivateKeyPEM: pem})
	if err != nil {
		t.Fatal(err)
	}
	if !priv.Equal(got) {
		t.Fatal("chave divergente")
	}

	path := filepath.Join(t.TempDir(), "jwt.pem")
	if err := os.WriteFile(path, []byte(pem), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err = loadJWTPrivateKey(config.Config{JWTPrivateKeyFile: path})
	if err != nil {
		t.Fatal(err)
	}
	if !priv.Equal(got) {
		t.Fatal("chave do arquivo divergente")
	}
	if _, err := loadJWTPrivateKey(config.Config{JWTPrivateKeyPEM: "nope"}); err == nil {
		t.Fatal("PEM inválido deveria falhar")
	}
}

func TestLoadBNCCFromFixture(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data", "bncc.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	body := `[{"code":"EF04MA01","stage":"EF","description":"N","years":"04","component":"MA","component_name":"Matemática"}]`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	wd, _ := os.Getwd()
	t.Cleanup(func() { _ = os.Chdir(wd) })
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	cat, err := loadBNCC(testLog())
	if err != nil || cat.Len() != 1 {
		t.Fatalf("loadBNCC = %v, %v", cat, err)
	}
}

func TestLoadBNCCMissingFails(t *testing.T) {
	wd, _ := os.Getwd()
	t.Cleanup(func() { _ = os.Chdir(wd) })
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if _, err := loadBNCC(testLog()); err == nil {
		t.Fatal("esperava erro sem bncc.json")
	}
}

func TestBuildRepositoryRequiresMongoURI(t *testing.T) {
	_, _, err := buildRepository(context.Background(), config.Config{}, testLog())
	if err == nil || !strings.Contains(err.Error(), "MONGO_URI") {
		t.Fatalf("err = %v", err)
	}
}

func TestRunPurgeJobStopsOnCancel(t *testing.T) {
	repo := memrepo.New()
	svc := plans.New(repo, &ai.Fake{}, analytics.NewRecorder(), &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, plans.Options{
		Logger: testLog(),
	})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		runPurgeJob(ctx, svc, 20*time.Millisecond, testLog())
		close(done)
	}()
	time.Sleep(50 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("runPurgeJob não encerrou")
	}
}

func TestRunFluencyPipelineStopsOnCancel(t *testing.T) {
	repo := memrepo.New()
	svc := appfluency.New(appfluency.Deps{
		Repo: repo, Blobs: nil, Analyzer: appfluency.NewFakeAnalyzer(),
		Clock: &sys.FixedClock{T: time.Now()}, IDs: &sys.SeqIDGen{},
	})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		runFluencyPipeline(ctx, svc, 20*time.Millisecond, testLog())
		close(done)
	}()
	time.Sleep(50 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("runFluencyPipeline não encerrou")
	}
}

func TestRunBlobPurgeJobDeletesExpiredBlobs(t *testing.T) {
	t.Setenv("BLOB_ENCRYPTION_KEY", "")
	scans, err := localstore.NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := scans.Put(ctx, "old-scan", []byte("scan"), ""); err != nil {
		t.Fatal(err)
	}
	lastYear := time.Date(time.Now().UTC().Year()-1, 6, 1, 12, 0, 0, 0, time.UTC)
	if err := os.Chtimes(filepath.Join(scans.Root, "old-scan"), lastYear, lastYear); err != nil {
		t.Fatal(err)
	}

	runCtx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		runBlobPurgeJob(runCtx, scans, nil, 15*time.Millisecond, testLog())
		close(done)
	}()
	deadline := time.After(2 * time.Second)
	for {
		_, _, scanErr := scans.Get(ctx, "old-scan")
		if scanErr != nil {
			break
		}
		select {
		case <-deadline:
			t.Fatal("blobs expirados não foram purgados")
		case <-time.After(20 * time.Millisecond):
		}
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("runBlobPurgeJob não encerrou")
	}
}

func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	return port
}

func TestBuildRepositoryConnectsMongo(t *testing.T) {
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		uri = "mongodb://127.0.0.1:27019"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	repo, closeFn, err := buildRepository(ctx, config.Config{
		MongoURI: uri,
		MongoDB:  "didax_test_api_" + strings.ReplaceAll(t.Name(), "/", "_"),
	}, testLog())
	if err != nil {
		t.Skipf("mongodb indisponível: %v", err)
	}
	defer closeFn()
	if repo == nil {
		t.Fatal("repo nil")
	}
}

// chdirToBNCCData muda para um diretório temporário com uma cópia de
// data/bncc.json. Não usa o backend/ real: a API cria data/correction-scans e
// data/literacy-handwriting (com a chave de cifra .key) relativos ao diretório atual,
// e o teste deixava essas chaves dentro do repositório.
func chdirToBNCCData(t *testing.T) {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	src := ""
	for dir := wd; ; dir = filepath.Dir(dir) {
		if candidate := filepath.Join(dir, "data", "bncc.json"); fileExists(candidate) {
			src = candidate
			break
		}
		if filepath.Dir(dir) == dir {
			t.Fatal("bncc.json não encontrado")
		}
	}

	tmp := t.TempDir()
	if err := os.MkdirAll(filepath.Join(tmp, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	copyFile(t, src, filepath.Join(tmp, "data", "bncc.json"))
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func copyFile(t *testing.T, from, to string) {
	t.Helper()
	in, err := os.Open(from)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	out, err := os.Create(to)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		t.Fatal(err)
	}
}

func TestRunWithContextHealthz(t *testing.T) {
	chdirToBNCCData(t)

	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		t.Skip("MONGO_URI não definida: pulando teste de integração runWithContext")
	}
	port := freePort(t)
	t.Setenv("AUTH_MODE", config.AuthDev)
	t.Setenv("ENV", "test")
	t.Setenv("AI_PROVIDER", config.AIClaude)
	t.Setenv("ANTHROPIC_API_KEY", "test-key")
	t.Setenv("MONGO_URI", uri)
	t.Setenv("MONGO_DB", "didax_test_run_"+strings.ReplaceAll(t.Name(), "/", "_"))
	t.Setenv("PORT", strconv.Itoa(port))
	t.Setenv("LOG_LEVEL", "error")

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- runWithContext(ctx) }()

	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := http.Get("http://127.0.0.1:" + strconv.Itoa(port) + "/v1/healthz")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				cancel()
				select {
				case err := <-done:
					if err != nil {
						t.Fatalf("runWithContext: %v", err)
					}
					return
				case <-time.After(10 * time.Second):
					t.Fatal("runWithContext não encerrou após cancel")
				}
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("runWithContext: %v", err)
		}
	case <-time.After(5 * time.Second):
	}
	t.Fatal("healthz não respondeu a tempo")
}

func TestFluencySimulatorOnlyRunsInDevelopment(t *testing.T) {
	for _, env := range []string{"production", "prod", "staging", ""} {
		t.Setenv("ENV", env)
		if a := fluencyAnalyzer(config.Config{}, testLog()); a != nil {
			t.Fatalf("ENV=%q sem motor não pode analisar: %T", env, a)
		}
	}
	t.Setenv("ENV", "development")
	if _, ok := fluencyAnalyzer(config.Config{}, testLog()).(*appfluency.FakeAnalyzer); !ok {
		t.Fatal("desenvolvimento sem motor usa o simulador")
	}
	t.Setenv("ENV", "production")
	cfg := config.Config{ReadingEngineURL: "http://motor", ReadingEngineKey: "k"}
	if _, ok := fluencyAnalyzer(cfg, testLog()).(*appfluency.EngineAnalyzer); !ok {
		t.Fatal("com motor configurado, usa o motor")
	}
}
