package httpapi_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	appcredits "github.com/tonnarruda/didax/backend/internal/app/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// openBatchStub dá a máxima a toda resposta, ou falha quando fail é true.
type openBatchStub struct {
	mu      sync.Mutex
	calls   int
	answers int
	fail    bool
	queued  int
}

func (f *openBatchStub) GradeOpenBatch(_ context.Context, in ports.OpenBatchInput) (ports.OpenBatchResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	f.answers += len(in.Answers)
	if f.fail {
		return ports.OpenBatchResult{}, lessonplan.AIUnavailable(errors.New("fora do ar"))
	}
	res := ports.OpenBatchResult{Grades: map[int]ports.OpenBatchGrade{}, Model: "m", PromptVersion: "v"}
	for _, a := range in.Answers {
		res.Grades[a.Number] = ports.OpenBatchGrade{Points: in.Question.Points}
	}
	return res, nil
}
func (f *openBatchStub) OpenBatchVersion() (string, string) { return "m", "v" }
func (f *openBatchStub) SubmitOpenBatches(_ context.Context, reqs []ports.OpenBatchRequest) (string, error) {
	f.queued += len(reqs)
	return "msgbatch_x", nil
}
func (f *openBatchStub) OpenBatchEnded(context.Context, string) (bool, error) { return false, nil }
func (f *openBatchStub) OpenBatchResults(context.Context, string, map[string]ports.OpenBatchInput) (map[string]ports.OpenBatchOutcome, error) {
	return nil, nil
}

type openGradingAPI struct {
	*creditsAPI
	stub    *openBatchStub
	asmID   string
	classID string
}

// newOpenGradingAPI monta uma prova só discursiva (2 pontos) com três
// envios na 9º A: dois iguais depois da normalização e um diferente.
func newOpenGradingAPI(t *testing.T, monthly int) *openGradingAPI {
	t.Helper()
	stub := &openBatchStub{}
	c := &creditsAPI{}
	c.api = newAPIWithDeps(t, nil, func(repo *memrepo.Repo, clock *sys.FixedClock, deps *httpapi.Deps) {
		ctx := context.Background()
		sc, err := school.New("sch_a", "Escola A", clock.Now())
		if err != nil {
			t.Fatal(err)
		}
		sc.CreditsMonthly, sc.CreditsMode = monthly, school.CreditsActive
		if err := repo.InsertSchool(ctx, sc); err != nil {
			t.Fatal(err)
		}
		c.repo = repo
		for _, u := range []*identity.User{
			{ID: "usr_ana", Username: "ana", Name: "Prof. Ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a", Status: identity.StatusActive},
			{ID: "usr_coord", Username: "coord", Name: "Coord", Role: lessonplan.RoleCoordinator, TenantID: "sch_a", Status: identity.StatusActive},
		} {
			u.CreatedAt = clock.Now()
			if err := repo.InsertUser(ctx, u); err != nil {
				t.Fatal(err)
			}
		}
		c.svc = appcredits.New(repo, repo, repo, clock, &sys.SeqIDGen{}, nil).WithUsers(repo).WithTeacherCaps(repo)
		deps.Credits = c.svc
		deps.Corrections.WithOpenGrading(stub, repo, repo, repo).WithOpenGradeRefunder(c.svc)
	})
	o := &openGradingAPI{creditsAPI: c, stub: stub}
	o.classID = decode(t, c.do(http.MethodPost, "/v1/classes", map[string]any{"name": "9º A"}))["id"].(string)
	var students []string
	for _, name := range []string{"Maria", "João", "Bia"} {
		rec := c.do(http.MethodPost, "/v1/classes/"+o.classID+"/students", map[string]any{"name": name})
		list := decode(t, rec)["students"].([]any)
		students = append(students, list[len(list)-1].(map[string]any)["id"].(string))
	}
	asmRec := c.do(http.MethodPost, "/v1/assessments", map[string]any{
		"title": "Prova", "subject": "Ciências", "grade": "9º ano", "class_ids": []string{o.classID},
		"items": []map[string]any{
			{"prompt": "Por que existem as estações?", "type": "open", "answer": "Inclinação do eixo.", "points": 2, "difficulty": "easy"},
		},
	})
	if asmRec.Code != http.StatusCreated {
		t.Fatalf("prova = %d %s", asmRec.Code, asmRec.Body)
	}
	o.asmID = decode(t, asmRec)["id"].(string)
	if rec := c.do(http.MethodPost, "/v1/assessments/"+o.asmID+"/publish", nil); rec.Code != http.StatusOK {
		t.Fatalf("publicar = %d %s", rec.Code, rec.Body)
	}
	for i, text := range []string{"A inclinação do eixo.", "a inclinacao do eixo", "a distância do sol"} {
		rec := c.do(http.MethodPost, "/v1/corrections", map[string]any{
			"assessment_id": o.asmID, "class_id": o.classID, "student_id": students[i], "student_name": []string{"Maria", "João", "Bia"}[i],
			"answers": []map[string]any{{"item_index": 0, "text": text}},
		})
		if rec.Code != http.StatusCreated {
			t.Fatalf("submissão = %d %s", rec.Code, rec.Body)
		}
	}
	return o
}

func (o *openGradingAPI) debits(t *testing.T) (n, total int) {
	t.Helper()
	for _, e := range o.entries(t) {
		if e.Kind == credits.KindDebit && e.Feature == usage.FeatureOpenGradeBatch {
			n++
			total += e.Credits
		}
	}
	return n, total
}

// RF-01 a RF-03: a estimativa aparece antes do clique; corrigir cobra só os
// blocos das respostas novas; repetir não cobra; concluir fecha a correção.
func TestOpenGradingFlowChargesOnlyNewAnswers(t *testing.T) {
	o := newOpenGradingAPI(t, 10)
	path := "/v1/assessments/" + o.asmID
	rec := o.do(http.MethodGet, path+"/open-answers?class_id="+o.classID, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("open-answers = %d %s", rec.Code, rec.Body)
	}
	view := decode(t, rec)
	est := view["estimate"].(map[string]any)
	if est["answers"] != 3.0 || est["groups"] != 2.0 || est["new"] != 2.0 || est["blocks"] != 1.0 || est["credits"] != 1.0 {
		t.Fatalf("estimativa = %v", est)
	}
	q := view["questions"].([]any)[0].(map[string]any)
	if g := q["groups"].([]any)[0].(map[string]any); len(g["students"].([]any)) != 2 || g["points"] != nil {
		t.Fatalf("grupo maior = %v", g)
	}

	rec = o.do(http.MethodPost, path+"/open-grades/ai", map[string]any{"class_id": o.classID})
	if rec.Code != http.StatusOK {
		t.Fatalf("ai = %d %s", rec.Code, rec.Body)
	}
	out := decode(t, rec)
	if out["credits"] != 1.0 || out["from_ai"] != 2.0 || o.stub.answers != 2 {
		t.Fatalf("ai = %v, respostas enviadas %d", out, o.stub.answers)
	}
	if n, total := o.debits(t); n != 1 || total != 1 {
		t.Fatalf("débitos = %d/%d, quer 1 de 1 crédito", n, total)
	}
	// Repetir não chama a IA nem cobra: tudo tem sugestão.
	rec = o.do(http.MethodPost, path+"/open-grades/ai", map[string]any{"class_id": o.classID})
	if out := decode(t, rec); rec.Code != http.StatusOK || out["credits"] != 0.0 || o.stub.calls != 1 {
		t.Fatalf("repetir = %d %v, chamadas %d", rec.Code, out, o.stub.calls)
	}
	if n, _ := o.debits(t); n != 1 {
		t.Fatalf("repetir cobrou: %d débitos", n)
	}

	view = decode(t, o.do(http.MethodGet, path+"/open-answers?class_id="+o.classID, nil))
	q = view["questions"].([]any)[0].(map[string]any)
	var grades []map[string]any
	for _, g := range q["groups"].([]any) {
		gm := g.(map[string]any)
		var ids []string
		for _, st := range gm["students"].([]any) {
			ids = append(ids, st.(map[string]any)["submission_id"].(string))
		}
		if gm["points"] != 2.0 || gm["source"] != "ai" {
			t.Fatalf("grupo depois da IA = %v", gm)
		}
		grades = append(grades, map[string]any{"submission_ids": ids, "points": gm["points"], "accepted": true})
	}
	rec = o.do(http.MethodPost, path+"/open-grades", map[string]any{"class_id": o.classID, "item_index": 0, "grades": grades})
	if out := decode(t, rec); rec.Code != http.StatusOK || out["saved"] != 3.0 || out["finalized"] != 3.0 {
		t.Fatalf("concluir = %d %v", rec.Code, out)
	}
	list := decode(t, o.do(http.MethodGet, "/v1/corrections?assessment_id="+o.asmID, nil))
	items, _ := list["items"].([]any)
	for _, it := range items {
		if st := it.(map[string]any)["status"]; st != "graded" {
			t.Fatalf("submissão = %v, quer graded", st)
		}
	}
}

// RN-P3-28: a parte que a IA não corrigiu devolve os blocos dela.
func TestOpenGradingRefundsFailedPart(t *testing.T) {
	o := newOpenGradingAPI(t, 10)
	o.stub.fail = true
	rec := o.do(http.MethodPost, "/v1/assessments/"+o.asmID+"/open-grades/ai", map[string]any{"class_id": o.classID})
	if rec.Code != http.StatusOK {
		t.Fatalf("ai = %d %s", rec.Code, rec.Body)
	}
	out := decode(t, rec)
	fails := out["failures"].([]any)
	if len(fails) != 1 || fails[0].(map[string]any)["units"] != 1.0 {
		t.Fatalf("falhas = %v", fails)
	}
	if b := o.balance(t); b.Used != 0 {
		t.Fatalf("usado = %d, quer 0 (a parte com falha devolve)", b.Used)
	}
}

// Sem saldo: recusa antes da IA, como as outras ações de IA.
func TestOpenGradingWithoutCredits(t *testing.T) {
	o := newOpenGradingAPI(t, 0)
	rec := o.do(http.MethodPost, "/v1/assessments/"+o.asmID+"/open-grades/ai", map[string]any{"class_id": o.classID})
	if rec.Code != http.StatusPaymentRequired || o.stub.calls != 0 {
		t.Fatalf("sem saldo = %d %s, chamadas %d", rec.Code, rec.Body, o.stub.calls)
	}
}

// Fase 2: o modo em segundo plano cobra no envio e devolve 202 com o job.
func TestOpenGradingBackgroundQueues(t *testing.T) {
	o := newOpenGradingAPI(t, 10)
	rec := o.do(http.MethodPost, "/v1/assessments/"+o.asmID+"/open-grades/ai", map[string]any{"class_id": o.classID, "mode": "background"})
	if rec.Code != http.StatusAccepted {
		t.Fatalf("segundo plano = %d %s", rec.Code, rec.Body)
	}
	out := decode(t, rec)
	job := out["job"].(map[string]any)
	if job["status"] != "running" || o.stub.queued != 1 || o.stub.calls != 0 || out["credits"] != 1.0 {
		t.Fatalf("job = %v, na fila %d, na hora %d", out, o.stub.queued, o.stub.calls)
	}
	view := decode(t, o.do(http.MethodGet, "/v1/assessments/"+o.asmID+"/open-answers?class_id="+o.classID, nil))
	if j := view["job"].(map[string]any); j["status"] != "running" {
		t.Fatalf("tela sem o job: %v", view["job"])
	}
	if rec := o.do(http.MethodPost, "/v1/assessments/"+o.asmID+"/open-grades/ai", map[string]any{"class_id": o.classID, "mode": "later"}); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("modo inválido = %d", rec.Code)
	}
}

// Critério 11: quem não é dono não vê nem corrige; a coordenação lê.
func TestOpenGradingAccessHTTP(t *testing.T) {
	o := newOpenGradingAPI(t, 10)
	path := "/v1/assessments/" + o.asmID
	bia := map[string]string{httpapi.HeaderUser: "usr_bia", httpapi.HeaderName: "Bia", httpapi.HeaderRole: "professor", httpapi.HeaderTenant: "sch_a"}
	if rec := o.doAs(http.MethodGet, path+"/open-answers?class_id="+o.classID, nil, bia); rec.Code != http.StatusNotFound {
		t.Fatalf("GET de outra professora = %d", rec.Code)
	}
	if rec := o.doAs(http.MethodPost, path+"/open-grades/ai", map[string]any{"class_id": o.classID}, bia); rec.Code != http.StatusNotFound {
		t.Fatalf("IA de outra professora = %d %s", rec.Code, rec.Body)
	}
	if rec := o.doAs(http.MethodPost, path+"/open-grades", map[string]any{"class_id": o.classID, "item_index": 0, "grades": []map[string]any{{"submission_ids": []string{"x"}, "points": 1}}}, bia); rec.Code != http.StatusNotFound {
		t.Fatalf("concluir de outra professora = %d", rec.Code)
	}
	rec := o.doAs(http.MethodGet, path+"/open-answers?class_id="+o.classID, nil, crCoord)
	if rec.Code != http.StatusOK || decode(t, rec)["can_manage"] != false {
		t.Fatalf("coordenação = %d %s", rec.Code, rec.Body)
	}
	if rec := o.doAs(http.MethodPost, path+"/open-grades/ai", map[string]any{"class_id": o.classID}, crCoord); rec.Code != http.StatusForbidden {
		t.Fatalf("coordenação pedindo IA = %d", rec.Code)
	}
	if n, _ := o.debits(t); n != 0 || o.stub.calls != 0 {
		t.Fatal("tentativa negada não pode cobrar nem chamar a IA")
	}
	if !strings.Contains(path, o.asmID) {
		t.Fatal()
	}
}
