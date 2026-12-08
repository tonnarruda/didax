package httpapi_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/classes"
	appidentity "github.com/tonnarruda/didax/backend/internal/app/identity"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/edjwt"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// Pedido de 2026-11-30: o aluno adicionado pelo professor (ou pela
// coordenação) na turma vira usuário, no padrão do backoffice: login é o
// e-mail ou "nome.sobrenome", conta pendente até o convite ser aceito.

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
	}).OnStudentSession(func(ctx context.Context, u *domainid.User) error {
		return classesSvc.LinkStudentAccount(ctx, u.TenantID, u.ID, u.Email)
	})
	classesSvc.WithStudentAccounts(classes.IdentityAccounts(idsvc))
	if _, err := idsvc.SeedDemoUsers(t.Context(), "Didax!demo"); err != nil {
		t.Fatal(err)
	}
	srv := httpapi.NewServer(httpapi.Deps{Identity: idsvc, Classes: classesSvc},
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

func TestTeacherAddsStudentAndStudentLogsInWithInvite(t *testing.T) {
	f := newAccountsFlow(t)
	prof, _ := f.login("ana@escola.didax")
	class := f.call(prof, http.MethodPost, "/v1/classes", map[string]any{"name": "Infantil V"})["id"].(string)

	// Com e-mail: o login é o e-mail.
	res := f.call(prof, http.MethodPost, "/v1/classes/"+class+"/students",
		map[string]any{"name": "Lia Souza", "email": "Lia.Souza@Familia.com"})
	inv := res["invite"].(map[string]any)
	if inv["login"] != "lia.souza@familia.com" {
		t.Fatalf("login = %v, quer o e-mail", inv["login"])
	}
	liaID := inv["student_id"].(string)
	if got := studentAccess(res, liaID); got != "pending" {
		t.Fatalf("acesso logo depois de criar = %q, quer pending", got)
	}

	// O aluno abre o convite, define a senha e entra: vê a turma.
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
	if got := studentAccess(f.call(prof, http.MethodGet, "/v1/classes/"+class, nil), liaID); got != "active" {
		t.Fatalf("acesso depois do convite = %q, quer active", got)
	}

	// Sem e-mail: o login é nome.sobrenome; homônimo ganha sufixo.
	first := f.call(prof, http.MethodPost, "/v1/classes/"+class+"/students", map[string]any{"name": "Pedro Álves"})["invite"].(map[string]any)
	second := f.call(prof, http.MethodPost, "/v1/classes/"+class+"/students", map[string]any{"name": "Pedro Álves"})["invite"].(map[string]any)
	if first["login"] != "pedro.alves" || second["login"] != "pedro.alves2" {
		t.Fatalf("logins sem e-mail = %v e %v, quer pedro.alves e pedro.alves2", first["login"], second["login"])
	}
	if rec := doJSON(f.handler, http.MethodPost, "/v1/auth/invites/accept",
		map[string]string{"token": inviteToken(t, first), "password": "Senha!forte1"}, nil); rec.Code >= 300 {
		t.Fatalf("aceitar convite sem e-mail = %d %s", rec.Code, rec.Body)
	}
	if rec := doJSON(f.handler, http.MethodPost, "/v1/auth/login",
		map[string]string{"email": "pedro.alves", "password": "Senha!forte1"}, nil); rec.Code != http.StatusOK {
		t.Fatalf("login por usuário = %d %s", rec.Code, rec.Body)
	}
}

func TestCoordinatorAddsStudentToTeachersClass(t *testing.T) {
	f := newAccountsFlow(t)
	prof, _ := f.login("ana@escola.didax")
	coord, _ := f.login("celia@escola.didax")
	class := f.call(prof, http.MethodPost, "/v1/classes", map[string]any{"name": "5º A"})["id"].(string)
	res := f.call(coord, http.MethodPost, "/v1/classes/"+class+"/students", map[string]any{"name": "Bia Lima"})
	if inv, _ := res["invite"].(map[string]any); inv == nil || inv["login"] != "bia.lima" {
		t.Fatalf("coordenação sem convite: %v", res["invite"])
	}
}

func TestEnrollRejectsEmailOfAnotherAccount(t *testing.T) {
	f := newAccountsFlow(t)
	prof, _ := f.login("ana@escola.didax")
	class := f.call(prof, http.MethodPost, "/v1/classes", map[string]any{"name": "5º A"})["id"].(string)
	rec := doJSON(f.handler, http.MethodPost, "/v1/classes/"+class+"/students",
		map[string]any{"name": "Célia", "email": "celia@escola.didax"}, nil, prof)
	if rec.Code != http.StatusBadRequest && rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("e-mail de outra conta = %d %s; quer erro de validação", rec.Code, rec.Body)
	}
	if !strings.Contains(rec.Body.String(), "outra conta") {
		t.Fatalf("mensagem sem orientação: %s", rec.Body)
	}
	// Nada ficou para trás: nem matrícula nem conta.
	if n := len(f.call(prof, http.MethodGet, "/v1/classes/"+class, nil)["students"].([]any)); n != 0 {
		t.Fatalf("matrícula órfã: %d alunos", n)
	}
}

// Matrícula antiga, de antes da conta: "Dar acesso" cria a conta com o mesmo
// ID (a matrícula já casa) e, chamado de novo, emite outro convite.
func TestStudentAccessForEnrollmentWithoutAccount(t *testing.T) {
	f := newAccountsFlow(t)
	prof, _ := f.login("ana@escola.didax")
	stuTok, _ := f.login("ana.beatriz@aluno.didax")
	class := f.call(prof, http.MethodPost, "/v1/classes", map[string]any{"name": "5º A"})["id"].(string)
	// Simula a matrícula antiga: aluno gravado direto na turma, sem conta.
	c, err := f.repo.FindClassByID(t.Context(), "sch_a", class)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.AddStudent("stu_antigo", "Caio Reis", "", time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := f.repo.UpdateClass(t.Context(), c); err != nil {
		t.Fatal(err)
	}
	if got := studentAccess(f.call(prof, http.MethodGet, "/v1/classes/"+class, nil), "stu_antigo"); got != "none" {
		t.Fatalf("matrícula antiga: acesso = %q, quer none", got)
	}

	// Aluno e outra pessoa sem a turma não dão acesso.
	if code := f.status(stuTok, http.MethodPost, "/v1/classes/"+class+"/students/stu_antigo/access"); code < 400 {
		t.Fatalf("aluno deu acesso: %d", code)
	}

	inv := f.call(prof, http.MethodPost, "/v1/classes/"+class+"/students/stu_antigo/access", nil)
	if inv["student_id"] != "stu_antigo" || inv["login"] != "caio.reis" {
		t.Fatalf("conta criada = %v / %v, quer stu_antigo / caio.reis", inv["student_id"], inv["login"])
	}
	again := f.call(prof, http.MethodPost, "/v1/classes/"+class+"/students/stu_antigo/access", nil)
	if inviteToken(t, again) == inviteToken(t, inv) {
		t.Fatal("convite novo repetiu o token")
	}
	// O primeiro convite deixou de valer; o novo funciona.
	if rec := doJSON(f.handler, http.MethodPost, "/v1/auth/invites/accept",
		map[string]string{"token": inviteToken(t, inv), "password": "Senha!forte1"}, nil); rec.Code < 400 {
		t.Fatalf("convite antigo ainda vale: %d", rec.Code)
	}
	if rec := doJSON(f.handler, http.MethodPost, "/v1/auth/invites/accept",
		map[string]string{"token": inviteToken(t, again), "password": "Senha!forte1"}, nil); rec.Code >= 300 {
		t.Fatalf("convite novo = %d %s", rec.Code, rec.Body)
	}
}

// "Criar acesso para todos": só quem está sem conta ganha conta e link; quem
// já tem conta não perde o link já enviado; um e-mail ocupado não trava os
// demais.
func TestStudentsAccessAllCreatesOnlyMissing(t *testing.T) {
	f := newAccountsFlow(t)
	prof, _ := f.login("ana@escola.didax")
	class := f.call(prof, http.MethodPost, "/v1/classes", map[string]any{"name": "5º A"})["id"].(string)
	withAccount := f.call(prof, http.MethodPost, "/v1/classes/"+class+"/students", map[string]any{"name": "Já Tem"})["invite"].(map[string]any)

	c, err := f.repo.FindClassByID(t.Context(), "sch_a", class)
	if err != nil {
		t.Fatal(err)
	}
	for _, st := range []struct{ id, name, email string }{
		{"stu_a1", "Caio Reis", ""},
		{"stu_a2", "Duda Melo", "duda@familia.com"},
		{"stu_a3", "Célia Errada", "celia@escola.didax"}, // e-mail da coordenadora
	} {
		if _, err := c.AddStudent(st.id, st.name, st.email, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.repo.UpdateClass(t.Context(), c); err != nil {
		t.Fatal(err)
	}

	res := f.call(prof, http.MethodPost, "/v1/classes/"+class+"/students/access", nil)
	got := map[string]string{}
	for _, it := range res["invites"].([]any) {
		inv := it.(map[string]any)
		got[inv["student_id"].(string)] = inv["login"].(string)
	}
	if len(got) != 2 || got["stu_a1"] != "caio.reis" || got["stu_a2"] != "duda@familia.com" {
		t.Fatalf("convites = %v, quer só caio.reis e duda@familia.com", got)
	}
	fails := res["failures"].([]any)
	if len(fails) != 1 || fails[0].(map[string]any)["student_id"] != "stu_a3" {
		t.Fatalf("falhas = %v, quer só stu_a3", fails)
	}
	// O link de quem já tinha conta continua valendo.
	if rec := doJSON(f.handler, http.MethodPost, "/v1/auth/invites/accept",
		map[string]string{"token": inviteToken(t, withAccount), "password": "Senha!forte1"}, nil); rec.Code >= 300 {
		t.Fatalf("link anterior perdeu a validade: %d %s", rec.Code, rec.Body)
	}
	// Repetir não cria nada de novo.
	again := f.call(prof, http.MethodPost, "/v1/classes/"+class+"/students/access", nil)
	if n := len(again["invites"].([]any)); n != 0 {
		t.Fatalf("segunda vez criou %d convites", n)
	}
}

// Defeito de 07/12/2026: sem APP_BASE_URL e sem Origin, adicionar aluno
// respondia 422 depois de gravar o aluno, a conta e o convite; cada nova
// tentativa matriculava o aluno de novo. Agora a falha vem antes de gravar.
func TestAddStudentWithoutInviteBaseDoesNotEnroll(t *testing.T) {
	f := newAccountsFlowWithBase(t, "")
	prof, _ := f.login("ana@escola.didax")
	class := f.call(prof, http.MethodPost, "/v1/classes", map[string]any{"name": "7º B"})["id"].(string)
	for i := 0; i < 2; i++ {
		rec := doJSON(f.handler, http.MethodPost, "/v1/classes/"+class+"/students", map[string]any{"name": "Lia Rocha"}, nil, prof)
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("sem base do convite: %d %s", rec.Code, rec.Body)
		}
	}
	if got := f.call(prof, http.MethodGet, "/v1/classes/"+class, nil)["students"].([]any); len(got) != 0 {
		t.Fatalf("o 422 não pode deixar aluno matriculado: %v", got)
	}
	req := httptest.NewRequest(http.MethodPost, "/v1/classes/"+class+"/students", strings.NewReader(`{"name":"Lia Rocha"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", prof)
	req.Header.Set("Origin", "https://escola.example")
	rec := httptest.NewRecorder()
	f.handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("com Origin: %d %s", rec.Code, rec.Body)
	}
	body := decodeMap(t, rec)
	if len(body["students"].([]any)) != 1 || !strings.HasPrefix(body["invite"].(map[string]any)["link"].(string), "https://escola.example/convite#token=") {
		t.Fatalf("matrícula com convite: %v", body)
	}
	// Sem a base, liberar o acesso também falha antes de criar convite.
	student := body["students"].([]any)[0].(map[string]any)["id"].(string)
	if rec := doJSON(f.handler, http.MethodPost, "/v1/classes/"+class+"/students/"+student+"/access", nil, nil, prof); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("acesso sem base: %d", rec.Code)
	}
}
