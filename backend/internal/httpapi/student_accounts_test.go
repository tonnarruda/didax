package httpapi_test

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	"github.com/tonnarruda/didax/backend/internal/app/classes"
	appidentity "github.com/tonnarruda/didax/backend/internal/app/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/edjwt"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// SPEC-025: o aluno é cadastro da escola, matriculado e com acesso dado pela
// gestão (administração, direção e coordenação). O professor só vê a lista.

type accountsFlow struct{ studentFlow }

func newAccountsFlow(t *testing.T) *accountsFlow {
	t.Helper()
	return newAccountsFlowWithBase(t, "https://app.didax.com.br")
}

// newAccountsFlowWithBase monta o fluxo com APP_BASE_URL (vazia: o link do
// convite sai da origem da requisição).
func newAccountsFlowWithBase(t *testing.T, base string) *accountsFlow {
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
		Users: repo, Sessions: repo, Invites: repo, Schools: repo,
		Signer: appidentity.NewSigner(priv, "didax", "didax-api", 15*time.Minute, clock, ids),
		Hasher: appidentity.NewHasher(appidentity.MinCost),
		Clock:  clock, IDs: ids, RefreshTTL: 7 * 24 * time.Hour,
	})
	classesSvc.WithStudentAccounts(classes.IdentityAccounts(idsvc))
	if _, err := idsvc.SeedDemoUsers(t.Context(), "Didax!demo"); err != nil {
		t.Fatal(err)
	}
	sc, err := school.New("sch_a", "Escola Demo", clock.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertSchool(t.Context(), sc); err != nil {
		t.Fatal(err)
	}
	bo := backoffice.New(backoffice.Deps{Users: repo, Schools: repo, Classes: repo, Invites: repo, Identity: idsvc, Clock: clock, IDs: ids})
	srv := httpapi.NewServer(httpapi.Deps{Identity: idsvc, Classes: classesSvc, Backoffice: bo},
		httpapi.NewJWTAuth(pub, "didax", "didax-api", clock, idsvc), log, nil)
	srv.SetAppBaseURL(base)
	return &accountsFlow{studentFlow{t: t, handler: srv.Handler(), repo: repo}}
}

func inviteToken(t *testing.T, invite map[string]any) string {
	t.Helper()
	link, _ := invite["link"].(string)
	_, token, ok := strings.Cut(link, "/convite#token=")
	if !ok || token == "" || !strings.HasPrefix(link, "https://app.didax.com.br/") {
		t.Fatalf("link de convite inesperado: %q", link)
	}
	return token
}

func studentAccess(body map[string]any, id string) string {
	for _, s := range body["students"].([]any) {
		st := s.(map[string]any)
		if st["id"] == id {
			a, _ := st["access"].(string)
			return a
		}
	}
	return "?"
}

// newStudent cadastra o aluno pela gestão e devolve o ID.
func (f *accountsFlow) newStudent(token, name, email string) string {
	f.t.Helper()
	return f.call(token, http.MethodPost, "/v1/school/students", map[string]any{"name": name, "email": email})["id"].(string)
}

func (f *accountsFlow) enrollIn(token, classID string, ids ...string) []any {
	f.t.Helper()
	return f.call(token, http.MethodPost, "/v1/classes/"+classID+"/enrollments", map[string]any{"student_ids": ids})["items"].([]any)
}

// A gestão cadastra, matricula e dá acesso; o aluno entra e vê a turma; o
// professor vê a lista sem e-mail e sem a situação do acesso (T-10).
func TestManagementEnrollsAndGivesAccess(t *testing.T) {
	f := newAccountsFlow(t)
	adm, _ := f.login("secretaria@escola.didax")
	prof, _ := f.login("ana@escola.didax")
	class := f.class("Infantil V")

	liaID := f.newStudent(adm, "Lia Souza", "Lia.Souza@Familia.com")
	if got := f.enrollIn(adm, class, liaID)[0].(map[string]any)["outcome"]; got != "enrolled" {
		t.Fatalf("matrícula = %v", got)
	}
	if got := studentAccess(f.call(adm, http.MethodGet, "/v1/classes/"+class, nil), liaID); got != "none" {
		t.Fatalf("acesso antes do convite = %q, quer none", got)
	}
	inv := f.call(adm, http.MethodPost, "/v1/school/students/"+liaID+"/access", nil)
	if inv["login"] != "lia.souza@familia.com" || inv["student_id"] != liaID {
		t.Fatalf("convite = %v", inv)
	}
	if rec := doJSON(f.handler, http.MethodPost, "/v1/auth/invites/accept",
		map[string]string{"token": inviteToken(t, inv), "password": "Senha!forte1"}, nil); rec.Code >= 300 {
		t.Fatalf("aceitar convite = %d %s", rec.Code, rec.Body)
	}
	rec := doJSON(f.handler, http.MethodPost, "/v1/auth/login",
		map[string]string{"email": "lia.souza@familia.com", "password": "Senha!forte1"}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("login do aluno = %d %s", rec.Code, rec.Body)
	}
	stu := "Bearer " + decodeMap(t, rec)["access_token"].(string)
	if ids := itemIDs(f.call(stu, http.MethodGet, "/v1/classes", nil)); !contains(ids, class) {
		t.Fatalf("aluno não vê a turma: %v", ids)
	}
	if got := studentAccess(f.call(adm, http.MethodGet, "/v1/classes/"+class, nil), liaID); got != "active" {
		t.Fatalf("acesso depois do convite = %q, quer active", got)
	}
	// O professor vê nome, sem e-mail nem acesso.
	got := f.call(prof, http.MethodGet, "/v1/classes/"+class, nil)["students"].([]any)[0].(map[string]any)
	if got["name"] != "Lia Souza" || got["email"] != nil || got["access"] != nil {
		t.Fatalf("aluno para o professor = %v", got)
	}

	// Sem e-mail: o login é nome.sobrenome; homônimo confirmado ganha sufixo.
	pedro := f.newStudent(adm, "Pedro Álves", "")
	rec = doJSON(f.handler, http.MethodPost, "/v1/school/students", map[string]any{"name": "pedro alves"}, nil, adm)
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "possible_duplicate") {
		t.Fatalf("homônimo sem confirmar = %d %s", rec.Code, rec.Body)
	}
	pedro2 := f.call(adm, http.MethodPost, "/v1/school/students", map[string]any{"name": "Pedro Álves", "confirm_duplicate": true})["id"].(string)
	first := f.call(adm, http.MethodPost, "/v1/school/students/"+pedro+"/access", nil)
	second := f.call(adm, http.MethodPost, "/v1/school/students/"+pedro2+"/access", nil)
	if first["login"] != "pedro.alves" || second["login"] != "pedro.alves2" {
		t.Fatalf("logins sem e-mail = %v e %v", first["login"], second["login"])
	}
}

// T-01 pela API: o professor não monta turma nem mexe em aluno.
func TestProfessorCannotManageByAPI(t *testing.T) {
	f := newAccountsFlow(t)
	adm, _ := f.login("secretaria@escola.didax")
	prof, _ := f.login("ana@escola.didax")
	class := f.class("5º A")
	lia := f.newStudent(adm, "Lia Souza", "")
	f.enrollIn(adm, class, lia)
	calls := []struct {
		method, path string
		body         any
	}{
		{http.MethodPost, "/v1/classes", map[string]any{"name": "X"}},
		{http.MethodPatch, "/v1/classes/" + class, map[string]any{"name": "X"}},
		{http.MethodPut, "/v1/classes/" + class + "/status", map[string]any{"status": "ended"}},
		{http.MethodDelete, "/v1/classes/" + class, nil},
		{http.MethodPost, "/v1/classes/" + class + "/teachers", map[string]any{"teacher_id": "usr_ana", "subject": "Artes"}},
		{http.MethodPost, "/v1/classes/" + class + "/enrollments", map[string]any{"student_ids": []string{lia}}},
		{http.MethodPost, "/v1/classes/" + class + "/students/" + lia + "/end", map[string]any{"reason": "correction"}},
		{http.MethodPost, "/v1/classes/" + class + "/students/" + lia + "/access", nil},
		{http.MethodPost, "/v1/classes/" + class + "/students/access", nil},
		{http.MethodPost, "/v1/school/students", map[string]any{"name": "Pedro"}},
		{http.MethodGet, "/v1/school/students", nil},
	}
	for _, c := range calls {
		if rec := doJSON(f.handler, c.method, c.path, c.body, nil, prof); rec.Code != http.StatusForbidden {
			t.Errorf("%s %s = %d, quer 403 (%s)", c.method, c.path, rec.Code, rec.Body)
		}
	}
	list := f.call(prof, http.MethodGet, "/v1/classes", nil)
	if list["can_create"] != false {
		t.Fatalf("can_create do professor = %v", list["can_create"])
	}
	perms := list["items"].([]any)[0].(map[string]any)["permissions"].(map[string]any)
	for _, k := range []string{"edit", "enroll", "teachers", "status", "archive"} {
		if perms[k] != false {
			t.Errorf("permissão %s do professor = %v", k, perms[k])
		}
	}
	if f.call(adm, http.MethodGet, "/v1/classes", nil)["can_create"] != true {
		t.Fatal("can_create da administração")
	}
}

// T-09: o aluno transferido vê só a turma nova, com a mesma conta.
func TestTransferredStudentSeesNewClass(t *testing.T) {
	f := newAccountsFlow(t)
	adm, _ := f.login("secretaria@escola.didax")
	stuToken, stuID := f.login("ana.beatriz@aluno.didax")
	a, b := f.class("6º A"), f.class("6º B")
	f.enrollDemo(a)
	if ids := itemIDs(f.call(stuToken, http.MethodGet, "/v1/classes", nil)); len(ids) != 1 || ids[0] != a {
		t.Fatalf("antes = %v", ids)
	}
	f.call(adm, http.MethodPost, "/v1/classes/"+a+"/students/"+stuID+"/transfer", map[string]any{"to_class_id": b})
	if ids := itemIDs(f.call(stuToken, http.MethodGet, "/v1/classes", nil)); len(ids) != 1 || ids[0] != b {
		t.Fatalf("depois da transferência = %v", ids)
	}
	detail := f.call(adm, http.MethodGet, "/v1/school/students/"+stuID, nil)
	hist := detail["history"].([]any)
	if len(hist) != 2 || hist[1].(map[string]any)["end_reason"] != "transferred" || detail["enrollment"].(map[string]any)["class_name"] != "6º B" {
		t.Fatalf("histórico = %v", detail)
	}
}

// "Criar acesso para todos": só quem está sem conta ganha conta e link; quem
// já tem conta não perde o link; um e-mail ocupado não trava os demais.
func TestStudentsAccessAllCreatesOnlyMissing(t *testing.T) {
	f := newAccountsFlow(t)
	coord, _ := f.login("celia@escola.didax")
	class := f.class("5º A")
	has := f.newStudent(coord, "Já Tem", "")
	withAccount := f.call(coord, http.MethodPost, "/v1/school/students/"+has+"/access", nil)
	caio := f.newStudent(coord, "Caio Reis", "")
	duda := f.newStudent(coord, "Duda Melo", "duda@familia.com")
	errada := f.newStudent(coord, "Célia Errada", "celia@escola.didax") // e-mail da coordenadora
	f.enrollIn(coord, class, has, caio, duda, errada)

	res := f.call(coord, http.MethodPost, "/v1/classes/"+class+"/students/access", nil)
	got := map[string]string{}
	for _, it := range res["invites"].([]any) {
		inv := it.(map[string]any)
		got[inv["student_id"].(string)] = inv["login"].(string)
	}
	if len(got) != 2 || got[caio] != "caio.reis" || got[duda] != "duda@familia.com" {
		t.Fatalf("convites = %v", got)
	}
	fails := res["failures"].([]any)
	if len(fails) != 1 || fails[0].(map[string]any)["student_id"] != errada {
		t.Fatalf("falhas = %v", fails)
	}
	if rec := doJSON(f.handler, http.MethodPost, "/v1/auth/invites/accept",
		map[string]string{"token": inviteToken(t, withAccount), "password": "Senha!forte1"}, nil); rec.Code >= 300 {
		t.Fatalf("link anterior perdeu a validade: %d %s", rec.Code, rec.Body)
	}
	again := f.call(coord, http.MethodPost, "/v1/classes/"+class+"/students/access", nil)
	if n := len(again["invites"].([]any)); n != 0 {
		t.Fatalf("segunda vez criou %d convites", n)
	}
}

// Sem APP_BASE_URL e sem Origin, dar acesso falha antes de criar a conta; com
// Origin, o link sai dela.
func TestStudentAccessWithoutInviteBase(t *testing.T) {
	f := newAccountsFlowWithBase(t, "")
	adm, _ := f.login("secretaria@escola.didax")
	lia := f.newStudent(adm, "Lia Rocha", "")
	if rec := doJSON(f.handler, http.MethodPost, "/v1/school/students/"+lia+"/access", nil, nil, adm); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("acesso sem base: %d", rec.Code)
	}
	if got := f.call(adm, http.MethodGet, "/v1/school/students/"+lia, nil)["access"]; got != "none" {
		t.Fatalf("o 422 não pode deixar conta: %v", got)
	}
	req := httptest.NewRequest(http.MethodPost, "/v1/school/students/"+lia+"/access", nil)
	req.Header.Set("Authorization", adm)
	req.Header.Set("Origin", "https://escola.example")
	rec := httptest.NewRecorder()
	f.handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.HasPrefix(decodeMap(t, rec)["link"].(string), "https://escola.example/convite#token=") {
		t.Fatalf("com Origin: %d %s", rec.Code, rec.Body)
	}
}

// Direção cadastra e matricula, mas não monta a turma (T-03 pela API).
func TestDirectorEnrollsByAPI(t *testing.T) {
	f := newAccountsFlow(t)
	dir, _ := f.login("diretor@escola.didax")
	class := f.class("8º A")
	id := f.newStudent(dir, "Rui Costa", "")
	if got := f.enrollIn(dir, class, id)[0].(map[string]any)["outcome"]; got != "enrolled" {
		t.Fatalf("matrícula pela direção = %v", got)
	}
	if rec := doJSON(f.handler, http.MethodPatch, "/v1/classes/"+class, map[string]any{"name": "X"}, nil, dir); rec.Code != http.StatusForbidden {
		t.Fatalf("direção renomeando = %d", rec.Code)
	}
}

// T-11 pela API (PF-01 a PF-04): administração e coordenação convidam; o
// professor pendente aparece na lista, ganha convite novo e já pode ser
// vinculado a uma disciplina; professor e direção não convidam.
func TestSchoolInvitesTeacher(t *testing.T) {
	f := newAccountsFlow(t)
	adm, _ := f.login("secretaria@escola.didax")
	coord, _ := f.login("celia@escola.didax")
	dir, _ := f.login("diretor@escola.didax")
	prof, _ := f.login("ana@escola.didax")

	inv := f.call(adm, http.MethodPost, "/v1/school/teachers/invites", map[string]any{"name": "Rui Prado", "email": "rui@escola.didax"})
	if inv["login"] != "rui@escola.didax" {
		t.Fatalf("convite = %v", inv)
	}
	inviteToken(t, inv)
	if rec := doJSON(f.handler, http.MethodPost, "/v1/school/teachers/invites", map[string]any{"name": "Rui", "email": "rui@escola.didax"}, nil, coord); rec.Code != http.StatusConflict {
		t.Fatalf("convite repetido = %d", rec.Code)
	}
	f.call(coord, http.MethodPost, "/v1/school/teachers/invites", map[string]any{"name": "Lu Dias", "email": "lu@escola.didax"})
	for name, tok := range map[string]string{"professor": prof, "direção": dir} {
		if rec := doJSON(f.handler, http.MethodPost, "/v1/school/teachers/invites", map[string]any{"name": "X Y", "email": "x@escola.didax"}, nil, tok); rec.Code != http.StatusForbidden {
			t.Fatalf("%s convidando = %d; quer 403", name, rec.Code)
		}
	}
	ruiID := ""
	for _, x := range f.call(adm, http.MethodGet, "/v1/school/teachers", nil)["items"].([]any) {
		it := x.(map[string]any)
		if it["login"] == "rui@escola.didax" {
			ruiID = it["id"].(string)
			if it["status"] != "pending" {
				t.Fatalf("situação do convidado = %v", it["status"])
			}
		}
	}
	if ruiID == "" {
		t.Fatal("convidado fora da lista de professores")
	}
	again := f.call(coord, http.MethodPost, "/v1/school/teachers/"+ruiID+"/invite", nil)
	if inviteToken(t, again) == inviteToken(t, inv) {
		t.Fatal("reenvio devolveu o mesmo convite")
	}
	// PF-04: o pendente já entra na disciplina.
	class := f.class("8º C")
	f.call(adm, http.MethodPost, "/v1/classes/"+class+"/teachers", map[string]any{"teacher_id": ruiID, "subject": "Arte"})
	got := f.call(adm, http.MethodGet, "/v1/classes/"+class, nil)
	found := false
	for _, x := range got["teachers"].([]any) {
		if x.(map[string]any)["teacher_id"] == ruiID {
			found = true
		}
	}
	if !found {
		t.Fatalf("pendente não vinculado: %v", got["teachers"])
	}
	// Depois de aceitar, o reenvio é recusado.
	if rec := doJSON(f.handler, http.MethodPost, "/v1/auth/invites/accept",
		map[string]string{"token": inviteToken(t, again), "password": "Senha!forte1"}, nil); rec.Code >= 300 {
		t.Fatalf("aceitar = %d %s", rec.Code, rec.Body)
	}
	if rec := doJSON(f.handler, http.MethodPost, "/v1/school/teachers/"+ruiID+"/invite", nil, nil, adm); rec.Code != http.StatusConflict {
		t.Fatalf("reenvio depois de aceitar = %d", rec.Code)
	}
}
