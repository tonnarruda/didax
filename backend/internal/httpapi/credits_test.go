package httpapi_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	appcredits "github.com/tonnarruda/didax/backend/internal/app/credits"
	"github.com/tonnarruda/didax/backend/internal/app/notifications"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// SPEC-018 F2: cobrança nas rotas de IA.

var (
	crCoord = map[string]string{
		httpapi.HeaderUser: "usr_coord", httpapi.HeaderName: "Coord", httpapi.HeaderRole: "coordenador", httpapi.HeaderTenant: "sch_a",
	}
	crStudent = map[string]string{
		httpapi.HeaderUser: "stu_bia", httpapi.HeaderName: "Bia", httpapi.HeaderRole: "aluno", httpapi.HeaderTenant: "sch_a",
	}
	planBody = map[string]any{"subject": "Matemática", "grade": "9º ano", "theme": "Frações"}
)

type creditsAPI struct {
	*api
	repo *memrepo.Repo
	svc  *appcredits.Service
}

// newCreditsAPI monta a escola sch_a com a professora usr_ana ativa e a
// franquia mensal dada.
func newCreditsAPI(t *testing.T, monthly int, mode school.CreditsMode) *creditsAPI {
	t.Helper()
	c := &creditsAPI{}
	c.api = newAPIWithDeps(t, nil, func(repo *memrepo.Repo, clock *sys.FixedClock, deps *httpapi.Deps) {
		ctx := context.Background()
		sc, err := school.New("sch_a", "Escola A", clock.Now())
		if err != nil {
			t.Fatal(err)
		}
		sc.CreditsMonthly, sc.CreditsMode = monthly, mode
		if err := repo.InsertSchool(ctx, sc); err != nil {
			t.Fatal(err)
		}
		for _, u := range []*identity.User{
			{ID: "usr_ana", Username: "ana", Name: "Prof. Ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a", Status: identity.StatusActive},
			{ID: "usr_coord", Username: "coord", Name: "Coord", Role: lessonplan.RoleCoordinator, TenantID: "sch_a", Status: identity.StatusActive},
		} {
			u.CreatedAt = clock.Now()
			if err := repo.InsertUser(ctx, u); err != nil {
				t.Fatal(err)
			}
		}
		c.repo = repo
		c.svc = appcredits.New(repo, repo, repo, clock, &sys.SeqIDGen{}, nil).WithUsers(repo).WithTeacherCaps(repo)
		deps.Credits = c.svc
		deps.Notifications = notifications.New(deps.Calendar, repo, repo, clock).WithCredits(c.svc)
	})
	return c
}

func (c *creditsAPI) balance(t *testing.T) appcredits.Balance {
	t.Helper()
	b, err := c.svc.Balance(context.Background(), "sch_a")
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func (c *creditsAPI) entries(t *testing.T) []credits.Entry {
	t.Helper()
	e, err := c.svc.Entries(context.Background(), "sch_a", 100)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// CR-06, CR-11: gerar plano debita 6; a coordenação vê o consumo por
// professora e por funcionalidade, em créditos.
func TestGenerateDebitsCreditsAndCoordinatorSeesUsage(t *testing.T) {
	c := newCreditsAPI(t, 100, school.CreditsActive)
	if rec := c.do(http.MethodPost, "/v1/lesson-plans/generate", planBody); rec.Code != http.StatusCreated {
		t.Fatalf("gerar = %d %s", rec.Code, rec.Body)
	}
	rec := c.doAs(http.MethodGet, "/v1/ai/credits", nil, crCoord)
	if rec.Code != http.StatusOK {
		t.Fatalf("créditos = %d %s", rec.Code, rec.Body)
	}
	got := decode(t, rec)
	if got["allowance"] != 100.0 || got["used"] != 6.0 || got["available"] != 94.0 || got["mode"] != "ativo" || got["blocked"] != false {
		t.Fatalf("saldo = %v", got)
	}
	byUser := got["by_user"].([]any)
	if len(byUser) != 1 || byUser[0].(map[string]any)["name"] != "Prof. Ana" || byUser[0].(map[string]any)["credits"] != 6.0 {
		t.Fatalf("por usuário = %v", byUser)
	}
	byFeature := got["by_feature"].([]any)
	if len(byFeature) != 1 || byFeature[0].(map[string]any)["feature"] != "plano_gerar" {
		t.Fatalf("por funcionalidade = %v", byFeature)
	}
	teachers := got["by_teacher"].([]any)
	if len(teachers) != 1 || got["prev_period"] != "2026-04" {
		t.Fatalf("por professor = %v (mês anterior %v)", teachers, got["prev_period"])
	}
	ana := teachers[0].(map[string]any)
	if ana["name"] != "Prof. Ana" || ana["credits"] != 6.0 || ana["prev_credits"] != 0.0 || ana["active"] != true ||
		ana["by_feature"].([]any)[0].(map[string]any)["feature"] != "plano_gerar" {
		t.Fatalf("Ana = %v", ana)
	}
	if staff := got["staff"].([]any); len(staff) != 0 {
		t.Fatalf("coordenação sem uso apareceu: %v", staff)
	}
	// Nenhum valor em dinheiro na resposta (CR-11).
	if body := rec.Body.String(); strings.Contains(body, "usd") || strings.Contains(body, "cost") {
		t.Fatalf("resposta com dinheiro: %s", body)
	}
}

// A resposta que cobrou avisa o app para recarregar o saldo na hora; a que não
// cobra (leitura do saldo) não avisa.
func TestChargedResponseSignalsCreditsChanged(t *testing.T) {
	c := newCreditsAPI(t, 100, school.CreditsActive)
	rec := c.do(http.MethodPost, "/v1/lesson-plans/generate", planBody)
	if rec.Code != http.StatusCreated || rec.Header().Get("X-Didax-Credits-Changed") != "1" {
		t.Fatalf("gerar = %d, cabeçalho %q", rec.Code, rec.Header().Get("X-Didax-Credits-Changed"))
	}
	if rec := c.doAs(http.MethodGet, "/v1/ai/credits", nil, crCoord); rec.Header().Get("X-Didax-Credits-Changed") != "" {
		t.Fatal("consulta do saldo não pode avisar mudança")
	}
}

// CR-01, D3: perguntas valem 1; plano anual tem peso e funcionalidade próprios.
func TestClarifyAndAnnualUseTheirOwnWeights(t *testing.T) {
	c := newCreditsAPI(t, 100, school.CreditsActive)
	if rec := c.do(http.MethodPost, "/v1/lesson-plans/clarify", planBody); rec.Code != http.StatusOK {
		t.Fatalf("perguntas = %d %s", rec.Code, rec.Body)
	}
	annual := map[string]any{"subject": "História", "grade": "7º ano", "kind": "anual", "period_kind": "bimestre", "lessons_per_week": 2}
	if rec := c.do(http.MethodPost, "/v1/lesson-plans/generate", annual); rec.Code != http.StatusCreated {
		t.Fatalf("anual = %d %s", rec.Code, rec.Body)
	}
	if b := c.balance(t); b.Used != 1+7 {
		t.Fatalf("usado = %d, quer 8", b.Used)
	}
	feats := map[string]int{}
	for _, e := range c.entries(t) {
		feats[string(e.Feature)] += e.Credits
	}
	if feats["plano_perguntas"] != 1 || feats["plano_anual"] != 7 || feats["plano_gerar"] != 0 {
		t.Fatalf("extrato por funcionalidade = %v", feats)
	}
}

// CR-07, D2: falha da IA devolve o crédito.
func TestAIFailureRefundsCredits(t *testing.T) {
	c := newCreditsAPI(t, 100, school.CreditsActive)
	c.fake.Err = errors.New("anthropic fora")
	if rec := c.do(http.MethodPost, "/v1/lesson-plans/generate", planBody); rec.Code < 500 {
		t.Fatalf("gerar com IA fora = %d", rec.Code)
	}
	if b := c.balance(t); b.Used != 0 {
		t.Fatalf("usado = %d depois da falha", b.Used)
	}
	kinds := map[credits.Kind]int{}
	for _, e := range c.entries(t) {
		kinds[e.Kind] += e.Credits
	}
	if kinds[credits.KindDebit] != 6 || kinds[credits.KindRefund] != 6 {
		t.Fatalf("extrato = %v", kinds)
	}
}

// CR-07: no SSE o status já saiu 200; o erro vai pelo evento e devolve mesmo assim.
func TestStreamFailureRefundsCredits(t *testing.T) {
	c := newCreditsAPI(t, 100, school.CreditsActive)
	c.fake.Err = errors.New("anthropic fora")
	rec := c.do(http.MethodPost, "/v1/lesson-plans/generate?stream=1", planBody)
	if !strings.Contains(rec.Body.String(), "event: error") && rec.Code < 400 {
		t.Fatalf("stream sem erro: %d %s", rec.Code, rec.Body)
	}
	if b := c.balance(t); b.Used != 0 {
		t.Fatalf("usado = %d depois da falha no stream", b.Used)
	}
}

// CR-08: sem saldo no modo ativo, 402 e nenhuma chamada à IA; o resto do
// produto segue funcionando. A coordenação (sem cota) esgota a franquia; a
// professora ainda tem cota e recebe o erro da escola, não o próprio limite.
func TestExhaustedQuotaReturns402WithoutCallingAI(t *testing.T) {
	c := newCreditsAPI(t, 6, school.CreditsActive)
	if _, err := c.svc.Reserve(context.Background(), appcredits.ReserveInput{TenantID: "sch_a", UserID: "usr_coord", Feature: usage.FeaturePlanGenerate, Key: "coord-1"}); err != nil {
		t.Fatalf("coordenação = %v", err)
	}
	calls := c.fake.GenerateCalls
	rec := c.do(http.MethodPost, "/v1/lesson-plans/generate", planBody)
	if rec.Code != http.StatusPaymentRequired {
		t.Fatalf("sem saldo = %d %s", rec.Code, rec.Body)
	}
	e := decode(t, rec)["error"].(map[string]any)
	if e["code"] != "ai_quota_exhausted" || !strings.Contains(e["message"].(string), "Fale com a coordenação") {
		t.Fatalf("erro = %v", e)
	}
	if c.fake.GenerateCalls != calls {
		t.Fatal("chamou a IA sem saldo")
	}
	if rec := c.do(http.MethodGet, "/v1/lesson-plans", nil); rec.Code != http.StatusOK {
		t.Fatalf("listar planos sem saldo = %d %s", rec.Code, rec.Body)
	}
	// Pacote liberado: a IA volta.
	if _, err := c.svc.Grant(context.Background(), appcredits.GrantInput{TenantID: "sch_a", Credits: 500, Reason: credits.ReasonSold}); err != nil {
		t.Fatal(err)
	}
	if rec := c.do(http.MethodPost, "/v1/lesson-plans/generate", planBody); rec.Code != http.StatusCreated {
		t.Fatalf("com pacote = %d %s", rec.Code, rec.Body)
	}
}

// Princípio 6: modo sombra nunca bloqueia; o excedente fica no extrato.
func TestShadowModeDoesNotBlock(t *testing.T) {
	c := newCreditsAPI(t, 0, school.CreditsShadow)
	for i := 0; i < 2; i++ {
		if rec := c.do(http.MethodPost, "/v1/lesson-plans/generate", planBody); rec.Code != http.StatusCreated {
			t.Fatalf("sombra %d = %d %s", i, rec.Code, rec.Body)
		}
	}
	over := 0
	for _, e := range c.entries(t) {
		if e.Kind == credits.KindOverage {
			over += e.Credits
		}
	}
	if over != 12 {
		t.Fatalf("excedente = %d", over)
	}
}

// CR-06, CR-07: correção por foto cobra 1 crédito a cada 4 folhas do professor
// no mês; arquivo que falha sai da conta, e o bloco só volta se ficar vazio.
func TestScanImportChargesPerFileAndRefundsFailures(t *testing.T) {
	c := newCreditsAPI(t, 100, school.CreditsActive)
	classRec := c.do(http.MethodPost, "/v1/classes", map[string]any{"name": "9º A"})
	classID := decode(t, classRec)["id"].(string)
	studentRec := c.do(http.MethodPost, "/v1/classes/"+classID+"/students", map[string]any{"name": "Maria"})
	studentID := decode(t, studentRec)["students"].([]any)[0].(map[string]any)["id"].(string)
	asmRec := c.do(http.MethodPost, "/v1/assessments", map[string]any{
		"title": "Prova", "subject": "História", "grade": "9º ano", "class_ids": []string{classID},
		"items": []map[string]any{{"prompt": "2+2?", "type": "open", "answer": "4", "points": 1, "difficulty": "easy"}},
	})
	if asmRec.Code != http.StatusCreated {
		t.Fatalf("prova = %d %s", asmRec.Code, asmRec.Body)
	}
	assessmentID := decode(t, asmRec)["id"].(string)

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	_ = w.WriteField("assessment_id", assessmentID)
	_ = w.WriteField("class_id", classID)
	for _, sid := range []string{studentID, "stu_fora_1", "stu_fora_2"} {
		_ = w.WriteField("student_ids", sid)
		_ = w.WriteField("student_names", "X")
		part, _ := w.CreateFormFile("files", "prova.jpg")
		_, _ = part.Write([]byte{0xff, 0xd8, 0xff, 0xd9})
	}
	_ = w.Close()
	req := httptest.NewRequest(http.MethodPost, "/v1/corrections/import", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set(httpapi.HeaderUser, "usr_ana")
	req.Header.Set(httpapi.HeaderName, "Prof. Ana")
	req.Header.Set(httpapi.HeaderRole, "professor")
	req.Header.Set(httpapi.HeaderTenant, "sch_a")
	rec := httptest.NewRecorder()
	c.handler.ServeHTTP(rec, req)
	body := decode(t, rec)
	if len(body["items"].([]any)) != 1 || len(body["errors"].([]any)) != 2 {
		t.Fatalf("importação = %d %v", rec.Code, body)
	}
	if b := c.balance(t); b.Used != 3 {
		t.Fatalf("usado = %d, quer 3 (v9: 3 por folha; as 2 que falharam devolvem o peso delas)", b.Used)
	}
}

// CR-11: professora vê só bloqueio e disponível; aluno não tem acesso.
func TestCreditsEndpointByRole(t *testing.T) {
	c := newCreditsAPI(t, 100, school.CreditsActive)
	rec := c.do(http.MethodGet, "/v1/ai/credits", nil)
	got := decode(t, rec)
	if rec.Code != http.StatusOK || got["blocked"] != false || got["available"] != 100.0 || got["by_user"] != nil {
		t.Fatalf("professora = %d %v", rec.Code, got)
	}
	if rec := c.doAs(http.MethodGet, "/v1/ai/credits", nil, crStudent); rec.Code != http.StatusForbidden {
		t.Fatalf("aluno = %d", rec.Code)
	}
}

// Papel antes da cobrança: coordenação não gera e não gasta crédito.
func TestForbiddenRoleIsNotCharged(t *testing.T) {
	c := newCreditsAPI(t, 100, school.CreditsActive)
	if rec := c.doAs(http.MethodPost, "/v1/lesson-plans/generate", planBody, crCoord); rec.Code != http.StatusForbidden {
		t.Fatalf("coordenação gerando = %d", rec.Code)
	}
	if rec := c.doAs(http.MethodPost, "/v1/ai/threads/current/messages", map[string]any{"content": "oi"}, crStudent); rec.Code != http.StatusForbidden {
		t.Fatalf("aluno no chat = %d", rec.Code)
	}
	if len(c.entries(t)) != 0 {
		t.Fatalf("extrato = %+v", c.entries(t))
	}
}

// CR-06: mensagem ao Tuco vale 1; a coordenação também usa o chat.
func TestChatChargesPerMessage(t *testing.T) {
	c := newCreditsAPI(t, 100, school.CreditsActive)
	if rec := c.doAs(http.MethodPost, "/v1/ai/threads/current/messages", map[string]any{"content": "oi"}, crCoord); rec.Code >= 300 {
		t.Fatalf("chat coordenação = %d %s", rec.Code, rec.Body)
	}
	if b := c.balance(t); b.Used != 1 {
		t.Fatalf("usado = %d", b.Used)
	}
	// O uso da coordenação fica fora da lista de professores (CR-11).
	got := decode(t, c.doAs(http.MethodGet, "/v1/ai/credits", nil, crCoord))
	staff := got["staff"].([]any)
	if len(staff) != 1 || staff[0].(map[string]any)["role"] != "coordenador" || staff[0].(map[string]any)["credits"] != 1.0 {
		t.Fatalf("coordenação = %v", staff)
	}
	for _, tr := range got["by_teacher"].([]any) {
		if tr.(map[string]any)["user_id"] == "usr_coord" {
			t.Fatal("coordenação na lista de professores")
		}
	}
}

// CR-09: 80% e 100% da franquia viram aviso para a coordenação, não para a professora.
func TestQuotaAlertsForCoordination(t *testing.T) {
	c := newCreditsAPI(t, 10, school.CreditsActive)
	if rec := c.do(http.MethodPost, "/v1/lesson-plans/generate", planBody); rec.Code != http.StatusCreated { // 6 de 10
		t.Fatalf("gerar = %d", rec.Code)
	}
	for i := 0; i < 2; i++ { // 8 de 10
		if rec := c.do(http.MethodPost, "/v1/lesson-plans/clarify", planBody); rec.Code != http.StatusOK {
			t.Fatalf("perguntas = %d", rec.Code)
		}
	}
	ids := func(h map[string]string) []string {
		rec := c.doAs(http.MethodGet, "/v1/notifications", nil, h)
		if rec.Code != http.StatusOK {
			t.Fatalf("notificações = %d %s", rec.Code, rec.Body)
		}
		var out []string
		for _, it := range decode(t, rec)["items"].([]any) {
			out = append(out, it.(map[string]any)["id"].(string))
		}
		return out
	}
	if got := ids(crCoord); !hasID(got, "ai-credits-80-2026-05") {
		t.Fatalf("coordenação em 80%% = %v", got)
	}
	if got := ids(map[string]string{httpapi.HeaderUser: "usr_ana", httpapi.HeaderName: "Ana", httpapi.HeaderRole: "professor", httpapi.HeaderTenant: "sch_a"}); hasID(got, "ai-credits-80-2026-05") {
		t.Fatalf("professora recebeu aviso de cota: %v", got)
	}
	if rec := c.do(http.MethodPost, "/v1/lesson-plans/clarify", planBody); rec.Code != http.StatusOK { // 9 de 10
		t.Fatalf("perguntas = %d", rec.Code)
	}
	if rec := c.do(http.MethodPost, "/v1/lesson-plans/clarify", planBody); rec.Code != http.StatusOK { // 10 de 10
		t.Fatalf("perguntas = %d", rec.Code)
	}
	if got := ids(crCoord); !hasID(got, "ai-credits-100-2026-05") || hasID(got, "ai-credits-80-2026-05") {
		t.Fatalf("coordenação em 100%% = %v", got)
	}
}

func hasID(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}

// CR-18: a coordenação libera os créditos de cada professor (um ou em lote);
// a soma não passa da franquia mais pacotes; o teto bloqueia com código
// próprio, e só coordenação e administração podem liberar.
func TestCoordinatorReleasesTeacherCredits(t *testing.T) {
	c := newCreditsAPI(t, 1000, school.CreditsActive) // 1 professora: migra com 1000
	ana := map[string]string{httpapi.HeaderUser: "usr_ana", httpapi.HeaderName: "Ana", httpapi.HeaderRole: "professor", httpapi.HeaderTenant: "sch_a"}
	put := func(h map[string]string, items ...map[string]any) *httptest.ResponseRecorder {
		return c.doAs(http.MethodPut, "/v1/ai/credits/allocations", map[string]any{"items": items}, h)
	}
	item := func(id string, n int) map[string]any { return map[string]any{"user_id": id, "credits": n} }

	for _, h := range []map[string]string{ana, crStudent} {
		if rec := put(h, item("usr_ana", 8)); rec.Code != http.StatusForbidden {
			t.Fatalf("%s liberando = %d", h[httpapi.HeaderRole], rec.Code)
		}
	}
	// A cota automática, o limite menor e o extra saíram: as rotas não existem mais.
	for _, path := range []string{"/v1/ai/credits/default-cap", "/v1/ai/credits/teachers/usr_ana/cap", "/v1/ai/credits/teachers/usr_ana/extra"} {
		if rec := c.doAs(http.MethodPut, path, map[string]any{"mode": "valor", "cap": 8, "credits": 8}, crCoord); rec.Code == http.StatusOK {
			t.Fatalf("%s ainda aceito = %d", path, rec.Code)
		}
	}
	coord := decode(t, c.doAs(http.MethodGet, "/v1/ai/credits", nil, crCoord))
	row := coord["by_teacher"].([]any)[0].(map[string]any)
	if coord["pool"] != 1000.0 || coord["allocated"] != 1000.0 || coord["active_teachers"] != 1.0 || row["cap"] != 1000.0 || row["cap_source"] != "liberado" {
		t.Fatalf("depois da migração = %v, linha %v", coord, row)
	}
	if _, ok := coord["quota"]; ok {
		t.Fatal("a cota automática ainda aparece na resposta")
	}
	for name, rec := range map[string]*httptest.ResponseRecorder{
		"vazio":          put(crCoord),
		"negativo":       put(crCoord, item("usr_ana", -5)),
		"acima do saldo": put(crCoord, item("usr_ana", 1001)),
		"repetido":       put(crCoord, item("usr_ana", 5), item("usr_ana", 6)),
	} {
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("%s = %d %s", name, rec.Code, rec.Body)
		}
	}
	if rec := put(crCoord, item("usr_fantasma", 1)); rec.Code != http.StatusNotFound {
		t.Fatalf("professor inexistente = %d", rec.Code)
	}
	rec := put(crCoord, item("usr_ana", 6))
	if m := decode(t, rec); rec.Code != http.StatusOK || m["items"].([]any)[0].(map[string]any)["cap"] != 6.0 {
		t.Fatalf("liberar 6 = %d %s", rec.Code, rec.Body)
	}
	if rec := c.do(http.MethodPost, "/v1/lesson-plans/generate", planBody); rec.Code != http.StatusCreated {
		t.Fatalf("primeiro plano = %d", rec.Code)
	}
	calls := c.fake.GenerateCalls
	rec = c.do(http.MethodPost, "/v1/lesson-plans/generate", planBody)
	if rec.Code != http.StatusPaymentRequired {
		t.Fatalf("no limite = %d %s", rec.Code, rec.Body)
	}
	if e := decode(t, rec)["error"].(map[string]any); e["code"] != "ai_teacher_limit_reached" || !strings.Contains(e["message"].(string), "seu limite mensal") {
		t.Fatalf("erro = %v", e)
	}
	if c.fake.GenerateCalls != calls {
		t.Fatal("chamou a IA com o teto atingido")
	}
	got := decode(t, c.do(http.MethodGet, "/v1/ai/credits", nil))
	if got["teacher_blocked"] != true || got["my_cap"] != 6.0 || got["my_used"] != 6.0 || got["blocked"] != false || got["my_source"] != "liberado" {
		t.Fatalf("professora vê = %v", got)
	}
	coord = decode(t, c.doAs(http.MethodGet, "/v1/ai/credits", nil, crCoord))
	row = coord["by_teacher"].([]any)[0].(map[string]any)
	if row["cap"] != 6.0 || row["cap_reached"] != true || coord["allocated"] != 6.0 {
		t.Fatalf("coordenação vê = %v / liberado %v", row, coord["allocated"])
	}
	// Um pacote entra no mesmo saldo a liberar.
	if _, err := c.svc.Grant(context.Background(), appcredits.GrantInput{TenantID: "sch_a", Credits: 100, Reason: credits.ReasonSold}); err != nil {
		t.Fatal(err)
	}
	if rec := put(crCoord, item("usr_ana", 1100)); rec.Code != http.StatusOK {
		t.Fatalf("liberar franquia + pacote = %d %s", rec.Code, rec.Body)
	}
	if coord := decode(t, c.doAs(http.MethodGet, "/v1/ai/credits", nil, crCoord)); coord["pool"] != 1100.0 || coord["packages_available"] != 100.0 {
		t.Fatalf("saldo a liberar = %v, pacotes %v", coord["pool"], coord["packages_available"])
	}
	if rec := c.do(http.MethodPost, "/v1/lesson-plans/generate", planBody); rec.Code != http.StatusCreated {
		t.Fatalf("depois de liberar mais = %d %s", rec.Code, rec.Body)
	}
}

// O professor vê quanto tem no mês, quanto resta e quanto custa cada ação; a
// coordenação também recebe a tabela de custos.
func TestTeacherSeesOwnBalanceAndCosts(t *testing.T) {
	c := newCreditsAPI(t, 100, school.CreditsActive) // 1 professora: cota 100
	got := decode(t, c.do(http.MethodGet, "/v1/ai/credits", nil))
	costs, _ := got["credits_per_action"].(map[string]any)
	if got["my_base"] != 100.0 || got["my_extra"] != 0.0 || got["my_used"] != 0.0 || got["my_remaining"] != 100.0 ||
		got["my_source"] != "liberado" || got["mode"] != "ativo" {
		t.Fatalf("saldo da professora = %v", got)
	}
	if costs["plano_gerar"] != 6.0 || costs["chat"] != 1.0 || costs["prova"] != 4.0 || costs["correcao_scan"] != 3.0 || costs["correcao_aberta"] != 2.0 || costs["recuperacao"] != 4.0 || costs["quiz"] != 2.0 || costs["quiz_editar"] != 2.0 ||
		costs["letramento_proposta"] != 3.0 || costs["letramento_transcricao"] != 1.0 || costs["letramento_correcao"] != 8.0 || costs["letramento_enem"] != 4.0 || costs["correcao_aberta_lote"] != 1.0 || costs["correcao_transcricao"] != 1.0 || len(costs) != 21 {
		t.Fatalf("custos = %v", costs)
	}
	// O peso dessas ações vale a cada N: questões por lote. Correções, desde a
	// v9, por folha e por entrega (sem bloco).
	units, _ := got["credits_per_units"].(map[string]any)
	if units["prova"] != 10.0 || units["questoes"] != 10.0 || units["recuperacao"] != 10.0 || units["correcao_aberta_lote"] != 10.0 || units["correcao_transcricao"] != 10.0 || len(units) != 5 {
		t.Fatalf("unidades = %v", units)
	}
	if _, ok := got["by_teacher"]; ok {
		t.Fatal("professora recebeu o detalhe da coordenação")
	}
	if rec := c.do(http.MethodPost, "/v1/lesson-plans/generate", planBody); rec.Code != http.StatusCreated {
		t.Fatalf("plano = %d", rec.Code)
	}
	if got := decode(t, c.do(http.MethodGet, "/v1/ai/credits", nil)); got["my_used"] != 6.0 || got["my_remaining"] != 94.0 {
		t.Fatalf("depois de um plano = %v", got)
	}
	// Liberação maior (com pacote) entra no total; o restante nunca passa do saldo da escola.
	if _, err := c.svc.Grant(context.Background(), appcredits.GrantInput{TenantID: "sch_a", Credits: 10, Reason: credits.ReasonSold}); err != nil {
		t.Fatal(err)
	}
	if rec := c.doAs(http.MethodPut, "/v1/ai/credits/allocations", map[string]any{"items": []map[string]any{{"user_id": "usr_ana", "credits": 110}}}, crCoord); rec.Code != http.StatusOK {
		t.Fatalf("liberar 110 = %d %s", rec.Code, rec.Body)
	}
	if got := decode(t, c.do(http.MethodGet, "/v1/ai/credits", nil)); got["my_base"] != 110.0 || got["my_remaining"] != 104.0 {
		t.Fatalf("com liberação maior = %v", got)
	}
	if coord := decode(t, c.doAs(http.MethodGet, "/v1/ai/credits", nil, crCoord)); coord["credits_per_action"].(map[string]any)["plano_gerar"] != 6.0 {
		t.Fatalf("custos da coordenação = %v", coord["credits_per_action"])
	}
	// Escola sem franquia: a professora vê zero.
	z := newCreditsAPI(t, 0, school.CreditsShadow)
	if got := decode(t, z.do(http.MethodGet, "/v1/ai/credits", nil)); got["my_base"] != 0.0 || got["my_remaining"] != 0.0 {
		t.Fatalf("sem franquia = %v", got)
	}
}

// debitsOf soma os créditos debitados de uma funcionalidade no extrato.
func (c *creditsAPI) debitsOf(t *testing.T, f usage.Feature) (n, total int) {
	t.Helper()
	for _, e := range c.entries(t) {
		if e.Feature == f && e.Kind == credits.KindDebit {
			n++
			total += e.Credits
		}
	}
	return n, total
}

// Produção, 2026-11-28: "Gerar slides" a partir do plano debitou 4 créditos de
// plano_revisar sem chamar a IA, e o material gerado depois debitou mais 5. A
// ação delegada só grava a semente do outro módulo: não cobra.
func TestHandoffActionsDoNotCharge(t *testing.T) {
	c := newCreditsAPI(t, 100, school.CreditsActive)
	id := c.createPlan()["id"].(string)
	for _, action := range []string{"generate_slides", "generate_assessment"} {
		if rec := c.do(http.MethodPost, "/v1/lesson-plans/"+id+"/ai/"+action, nil); rec.Code != http.StatusAccepted {
			t.Fatalf("%s = %d %s", action, rec.Code, rec.Body)
		}
	}
	if n, total := c.debitsOf(t, usage.FeaturePlanTransform); n != 0 {
		t.Fatalf("ação delegada debitou %d vezes (%d créditos), want 0", n, total)
	}
	if used := c.balance(t).Used; used != 0 {
		t.Fatalf("franquia usada = %d, want 0", used)
	}

	// Falsificação: uma revisão de verdade continua cobrando o peso de plano_revisar.
	if rec := c.do(http.MethodPost, "/v1/lesson-plans/"+id+"/ai/simplify", map[string]any{"section": "stages", "expected_version": 1}); rec.Code != http.StatusOK {
		t.Fatalf("simplify = %d %s", rec.Code, rec.Body)
	}
	if n, total := c.debitsOf(t, usage.FeaturePlanTransform); n != 1 || total != 1 {
		t.Fatalf("revisão: %d débitos, %d créditos; want 1 e 1", n, total)
	}
}

// Pedir de novo uma adaptação que o professor já tem devolve a versão guardada,
// sem IA: só a primeira cobra.
func TestExistingAdaptationDoesNotCharge(t *testing.T) {
	c := newCreditsAPI(t, 100, school.CreditsActive)
	id := c.createPlan()["id"].(string)
	body := map[string]any{"action": "adapt_asd"}
	if rec := c.do(http.MethodPost, "/v1/lesson-plans/"+id+"/adaptations", body); rec.Code != http.StatusCreated {
		t.Fatalf("primeira adaptação = %d %s", rec.Code, rec.Body)
	}
	if rec := c.do(http.MethodPost, "/v1/lesson-plans/"+id+"/adaptations", body); rec.Code != http.StatusOK {
		t.Fatalf("adaptação existente = %d %s", rec.Code, rec.Body)
	}
	if n, total := c.debitsOf(t, usage.FeaturePlanTransform); n != 1 || total != 1 {
		t.Fatalf("adaptação: %d débitos, %d créditos; want 1 e 1", n, total)
	}
	if used := c.balance(t).Used; used != 1 {
		t.Fatalf("franquia usada = %d, want 1", used)
	}
}

// "Corrigir pelo gabarito" cobra correcao_aberta só quando a IA pontua
// discursiva respondida: 2 créditos por entrega (v9). Em branco (ou prova só
// objetiva) não cobra.
func TestAutoGradeChargesOnlyWhenOpenAnswered(t *testing.T) {
	c := newCreditsAPI(t, 2, school.CreditsActive)
	classID := decode(t, c.do(http.MethodPost, "/v1/classes", map[string]any{"name": "9º A"}))["id"].(string)
	var students []string
	for _, name := range []string{"Maria", "João", "Bia"} {
		rec := c.do(http.MethodPost, "/v1/classes/"+classID+"/students", map[string]any{"name": name})
		list := decode(t, rec)["students"].([]any)
		students = append(students, list[len(list)-1].(map[string]any)["id"].(string))
	}
	asmRec := c.do(http.MethodPost, "/v1/assessments", map[string]any{
		"title": "Prova", "subject": "História", "grade": "9º ano", "class_ids": []string{classID},
		"items": []map[string]any{
			{"prompt": "Ano?", "type": "mcq", "choices": []string{"1822", "1889"}, "answer": "1822", "points": 4, "difficulty": "easy"},
			{"prompt": "Explique o contexto.", "type": "open", "answer": "Crise do sistema colonial.", "points": 6, "difficulty": "easy"},
		},
	})
	if asmRec.Code != http.StatusCreated {
		t.Fatalf("prova = %d %s", asmRec.Code, asmRec.Body)
	}
	asmID := decode(t, asmRec)["id"].(string)
	if rec := c.do(http.MethodPost, "/v1/assessments/"+asmID+"/publish", nil); rec.Code != http.StatusOK {
		t.Fatalf("publicar = %d %s", rec.Code, rec.Body)
	}
	submit := func(studentID, open string) string {
		rec := c.do(http.MethodPost, "/v1/corrections", map[string]any{
			"assessment_id": asmID, "class_id": classID, "student_id": studentID, "student_name": "X",
			"answers": []map[string]any{{"item_index": 0, "text": "1822"}, {"item_index": 1, "text": open}},
		})
		if rec.Code != http.StatusCreated {
			t.Fatalf("submissão = %d %s", rec.Code, rec.Body)
		}
		return decode(t, rec)["id"].(string)
	}
	blank, answered, answered2 := submit(students[0], "  "), submit(students[1], "Crise do sistema colonial."), submit(students[2], "Outra coisa.")

	if rec := c.do(http.MethodPost, "/v1/corrections/"+blank+"/auto-grade", nil); rec.Code != http.StatusOK {
		t.Fatalf("auto-grade com discursiva em branco = %d %s", rec.Code, rec.Body)
	}
	if b := c.balance(t); b.Used != 0 {
		t.Fatalf("usado = %d, quer 0 (discursiva em branco não chama a IA)", b.Used)
	}

	rec := c.do(http.MethodPost, "/v1/corrections/"+answered+"/auto-grade", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("auto-grade com discursiva = %d %s", rec.Code, rec.Body)
	}
	if got := decode(t, rec); got["status"] != "pending" || got["score"].(float64) != 10 {
		t.Fatalf("auto-grade = status %v nota %v; quer pendente com 10", got["status"], got["score"])
	}
	if b := c.balance(t); b.Used != 2 {
		t.Fatalf("usado = %d, quer 2 (2 por entrega)", b.Used)
	}
	var debit *credits.Entry
	for _, e := range c.entries(t) {
		if e.Kind == credits.KindDebit {
			e := e
			debit = &e
		}
	}
	if debit == nil || debit.Feature != usage.FeatureOpenGrade || debit.Credits != 2 {
		t.Fatalf("débito = %+v, quer correcao_aberta 2", debit)
	}

	// A segunda entrega não cabe mais na franquia de 2: recusada antes da IA.
	if rec := c.do(http.MethodPost, "/v1/corrections/"+answered2+"/auto-grade", nil); rec.Code != http.StatusPaymentRequired {
		t.Fatalf("auto-grade sem saldo = %d %s, quer 402", rec.Code, rec.Body)
	}
	if b := c.balance(t); b.Used != 2 {
		t.Fatalf("usado = %d depois da recusa, quer 2", b.Used)
	}
	if rec := c.do(http.MethodPost, "/v1/corrections/"+blank+"/auto-grade", nil); rec.Code != http.StatusOK {
		t.Fatalf("auto-grade sem IA, sem saldo = %d %s", rec.Code, rec.Body)
	}
}

// CR-19: a coordenação transfere a sobra da cota de uma professora para outra
// no mês; professora e aluno não transferem.
func TestCoordinatorTransfersTeacherCredits(t *testing.T) {
	c := newCreditsAPI(t, 200, school.CreditsActive)
	if err := c.repo.InsertUser(context.Background(), &identity.User{ID: "usr_bia", Username: "bia", Name: "Prof. Bia",
		Role: lessonplan.RoleProfessor, TenantID: "sch_a", Status: identity.StatusActive}); err != nil {
		t.Fatal(err)
	}
	ana := map[string]string{httpapi.HeaderUser: "usr_ana", httpapi.HeaderName: "Ana", httpapi.HeaderRole: "professor", httpapi.HeaderTenant: "sch_a"}
	body := map[string]any{"from": "usr_ana", "to": "usr_bia", "credits": 20}
	for _, h := range []map[string]string{ana, crStudent} {
		if rec := c.doAs(http.MethodPost, "/v1/ai/credits/transfers", body, h); rec.Code != http.StatusForbidden {
			t.Fatalf("%s transferindo = %d", h[httpapi.HeaderRole], rec.Code)
		}
	}
	if rec := c.doAs(http.MethodPost, "/v1/ai/credits/transfers", map[string]any{"from": "usr_ana", "to": "usr_bia", "credits": 101}, crCoord); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("acima da cota = %d", rec.Code)
	}
	rec := c.doAs(http.MethodPost, "/v1/ai/credits/transfers", body, crCoord)
	if rec.Code != http.StatusOK {
		t.Fatalf("transferência = %d %s", rec.Code, rec.Body)
	}
	m := decode(t, rec)
	from, to := m["from"].(map[string]any), m["to"].(map[string]any)
	if from["cap"] != 100.0 || from["moved"] != -20.0 || to["moved"] != 20.0 {
		t.Fatalf("resposta = %v", m)
	}
	// Disciplinas das turmas de cada professora, sem repetição e em ordem.
	for i, subj := range []string{"Matemática", "Ciências", "Matemática"} {
		cls, err := classroom.New(fmt.Sprintf("cls_%d", i), "sch_a", "usr_ana", fmt.Sprintf("Turma %d", i), "9º", subj, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		if err := c.repo.InsertClass(context.Background(), cls); err != nil {
			t.Fatal(err)
		}
	}
	coord := decode(t, c.doAs(http.MethodGet, "/v1/ai/credits", nil, crCoord))
	for _, r := range coord["by_teacher"].([]any) {
		row := r.(map[string]any)
		subjects := fmt.Sprint(row["subjects"])
		if wantSubj := map[string]string{"usr_ana": "[Ciências Matemática]", "usr_bia": "[]"}[row["user_id"].(string)]; subjects != wantSubj {
			t.Fatalf("disciplinas de %s = %s, quer %s", row["user_id"], subjects, wantSubj)
		}
		want := map[string]float64{"usr_ana": -20, "usr_bia": 20}[row["user_id"].(string)]
		if row["moved"] != want || row["cap"] != 100.0 {
			t.Fatalf("linha %v", row)
		}
	}
	if b := c.balance(t); b.Allowance != 200 {
		t.Fatalf("transferência mexeu na franquia: %d", b.Allowance)
	}
	got := decode(t, c.do(http.MethodGet, "/v1/ai/credits", nil))
	if got["my_moved"] != -20.0 || got["my_remaining"] != 80.0 {
		t.Fatalf("professora que enviou vê = %v", got)
	}
	// Histórico: só coordenação; a transferência com os nomes.
	if rec := c.doAs(http.MethodGet, "/v1/ai/credits/transfers", nil, ana); rec.Code != http.StatusForbidden {
		t.Fatalf("professora vendo histórico = %d", rec.Code)
	}
	rec = c.doAs(http.MethodGet, "/v1/ai/credits/transfers", nil, crCoord)
	items, _ := decode(t, rec)["items"].([]any)
	if rec.Code != http.StatusOK || len(items) != 1 {
		t.Fatalf("histórico = %d %s", rec.Code, rec.Body)
	}
	if it := items[0].(map[string]any); it["from_name"] != "Prof. Ana" || it["to_name"] != "Prof. Bia" || it["credits"] != 20.0 || it["by"] != "usr_coord" {
		t.Fatalf("registro = %v", it)
	}
}

// CR-21: peso salvo pelo backoffice vale na cobrança e na tela da professora;
// o extrato guarda a versão de cada débito.
func TestSavedWeightsChargeAndShowToTeacher(t *testing.T) {
	c := newCreditsAPI(t, 100, school.CreditsActive)
	c.svc.WithWeights(c.repo)
	if rec := c.do(http.MethodPost, "/v1/lesson-plans/generate", planBody); rec.Code != http.StatusCreated {
		t.Fatalf("gerar = %d %s", rec.Code, rec.Body)
	}
	next := credits.Weights()
	next[usage.FeaturePlanGenerate] = 12
	saved, err := c.svc.SaveWeights(context.Background(), appcredits.SaveWeightsInput{BaseVersion: credits.WeightsVersion, Weights: next, Note: "plano caro"})
	if err != nil {
		t.Fatal(err)
	}
	if rec := c.do(http.MethodPost, "/v1/lesson-plans/generate", planBody); rec.Code != http.StatusCreated {
		t.Fatalf("gerar de novo = %d %s", rec.Code, rec.Body)
	}
	if b := c.balance(t); b.Used != 18 {
		t.Fatalf("usado = %d, quer 6 + 12", b.Used)
	}
	versions := map[string]int{}
	for _, e := range c.entries(t) {
		if e.Kind == credits.KindDebit {
			versions[e.WeightsVersion] += e.Credits
		}
	}
	if versions[credits.WeightsVersion] != 6 || versions[saved.Version] != 12 {
		t.Fatalf("débitos por versão = %v", versions)
	}
	costs := decode(t, c.do(http.MethodGet, "/v1/ai/credits", nil))["credits_per_action"].(map[string]any)
	if costs["plano_gerar"] != 12.0 || costs["chat"] != 1.0 {
		t.Fatalf("custos na tela da professora = %v", costs)
	}
}

// SPEC-020 QZ-06, QZ-07 × CR-01/CR-07: gerar quiz custa 2, pedir mudança 2;
// briefing inválido e falha da IA devolvem o crédito.
func TestQuizAIChargesAndRefunds(t *testing.T) {
	c := newCreditsAPI(t, 100, school.CreditsActive)
	rec := c.do(http.MethodPost, "/v1/quizzes/generate", map[string]any{"theme": "Frações", "grade": "5º ano", "count": 5})
	if rec.Code != http.StatusCreated {
		t.Fatalf("gerar quiz = %d %s", rec.Code, rec.Body)
	}
	id := decode(t, rec)["id"].(string)
	if rec := c.do(http.MethodPost, "/v1/quizzes/"+id+"/ai-edit", map[string]any{"instruction": "Mais difícil"}); rec.Code != http.StatusOK {
		t.Fatalf("editar com IA = %d %s", rec.Code, rec.Body)
	}
	if b := c.balance(t); b.Used != 2+2 {
		t.Fatalf("usado = %d, quer 4", b.Used)
	}
	// Briefing sem tema: 422 e o crédito volta.
	if rec := c.do(http.MethodPost, "/v1/quizzes/generate", map[string]any{"grade": "5º ano"}); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("sem tema = %d", rec.Code)
	}
	c.fake.Err = errors.New("anthropic fora")
	if rec := c.do(http.MethodPost, "/v1/quizzes/generate", map[string]any{"theme": "x", "grade": "5º ano"}); rec.Code < 500 {
		t.Fatalf("IA fora = %d", rec.Code)
	}
	if b := c.balance(t); b.Used != 4 {
		t.Fatalf("usado = %d depois das falhas, quer 4", b.Used)
	}
	feats := map[string]int{}
	for _, e := range c.entries(t) {
		if e.Kind == credits.KindDebit {
			feats[string(e.Feature)] += e.Credits
		}
	}
	if feats["quiz"] != 6 || feats["quiz_editar"] != 2 {
		t.Fatalf("débitos por funcionalidade = %v", feats)
	}
}
