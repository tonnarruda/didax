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
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/edjwt"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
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

	classesSvc := classes.New(repo, clock, ids, log).WithDirectory(repo).OnStudentRelinked(repo.RelinkSubmissionsStudent)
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

// REG-01 / FIX-1: prova importada pelo professor antes de a aluna ter conta
// fica com o ID da matrícula (stu_xxx). Depois do vínculo no login, a aluna
// precisa ver essa correção e não pode enviar a mesma prova de novo.
func TestImportedSubmissionFollowsStudentAfterLink(t *testing.T) {
	f := newStudentFlow(t)
	ctx := t.Context()
	prof, _ := f.login("ana@escola.didax")

	legacy, err := classroom.New("cls_legado", "sch_a", "usr_ana", "8º A", "", "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	for _, st := range []struct{ id, name, email string }{
		{"stu_maria", "Ana Beatriz", "ana.beatriz@aluno.didax"},
		{"stu_joao", "João", ""},
	} {
		if _, err := legacy.AddStudent(st.id, st.name, st.email, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.repo.InsertClass(ctx, legacy); err != nil {
		t.Fatal(err)
	}
	asm := f.call(prof, http.MethodPost, "/v1/assessments", map[string]any{
		"title": "P1", "subject": "História", "grade": "8º ano",
		"class_ids": []string{"cls_legado"},
		"items": []map[string]any{{"prompt": "Ano da independência?", "type": "mcq",
			"choices": []string{"1822", "1889"}, "answer": "1822", "points": 10}},
	})
	asmID := asm["id"].(string)
	f.call(prof, http.MethodPost, "/v1/assessments/"+asmID+"/publish", nil)

	// Importação do professor, como em corrections/import.go: ID do roster.
	imported := map[string]string{}
	for _, st := range []struct{ subID, stuID, name string }{
		{"sub_maria", "stu_maria", "Ana Beatriz"}, {"sub_joao", "stu_joao", "João"},
	} {
		sub, err := correction.New(st.subID, "sch_a", "usr_ana", correction.Input{
			AssessmentID: asmID, ClassID: "cls_legado", StudentID: st.stuID, StudentName: st.name,
			Origin:      correction.OriginImport,
			Attachments: []correction.Attachment{{Name: "p1.pdf", ContentType: "application/pdf", StorageKey: "k/" + st.subID}},
		}, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		if err := f.repo.InsertSubmission(ctx, sub); err != nil {
			t.Fatal(err)
		}
		imported[st.stuID] = st.subID
	}

	// Cenário 1: depois do login, a aluna lista e abre a correção importada.
	stuToken, stuID := f.login("ana.beatriz@aluno.didax")
	if !contains(itemIDs(f.call(stuToken, http.MethodGet, "/v1/corrections", nil)), "sub_maria") {
		t.Fatal("aluna não lista a correção importada antes do vínculo")
	}
	if code := f.status(stuToken, http.MethodGet, "/v1/corrections/sub_maria"); code != http.StatusOK {
		t.Fatalf("aluna abre a correção importada = %d, quer 200", code)
	}

	// Cenário 2: reenviar a mesma prova é recusado.
	rec := doJSON(f.handler, http.MethodPost, "/v1/corrections", map[string]any{
		"assessment_id": asmID, "class_id": "cls_legado",
		"answers": []map[string]any{{"item_index": 0, "text": "1822"}},
	}, nil, stuToken)
	if rec.Code != http.StatusConflict {
		t.Fatalf("reenvio da prova importada = %d %s, quer 409", rec.Code, rec.Body)
	}

	// Cenário 3: vínculo idempotente — logar de novo não duplica nem muda.
	f.login("ana.beatriz@aluno.didax")
	subs, err := f.repo.ListSubmissions(ctx, "sch_a", "", ports.CorrectionFilter{AssessmentID: asmID, StudentID: stuID})
	if err != nil || len(subs) != 1 || subs[0].ID != "sub_maria" {
		t.Fatalf("submissões da aluna = %+v, %v; quer só sub_maria", subs, err)
	}

	// Cenário 4 (falsificação): a submissão do João não muda.
	joao, err := f.repo.FindSubmissionByID(ctx, "sch_a", imported["stu_joao"])
	if err != nil || joao.StudentID != "stu_joao" {
		t.Fatalf("submissão do João = %+v, %v; quer student_id stu_joao", joao, err)
	}
}

// A aluna vê o valor de cada questão na prova corrigida; o professor ajusta
// a questão e a nota total é a soma (2026-11-29).
func TestStudentSeesPointsPerQuestion(t *testing.T) {
	f := newStudentFlow(t)
	prof, _ := f.login("ana@escola.didax")
	stuToken, _ := f.login("ana.beatriz@aluno.didax")
	classID := f.call(prof, http.MethodPost, "/v1/classes", map[string]any{"name": "5º A"})["id"].(string)
	f.call(prof, http.MethodPost, "/v1/classes/"+classID+"/students",
		map[string]any{"name": "Ana Beatriz", "email": "ana.beatriz@aluno.didax"})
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
	class := f.call(prof, http.MethodPost, "/v1/classes", map[string]any{"name": "9º B"})["id"].(string)
	f.call(prof, http.MethodPost, "/v1/classes/"+class+"/students",
		map[string]any{"name": "Ana Beatriz", "email": "ana.beatriz@aluno.didax"})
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
