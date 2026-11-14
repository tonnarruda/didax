package httpapi_test

import (
	"io"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"context"
	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/analytics"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/classes"
	"github.com/tonnarruda/didax/backend/internal/app/corrections"
	appidentity "github.com/tonnarruda/didax/backend/internal/app/identity"
	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/edjwt"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// Fluxo do aluno com login de verdade (JWT), montado como em main.go.
// A1: a matrícula feita pelo professor nunca casava com a conta do aluno, e as
// turmas do aluno vinham do token, não da matrícula.

type studentFlow struct {
	t       *testing.T
	handler http.Handler
	repo    *memrepo.Repo
}

func newStudentFlow(t *testing.T) *studentFlow {
	t.Helper()
	priv, pub, err := edjwt.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	clock := &sys.FixedClock{T: time.Date(2026, 9, 8, 15, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo := memrepo.New()

	classesSvc := classes.New(repo, clock, ids, log).WithDirectory(repo)
	idsvc := appidentity.New(appidentity.Deps{
		Users: repo, Sessions: repo,
		Signer: appidentity.NewSigner(priv, "didax", "didax-api", 15*time.Minute, clock, ids),
		Hasher: appidentity.NewHasher(appidentity.MinCost),
		Clock:  clock, IDs: ids, RefreshTTL: 7 * 24 * time.Hour,
	}).OnStudentSession(func(ctx context.Context, u *domainid.User) error {
		return classesSvc.LinkStudentAccount(ctx, u.TenantID, u.ID, u.Email)
	})
	if _, err := idsvc.SeedDemoUsers(t.Context(), "Didax!demo"); err != nil {
		t.Fatal(err)
	}
	plansSvc := plans.New(repo, &ai.Fake{}, analytics.NewRecorder(), clock, ids,
		plans.Options{Logger: log, Handoffs: repo})

	fake := &ai.Fake{}
	srv := httpapi.NewServer(httpapi.Deps{
		Identity: idsvc, Classes: classesSvc, Plans: plansSvc,
		Assessments: assessments.New(repo, fake, clock, ids, repo).WithSubmissions(repo),
		Corrections: corrections.New(repo, fake, clock, ids, repo, repo, nil),
	}, httpapi.NewJWTAuth(pub, "didax", "didax-api", clock, idsvc), log, nil)
	return &studentFlow{t: t, handler: srv.Handler(), repo: repo}
}

func (f *studentFlow) login(email string) (token, userID string) {
	f.t.Helper()
	rec := doJSON(f.handler, http.MethodPost, "/v1/auth/login",
		map[string]string{"email": email, "password": "Didax!demo"}, nil)
	if rec.Code != http.StatusOK {
		f.t.Fatalf("login %s = %d %s", email, rec.Code, rec.Body)
	}
	body := decodeMap(f.t, rec)
	return "Bearer " + body["access_token"].(string), body["user"].(map[string]any)["id"].(string)
}

func (f *studentFlow) call(token, method, path string, body any) map[string]any {
	f.t.Helper()
	rec := doJSON(f.handler, method, path, body, nil, token)
	if rec.Code >= 300 {
		f.t.Fatalf("%s %s = %d %s", method, path, rec.Code, rec.Body)
	}
	if rec.Code == http.StatusNoContent {
		return nil
	}
	return decodeMap(f.t, rec)
}

func (f *studentFlow) status(token, method, path string) int {
	return doJSON(f.handler, method, path, nil, nil, token).Code
}

func itemIDs(body map[string]any) []string {
	var ids []string
	items, _ := body["items"].([]any)
	for _, it := range items {
		ids = append(ids, it.(map[string]any)["id"].(string))
	}
	return ids
}

func contains(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

func TestStudentEnrolledByEmailSeesClassAndPublishedPlan(t *testing.T) {
	f := newStudentFlow(t)
	prof, _ := f.login("ana@escola.didax")
	coord, _ := f.login("celia@escola.didax")
	stuToken, stuID := f.login("ana.beatriz@aluno.didax")

	// Professora cria a turma e matricula a aluna pelo e-mail da conta.
	class := f.call(prof, http.MethodPost, "/v1/classes", map[string]any{"name": "9º B"})
	classID := class["id"].(string)
	class = f.call(prof, http.MethodPost, "/v1/classes/"+classID+"/students",
		map[string]any{"name": "Ana Beatriz", "email": "Ana.Beatriz@aluno.didax"})
	enrolled := class["students"].([]any)[0].(map[string]any)["id"].(string)
	if enrolled != stuID {
		t.Fatalf("matrícula com ID %q; queria o ID da conta %q", enrolled, stuID)
	}

	// Plano publicado para a turma (professora envia, coordenação aprova).
	plan := f.call(prof, http.MethodPost, "/v1/lesson-plans", map[string]any{
		"info": map[string]any{
			"title": "Frações", "subject": "Matemática", "grade": "9º ano",
			"duration_minutes": 50, "class_ids": []string{classID},
		},
		"content": map[string]any{"objectives": []string{"Comparar frações"}},
	})
	planID := plan["id"].(string)
	f.call(prof, http.MethodPost, "/v1/lesson-plans/"+planID+"/submit-review", nil)
	f.call(coord, http.MethodPost, "/v1/lesson-plans/"+planID+"/approve", map[string]any{})

	// A aluna, com o token emitido ANTES da matrícula, já enxerga tudo: as
	// turmas vêm da matrícula a cada requisição, não do token.
	classesBody := f.call(stuToken, http.MethodGet, "/v1/classes", nil)
	if !contains(itemIDs(classesBody), classID) {
		t.Fatalf("aluna não vê a turma em que foi matriculada: %v", classesBody)
	}
	if !contains(itemIDs(f.call(stuToken, http.MethodGet, "/v1/lesson-plans", nil)), planID) {
		t.Fatal("aluna não lista o plano publicado da turma")
	}
	if code := f.status(stuToken, http.MethodGet, "/v1/lesson-plans/"+planID); code != http.StatusOK {
		t.Fatalf("aluna abre o plano da turma = %d, quer 200", code)
	}

	// Saiu da turma: perde o acesso na hora, mesmo com o mesmo token.
	f.call(prof, http.MethodDelete, "/v1/classes/"+classID+"/students/"+stuID, nil)
	if code := f.status(stuToken, http.MethodGet, "/v1/lesson-plans/"+planID); code != http.StatusNotFound {
		t.Fatalf("aluna fora da turma abre o plano = %d, quer 404", code)
	}

	// Matricular a mesma conta duas vezes na turma é recusado.
	f.call(prof, http.MethodPost, "/v1/classes/"+classID+"/students",
		map[string]any{"name": "Ana Beatriz", "email": "ana.beatriz@aluno.didax"})
	rec := doJSON(f.handler, http.MethodPost, "/v1/classes/"+classID+"/students",
		map[string]any{"name": "Bia", "email": "ana.beatriz@aluno.didax"}, nil, prof)
	if rec.Code != http.StatusConflict {
		t.Fatalf("matrícula duplicada = %d, quer 409", rec.Code)
	}
}

func TestEmailOfNonStudentOrUnknownGetsOwnEnrollmentID(t *testing.T) {
	f := newStudentFlow(t)
	prof, profID := f.login("ana@escola.didax")
	class := f.call(prof, http.MethodPost, "/v1/classes", map[string]any{"name": "9º C"})
	classID := class["id"].(string)

	// E-mail de professora não vira matrícula com o ID dela.
	class = f.call(prof, http.MethodPost, "/v1/classes/"+classID+"/students",
		map[string]any{"name": "Ana", "email": "ana@escola.didax"})
	if id := class["students"].([]any)[0].(map[string]any)["id"].(string); id == profID {
		t.Fatal("e-mail de professora não pode virar matrícula de aluno com o ID dela")
	}
	// E-mail sem conta segue com ID próprio, como antes.
	class = f.call(prof, http.MethodPost, "/v1/classes/"+classID+"/students",
		map[string]any{"name": "Lia", "email": "lia@fora.didax"})
	if len(class["students"].([]any)) != 2 {
		t.Fatalf("matrícula sem conta falhou: %v", class)
	}
}

func TestLegacyEnrollmentIsLinkedOnStudentLogin(t *testing.T) {
	// Matrícula criada antes do vínculo por e-mail: ID aleatório, mesmo e-mail.
	f := newStudentFlow(t)
	ctx := t.Context()
	legacy, err := classroom.New("cls_legado", "sch_a", "usr_ana", "8º A", "", "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := legacy.AddStudent("stu_aleatorio", "Ana Beatriz", "ana.beatriz@aluno.didax", time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := f.repo.InsertClass(ctx, legacy); err != nil {
		t.Fatal(err)
	}

	stuToken, stuID := f.login("ana.beatriz@aluno.didax")
	if !contains(itemIDs(f.call(stuToken, http.MethodGet, "/v1/classes", nil)), "cls_legado") {
		t.Fatal("matrícula antiga não foi vinculada no login da aluna")
	}
	got, err := f.repo.FindClassByID(ctx, "sch_a", "cls_legado")
	if err != nil {
		t.Fatal(err)
	}
	if !got.HasStudent(stuID) || got.HasStudent("stu_aleatorio") {
		t.Fatalf("matrícula não foi reescrita para o ID da conta: %+v", got.Students)
	}
}

func TestStudentCycleEnrollSubmitGradeSeeScore(t *testing.T) {
	// Ciclo do aluno de ponta a ponta, com login real (plano 3.4): matrícula
	// por e-mail, prova em duas turmas com a aluna só na segunda, envio,
	// correção pelo gabarito em prova mista (fica pendente), correção manual,
	// e a nota aparece para a aluna.
	f := newStudentFlow(t)
	prof, _ := f.login("ana@escola.didax")
	stuToken, _ := f.login("ana.beatriz@aluno.didax")

	other := f.call(prof, http.MethodPost, "/v1/classes", map[string]any{"name": "9º A"})["id"].(string)
	mine := f.call(prof, http.MethodPost, "/v1/classes", map[string]any{"name": "9º B"})["id"].(string)
	f.call(prof, http.MethodPost, "/v1/classes/"+mine+"/students",
		map[string]any{"name": "Ana Beatriz", "email": "ana.beatriz@aluno.didax"})

	asm := f.call(prof, http.MethodPost, "/v1/assessments", map[string]any{
		"title": "Prova bimestral", "subject": "História", "grade": "9º ano",
		"class_ids": []string{other, mine},
		"items": []map[string]any{
			{"prompt": "Ano da independência?", "type": "mcq", "choices": []string{"1822", "1889"}, "answer": "1822", "points": 4},
			{"prompt": "Explique o contexto.", "type": "open", "points": 6},
		},
	})
	asmID := asm["id"].(string)
	f.call(prof, http.MethodPost, "/v1/assessments/"+asmID+"/publish", nil)

	// A aluna envia mandando a primeira turma da prova, como o front antigo.
	sub := f.call(stuToken, http.MethodPost, "/v1/corrections", map[string]any{
		"assessment_id": asmID, "class_id": other,
		"answers": []map[string]any{{"item_index": 0, "text": "1822"}, {"item_index": 1, "text": "Crise do sistema colonial."}},
	})
	subID := sub["id"].(string)
	if sub["class_id"] != mine {
		t.Fatalf("envio gravado na turma %v, quer %s", sub["class_id"], mine)
	}

	// Correção pelo gabarito em prova mista: nota parcial, segue pendente.
	auto := f.call(prof, http.MethodPost, "/v1/corrections/"+subID+"/auto-grade", nil)
	if auto["status"] != "pending" || auto["score"].(float64) != 4 {
		t.Fatalf("auto-grade = status %v nota %v; quer pendente com 4,0", auto["status"], auto["score"])
	}
	seen := f.call(stuToken, http.MethodGet, "/v1/corrections/"+subID, nil)
	if seen["score"] != nil {
		t.Fatalf("aluna viu a nota parcial: %v", seen["score"])
	}
	exam := f.call(stuToken, http.MethodGet, "/v1/corrections/"+subID+"/exam", nil)
	if key := exam["items"].([]any)[0].(map[string]any)["answer"]; key != "" && key != nil {
		t.Fatalf("aluna viu o gabarito com a correção pendente: %v", key)
	}

	// A professora conclui à mão: a aluna vê nota e gabarito.
	f.call(prof, http.MethodPost, "/v1/corrections/"+subID+"/grade", map[string]any{"score": 8.5, "feedback": "Boa análise."})
	seen = f.call(stuToken, http.MethodGet, "/v1/corrections/"+subID, nil)
	if seen["status"] != "graded" || seen["score"].(float64) != 8.5 {
		t.Fatalf("depois da correção a aluna vê status %v nota %v", seen["status"], seen["score"])
	}
	exam = f.call(stuToken, http.MethodGet, "/v1/corrections/"+subID+"/exam", nil)
	if exam["items"].([]any)[0].(map[string]any)["answer"] != "1822" {
		t.Fatal("depois da correção a aluna deveria ver o gabarito")
	}
}
