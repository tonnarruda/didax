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
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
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
	plans   *plans.Service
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
	return &studentFlow{t: t, handler: srv.Handler(), repo: repo, plans: plansSvc}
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

// demoStudentID é a aluna Ana Beatriz do seed: conta e cadastro com o mesmo ID.
const demoStudentID = "stu_e582edf5eced3b15"

// class é a turma montada pela secretaria com a professora Ana na disciplina
// (SPEC-025: a gestão monta a turma).
func (f *studentFlow) class(name string) string {
	f.t.Helper()
	adm, _ := f.login("secretaria@escola.didax")
	return f.call(adm, http.MethodPost, "/v1/classes", map[string]any{"name": name, "subject": "História", "teacher_id": "usr_ana"})["id"].(string)
}

// enrollDemo cadastra (uma vez) e matricula a aluna do seed na turma.
func (f *studentFlow) enrollDemo(classID string) {
	f.t.Helper()
	if _, err := f.repo.FindStudent(f.t.Context(), "sch_a", demoStudentID); err != nil {
		if err := f.repo.InsertStudent(f.t.Context(), &student.Student{ID: demoStudentID, TenantID: "sch_a", Name: "Ana Beatriz",
			Email: "ana.beatriz@aluno.didax", UserID: demoStudentID, Status: student.StatusActive}); err != nil {
			f.t.Fatal(err)
		}
	}
	adm, _ := f.login("secretaria@escola.didax")
	res := f.call(adm, http.MethodPost, "/v1/classes/"+classID+"/enrollments", map[string]any{"student_ids": []string{demoStudentID}})
	if got := res["items"].([]any)[0].(map[string]any)["outcome"]; got != "enrolled" {
		f.t.Fatalf("matrícula da aluna = %v", got)
	}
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
	prof, profID := f.login("ana@escola.didax")
	coord, _ := f.login("celia@escola.didax")
	stuToken, stuID := f.login("ana.beatriz@aluno.didax")

	// A secretaria monta a turma e matricula a aluna (SPEC-025).
	classID := f.class("9º B")
	f.enrollDemo(classID)
	class := f.call(prof, http.MethodGet, "/v1/classes/"+classID, nil)
	enrolled := class["students"].([]any)[0].(map[string]any)
	if enrolled["id"] != stuID {
		t.Fatalf("matrícula com ID %q; queria o ID da conta %q", enrolled["id"], stuID)
	}
	if _, has := enrolled["email"]; has {
		t.Fatalf("professora recebeu o e-mail do aluno: %v", enrolled)
	}

	// Plano publicado para a turma (professora envia, coordenação aprova).
	// Sem rota de plano sem IA (SPEC-024 PL-01): o plano entra pelo serviço.
	plan, err := f.plans.Create(context.Background(), lessonplan.Actor{UserID: profID, Role: lessonplan.RoleProfessor, TenantID: "sch_a", ClassIDs: []string{classID}},
		plans.CreateInput{
			Info:    lessonplan.Info{Title: "Frações", Subject: "Matemática", Grade: "9º ano", DurationMinutes: 50, ClassIDs: []string{classID}},
			Content: lessonplan.Content{Objectives: []string{"Comparar frações"}},
		})
	if err != nil {
		t.Fatalf("criar plano: %v", err)
	}
	planID := plan.ID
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

	// Matrícula encerrada: perde o acesso na hora, mesmo com o mesmo token.
	adm, _ := f.login("secretaria@escola.didax")
	f.call(adm, http.MethodPost, "/v1/classes/"+classID+"/students/"+stuID+"/end", map[string]any{"reason": "correction"})
	if code := f.status(stuToken, http.MethodGet, "/v1/lesson-plans/"+planID); code != http.StatusNotFound {
		t.Fatalf("aluna fora da turma abre o plano = %d, quer 404", code)
	}

	// Matrícula de novo, e uma segunda no mesmo ano é recusada aluno a aluno.
	f.enrollDemo(classID)
	other := f.class("9º C")
	res := f.call(adm, http.MethodPost, "/v1/classes/"+other+"/enrollments", map[string]any{"student_ids": []string{stuID}})
	item := res["items"].([]any)[0].(map[string]any)
	if item["outcome"] != "already_enrolled" || item["enrollment"].(map[string]any)["class_name"] != "9º B" {
		t.Fatalf("segunda matrícula no ano = %v", item)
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

	other := f.class("9º A")
	mine := f.class("9º B")
	f.enrollDemo(mine)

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

	// Antes da primeira correção, o botão "Corrigir pelo gabarito" está liberado.
	if got := f.call(prof, http.MethodGet, "/v1/corrections/"+subID, nil)["auto_grade_block"]; got != "" {
		t.Fatalf("auto_grade_block antes da correção = %#v, quer \"\"", got)
	}

	// Correção pelo gabarito em prova mista: objetiva (4) + metade da
	// discursiva pela IA simulada (3) = 7, sugerida e ainda pendente.
	auto := f.call(prof, http.MethodPost, "/v1/corrections/"+subID+"/auto-grade", nil)
	if auto["status"] != "pending" || auto["score"].(float64) != 7 {
		t.Fatalf("auto-grade = status %v nota %v; quer pendente com 7,0", auto["status"], auto["score"])
	}
	seen := f.call(stuToken, http.MethodGet, "/v1/corrections/"+subID, nil)
	if seen["score"] != nil {
		t.Fatalf("aluna viu a nota parcial: %v", seen["score"])
	}
	exam := f.call(stuToken, http.MethodGet, "/v1/corrections/"+subID+"/exam", nil)
	if key := exam["items"].([]any)[0].(map[string]any)["answer"]; key != "" && key != nil {
		t.Fatalf("aluna viu o gabarito com a correção pendente: %v", key)
	}

	// A professora conclui à mão (objetiva 4 + discursiva 4,5 = 8,5): a aluna vê nota e gabarito.
	f.call(prof, http.MethodPost, "/v1/corrections/"+subID+"/grade", map[string]any{"open_points": []map[string]any{{"item_index": 1, "points": 4.5}}, "feedback": "Boa análise."})
	seen = f.call(stuToken, http.MethodGet, "/v1/corrections/"+subID, nil)
	if seen["status"] != "graded" || seen["score"].(float64) != 8.5 {
		t.Fatalf("depois da correção a aluna vê status %v nota %v", seen["status"], seen["score"])
	}
	exam = f.call(stuToken, http.MethodGet, "/v1/corrections/"+subID+"/exam", nil)
	if exam["items"].([]any)[0].(map[string]any)["answer"] != "1822" {
		t.Fatal("depois da correção a aluna deveria ver o gabarito")
	}
	if _, ok := seen["auto_grade_block"]; ok {
		t.Fatal("auto_grade_block vazou para a aluna")
	}

	// REG-02: corrigida, a prova mista não pode ser corrigida pelo gabarito de
	// novo. A API diz o motivo (o front desabilita o botão) e recusa o clique.
	got := f.call(prof, http.MethodGet, "/v1/corrections/"+subID, nil)
	if block, _ := got["auto_grade_block"].(string); block == "" {
		t.Fatalf("auto_grade_block depois da correção = %#v, quer o motivo", got["auto_grade_block"])
	}
	list := f.call(prof, http.MethodGet, "/v1/corrections?assessment_id="+asmID, nil)
	if block, _ := list["items"].([]any)[0].(map[string]any)["auto_grade_block"].(string); block == "" {
		t.Fatal("auto_grade_block ausente na listagem")
	}
	if code := f.status(prof, http.MethodPost, "/v1/corrections/"+subID+"/auto-grade"); code != http.StatusConflict {
		t.Fatalf("auto-grade em prova mista corrigida = %d, quer 409", code)
	}
	seen = f.call(stuToken, http.MethodGet, "/v1/corrections/"+subID, nil)
	if seen["status"] != "graded" || seen["score"].(float64) != 8.5 {
		t.Fatalf("auto-grade recusado alterou a submissão: status %v nota %v", seen["status"], seen["score"])
	}
}

// A aluna vê o valor de cada questão na prova corrigida; o professor ajusta
// a questão e a nota total é a soma (2026-11-29).
func TestStudentSeesPointsPerQuestion(t *testing.T) {
	f := newStudentFlow(t)
	prof, _ := f.login("ana@escola.didax")
	stuToken, _ := f.login("ana.beatriz@aluno.didax")
	classID := f.class("5º A")
	f.enrollDemo(classID)
	asmID := f.call(prof, http.MethodPost, "/v1/assessments", map[string]any{
		"title": "Português", "subject": "Português", "grade": "5º ano", "class_ids": []string{classID},
		"items": []map[string]any{
			{"prompt": "Obedece é transitivo indireto?", "type": "true_false", "answer": "true", "points": 1},
			{"prompt": "Classifique o verbo gostar.", "type": "open", "answer": "Transitivo indireto.", "points": 1},
		},
	})["id"].(string)
	f.call(prof, http.MethodPost, "/v1/assessments/"+asmID+"/publish", nil)
	subID := f.call(stuToken, http.MethodPost, "/v1/corrections", map[string]any{
		"assessment_id": asmID, "class_id": classID,
		"answers": []map[string]any{{"item_index": 0, "text": "Verdadeiro"}, {"item_index": 1, "text": "Transitivo"}},
	})["id"].(string)

	// Pendente: a aluna não recebe a divisão.
	if got := f.call(stuToken, http.MethodGet, "/v1/corrections/"+subID, nil)["item_scores"].([]any); len(got) != 0 {
		t.Fatalf("aluna viu item_scores com a correção pendente: %v", got)
	}
	// Discursiva sem pontos: 422.
	if rec := doJSON(f.handler, http.MethodPost, "/v1/corrections/"+subID+"/grade",
		map[string]any{"feedback": "x", "open_points": []map[string]any{}}, nil, prof); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("grade sem a discursiva = %d %s", rec.Code, rec.Body)
	}
	// Score digitado é ignorado: a nota é a soma (1 + 0,5 de 2 = 7,5).
	graded := f.call(prof, http.MethodPost, "/v1/corrections/"+subID+"/grade", map[string]any{
		"score": 10, "feedback": "Faltou justificar.", "open_points": []map[string]any{{"item_index": 1, "points": 0.5}},
	})
	if graded["status"] != "graded" || graded["score"].(float64) != 7.5 {
		t.Fatalf("grade = status %v nota %v; quer graded 7,5", graded["status"], graded["score"])
	}
	seen := f.call(stuToken, http.MethodGet, "/v1/corrections/"+subID, nil)
	items := seen["item_scores"].([]any)
	if len(items) != 2 {
		t.Fatalf("item_scores = %v", items)
	}
	q1, q2 := items[0].(map[string]any), items[1].(map[string]any)
	if q1["points"].(float64) != 1 || q1["max"].(float64) != 1 || q1["source"] != "answer_key" ||
		q2["points"].(float64) != 0.5 || q2["max"].(float64) != 1 || q2["source"] != "teacher" {
		t.Fatalf("item_scores = %v / %v", q1, q2)
	}
}

// Edição no cartão: a tela trava o que muda a correção quando a prova já tem
// envio. A leitura da prova diz quantos envios há (só para quem edita).
func TestAssessmentGetReportsSubmissionCount(t *testing.T) {
	f := newStudentFlow(t)
	prof, _ := f.login("ana@escola.didax")
	stuToken, _ := f.login("ana.beatriz@aluno.didax")
	class := f.class("9º B")
	f.enrollDemo(class)
	asmID := f.call(prof, http.MethodPost, "/v1/assessments", map[string]any{
		"title": "Prova", "subject": "História", "grade": "9º ano", "class_ids": []string{class},
		"items": []map[string]any{{"prompt": "Ano?", "type": "mcq", "choices": []string{"1822", "1889"}, "answer": "1822", "points": 1}},
	})["id"].(string)
	f.call(prof, http.MethodPost, "/v1/assessments/"+asmID+"/publish", nil)

	if got := f.call(prof, http.MethodGet, "/v1/assessments/"+asmID, nil)["submission_count"]; got != float64(0) {
		t.Fatalf("sem envio: submission_count = %#v, quer 0", got)
	}
	f.call(stuToken, http.MethodPost, "/v1/corrections", map[string]any{
		"assessment_id": asmID, "class_id": class,
		"answers": []map[string]any{{"item_index": 0, "text": "1822"}},
	})
	if got := f.call(prof, http.MethodGet, "/v1/assessments/"+asmID, nil)["submission_count"]; got != float64(1) {
		t.Fatalf("com envio: submission_count = %#v, quer 1", got)
	}
	if _, ok := f.call(stuToken, http.MethodGet, "/v1/assessments/"+asmID, nil)["submission_count"]; ok {
		t.Fatal("submission_count vazou para a aluna")
	}
}

// T-16 (SPEC-025 SD-03): cada leitura segue a matrícula. Matriculada na A, a
// aluna vê a turma e a prova da A; transferida para a B, passa a ver só as da
// B, some da lista da A para a professora e não envia mais na prova da A; com
// a matrícula encerrada, não vê turma nem prova.
func TestReadsFollowEnrollment(t *testing.T) {
	f := newStudentFlow(t)
	adm, _ := f.login("secretaria@escola.didax")
	prof, _ := f.login("ana@escola.didax")
	stu, stuID := f.login("ana.beatriz@aluno.didax")
	a, b := f.class("6º A"), f.class("6º B")
	f.enrollDemo(a)

	publish := func(classID, title string) string {
		asm := f.call(prof, http.MethodPost, "/v1/assessments", map[string]any{
			"title": title, "subject": "História", "grade": "6º ano", "class_ids": []string{classID},
			"items": []map[string]any{{"prompt": "1+1?", "type": "mcq", "choices": []string{"2", "3"}, "answer": "2", "points": 1}},
		})
		f.call(prof, http.MethodPost, "/v1/assessments/"+asm["id"].(string)+"/publish", nil)
		return asm["id"].(string)
	}
	asmA, asmB := publish(a, "Prova da A"), publish(b, "Prova da B")
	roster := func(classID string) []string {
		ids := []string{}
		for _, x := range f.call(prof, http.MethodGet, "/v1/classes/"+classID+"/students", nil)["items"].([]any) {
			ids = append(ids, x.(map[string]any)["id"].(string))
		}
		return ids
	}
	see := func(stage string, wantClasses, wantAsm []string) {
		t.Helper()
		if got := itemIDs(f.call(stu, http.MethodGet, "/v1/classes", nil)); len(got) != len(wantClasses) || (len(got) > 0 && got[0] != wantClasses[0]) {
			t.Fatalf("%s: turmas da aluna = %v; quer %v", stage, got, wantClasses)
		}
		got := itemIDs(f.call(stu, http.MethodGet, "/v1/assessments", nil))
		if len(got) != len(wantAsm) || (len(got) > 0 && got[0] != wantAsm[0]) {
			t.Fatalf("%s: provas da aluna = %v; quer %v", stage, got, wantAsm)
		}
	}

	see("matriculada na A", []string{a}, []string{asmA})
	if r := roster(a); !contains(r, stuID) {
		t.Fatalf("lista da A sem a aluna: %v", r)
	}

	f.call(adm, http.MethodPost, "/v1/classes/"+a+"/students/"+stuID+"/transfer", map[string]any{"to_class_id": b})
	see("transferida para a B", []string{b}, []string{asmB})
	if r := roster(a); contains(r, stuID) {
		t.Fatalf("aluna transferida ainda na lista da A: %v", r)
	}
	if r := roster(b); !contains(r, stuID) {
		t.Fatalf("lista da B sem a aluna: %v", r)
	}
	if code := doJSON(f.handler, http.MethodPost, "/v1/corrections", map[string]any{"assessment_id": asmA, "class_id": a,
		"answers": []map[string]any{{"item_index": 0, "text": "2"}}}, nil, stu).Code; code < 400 {
		t.Fatalf("envio na prova da turma antiga = %d; quer recusa", code)
	}
	f.call(stu, http.MethodPost, "/v1/corrections", map[string]any{"assessment_id": asmB, "class_id": b,
		"answers": []map[string]any{{"item_index": 0, "text": "2"}}})

	f.call(adm, http.MethodPost, "/v1/classes/"+b+"/students/"+stuID+"/end", map[string]any{"reason": "left_school"})
	see("matrícula encerrada", nil, nil)
	if r := roster(b); contains(r, stuID) {
		t.Fatalf("aluna com matrícula encerrada na lista da B: %v", r)
	}
	// O registro da aluna na B fica para a professora.
	if got := f.call(prof, http.MethodGet, "/v1/corrections?assessment_id="+asmB, nil)["items"].([]any); len(got) != 1 {
		t.Fatalf("correções da B depois do encerramento = %d; quer 1", len(got))
	}
}
