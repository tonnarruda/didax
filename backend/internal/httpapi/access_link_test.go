package httpapi_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	"github.com/tonnarruda/didax/backend/internal/app/classes"
	appidentity "github.com/tonnarruda/didax/backend/internal/app/identity"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/edjwt"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// BACKLOG P2-4: a coordenação gera um link de acesso novo para o aluno que
// esqueceu a senha, sem depender da Didax.
func TestCoordinatorReissuesStudentAccessLink(t *testing.T) {
	priv, pub, _ := edjwt.GenerateKey()
	clock := &sys.FixedClock{T: time.Now().UTC().Truncate(time.Second)}
	repo := memrepo.New()
	ids := &sys.SeqIDGen{}
	signer := appidentity.NewSigner(priv, "didax", "didax-api", 15*time.Minute, clock, ids)
	idsvc := appidentity.New(appidentity.Deps{
		Users: repo, Sessions: repo, Invites: repo, Schools: repo, Signer: signer,
		Hasher: appidentity.NewHasher(appidentity.MinCost), Clock: clock, IDs: ids, RefreshTTL: time.Hour,
	})
	bo := backoffice.New(backoffice.Deps{Users: repo, Schools: repo, Classes: repo, Invites: repo, Identity: idsvc, Clock: clock, IDs: ids, Audit: repo})
	_, _ = bo.CreateSchool(context.Background(), "sch_a", backofficeTestProfile())
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	cls := classes.New(repo, clock, ids, log).SetSchoolAdmin(repo, bo)
	ctx := context.Background()
	mk := func(id, username, name string, role lessonplan.Role, tenant string) {
		if err := idsvc.CreateUser(ctx, domainid.User{ID: id, Username: username, Name: name, Role: role, TenantID: tenant}, "senha-esquecida"); err != nil {
			t.Fatal(err)
		}
	}
	mk("stu_bia", "bia.9a", "Bia", lessonplan.RoleStudent, "sch_a")
	mk("usr_prof", "prof.a", "Prof", lessonplan.RoleProfessor, "sch_a")
	mk("stu_outra", "zeca.9b", "Zeca", lessonplan.RoleStudent, "sch_b")
	srv := httpapi.NewServer(httpapi.Deps{Identity: idsvc, Classes: cls}, httpapi.NewJWTAuth(pub, "didax", "didax-api", clock, idsvc), log, nil)
	srv.SetAppBaseURL("https://app.didax.com.br")
	h := srv.Handler()
	tok := func(id, name, role string) string {
		s, _, _, _ := signer.Issue(id, name, role, "sch_a", nil)
		return "Bearer " + s
	}
	coord := tok("usr_coord", "Célia", "coordenador")

	// A aluna tinha uma sessão aberta (ex.: celular perdido).
	old, err := idsvc.Login(ctx, appidentity.Credentials{Login: "bia.9a", Password: "senha-esquecida"})
	if err != nil {
		t.Fatal(err)
	}

	rec := doJSON(h, http.MethodPost, "/v1/school/people/stu_bia/access-link", nil, nil, coord)
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("gerar link = %d %s", rec.Code, rec.Body)
	}
	body := decode(t, rec)
	link, _ := body["link"].(string)
	if body["login"] != "bia.9a" || !strings.HasPrefix(link, "https://app.didax.com.br/convite#token=") {
		t.Fatalf("resposta = %v", body)
	}
	// Gerar o link não tranca a aluna: a senha antiga vale até ela usar o link.
	if _, err := idsvc.Login(ctx, appidentity.Credentials{Login: "bia.9a", Password: "senha-esquecida"}); err != nil {
		t.Fatalf("senha antiga deveria valer até o link ser usado: %v", err)
	}
	token := strings.TrimPrefix(link, "https://app.didax.com.br/convite#token=")
	if err := idsvc.AcceptInvite(ctx, token, "senha-nova-bia"); err != nil {
		t.Fatal(err)
	}
	if _, err := idsvc.Login(ctx, appidentity.Credentials{Login: "bia.9a", Password: "senha-nova-bia"}); err != nil {
		t.Fatalf("login com a senha nova: %v", err)
	}
	if _, err := idsvc.Refresh(ctx, old.RefreshToken); !appidentity.IsUnauthorized(err) {
		t.Fatalf("sessão antiga deveria cair após a redefinição, err = %v", err)
	}
	// Auditoria registra quem da escola gerou.
	entries, _ := repo.ListAudit(ctx, portsAuditAll())
	if len(entries) == 0 || entries[0].OperatorEmail != "escola: Célia" || strings.Contains(entries[0].Detail, token) {
		t.Fatalf("auditoria = %+v", entries)
	}

	// Professor que ainda não criou senha: a escola reemite (não há conta para tomar).
	pending, err := idsvc.CreatePendingUser(ctx, domainid.User{ID: "usr_novo", Username: "prof.novo", Name: "Prof Novo", Role: lessonplan.RoleProfessor, TenantID: "sch_a"})
	if err != nil {
		t.Fatal(err)
	}
	if rec := doJSON(h, http.MethodPost, "/v1/school/people/"+pending.ID+"/access-link", nil, nil, coord); rec.Code != http.StatusOK {
		t.Fatalf("link p/ professor pendente = %d %s", rec.Code, rec.Body)
	}
	mk("usr_coord2", "coord.b", "Outra coord", lessonplan.RoleCoordinator, "sch_a")

	// Recusas.
	cases := []struct {
		name, path, auth string
		want             int
	}{
		{"professor ativo como alvo", "/v1/school/people/usr_prof/access-link", coord, http.StatusForbidden},
		{"coordenação como alvo", "/v1/school/people/usr_coord2/access-link", coord, http.StatusForbidden},
		{"aluno de outra escola", "/v1/school/people/stu_outra/access-link", coord, http.StatusNotFound},
		{"inexistente", "/v1/school/people/stu_nada/access-link", coord, http.StatusNotFound},
		{"professor pedindo", "/v1/school/people/stu_bia/access-link", tok("usr_prof", "Prof", "professor"), http.StatusForbidden},
		{"aluno pedindo", "/v1/school/people/stu_bia/access-link", tok("stu_bia", "Bia", "aluno"), http.StatusForbidden},
	}
	for _, c := range cases {
		if rec := doJSON(h, http.MethodPost, c.path, nil, nil, c.auth); rec.Code != c.want {
			t.Errorf("%s = %d %s, quer %d", c.name, rec.Code, rec.Body, c.want)
		}
	}
}

// BACKLOG P2-4: a escola convida professor novo; o convite funciona e o
// professor aparece para ser escolhido como responsável de turma.
func TestCoordinatorInvitesProfessor(t *testing.T) {
	priv, pub, _ := edjwt.GenerateKey()
	clock := &sys.FixedClock{T: time.Now().UTC().Truncate(time.Second)}
	repo := memrepo.New()
	ids := &sys.SeqIDGen{}
	signer := appidentity.NewSigner(priv, "didax", "didax-api", 15*time.Minute, clock, ids)
	idsvc := appidentity.New(appidentity.Deps{
		Users: repo, Sessions: repo, Invites: repo, Schools: repo, Signer: signer,
		Hasher: appidentity.NewHasher(appidentity.MinCost), Clock: clock, IDs: ids, RefreshTTL: time.Hour,
	})
	bo := backoffice.New(backoffice.Deps{Users: repo, Schools: repo, Classes: repo, Invites: repo, Identity: idsvc, Clock: clock, IDs: ids, Audit: repo})
	_, _ = bo.CreateSchool(context.Background(), "sch_a", backofficeTestProfile())
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	cls := classes.New(repo, clock, ids, log).SetSchoolAdmin(repo, bo)
	srv := httpapi.NewServer(httpapi.Deps{Identity: idsvc, Classes: cls}, httpapi.NewJWTAuth(pub, "didax", "didax-api", clock, idsvc), log, nil)
	srv.SetAppBaseURL("https://app.didax.com.br")
	h := srv.Handler()
	issue := func(id, name, role string) string { s, _, _, _ := signer.Issue(id, name, role, "sch_a", nil); return "Bearer " + s }
	coord := issue("usr_coord", "Célia", "coordenador")

	rec := doJSON(h, http.MethodPost, "/v1/school/people", map[string]any{"role": "professor", "name": "Márcia Souza", "email": "marcia@escola.com.br"}, nil, coord)
	if rec.Code != http.StatusCreated || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("convidar = %d %s", rec.Code, rec.Body)
	}
	body := decode(t, rec)
	link, _ := body["link"].(string)
	if body["login"] != "marcia@escola.com.br" || !strings.HasPrefix(link, "https://app.didax.com.br/convite#token=") {
		t.Fatalf("convite = %v", body)
	}
	// Aparece como professor pendente na lista da escola.
	rec = doJSON(h, http.MethodGet, "/v1/school/people?role=professor", nil, nil, coord)
	items := decode(t, rec)["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["status"] != "pending" {
		t.Fatalf("professores = %s", rec.Body)
	}
	// O convite funciona.
	if err := idsvc.AcceptInvite(context.Background(), strings.TrimPrefix(link, "https://app.didax.com.br/convite#token="), "senha-da-marcia"); err != nil {
		t.Fatal(err)
	}
	if _, err := idsvc.Login(context.Background(), appidentity.Credentials{Login: "marcia@escola.com.br", Password: "senha-da-marcia"}); err != nil {
		t.Fatal(err)
	}

	// Recusas: repetido, sem login, aluno por aqui, professor convidando.
	cases := []struct {
		name string
		body map[string]any
		auth string
		want int
	}{
		{"e-mail repetido", map[string]any{"role": "professor", "name": "Outra", "email": "marcia@escola.com.br"}, coord, http.StatusConflict},
		{"sem e-mail nem usuário", map[string]any{"role": "professor", "name": "Sem Login"}, coord, http.StatusUnprocessableEntity},
		{"aluno por esta rota", map[string]any{"role": "aluno", "name": "Bia", "username": "bia.x"}, coord, http.StatusUnprocessableEntity},
		{"professor convidando", map[string]any{"role": "professor", "name": "X", "email": "x@escola.com.br"}, issue("usr_p", "P", "professor"), http.StatusForbidden},
	}
	for _, c := range cases {
		if rec := doJSON(h, http.MethodPost, "/v1/school/people", c.body, nil, c.auth); rec.Code != c.want {
			t.Errorf("%s = %d %s, quer %d", c.name, rec.Code, rec.Body, c.want)
		}
	}
}
