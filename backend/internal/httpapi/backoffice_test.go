package httpapi_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	appidentity "github.com/tonnarruda/didax/backend/internal/app/identity"
	appletramento "github.com/tonnarruda/didax/backend/internal/app/letramento"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/edjwt"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

type boHarness struct {
	handler  http.Handler
	server   *httpapi.Server
	svc      *backoffice.Service
	repo     *memrepo.Repo
	password string
	appToken string
	// Só com newBOHarnessGated (SPEC-022): token de professora de sch_a.
	teacherToken string
	clock        *sys.FixedClock
}

func newBOHarness(t *testing.T) *boHarness {
	t.Helper()
	return newBOHarnessWith(t, false)
}

// newBOHarnessGated liga a troca de módulos e o SchoolGate (SPEC-022).
func newBOHarnessGated(t *testing.T) *boHarness {
	t.Helper()
	return newBOHarnessWith(t, true)
}

func newBOHarnessWith(t *testing.T, gated bool) *boHarness {
	t.Helper()
	priv, pub, err := edjwt.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	clock := &sys.FixedClock{T: time.Now().UTC().Truncate(time.Second)}
	repo := memrepo.New()
	ids := &sys.SeqIDGen{}
	appSigner := appidentity.NewSigner(priv, "didax", "didax-api", 15*time.Minute, clock, ids)
	idsvc := appidentity.New(appidentity.Deps{
		Users: repo, Sessions: repo, Invites: repo, Schools: repo, Signer: appSigner,
		Hasher: appidentity.NewHasher(appidentity.MinCost), Clock: clock, IDs: ids,
	})
	deps := backoffice.Deps{
		Users: repo, Schools: repo, Classes: repo, Invites: repo, Identity: idsvc, Clock: clock, IDs: ids,
		Operators: repo, Audit: repo, Sessions: repo, Usage: repo, AIContent: repo, FairUse: repo, Proposals: repo, FX: repo, AIRoutes: repo, ModelPrices: repo, Records: repo,
		Letramento: appletramento.New(repo, repo, repo, clock), LiteracyResults: repo,
		Auth: &backoffice.OperatorAuth{
			Signer: appidentity.NewSigner(priv, "didax", backoffice.OperatorAudience, backoffice.OperatorTokenTTL, clock, ids),
			Public: pub, Hasher: appidentity.NewHasher(appidentity.MinCost),
		},
	}
	if gated {
		deps.Modules, deps.ModuleCounts, deps.Notifications = repo, repo, repo
		deps.Contracts = repo // contrato liga os recursos na escola (DIDAX-COM-004)
	}
	svc := backoffice.New(deps)
	_, password, err := svc.CreateOperator(context.Background(), "ops@didax.com.br", "Ops")
	if err != nil {
		t.Fatal(err)
	}
	if err := idsvc.CreateUser(context.Background(), userCoordFixture(), "senha-coord-1"); err != nil {
		t.Fatal(err)
	}
	appTok, _, _, _ := appSigner.Issue("usr_c", "C", "coordenador", "sch_a", nil)
	auth := httpapi.NewJWTAuth(pub, "didax", "didax-api", clock, idsvc)
	srvDeps := httpapi.Deps{Identity: idsvc, Backoffice: svc}
	teacherTok := ""
	if gated {
		srvDeps.SchoolGate = httpapi.NewSchoolGate(repo, clock)
		teacherTok, _, _, _ = appSigner.Issue("usr_ana", "Ana", "professor", "sch_a", nil)
	}
	srv := httpapi.NewServer(srvDeps, auth, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	srv.SetAppBaseURL("https://app.didax.com.br/")
	return &boHarness{handler: srv.Handler(), server: srv, svc: svc, repo: repo, password: password, appToken: appTok, teacherToken: teacherTok, clock: clock}
}

func (h *boHarness) login(t *testing.T) string {
	t.Helper()
	rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/auth/login", map[string]string{"email": "ops@didax.com.br", "password": h.password}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("login = %d %s", rec.Code, rec.Body)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Error("login sem no-store")
	}
	tok, _ := decodeMap(t, rec)["access_token"].(string)
	return "Bearer " + tok
}

func (h *boHarness) importFiles(t *testing.T, auth, school string, files map[string]string, fields map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for name, content := range files {
		fw, _ := mw.CreateFormFile(name, name+".csv")
		_, _ = fw.Write([]byte(content))
	}
	for k, v := range fields {
		_ = mw.WriteField(k, v)
	}
	_ = mw.Close()
	req := httptest.NewRequest(http.MethodPost, "/v1/backoffice/schools/"+school+"/import", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", auth)
	rec := httptest.NewRecorder()
	h.handler.ServeHTTP(rec, req)
	return rec
}

const boClasses = "codigo;nome;professor\n5A;5º ano A;marcia@escola.com\n"
const boUsers = "papel;nome;email;usuario;turmas\nprofessor;Márcia;marcia@escola.com;;\naluno;Ana Souza;;;5A\n"

// BO-02, BO-03: o backoffice exige token de operador; token de escola não entra.
func TestBackofficeRequiresOperatorToken(t *testing.T) {
	h := newBOHarness(t)
	routes := [][2]string{
		{http.MethodGet, "/v1/backoffice/schools"},
		{http.MethodPost, "/v1/backoffice/schools"},
		{http.MethodGet, "/v1/backoffice/audit"},
		{http.MethodPost, "/v1/backoffice/users/x/invite"},
		{http.MethodGet, "/v1/backoffice/auth/me"},
		{http.MethodPost, "/v1/backoffice/auth/refresh"},
	}
	for _, rt := range routes {
		for _, auth := range []string{"", "Bearer " + h.appToken, "Bearer lixo"} {
			var rec *httptest.ResponseRecorder
			if auth == "" {
				rec = doJSON(h.handler, rt[0], rt[1], nil, nil)
			} else {
				rec = doJSON(h.handler, rt[0], rt[1], nil, nil, auth)
			}
			if rec.Code != http.StatusUnauthorized {
				t.Errorf("%s %s com %q = %d", rt[0], rt[1], auth[:min(len(auth), 12)], rec.Code)
			}
		}
	}
	// E o token de operador não vale na API do app.
	op := h.login(t)
	if rec := doJSON(h.handler, http.MethodGet, "/v1/auth/me", nil, nil, op); rec.Code != http.StatusUnauthorized {
		t.Fatalf("token de operador aceito no app: %d", rec.Code)
	}
	rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/auth/login", map[string]string{"email": "ops@didax.com.br", "password": "errada"}, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("senha errada = %d", rec.Code)
	}
}

// BO-02: a renovação devolve outro token que vale nas rotas do backoffice.
func TestBackofficeRefreshesOperatorSession(t *testing.T) {
	h := newBOHarness(t)
	op := h.login(t)
	rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/auth/refresh", nil, nil, op)
	if rec.Code != http.StatusOK {
		t.Fatalf("refresh = %d %s", rec.Code, rec.Body)
	}
	body := decodeMap(t, rec)
	tok, _ := body["access_token"].(string)
	if tok == "" || "Bearer "+tok == op || body["expires_at"] == nil {
		t.Fatalf("refresh sem token novo: %s", rec.Body)
	}
	if rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/auth/me", nil, nil, "Bearer "+tok); rec.Code != http.StatusOK {
		t.Fatalf("token renovado recusado: %d", rec.Code)
	}
}

// BO-04..BO-07: jornada completa do operador pela API.
func TestBackofficeOperatorJourney(t *testing.T) {
	h := newBOHarness(t)
	op := h.login(t)

	rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/auth/me", nil, nil, op)
	if rec.Code != http.StatusOK || decodeMap(t, rec)["email"] != "ops@didax.com.br" {
		t.Fatalf("me = %d %s", rec.Code, rec.Body)
	}

	rec = doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", schoolPayload("sch_piloto", "Escola Piloto", 1), nil, op)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar escola = %d %s", rec.Code, rec.Body)
	}
	rec = doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", schoolPayload("invalida", "X", 2), nil, op)
	if rec.Code < 400 || rec.Code >= 500 {
		t.Fatalf("escola inválida = %d", rec.Code)
	}

	// SPEC-025 BO-01: a importação por planilha saiu; a rota não existe mais.
	if rec := h.importFiles(t, op, "sch_piloto", map[string]string{"users": "papel;nome\n"}, nil); rec.Code != http.StatusNotFound && rec.Code != http.StatusMethodNotAllowed && rec.Code != http.StatusUnauthorized {
		t.Fatalf("importação = %d, quer que a rota não exista", rec.Code)
	}
	// O backoffice cadastra só a gestão (BO-02), com o link do convite.
	for _, u := range []map[string]any{
		{"role": "coordenador", "name": "Márcia Coord", "email": "marcia@escola.com"},
		{"role": "diretor", "name": "Ana Souza", "username": "ana.souza"},
	} {
		rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools/sch_piloto/users", u, nil, op)
		if rec.Code != http.StatusCreated || !strings.HasPrefix(decodeMap(t, rec)["link"].(string), "https://app.didax.com.br/convite#token=") {
			t.Fatalf("adicionar %v = %d %s", u["role"], rec.Code, rec.Body)
		}
	}
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools/sch_piloto/users",
		map[string]any{"role": "professor", "name": "Prof X", "email": "x@escola.com"}, nil, op); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("backoffice cadastrando professor = %d, quer 422", rec.Code)
	}
	// Turma da escola (montada pela escola; aqui, direto no repositório):
	// professora Márcia e um aluno matriculado.
	ctx := context.Background()
	if err := h.repo.InsertUser(ctx, &domainid.User{ID: "usr_marcia", Name: "Márcia", Email: "marcia.prof@escola.com", Username: "marcia.prof",
		Role: lessonplan.RoleProfessor, TenantID: "sch_piloto", Status: domainid.StatusPending, CreatedAt: h.clock.Now()}); err != nil {
		t.Fatal(err)
	}
	c5a, _ := classroom.New("cls_5a", "sch_piloto", "usr_marcia", "5º ano A", "5º ano", "Português", h.clock.Now())
	c5a.Students = []classroom.Student{{ID: "stu_ze", Name: "Zé", CreatedAt: h.clock.Now()}}
	if err := h.repo.InsertClass(ctx, c5a); err != nil {
		t.Fatal(err)
	}

	rec = doJSON(h.handler, http.MethodGet, "/v1/backoffice/schools", nil, nil, op)
	items := decodeMap(t, rec)["items"].([]any)
	piloto := items[0].(map[string]any)
	if piloto["id"] != "sch_piloto" || piloto["users"].(float64) != 3 || piloto["pending"].(float64) != 3 || piloto["classes"].(float64) != 1 {
		t.Fatalf("lista de escolas = %v", items)
	}
	rec = doJSON(h.handler, http.MethodGet, "/v1/backoffice/schools/sch_piloto", nil, nil, op)
	if rec.Code != http.StatusOK {
		t.Fatalf("detalhe = %d", rec.Code)
	}
	if rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/schools/sch_x", nil, nil, op); rec.Code != http.StatusNotFound {
		t.Fatalf("escola inexistente = %d", rec.Code)
	}

	rec = doJSON(h.handler, http.MethodGet, "/v1/backoffice/schools/sch_piloto/users", nil, nil, op)
	users := decodeMap(t, rec)["items"].([]any)
	if len(users) != 3 {
		t.Fatalf("usuários = %v", users)
	}
	var ana map[string]any
	for _, u := range users {
		if m := u.(map[string]any); m["login"] == "ana.souza" {
			ana = m
		}
		if m := u.(map[string]any); m["name"] == "Márcia" && m["classes"].([]any)[0].(map[string]any)["name"] != "5º ano A" {
			t.Fatalf("turmas da Márcia = %v", m["classes"])
		}
	}
	if ana == nil || ana["status"] != "pending" {
		t.Fatalf("Ana = %v", ana)
	}
	if strings.Contains(rec.Body.String(), "password") {
		t.Fatal("lista de usuários expõe senha")
	}
	rec = doJSON(h.handler, http.MethodGet, "/v1/backoffice/schools/sch_piloto/classes", nil, nil, op)
	cls := decodeMap(t, rec)["items"].([]any)[0].(map[string]any)
	if cls["owner_name"] != "Márcia" || cls["students"].(float64) != 1 {
		t.Fatalf("turma = %v", cls)
	}

	// Reemitir convite e desativar.
	anaID := ana["id"].(string)
	rec = doJSON(h.handler, http.MethodPost, "/v1/backoffice/users/"+anaID+"/invite", nil, nil, op)
	link := decodeMap(t, rec)["link"]
	if rec.Code != http.StatusOK || !strings.HasPrefix(link.(string), "https://app.didax.com.br/convite#token=") || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("convite = %d %s", rec.Code, rec.Body)
	}
	rec = doJSON(h.handler, http.MethodPost, "/v1/backoffice/users/"+anaID+"/disable", nil, nil, op)
	if rec.Code != http.StatusOK || decodeMap(t, rec)["status"] != "disabled" {
		t.Fatalf("desativar = %d %s", rec.Code, rec.Body)
	}
	rec = doJSON(h.handler, http.MethodPost, "/v1/backoffice/users/"+anaID+"/enable", nil, nil, op)
	if decodeMap(t, rec)["status"] != "pending" {
		t.Fatalf("reativar sem senha = %s", rec.Body)
	}

	rec = doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools/sch_piloto/suspend", nil, nil, op)
	if rec.Code != http.StatusOK || decodeMap(t, rec)["status"] != "suspended" {
		t.Fatalf("suspender = %d %s", rec.Code, rec.Body)
	}
	rec = doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools/sch_piloto/activate", nil, nil, op)
	if decodeMap(t, rec)["status"] != "active" {
		t.Fatalf("reativar = %s", rec.Body)
	}

	rec = doJSON(h.handler, http.MethodGet, "/v1/backoffice/audit?school_id=sch_piloto", nil, nil, op)
	audit := decodeMap(t, rec)["items"].([]any)
	// criar escola, vincular à organização (2.0 RF-003), 2 pessoas
	// adicionadas, convite, desativar, reativar, suspender e reativar a escola.
	if len(audit) != 9 {
		t.Fatalf("auditoria = %d itens: %s", len(audit), rec.Body)
	}
	if strings.Contains(rec.Body.String(), "token=") {
		t.Fatal("auditoria expõe link de convite")
	}

	// Logout revoga o token.
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/auth/logout", nil, nil, op); rec.Code != http.StatusNoContent {
		t.Fatalf("logout = %d", rec.Code)
	}
	if rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/schools", nil, nil, op); rec.Code != http.StatusUnauthorized {
		t.Fatalf("depois do logout = %d", rec.Code)
	}
}

// SPEC-025 BO-01: a importação por planilha do backoffice foi excluída.
func TestBackofficeImportRemoved(t *testing.T) {
	h := newBOHarness(t)
	op := h.login(t)
	doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", schoolPayload("sch_p", "P", 3), nil, op)
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools/sch_p/import", map[string]string{"x": "y"}, nil, op); rec.Code != http.StatusNotFound && rec.Code != http.StatusMethodNotAllowed && rec.Code != http.StatusUnauthorized {
		// Sem rota do backoffice, o caminho cai na autenticação do app (401).
		t.Fatalf("rota da importação = %d, quer que não exista", rec.Code)
	}
}

// Sem APP_BASE_URL, o link usa a origem do próprio backoffice.
func TestBackofficeInviteBaseFromOrigin(t *testing.T) {
	h := newBOHarness(t)
	h.server.SetAppBaseURL("")
	handler := h.server.Handler()
	op := h.login(t)
	doJSON(handler, http.MethodPost, "/v1/backoffice/schools", schoolPayload("sch_p", "P", 3), nil, op)
	rec := doJSON(handler, http.MethodPost, "/v1/backoffice/schools/sch_p/users", map[string]any{"role": "coordenador", "name": "M", "email": "m@x.com"}, nil, op)
	if rec.Code < 400 {
		t.Fatalf("sem base e sem Origin deveria falhar: %d", rec.Code)
	}
	req := httptest.NewRequest(http.MethodPost, "/v1/backoffice/users/usr_c/invite", nil)
	req.Header.Set("Authorization", op)
	req.Header.Set("Origin", "http://127.0.0.1:5173")
	out := httptest.NewRecorder()
	handler.ServeHTTP(out, req)
	if out.Code != http.StatusOK || !strings.HasPrefix(decodeMap(t, out)["link"].(string), "http://127.0.0.1:5173/convite#token=") {
		t.Fatalf("link pela origem = %d %s", out.Code, out.Body)
	}
}

// O backoffice roda em outro host: o link de convite aponta para o app da escola.
func TestBackofficeInviteBaseFromBackofficeHost(t *testing.T) {
	h := newBOHarness(t)
	h.server.SetAppBaseURL("")
	handler := h.server.Handler()
	op := h.login(t)
	doJSON(handler, http.MethodPost, "/v1/backoffice/schools", schoolPayload("sch_p", "P", 3), nil, op)
	h.importFiles(t, op, "sch_p", map[string]string{"users": "papel;nome;email\nprofessor;M;m@x.com\n"}, nil)
	invite := func(origin string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/v1/backoffice/users/usr_c/invite", nil)
		req.Header.Set("Authorization", op)
		req.Header.Set("Origin", origin)
		out := httptest.NewRecorder()
		handler.ServeHTTP(out, req)
		return out
	}
	out := invite("http://backoffice.localhost:5173")
	if out.Code != http.StatusOK || !strings.HasPrefix(decodeMap(t, out)["link"].(string), "http://localhost:5173/convite#token=") {
		t.Fatalf("link pelo host do backoffice = %d %s", out.Code, out.Body)
	}
	// Falsificação: host de backoffice sem prefixo não vira link para o próprio backoffice.
	if out := invite("https://didax-backoffice.vercel.app"); out.Code < 400 || !strings.Contains(out.Body.String(), "APP_BASE_URL") {
		t.Fatalf("didax-backoffice sem APP_BASE_URL deveria falhar: %d %s", out.Code, out.Body)
	}
	h.server.SetAppBaseURL("https://didax-app.vercel.app")
	if out := invite("https://didax-backoffice.vercel.app"); out.Code != http.StatusOK || !strings.HasPrefix(decodeMap(t, out)["link"].(string), "https://didax-app.vercel.app/convite#token=") {
		t.Fatalf("com APP_BASE_URL = %d %s", out.Code, out.Body)
	}
}

// BO-02: limite de tentativas de login do operador.
func TestBackofficeLoginRateLimited(t *testing.T) {
	h := newBOHarness(t)
	var last int
	for i := 0; i < 11; i++ {
		last = doJSON(h.handler, http.MethodPost, "/v1/backoffice/auth/login", map[string]string{"email": "ops@didax.com.br", "password": "x"}, nil).Code
	}
	if last != http.StatusTooManyRequests {
		t.Fatalf("11ª tentativa = %d", last)
	}
}

func TestBackofficeDisabledWithoutService(t *testing.T) {
	srv := httpapi.NewServer(httpapi.Deps{}, httpapi.NewDevAuth(), slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	rec := doJSON(srv.Handler(), http.MethodGet, "/v1/backoffice/schools", nil, nil, "Bearer x")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("backoffice sem serviço = %d", rec.Code)
	}
}

func userCoordFixture() domainid.User {
	return domainid.User{ID: "usr_c", Email: "c@escola.com", Name: "C", Role: lessonplan.RoleCoordinator, TenantID: "sch_a"}
}

func schoolPayload(id, name string, seed int) map[string]any {
	base := fmt.Sprintf("11222333%04d", seed)
	return map[string]any{
		"id": id, "name": name, "legal_name": name + " Ltda", "cnpj": base + school.CNPJCheckDigits(base),
		"address": map[string]string{"cep": "01310-100", "street": "Av. Paulista", "number": "1000", "complement": "", "district": "Bela Vista", "city": "São Paulo", "uf": "sp"},
		"contact": map[string]string{"name": "Diretora", "email": "Direcao@Escola.com.br", "phone": "(11) 98888-7777"},
	}
}

// BO-11: cadastro completo na criação, edição auditada e CNPJ único.
func TestBackofficeSchoolProfile(t *testing.T) {
	h := newBOHarness(t)
	op := h.login(t)
	rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", schoolPayload("sch_a1", "Escola A", 1), nil, op)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar = %d %s", rec.Code, rec.Body)
	}
	body := decodeMap(t, rec)
	addr := body["address"].(map[string]any)
	contact := body["contact"].(map[string]any)
	if len(body["cnpj"].(string)) != 14 || addr["cep"] != "01310100" || addr["uf"] != "SP" || contact["phone"] != "11988887777" || contact["email"] != "direcao@escola.com.br" {
		t.Fatalf("cadastro normalizado = %v", body)
	}

	incomplete := schoolPayload("sch_a2", "Escola B", 2)
	incomplete["contact"] = map[string]string{"name": "", "email": "x", "phone": "123"}
	rec = doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", incomplete, nil, op)
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "telefone do responsável") {
		t.Fatalf("incompleto = %d %s", rec.Code, rec.Body)
	}
	badCNPJ := schoolPayload("sch_a3", "Escola C", 3)
	badCNPJ["cnpj"] = "11.222.333/0001-00"
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", badCNPJ, nil, op); !strings.Contains(rec.Body.String(), `"field":"cnpj"`) {
		t.Fatalf("CNPJ inválido = %s", rec.Body)
	}
	dup := schoolPayload("sch_a4", "Escola D", 1)
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", dup, nil, op); rec.Code != http.StatusConflict {
		t.Fatalf("CNPJ repetido = %d %s", rec.Code, rec.Body)
	}

	edit := schoolPayload("ignorado", "Escola A Renomeada", 1)
	edit["contact"] = map[string]string{"name": "Novo Diretor", "email": "novo@escola.com.br", "phone": "1133334444"}
	rec = doJSON(h.handler, http.MethodPatch, "/v1/backoffice/schools/sch_a1", edit, nil, op)
	if rec.Code != http.StatusOK {
		t.Fatalf("editar = %d %s", rec.Code, rec.Body)
	}
	body = decodeMap(t, rec)
	if body["id"] != "sch_a1" || body["name"] != "Escola A Renomeada" || body["contact"].(map[string]any)["name"] != "Novo Diretor" {
		t.Fatalf("editado = %v", body)
	}
	rec = doJSON(h.handler, http.MethodGet, "/v1/backoffice/audit?school_id=sch_a1", nil, nil, op)
	if !strings.Contains(rec.Body.String(), `"detail":"nome, razão social, responsável"`) || strings.Contains(rec.Body.String(), "Novo Diretor") {
		t.Fatalf("auditoria da edição = %s", rec.Body)
	}
	if rec := doJSON(h.handler, http.MethodPatch, "/v1/backoffice/schools/sch_x", edit, nil, op); rec.Code != http.StatusNotFound {
		t.Fatalf("editar inexistente = %d", rec.Code)
	}
}

// BO-15: o painel exige operador e devolve o formato esperado.
func TestBackofficeDashboardEndpoint(t *testing.T) {
	h := newBOHarness(t)
	if rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/dashboard", nil, nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("sem token = %d", rec.Code)
	}
	op := h.login(t)
	doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", schoolPayload("sch_d", "Escola D", 7), nil, op)
	rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/dashboard", nil, nil, op)
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("painel = %d %s", rec.Code, rec.Body)
	}
	body := decodeMap(t, rec)
	for _, key := range []string{"generated_at", "schools", "active_schools", "users", "activation_rate", "active_7d", "ai_7d", "ai_30d", "ai_by_day", "ai_by_feature", "per_school", "expiring_invites", "low_activation"} {
		if _, ok := body[key]; !ok {
			t.Errorf("campo ausente: %s", key)
		}
	}
	if len(body["ai_by_day"].([]any)) != 30 || body["schools"].(float64) != 1 {
		t.Fatalf("painel = %v", body)
	}
}

// BO-15: cada rota de IA marca no contexto a escola e a funcionalidade, que o
// adaptador de IA usa para contar a chamada real ao modelo.
func TestAIRoutesMarkOrigin(t *testing.T) {
	a := newAPI(t)
	body := map[string]any{"subject": "Matemática", "grade": "9º ano", "theme": "Frações"}
	rec := a.do(http.MethodPost, "/v1/lesson-plans/generate", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("generate = %d %s", rec.Code, rec.Body)
	}
	id := decodeMap(t, rec)["id"].(string)
	if rec := a.do(http.MethodPost, "/v1/lesson-plans/"+id+"/ai/simplify", map[string]any{"section": "stages", "expected_version": 1}); rec.Code != http.StatusOK {
		t.Fatalf("revisar = %d %s", rec.Code, rec.Body)
	}
	a.do(http.MethodGet, "/v1/lesson-plans", nil) // rota sem IA não marca
	want := []string{"sch_a|plano_gerar", "sch_a|plano_revisar"}
	if strings.Join(a.fake.Origins, ",") != strings.Join(want, ",") {
		t.Fatalf("origens = %v, want %v", a.fake.Origins, want)
	}
}

// BO-16: adicionar coordenadora pela API devolve o link e audita.
func TestBackofficeAddUser(t *testing.T) {
	h := newBOHarness(t)
	op := h.login(t)
	doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", schoolPayload("sch_u", "Escola U", 8), nil, op)
	rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools/sch_u/users", map[string]any{
		"role": "coordenador", "name": "Ana Diretora", "email": "ana@escola.com.br",
	}, nil, op)
	if rec.Code != http.StatusCreated || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("adicionar = %d %s", rec.Code, rec.Body)
	}
	body := decodeMap(t, rec)
	if body["login"] != "ana@escola.com.br" || !strings.HasPrefix(body["link"].(string), "https://app.didax.com.br/convite#token=") {
		t.Fatalf("resposta = %v", body)
	}
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools/sch_u/users", map[string]any{"role": "coordenador", "name": "Ana Diretora", "email": "ana@escola.com.br"}, nil, op); rec.Code != http.StatusConflict {
		t.Fatalf("repetido = %d", rec.Code)
	}
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools/sch_u/users", map[string]any{"role": "coordenador", "name": "Sem Login"}, nil, op); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("sem login = %d", rec.Code)
	}
	rec = doJSON(h.handler, http.MethodGet, "/v1/backoffice/audit?school_id=sch_u", nil, nil, op)
	if !strings.Contains(rec.Body.String(), `"action":"usuario.adicionar","school_id":"sch_u","target":"ana@escola.com.br"`) || strings.Contains(rec.Body.String(), "token=") {
		t.Fatalf("auditoria = %s", rec.Body)
	}
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools/sch_u/users", map[string]any{"role": "coordenador", "name": "X", "email": "x@x.com"}, nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("sem token = %d", rec.Code)
	}
}
