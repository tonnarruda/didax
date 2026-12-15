package httpapi

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/tonnarruda/didax/backend/gateway"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/app"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/domain"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/prompts"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

var (
	t0       = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	userID   = bson.NewObjectID().Hex()
	schoolID = bson.NewObjectID().Hex()
	planID   = bson.NewObjectID().Hex()
)

// fakeService embute a interface: método não sobrescrito entra em pânico.
type fakeService struct {
	Service
	err      error
	deadline time.Duration
	// recebido
	rc        reqctx.RequestContext
	briefing  domain.Briefing
	genIn     app.GenerateInput
	transform app.TransformInput
	edit      domain.Edit
	expected  int
	manual    app.ManualPlanInput
	planQ     app.PlanQuery
	skillQ    app.SkillQuery
	grant     [4]any
	// devolvido
	generate func(in app.GenerateInput) (app.PlanResult, error)
	replayed bool
	view     app.WalletView
}

func samplePlan() domain.Plan {
	return domain.Plan{ID: planID, ClassGroupID: "c", SubjectID: "s", GradeLevelID: "g", AcademicYearID: "y", AuthorUserID: userID,
		Kind: domain.KindLesson, Origin: domain.OriginAI, Title: "Frações", DurationMinutes: 50, Version: 3,
		Wizard:      &domain.Briefing{ClassGroupID: "c", SubjectID: "s", Theme: "Frações", BookFile: &domain.File{Name: "l.pdf", ContentType: "application/pdf"}},
		Content:     domain.Content{Objectives: []string{"o"}, Skills: []domain.BNCCRef{{Code: "EF06MA07", Description: "d"}}, Stages: []domain.Stage{{Name: "Abertura", DurationMinutes: 50, Description: "x", Skills: []string{"EF06MA09"}}}},
		BnccRemoved: []string{"EF99XX99"}, CreatedAt: t0, UpdatedAt: t0}
}

func (f *fakeService) ActionDeadline() time.Duration { return f.deadline }

func (f *fakeService) Wallet(_ context.Context, rc reqctx.RequestContext) (app.WalletView, error) {
	f.rc = rc
	return f.view, f.err
}

func (f *fakeService) BackofficeWallet(_ context.Context, school string) (app.WalletView, error) {
	f.grant[1] = school
	return f.view, f.err
}

func (f *fakeService) Grant(_ context.Context, op, school string, credits int, reason string) (app.WalletView, error) {
	f.grant = [4]any{op, school, credits, reason}
	return f.view, f.err
}

func (f *fakeService) SearchSkills(_ context.Context, _ reqctx.RequestContext, q app.SkillQuery) ([]prompts.Skill, error) {
	f.skillQ = q
	return []prompts.Skill{{Code: "EF06MA07", Description: "frações"}}, f.err
}

func (f *fakeService) Clarify(_ context.Context, rc reqctx.RequestContext, b domain.Briefing) (app.ClarifyResult, error) {
	f.rc, f.briefing = rc, b
	return app.ClarifyResult{Questions: []domain.ClarifyQuestion{{Question: "Foco?", Options: []string{"a", "b"}}}, CreditsUsed: 1, Available: 9}, f.err
}

func (f *fakeService) Generate(_ context.Context, rc reqctx.RequestContext, in app.GenerateInput) (app.PlanResult, error) {
	f.rc, f.genIn, f.briefing = rc, in, in.Briefing
	if f.generate != nil {
		return f.generate(in)
	}
	return app.PlanResult{Plan: samplePlan(), CreditsUsed: 6, Available: 594, BnccRemoved: []string{"EF99XX99"}, Replayed: f.replayed}, f.err
}

func (f *fakeService) Transform(_ context.Context, _ reqctx.RequestContext, in app.TransformInput) (app.TransformResult, error) {
	f.transform = in
	return app.TransformResult{PlanResult: app.PlanResult{Plan: samplePlan(), CreditsUsed: 1, Available: 5}, Summary: "feito"}, f.err
}

func (f *fakeService) Adapt(_ context.Context, _ reqctx.RequestContext, id string, a domain.AIAction) (app.TransformResult, error) {
	f.transform = app.TransformInput{PlanID: id, Action: a}
	return app.TransformResult{PlanResult: app.PlanResult{Plan: samplePlan(), Replayed: f.replayed}}, f.err
}

func (f *fakeService) Adaptations(context.Context, reqctx.RequestContext, string) (app.PlanPage, error) {
	return app.PlanPage{Items: []app.PlanItem{{Plan: samplePlan(), AuthorName: "Ana"}}}, f.err
}

func (f *fakeService) CreateManual(_ context.Context, _ reqctx.RequestContext, in app.ManualPlanInput) (domain.Plan, error) {
	f.manual = in
	return samplePlan(), f.err
}

func (f *fakeService) ListPlans(_ context.Context, _ reqctx.RequestContext, q app.PlanQuery) (app.PlanPage, error) {
	f.planQ = q
	return app.PlanPage{Items: []app.PlanItem{{Plan: samplePlan(), AuthorName: "Ana"}}, NextCursor: "next"}, f.err
}

func (f *fakeService) GetPlan(context.Context, reqctx.RequestContext, string) (domain.Plan, error) {
	return samplePlan(), f.err
}

func (f *fakeService) UpdatePlan(_ context.Context, _ reqctx.RequestContext, _ string, e domain.Edit, v int) (domain.Plan, error) {
	f.edit, f.expected = e, v
	return samplePlan(), f.err
}

func (f *fakeService) DeletePlan(context.Context, reqctx.RequestContext, string) error { return f.err }

type mountFunc func(*gateway.Router)

func (m mountFunc) Mount(r *gateway.Router) { m(r) }

func quiet(t *testing.T) {
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(io.Discard, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })
}

func handler(t *testing.T, svc Service) http.Handler {
	t.Helper()
	quiet(t)
	auth, err := gateway.NewDevHeaderAuthenticator("test")
	if err != nil {
		t.Fatal(err)
	}
	return gateway.New(gateway.Config{Auth: auth}, mountFunc(New(svc).Mount))
}

type reqOpt func(*http.Request)

func role(r reqctx.Role) reqOpt {
	return func(q *http.Request) { q.Header.Set(gateway.DevRoleHeader, string(r)) }
}

func header(k, v string) reqOpt { return func(q *http.Request) { q.Header.Set(k, v) } }

func platformAdmin(q *http.Request) {
	q.Header.Set(gateway.DevPlatformAdminHeader, "true")
	q.Header.Del(gateway.DevSchoolHeader)
	q.Header.Del(gateway.DevRoleHeader)
}

func newReq(method, path string, body io.Reader, opts ...reqOpt) *http.Request {
	req := httptest.NewRequest(method, path, body)
	req.Header.Set(gateway.DevUserHeader, userID)
	req.Header.Set(gateway.DevSchoolHeader, schoolID)
	req.Header.Set(gateway.DevRoleHeader, string(reqctx.RoleTeacher))
	req.Header.Set("Content-Type", "application/json")
	for _, o := range opts {
		o(req)
	}
	return req
}

func serve(t *testing.T, svc Service, method, path, body string, opts ...reqOpt) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	handler(t, svc).ServeHTTP(rec, newReq(method, path, strings.NewReader(body), opts...))
	return rec
}

func decodeMap(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("corpo não é JSON: %s", rec.Body.String())
	}
	return m
}

func errOf(t *testing.T, rec *httptest.ResponseRecorder) (string, string) {
	t.Helper()
	e, _ := decodeMap(t, rec)["error"].(map[string]any)
	code, _ := e["code"].(string)
	msg, _ := e["message"].(string)
	return code, msg
}

const briefingBody = `{"classGroupId":"c","subjectId":"s","theme":"Frações","preferredSkills":["EF06MA07"],"clarifications":[{"question":"Q","answer":"A"}]}`

// Mapeamento dos erros da IA (402, 409, 429, 502, 503) com as mensagens da spec.
func TestErrorMapping(t *testing.T) {
	cases := []struct {
		err    error
		status int
		code   string
		msg    string
	}{
		{errs.NewPaymentRequired(domain.MsgInsufficient), 402, "PAYMENT_REQUIRED", "Créditos de IA insuficientes."},
		{errs.NewPaymentRequired(app.MsgSubscriptionBlocked), 402, "PAYMENT_REQUIRED", app.MsgSubscriptionBlocked},
		{errs.NewConflict(app.MsgInProgress), 409, "CONFLICT", "Esta ação ainda está em andamento."},
		{errs.NewRateLimited(app.MsgRateLimited, 1500*time.Millisecond), 429, "RATE_LIMITED", app.MsgRateLimited},
		{domain.InvalidOutput(errs.NewInvalid("content", "x")), 502, "BAD_GATEWAY", domain.MsgInvalidOutput},
		{errs.Wrap(errs.Unavailable, domain.MsgUnavailable, io.ErrUnexpectedEOF), 503, "UNAVAILABLE", domain.MsgUnavailable},
		{errs.NewForbidden("sem acesso"), 403, "FORBIDDEN", "sem acesso"},
		{errs.NewNotFound(domain.MsgPlanNotFound), 404, "NOT_FOUND", domain.MsgPlanNotFound},
	}
	for _, c := range cases {
		rec := serve(t, &fakeService{err: c.err}, http.MethodPost, "/api/v1/ai/lesson-plans/generate", briefingBody)
		code, msg := errOf(t, rec)
		if rec.Code != c.status || code != c.code || msg != c.msg {
			t.Fatalf("%v → %d %s %q", c.err, rec.Code, code, msg)
		}
		if c.status == 429 && rec.Header().Get("Retry-After") != "2" {
			t.Fatalf("Retry-After = %q", rec.Header().Get("Retry-After"))
		}
		if c.status == 502 && strings.Contains(rec.Body.String(), "details") {
			t.Fatalf("502 com details: %s", rec.Body.String())
		}
	}
	rec := serve(t, &fakeService{err: errs.NewInvalid("preferredSkills.EF09MA01", domain.ReasonUnknownSkill)}, http.MethodPost, "/api/v1/ai/lesson-plans/generate", briefingBody)
	if rec.Code != 422 || !strings.Contains(rec.Body.String(), `"reason":"NOT_IN_GRADE_SUBJECT"`) {
		t.Fatalf("422: %d %s", rec.Code, rec.Body.String())
	}
}

// FR-68 e FR-70 em JSON: 201, ou 200 na repetição; a chave chega ao caso de uso.
func TestGenerateJSON(t *testing.T) {
	f := &fakeService{}
	rec := serve(t, f, http.MethodPost, "/api/v1/ai/lesson-plans/generate", briefingBody, header(IdempotencyHeader, " chave-1 "))
	if rec.Code != 201 {
		t.Fatalf("status = %d %s", rec.Code, rec.Body.String())
	}
	m := decodeMap(t, rec)
	plan := m["plan"].(map[string]any)
	if m["creditsUsed"] != 6.0 || m["available"] != 594.0 || !reflect.DeepEqual(m["bnccRemoved"], []any{"EF99XX99"}) ||
		plan["id"] != planID || plan["version"] != 3.0 || plan["content"] == nil ||
		!reflect.DeepEqual(plan["bnccSkillCodes"], []any{"EF06MA07", "EF06MA09"}) {
		t.Fatalf("resposta = %v", m)
	}
	wiz := plan["wizardInput"].(map[string]any)
	if wiz["bookFile"].(map[string]any)["contentType"] != "application/pdf" || wiz["theme"] != "Frações" {
		t.Fatalf("wizardInput = %v", wiz)
	}
	b := f.briefing
	if f.genIn.IdempotencyKey != "chave-1" || b.ClassGroupID != "c" || b.Theme != "Frações" || len(b.Clarifications) != 1 ||
		b.Clarifications[0].Answer != "A" || f.genIn.Progress != nil || f.rc.ActiveSchoolID != schoolID || f.rc.Role != reqctx.RoleTeacher {
		t.Fatalf("recebido = %+v %+v", f.genIn, f.rc)
	}
	f.replayed = true
	if rec := serve(t, f, http.MethodPost, "/api/v1/ai/lesson-plans/generate", briefingBody); rec.Code != 200 {
		t.Fatalf("repetição = %d", rec.Code)
	}
	for body, status := range map[string]int{`{"classGroupId":"c","bogus":1}`: 422, `{`: 400, ``: 400, `{"durationMinutes":"50"}`: 422} {
		if rec := serve(t, &fakeService{}, http.MethodPost, "/api/v1/ai/lesson-plans/generate", body); rec.Code != status {
			t.Fatalf("%q → %d", body, rec.Code)
		}
	}
}

type part struct {
	name, file string
	data       []byte
}

func multipartBody(t *testing.T, parts ...part) (*bytes.Buffer, string) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for _, p := range parts {
		h := textproto.MIMEHeader{}
		disp := `form-data; name="` + p.name + `"`
		if p.file != "" {
			disp += `; filename="` + p.file + `"`
		}
		h.Set("Content-Disposition", disp)
		w, err := mw.CreatePart(h)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write(p.data)
	}
	_ = mw.Close()
	return &buf, mw.FormDataContentType()
}

// FR-64: multipart com payload e arquivos; os bytes chegam ao caso de uso.
func TestGenerateMultipart(t *testing.T) {
	pdf := append([]byte("%PDF-1.7\n"), bytes.Repeat([]byte("a"), 1<<20)...)
	payload := []byte(`{"classGroupId":"c","subjectId":"s","base":"BOOK"}`)
	send := func(f *fakeService, parts ...part) *httptest.ResponseRecorder {
		body, ct := multipartBody(t, parts...)
		rec := httptest.NewRecorder()
		handler(t, f).ServeHTTP(rec, newReq(http.MethodPost, "/api/v1/ai/lesson-plans/generate", body, header("Content-Type", ct)))
		return rec
	}
	f := &fakeService{}
	rec := send(f, part{"payload", "", payload}, part{"bookFile", "livro.pdf", pdf}, part{"referenceFile", "ref.png", []byte("\x89PNG")})
	if rec.Code != 201 {
		t.Fatalf("status = %d %s", rec.Code, rec.Body.String())
	}
	b := f.briefing
	if b.Base != domain.BaseBook || b.BookFile == nil || b.BookFile.Name != "livro.pdf" || !bytes.Equal(b.BookFile.Data, pdf) ||
		b.ReferenceFile == nil || string(b.ReferenceFile.Data) != "\x89PNG" {
		t.Fatalf("briefing = %+v", b)
	}
	// arquivo grande: lê só até um byte além do limite, e o domínio recusa (too_large)
	big := append([]byte("%PDF"), make([]byte, 13<<20)...)
	send(f, part{"payload", "", payload}, part{"bookFile", "grande.pdf", big})
	if len(f.briefing.BookFile.Data) != domain.MaxFileBytes+1 {
		t.Fatalf("lidos %d bytes", len(f.briefing.BookFile.Data))
	}
	for name, c := range map[string]struct {
		parts  []part
		status int
	}{
		"sem payload":        {[]part{{"bookFile", "l.pdf", pdf}}, 422},
		"parte desconhecida": {[]part{{"payload", "", payload}, {"virus", "x.exe", []byte("MZ")}}, 422},
		"arquivo repetido":   {[]part{{"payload", "", payload}, {"bookFile", "a.pdf", pdf}, {"bookFile", "b.pdf", pdf}}, 422},
		"payload quebrado":   {[]part{{"payload", "", []byte("{")}}, 400},
		"campo desconhecido": {[]part{{"payload", "", []byte(`{"x":1}`)}}, 422},
	} {
		if rec := send(&fakeService{}, c.parts...); rec.Code != c.status {
			t.Fatalf("%s → %d %s", name, rec.Code, rec.Body.String())
		}
	}
	rec = httptest.NewRecorder()
	handler(t, &fakeService{}).ServeHTTP(rec, newReq(http.MethodPost, "/api/v1/ai/lesson-plans/generate", strings.NewReader("x"), header("Content-Type", "multipart/form-data")))
	if rec.Code != 400 {
		t.Fatalf("sem boundary → %d", rec.Code)
	}
	// corpo acima do teto do multipart
	huge := bytes.Repeat([]byte("a"), maxMultipart)
	rec = send(&fakeService{}, part{"payload", "", payload}, part{"bookFile", "a.pdf", huge}, part{"referenceFile", "b.pdf", huge})
	if rec.Code != 400 {
		t.Fatalf("acima do teto → %d", rec.Code)
	}
}

type sseEvent struct {
	name string
	data map[string]any
}

func readSSE(t *testing.T, r io.Reader) []sseEvent {
	t.Helper()
	var out []sseEvent
	var cur sseEvent
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "event: "):
			cur.name = strings.TrimPrefix(line, "event: ")
		case strings.HasPrefix(line, "data: "):
			if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &cur.data); err != nil {
				t.Fatal(err)
			}
		case line == "":
			out = append(out, cur)
			cur = sseEvent{}
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// FR-69 / AC-70: progresso na ordem, depois o plano; erro no meio vira evento;
// erro antes de começar sai como JSON comum.
func TestGenerateStream(t *testing.T) {
	quiet(t)
	f := &fakeService{deadline: time.Minute}
	srv := httptest.NewServer(handler(t, f))
	defer srv.Close()
	post := func(path string, accept string) *http.Response {
		req := newReq(http.MethodPost, srv.URL+path, strings.NewReader(briefingBody))
		req.RequestURI = ""
		if accept != "" {
			req.Header.Set("Accept", accept)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}
	gotFirst := make(chan struct{})
	var once sync.Once
	release := func() { once.Do(func() { close(gotFirst) }) }
	defer release()        // falha no meio não deixa a geração presa
	var waited atomic.Bool // o cliente não viu o 1º evento a tempo (faltou flush)
	f.generate = func(in app.GenerateInput) (app.PlanResult, error) {
		in.Progress("title")
		select { // o primeiro evento chega antes de a geração terminar
		case <-gotFirst:
		case <-time.After(3 * time.Second):
			waited.Store(true)
		}
		in.Progress("content")
		return app.PlanResult{Plan: samplePlan(), CreditsUsed: 6, Available: 594}, nil
	}
	resp := post("/api/v1/ai/lesson-plans/generate?stream=1", "")
	if resp.StatusCode != 200 || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") ||
		resp.Header.Get("X-Accel-Buffering") != "no" || resp.Header.Get("Cache-Control") != "no-cache" {
		t.Fatalf("status = %d %s", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	br := bufio.NewReader(resp.Body)
	first, _ := br.ReadString('\n')
	if waited.Load() {
		t.Fatal("o primeiro evento só chegou no fim da geração (sem flush)")
	}
	if first != "event: progress\n" {
		t.Fatalf("primeira linha = %q", first)
	}
	release()
	events := readSSE(t, io.MultiReader(strings.NewReader(first), br))
	resp.Body.Close()
	if len(events) != 3 || events[0].data["section"] != "title" || events[1].data["section"] != "content" ||
		events[2].name != "plan" || events[2].data["creditsUsed"] != 6.0 || events[2].data["plan"].(map[string]any)["id"] != planID {
		t.Fatalf("eventos = %+v", events)
	}
	// falha no meio
	f.generate = func(in app.GenerateInput) (app.PlanResult, error) {
		in.Progress("title")
		return app.PlanResult{}, domain.InvalidOutput(nil)
	}
	resp = post("/api/v1/ai/lesson-plans/generate", "text/event-stream")
	events = readSSE(t, resp.Body)
	resp.Body.Close()
	last := events[len(events)-1]
	if resp.StatusCode != 200 || len(events) != 2 || last.name != "error" || last.data["status"] != 502.0 ||
		last.data["error"].(map[string]any)["message"] != domain.MsgInvalidOutput {
		t.Fatalf("erro no meio = %+v", events)
	}
	// erro antes de começar: JSON comum
	f.generate = func(app.GenerateInput) (app.PlanResult, error) {
		return app.PlanResult{}, errs.NewPaymentRequired(domain.MsgInsufficient)
	}
	resp = post("/api/v1/ai/lesson-plans/generate?stream=1", "")
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 402 || !strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json") || !strings.Contains(string(body), "Créditos de IA insuficientes.") {
		t.Fatalf("antes de começar = %d %s", resp.StatusCode, body)
	}
}

// BR-51: a ação de IA não é cortada pelo WriteTimeout do servidor.
func TestActionOutlivesServerWriteTimeout(t *testing.T) {
	quiet(t)
	f := &fakeService{deadline: 5 * time.Second}
	f.generate = func(app.GenerateInput) (app.PlanResult, error) {
		time.Sleep(700 * time.Millisecond)
		return app.PlanResult{Plan: samplePlan()}, nil
	}
	srv := httptest.NewUnstartedServer(handler(t, f))
	srv.Config.WriteTimeout = 300 * time.Millisecond
	srv.Start()
	defer srv.Close()
	req := newReq(http.MethodPost, srv.URL+"/api/v1/ai/lesson-plans/generate", strings.NewReader(briefingBody))
	req.RequestURI = ""
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("ação cortada: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != 201 {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

func TestClarify(t *testing.T) {
	f := &fakeService{}
	rec := serve(t, f, http.MethodPost, "/api/v1/ai/lesson-plans/clarify", briefingBody)
	m := decodeMap(t, rec)
	if rec.Code != 200 || m["creditsUsed"] != 1.0 || len(m["questions"].([]any)) != 1 || f.briefing.Theme != "Frações" {
		t.Fatalf("%d %v", rec.Code, m)
	}
	if rec := serve(t, &fakeService{}, http.MethodPost, "/api/v1/ai/lesson-plans/clarify", `{`); rec.Code != 400 {
		t.Fatalf("corpo quebrado → %d", rec.Code)
	}
}

// FR-59 e FR-60: professor vê só o disponível; backoffice só para platform admin.
func TestWallet(t *testing.T) {
	view := app.WalletView{Period: "2026-12", MonthlyAllowance: 600, MonthlyRemaining: 594, ExtraCredits: 5, Available: 599, Reserved: 1, Full: true,
		Ledger:            []domain.LedgerEntry{{ID: "op", Kind: domain.LedgerDebit, Action: domain.ActionGenerateLesson, Credits: 6, CreatedAt: t0}},
		MonthCostMicroUSD: 1_234_567, UnpricedCalls: 2}
	f := &fakeService{view: view}
	rec := serve(t, f, http.MethodGet, "/api/v1/ai/wallet", "")
	if m := decodeMap(t, rec); rec.Code != 200 || len(m) != 2 || m["available"] != 599.0 || m["period"] != "2026-12" {
		t.Fatalf("professor = %v", m)
	}
	rec = serve(t, f, http.MethodGet, "/api/v1/ai/wallet", "", role(reqctx.RoleCoordinator))
	m := decodeMap(t, rec)
	if m["monthlyAllowance"] != 600.0 || m["reserved"] != 1.0 || len(m["ledger"].([]any)) != 1 || m["monthCostUsd"] != nil {
		t.Fatalf("coordenador = %v", m)
	}
	if rec := serve(t, f, http.MethodGet, "/api/v1/backoffice/schools/"+schoolID+"/ai-wallet", "", role(reqctx.RoleSchoolAdmin)); rec.Code != 403 {
		t.Fatalf("admin da escola no backoffice → %d", rec.Code)
	}
	rec = serve(t, f, http.MethodGet, "/api/v1/backoffice/schools/sch-9/ai-wallet", "", platformAdmin)
	m = decodeMap(t, rec)
	if rec.Code != 200 || m["monthCostUsd"] != 1.234567 || m["unpricedCalls"] != 2.0 || f.grant[1] != "sch-9" {
		t.Fatalf("backoffice = %d %v", rec.Code, m)
	}
	rec = serve(t, f, http.MethodPost, "/api/v1/backoffice/schools/sch-9/ai-wallet/grants", `{"credits":20,"reason":"piloto"}`, platformAdmin)
	if rec.Code != 201 || f.grant != [4]any{userID, "sch-9", 20, "piloto"} {
		t.Fatalf("grant = %d %v", rec.Code, f.grant)
	}
	if rec := serve(t, f, http.MethodPost, "/api/v1/backoffice/schools/sch-9/ai-wallet/grants", `{"credits":"x"}`, platformAdmin); rec.Code != 422 {
		t.Fatalf("grant inválido → %d", rec.Code)
	}
	f.err = errs.NewNotFound("carteira de IA não encontrada")
	if rec := serve(t, f, http.MethodGet, "/api/v1/ai/wallet", ""); rec.Code != 404 {
		t.Fatalf("erro → %d", rec.Code)
	}
}

func TestSkills(t *testing.T) {
	f := &fakeService{}
	rec := serve(t, f, http.MethodGet, "/api/v1/ai/bncc-skills?classGroupId=c&subjectId=s&q=fra&codes=EF06MA07,+EF06MA09,,&limit=5", "")
	if rec.Code != 200 || !reflect.DeepEqual(f.skillQ, app.SkillQuery{ClassGroupID: "c", SubjectID: "s", Q: "fra", Codes: []string{"EF06MA07", "EF06MA09"}, Limit: 5}) {
		t.Fatalf("%d %+v", rec.Code, f.skillQ)
	}
	if items := decodeMap(t, rec)["items"].([]any); len(items) != 1 {
		t.Fatalf("items = %v", items)
	}
	if rec := serve(t, f, http.MethodGet, "/api/v1/ai/bncc-skills?limit=dez", ""); rec.Code != 422 {
		t.Fatalf("limit inválido → %d", rec.Code)
	}
}

// FR-71 e FR-73: ação e adaptação, com versão obrigatória na ação.
func TestTransformAndAdapt(t *testing.T) {
	f := &fakeService{}
	rec := serve(t, f, http.MethodPost, "/api/v1/ai/lesson-plans/"+planID+"/ai/simplify", `{"expectedVersion":3,"section":"stages","instruction":"curto"}`)
	m := decodeMap(t, rec)
	if rec.Code != 200 || m["summary"] != "feito" || m["creditsUsed"] != 1.0 ||
		f.transform != (app.TransformInput{PlanID: planID, Action: domain.AISimplify, Section: domain.SectionStages, Instruction: "curto", ExpectedVersion: 3}) {
		t.Fatalf("%d %v %+v", rec.Code, m, f.transform)
	}
	if rec := serve(t, f, http.MethodPost, "/api/v1/ai/lesson-plans/"+planID+"/ai/simplify", `{}`); rec.Code != 422 {
		t.Fatalf("sem versão → %d", rec.Code)
	}
	if rec := serve(t, f, http.MethodPost, "/api/v1/ai/lesson-plans/"+planID+"/ai/simplify", `{`); rec.Code != 400 {
		t.Fatalf("corpo quebrado → %d", rec.Code)
	}
	rec = serve(t, f, http.MethodPost, "/api/v1/ai/lesson-plans/"+planID+"/adaptations", `{"action":"adapt_asd"}`)
	if rec.Code != 201 || f.transform.Action != domain.AIAdaptASD || f.transform.PlanID != planID {
		t.Fatalf("adaptação = %d %+v", rec.Code, f.transform)
	}
	f.replayed = true
	if rec := serve(t, f, http.MethodPost, "/api/v1/ai/lesson-plans/"+planID+"/adaptations", `{"action":"adapt_asd"}`); rec.Code != 200 {
		t.Fatalf("adaptação existente → %d", rec.Code)
	}
	if rec := serve(t, f, http.MethodPost, "/api/v1/ai/lesson-plans/"+planID+"/adaptations", `{"x":1}`); rec.Code != 422 {
		t.Fatalf("corpo inválido → %d", rec.Code)
	}
	rec = serve(t, f, http.MethodGet, "/api/v1/ai/lesson-plans/"+planID+"/adaptations", "")
	if items := decodeMap(t, rec)["items"].([]any); rec.Code != 200 || len(items) != 1 || items[0].(map[string]any)["content"] != nil {
		t.Fatalf("lista = %d %v", rec.Code, items)
	}
}

// FR-74..FR-76: à mão, listar, abrir, editar e apagar.
func TestPlans(t *testing.T) {
	f := &fakeService{}
	body := `{"classGroupId":"c","subjectId":"s","kind":"ANNUAL","title":"Ano","content":{"objectives":["o"],"stages":[{"name":"A","durationMinutes":10,"skills":["EF06MA07"]}],"activities":[{"title":"t","durationMinutes":5}],"skills":[{"code":"EF06MA07"}]},"annual":{"periodKind":"BIMESTRE","periods":[{"name":"1º","units":[{"title":"U","lessons":4,"skills":[{"code":"EF06MA09"}]}]}]}}`
	rec := serve(t, f, http.MethodPost, "/api/v1/ai/lesson-plans", body)
	in := f.manual
	if rec.Code != 201 || in.ClassGroupID != "c" || in.Kind != domain.KindAnnual || in.Title != "Ano" || in.Content.Stages[0].Skills[0] != "EF06MA07" ||
		in.Content.Activities[0].Title != "t" || in.Annual == nil || in.Annual.Periods[0].Units[0].Skills[0].Code != "EF06MA09" || in.Content.Skills[0].Code != "EF06MA07" {
		t.Fatalf("%d %+v", rec.Code, in)
	}
	if rec := serve(t, f, http.MethodPost, "/api/v1/ai/lesson-plans", `{"classGroupId":"c","subjectId":"s"}`); rec.Code != 201 || f.manual.Annual != nil {
		t.Fatalf("sem conteúdo → %d", rec.Code)
	}
	rec = serve(t, f, http.MethodGet, "/api/v1/ai/lesson-plans?classGroupId=c&subjectId=s&kind=LESSON&origin=AI&cursor=k&limit=10", "")
	m := decodeMap(t, rec)
	item := m["items"].([]any)[0].(map[string]any)
	if rec.Code != 200 || m["nextCursor"] != "next" || item["authorName"] != "Ana" || item["content"] != nil || item["wizardInput"] != nil ||
		f.planQ != (app.PlanQuery{ClassGroupID: "c", SubjectID: "s", Kind: domain.KindLesson, Origin: domain.OriginAI, Cursor: "k", Limit: 10}) {
		t.Fatalf("lista = %d %v %+v", rec.Code, m, f.planQ)
	}
	if rec := serve(t, f, http.MethodGet, "/api/v1/ai/lesson-plans?limit=x", ""); rec.Code != 422 {
		t.Fatalf("limit inválido → %d", rec.Code)
	}
	rec = serve(t, f, http.MethodGet, "/api/v1/ai/lesson-plans/"+planID, "")
	if m := decodeMap(t, rec); rec.Code != 200 || m["content"] == nil || m["annual"] != nil {
		t.Fatalf("leitura = %v", m)
	}
	rec = serve(t, f, http.MethodPatch, "/api/v1/ai/lesson-plans/"+planID, `{"expectedVersion":3,"title":"Novo","content":{"objectives":["x"]},"annual":{"periodKind":"SEMESTRE"}}`)
	if rec.Code != 200 || f.expected != 3 || *f.edit.Title != "Novo" || f.edit.DurationMinutes != nil || f.edit.Content.Objectives[0] != "x" || f.edit.Annual.PeriodKind != domain.PeriodSemester {
		t.Fatalf("edição = %d %+v", rec.Code, f.edit)
	}
	if rec := serve(t, f, http.MethodPatch, "/api/v1/ai/lesson-plans/"+planID, `{"title":"x"}`); rec.Code != 422 {
		t.Fatalf("sem versão → %d", rec.Code)
	}
	if rec := serve(t, f, http.MethodPatch, "/api/v1/ai/lesson-plans/"+planID, `{`); rec.Code != 400 {
		t.Fatalf("corpo quebrado → %d", rec.Code)
	}
	if rec := serve(t, f, http.MethodPost, "/api/v1/ai/lesson-plans", `{`); rec.Code != 400 {
		t.Fatalf("corpo quebrado → %d", rec.Code)
	}
	if rec := serve(t, f, http.MethodDelete, "/api/v1/ai/lesson-plans/"+planID, ""); rec.Code != 204 || rec.Body.Len() != 0 {
		t.Fatalf("exclusão → %d", rec.Code)
	}
	f.err = errs.NewForbidden(domain.MsgOnlyAuthor)
	if rec := serve(t, f, http.MethodDelete, "/api/v1/ai/lesson-plans/"+planID, ""); rec.Code != 403 {
		t.Fatalf("exclusão proibida → %d", rec.Code)
	}
}

// RF-GW-02: /api/v1/ai/** exige escola ativa (do gateway).
func TestRequiresSchool(t *testing.T) {
	rec := serve(t, &fakeService{}, http.MethodGet, "/api/v1/ai/wallet", "", func(q *http.Request) { q.Header.Del(gateway.DevSchoolHeader); q.Header.Del(gateway.DevRoleHeader) })
	if rec.Code != 422 {
		t.Fatalf("sem escola → %d", rec.Code)
	}
}

// Ida e volta domínio → JSON → domínio: campo esquecido no mapeamento aparece aqui.
func TestPlanJSONRoundTrip(t *testing.T) {
	c := domain.Content{Summary: "s", Objectives: []string{"o"}, Competencies: []domain.BNCCRef{{Code: "CG02", Description: "c"}},
		Skills: []domain.BNCCRef{{Code: "EF06MA07", Description: "d"}}, Syllabus: "sy", Methodology: "m",
		Stages:    []domain.Stage{{Name: "A", DurationMinutes: 10, Description: "de", TeacherScript: "ts", StudentAction: "sa", Skills: []string{"EF06MA09"}}},
		Resources: []string{"r"}, Assessment: []string{"a"}, Activities: []domain.Activity{{Title: "t", Description: "td", DurationMinutes: 5}},
		Homework: "h", Notes: "n"}
	an := &domain.Annual{PeriodKind: domain.PeriodBimester, PeriodNumber: 2, LessonsPerWeek: 3, Periods: []domain.AnnualPeriod{
		{Name: "2º bimestre", Assessment: []string{"prova"}, Units: []domain.AnnualUnit{{Title: "U", Contents: []string{"x"},
			Skills: []domain.BNCCRef{{Code: "EF06MA01", Description: "e"}}, Lessons: 8, Methodology: "mm"}}}}}
	wiz := &domain.Briefing{ClassGroupID: "c", SubjectID: "s", Kind: domain.KindAnnual, Base: domain.BaseBook, Theme: "t",
		PreferredSkills: []string{"EF06MA01"}, KnowledgeObjects: "k", LearningObjectives: "l", DurationMinutes: 0,
		Methodology: domain.MethodologyFiveE, Language: domain.LanguageES, Clarifications: []domain.Clarification{{Question: "q", Answer: "a"}},
		BookSummary: "b", PeriodKind: domain.PeriodBimester, PeriodNumber: 2, LessonsPerWeek: 3,
		BookFile: &domain.File{Name: "l.pdf", ContentType: "application/pdf"}}
	p := samplePlan()
	p.Kind, p.Content, p.Annual, p.Wizard = domain.KindAnnual, c, an, wiz
	raw, err := json.Marshal(planJSON(p, true))
	if err != nil {
		t.Fatal(err)
	}
	var back PlanJSON
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	if got := back.Content.domain(); !reflect.DeepEqual(got, c) {
		t.Fatalf("conteúdo:\n%+v\n%+v", got, c)
	}
	if got := back.Annual.domain(); !reflect.DeepEqual(got, an) {
		t.Fatalf("anual:\n%+v\n%+v", got, an)
	}
	gotWiz := back.WizardInput.BriefingJSON.domain()
	want := *wiz
	want.BookFile = nil
	if !reflect.DeepEqual(gotWiz, want) || *back.WizardInput.BookFile != (FileJSON{Name: "l.pdf", ContentType: "application/pdf"}) {
		t.Fatalf("briefing:\n%+v\n%+v", gotWiz, want)
	}
	if strings.Contains(string(raw), `"data"`) {
		t.Fatal("bytes do arquivo na resposta")
	}
}
