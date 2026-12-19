package httpapi_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	appidentity "github.com/tonnarruda/didax/backend/internal/app/identity"
	appops "github.com/tonnarruda/didax/backend/internal/app/ops"
	"github.com/tonnarruda/didax/backend/internal/domain/ops"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/edjwt"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// schoolNames é o cadastro de escolas do teste.
type schoolNames map[string]string

func (n schoolNames) FindSchool(_ context.Context, id string) (*school.School, error) {
	name, ok := n[id]
	if !ok {
		return nil, errors.New("escola não encontrada")
	}
	return &school.School{ID: id, Name: name}, nil
}

// memOps guarda os eventos em memória e agrupa como o Mongo agrupa.
type memOps struct {
	mu      sync.Mutex
	events  []ops.ErrorEvent
	buckets []ops.ClientErrorBucket
}

func (m *memOps) AddClientErrors(_ context.Context, b []ops.ClientErrorBucket) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.buckets = append(m.buckets, b...)
	return nil
}

func (m *memOps) ClientErrorGroups(_ context.Context, since time.Time, limit int) ([]ops.ClientErrorGroup, int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	by := map[string]*ops.ClientErrorGroup{}
	schools := map[string]map[string]bool{}
	total := 0
	for _, b := range m.buckets {
		if b.Minute.Before(since.Truncate(time.Minute)) {
			continue
		}
		k := b.Method + "|" + b.Route + "|" + strconv.Itoa(b.Status) + "|" + b.Code
		g := by[k]
		if g == nil {
			g = &ops.ClientErrorGroup{Method: b.Method, Route: b.Route, Status: b.Status, Code: b.Code}
			by[k], schools[k] = g, map[string]bool{}
		}
		g.Count += b.Count
		total += b.Count
		if b.LastAt.After(g.LastAt) {
			g.LastAt = b.LastAt
		}
		for _, sc := range b.Schools {
			schools[k][sc] = true
		}
		g.Schools = len(schools[k])
	}
	out := []ops.ClientErrorGroup{}
	for _, g := range by {
		out = append(out, *g)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Count > out[j].Count })
	return out, total, nil
}

func (m *memOps) InsertErrorEvents(_ context.Context, ev []ops.ErrorEvent) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, ev...)
	return nil
}

func (m *memOps) ErrorGroups(_ context.Context, since time.Time, limit int) ([]ops.ErrorGroup, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	by := map[string]*ops.ErrorGroup{}
	schools := map[string]map[string]bool{}
	for _, e := range m.events {
		if e.At.Before(since) {
			continue
		}
		fp := e.Fingerprint()
		g := by[fp]
		if g == nil {
			g = &ops.ErrorGroup{Fingerprint: fp, Method: e.Method, Route: e.Route, Status: e.Status, Code: e.Code, Message: e.Message, FirstAt: e.At}
			by[fp], schools[fp] = g, map[string]bool{}
		}
		g.Count++
		g.LastAt, g.LastRequestID = e.At, e.RequestID
		if e.TenantID != "" {
			schools[fp][e.TenantID] = true
		}
		g.Schools = len(schools[fp])
	}
	out := make([]ops.ErrorGroup, 0, len(by))
	for _, g := range by {
		out = append(out, *g)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].LastAt.After(out[j].LastAt) })
	return out, nil
}

func (m *memOps) ErrorEvents(_ context.Context, fp string, since time.Time, limit int) ([]ops.ErrorEvent, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []ops.ErrorEvent
	for _, e := range m.events {
		if e.Fingerprint() == fp && !e.At.Before(since) {
			out = append(out, e)
		}
	}
	return out, nil
}

// F0-07: ID por requisição, falha 5xx gravada para o backoffice e healthz que
// confere o banco.
func TestObservabilityForBackoffice(t *testing.T) {
	priv, pub, err := edjwt.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	clock := &sys.FixedClock{T: time.Now().UTC().Truncate(time.Second)}
	repo := memrepo.New()
	ids := &sys.SeqIDGen{}
	appSigner := appidentity.NewSigner(priv, "didax", "didax-api", 15*time.Minute, clock, ids)
	idsvc := appidentity.New(appidentity.Deps{Users: repo, Sessions: repo, Invites: repo, Schools: repo, Signer: appSigner,
		Hasher: appidentity.NewHasher(appidentity.MinCost), Clock: clock, IDs: ids})
	bo := backoffice.New(backoffice.Deps{Users: repo, Schools: repo, Classes: repo, Invites: repo, Identity: idsvc, Clock: clock, IDs: ids,
		Operators: repo, Audit: repo, Sessions: repo,
		Auth: &backoffice.OperatorAuth{Signer: appidentity.NewSigner(priv, "didax", backoffice.OperatorAudience, backoffice.OperatorTokenTTL, clock, ids),
			Public: pub, Hasher: appidentity.NewHasher(appidentity.MinCost)}})
	_, password, err := bo.CreateOperator(context.Background(), "ops@didax.com.br", "Ops")
	if err != nil {
		t.Fatal(err)
	}
	if err := idsvc.CreateUser(context.Background(), userCoordFixture(), "senha-coord-1"); err != nil {
		t.Fatal(err)
	}
	coordTok, _, _, _ := appSigner.Issue("usr_c", "C", "coordenador", "sch_a", nil)

	store := &memOps{}
	rec := appops.NewRecorder(store, nil)
	dbUp := true
	ping := func(context.Context) error {
		if !dbUp {
			return errors.New("sem banco")
		}
		return nil
	}
	svc := appops.NewService(store, rec, ping, clock.T.Add(-time.Hour), func() time.Time { return clock.T.Add(time.Minute) }).
		WithSchools(schoolNames{"sch_a": "Colégio Horizonte"})
	auth := httpapi.NewJWTAuth(pub, "didax", "didax-api", clock, idsvc)
	// Sem o serviço de relatórios: /v1/reports/summary responde 500 de verdade.
	srv := httpapi.NewServer(httpapi.Deps{Identity: idsvc, Backoffice: bo, Ops: svc, OpsRecorder: rec, Ping: ping}, auth,
		slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	h := srv.Handler()

	call := func(reqID string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/v1/reports/summary", nil)
		req.Header.Set("Authorization", "Bearer "+coordTok)
		if reqID != "" {
			req.Header.Set("X-Request-ID", reqID)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w
	}
	first := call("suporte-123")
	if first.Code != http.StatusInternalServerError || first.Header().Get("X-Request-ID") != "suporte-123" {
		t.Fatalf("500 com o ID de entrada: %d, header %q", first.Code, first.Header().Get("X-Request-ID"))
	}
	if body := decodeMap(t, first)["error"].(map[string]any); body["request_id"] != "suporte-123" {
		t.Fatalf("o corpo do 5xx tem que trazer o request_id: %v", body)
	}
	second := call("<script>")
	if got := second.Header().Get("X-Request-ID"); got == "<script>" || len(got) != 16 {
		t.Fatalf("ID inválido de fora tem que ser trocado: %q", got)
	}
	// 4xx: contados por rota, status e código, sem virar ocorrência.
	noToken := httptest.NewRecorder()
	h.ServeHTTP(noToken, httptest.NewRequest(http.MethodGet, "/v1/reports/summary", nil))
	if noToken.Code != http.StatusUnauthorized {
		t.Fatalf("sem token = %d", noToken.Code)
	}
	for range 3 {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/v1/nao-existe/123", nil)
		req.Header.Set("Authorization", "Bearer "+coordTok)
		h.ServeHTTP(w, req)
		if w.Code != http.StatusNotFound {
			t.Fatalf("rota inexistente = %d", w.Code)
		}
	}
	rec.Close() // grava a fila

	// Backoffice: só operador; o grupo junta as duas falhas da mesma causa.
	login := doJSON(h, http.MethodPost, "/v1/backoffice/auth/login", map[string]string{"email": "ops@didax.com.br", "password": password}, nil)
	opTok, _ := decodeMap(t, login)["access_token"].(string)
	get := func(path, tok string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("Authorization", "Bearer "+tok)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w
	}
	if w := get("/v1/backoffice/ops/summary?hours=24", coordTok); w.Code != http.StatusUnauthorized && w.Code != http.StatusForbidden {
		t.Fatalf("coordenação na saúde do sistema = %d, quer 401/403", w.Code)
	}
	w := get("/v1/backoffice/ops/summary?hours=24", opTok)
	if w.Code != http.StatusOK {
		t.Fatalf("summary = %d %s", w.Code, w.Body)
	}
	sum := decodeMap(t, w)
	groups := sum["groups"].([]any)
	if sum["errors_total"].(float64) != 2 || len(groups) != 1 {
		t.Fatalf("quer 1 grupo com 2 falhas: %v", sum)
	}
	g := groups[0].(map[string]any)
	if g["route"] != "GET /v1/reports/summary" || g["message"] != "módulo de relatórios indisponível" || g["schools"].(float64) != 1 || g["status"].(float64) != 500 {
		t.Fatalf("grupo = %v", g)
	}
	clientRows := map[string]map[string]any{}
	for _, x := range sum["client_errors"].([]any) {
		row := x.(map[string]any)
		clientRows[row["route"].(string)+" "+strconv.Itoa(int(row["status"].(float64)))] = row
	}
	if r := clientRows["GET /v1/reports/summary 401"]; r == nil || r["code"] != "unauthenticated" || r["count"].(float64) != 1 || r["schools"].(float64) != 0 {
		t.Fatalf("401 sem token = %v (todas: %v)", r, clientRows)
	}
	if r := clientRows[ops.UnknownRoute+" 404"]; r == nil || r["count"].(float64) != 3 || r["method"] != "GET" || r["schools"].(float64) != 1 {
		t.Fatalf("rota inexistente agrupada sem o caminho = %v (todas: %v)", r, clientRows)
	}
	if sum["client_errors_total"].(float64) != 4 {
		t.Fatalf("total de 4xx = %v, quer 4", sum["client_errors_total"])
	}
	if sum["errors_total"].(float64) != 2 {
		t.Fatalf("4xx não pode entrar nas falhas 5xx: %v", sum["errors_total"])
	}
	if db := sum["database"].(map[string]any); db["ok"] != true {
		t.Fatalf("banco = %v", db)
	}
	ev := get("/v1/backoffice/ops/events?hours=24&fingerprint="+url.QueryEscape(g["fingerprint"].(string)), opTok)
	items := decodeMap(t, ev)["items"].([]any)
	if len(items) != 2 || items[0].(map[string]any)["school_id"] != "sch_a" || items[0].(map[string]any)["school_name"] != "Colégio Horizonte" || items[0].(map[string]any)["role"] != "coordenador" {
		t.Fatalf("ocorrências = %v", items)
	}
	if w := get("/v1/backoffice/ops/summary?hours=5", opTok); w.Code != http.StatusBadRequest && w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("janela fora da lista = %d", w.Code)
	}

	// healthz confere o banco.
	health := func() int {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/v1/healthz", nil))
		return w.Code
	}
	if code := health(); code != http.StatusOK {
		t.Fatalf("healthz com banco = %d", code)
	}
	dbUp = false
	if code := health(); code != http.StatusServiceUnavailable {
		t.Fatalf("healthz sem banco = %d, quer 503", code)
	}
}
