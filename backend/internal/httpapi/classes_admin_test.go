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
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/edjwt"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// SPEC-017 TU-01: professor não cria, edita, exclui nem matricula.
func TestProfessorCannotMutateClassesHTTP(t *testing.T) {
	a := newAPI(t)
	created := a.classDo(http.MethodPost, "/v1/classes", map[string]any{"name": "9º A"})
	if created.Code != http.StatusCreated || decode(t, created)["owner_id"] != "usr_ana" {
		t.Fatalf("coordenação cria = %d %s", created.Code, created.Body)
	}
	id := decode(t, created)["id"].(string)
	cases := []struct{ method, path string }{
		{http.MethodPost, "/v1/classes"},
		{http.MethodPatch, "/v1/classes/" + id},
		{http.MethodDelete, "/v1/classes/" + id},
		{http.MethodPost, "/v1/classes/" + id + "/students"},
		{http.MethodDelete, "/v1/classes/" + id + "/students/stu_x"},
		{http.MethodGet, "/v1/school/people?role=aluno"},
	}
	for _, c := range cases {
		rec := a.do(c.method, c.path, map[string]any{"name": "X"})
		if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "coordenação") {
			t.Errorf("professor %s %s = %d %s", c.method, c.path, rec.Code, rec.Body)
		}
	}
	// A professora responsável continua vendo a turma.
	if rec := a.do(http.MethodGet, "/v1/classes/"+id, nil); rec.Code != http.StatusOK {
		t.Fatalf("professora responsável lê = %d", rec.Code)
	}
}

// TU-07: lista de pessoas para os seletores da coordenação.
func TestSchoolPeopleHTTP(t *testing.T) {
	a := newAPI(t)
	_ = a.repo.InsertUser(context.Background(), &domainid.User{ID: "stu_1", Username: "maria.9a", Name: "Maria", Role: lessonplan.RoleStudent, TenantID: "sch_a"})
	rec := a.doAs(http.MethodGet, "/v1/school/people?role=professor", nil, classCoordHeaders)
	items := decode(t, rec)["items"].([]any)
	if rec.Code != http.StatusOK || len(items) != 1 || items[0].(map[string]any)["id"] != "usr_ana" {
		t.Fatalf("professores = %d %s", rec.Code, rec.Body)
	}
	rec = a.doAs(http.MethodGet, "/v1/school/people?role=aluno", nil, classCoordHeaders)
	if items := decode(t, rec)["items"].([]any); len(items) != 1 || items[0].(map[string]any)["login"] != "maria.9a" {
		t.Fatalf("alunos = %s", rec.Body)
	}
	if rec := a.doAs(http.MethodGet, "/v1/school/people?role=coordenador", nil, classCoordHeaders); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("papel inválido = %d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "password") {
		t.Fatal("lista expõe senha")
	}
}

// TU-04: excluir turma com aluno é conflito.
func TestDeleteClassWithStudentsHTTP(t *testing.T) {
	a := newAPI(t)
	id := decode(t, a.classDo(http.MethodPost, "/v1/classes", map[string]any{"name": "9º A"}))["id"].(string)
	a.classDo(http.MethodPost, "/v1/classes/"+id+"/students", map[string]any{"name": "Maria"})
	if rec := a.classDo(http.MethodDelete, "/v1/classes/"+id, nil); rec.Code != http.StatusConflict {
		t.Fatalf("excluir com aluno = %d", rec.Code)
	}
}

// TU-05 ponta a ponta: coordenadora matricula aluno novo, que recebe login e
// convite; o convite funciona e o aluno entra vendo a turma.
func TestCoordinatorEnrollsNewStudentWithInvite(t *testing.T) {
	priv, pub, _ := edjwt.GenerateKey()
	clock := &sys.FixedClock{T: time.Now().UTC().Truncate(time.Second)}
	repo := memrepo.New()
	ids := &sys.SeqIDGen{}
	signer := appidentity.NewSigner(priv, "didax", "didax-api", 15*time.Minute, clock, ids)
	idsvc := appidentity.New(appidentity.Deps{
		Users: repo, Sessions: repo, Invites: repo, Schools: repo, Signer: signer,
		Hasher: appidentity.NewHasher(appidentity.MinCost), Clock: clock, IDs: ids,
	})
	bo := backoffice.New(backoffice.Deps{Users: repo, Schools: repo, Classes: repo, Invites: repo, Identity: idsvc, Clock: clock, IDs: ids, Audit: repo})
	_, _ = bo.CreateSchool(context.Background(), "sch_a", backofficeTestProfile())
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	cls := classes.New(repo, clock, ids, log).SetSchoolAdmin(repo, bo)
	ctx := context.Background()
	_ = repo.InsertUser(ctx, &domainid.User{ID: "usr_prof", Email: "prof@x.com", Name: "Prof", Role: lessonplan.RoleProfessor, TenantID: "sch_a", Status: domainid.StatusActive})
	srv := httpapi.NewServer(httpapi.Deps{Identity: idsvc, Classes: cls}, httpapi.NewJWTAuth(pub, "didax", "didax-api", clock, idsvc), log, nil)
	srv.SetAppBaseURL("https://app.didax.com.br")
	h := srv.Handler()
	coordTok, _, _, _ := signer.Issue("usr_coord", "Célia", "coordenador", "sch_a", nil)
	auth := "Bearer " + coordTok

	rec := doJSON(h, http.MethodPost, "/v1/classes", map[string]any{"name": "6º B", "owner_id": "usr_prof"}, nil, auth)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar = %d %s", rec.Code, rec.Body)
	}
	classID := decode(t, rec)["id"].(string)
	rec = doJSON(h, http.MethodPost, "/v1/classes/"+classID+"/students", map[string]any{"name": "João Pedro"}, nil, auth)
	if rec.Code != http.StatusCreated || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("matricular novo = %d %s", rec.Code, rec.Body)
	}
	body := decode(t, rec)
	invite := body["invite"].(map[string]any)
	link := invite["link"].(string)
	if invite["login"] != "joao.pedro.6b" || !strings.HasPrefix(link, "https://app.didax.com.br/convite#token=") {
		t.Fatalf("convite = %v", invite)
	}
	if len(body["students"].([]any)) != 1 {
		t.Fatalf("turma sem o aluno: %v", body["students"])
	}
	// Auditoria registra quem da escola matriculou.
	entries, _ := repo.ListAudit(ctx, portsAuditAll())
	if len(entries) == 0 || entries[0].OperatorEmail != "escola: Célia" || entries[0].Action != "usuario.adicionar" {
		t.Fatalf("auditoria = %+v", entries)
	}
	// O convite funciona e o aluno entra vendo a turma.
	token := strings.TrimPrefix(link, "https://app.didax.com.br/convite#token=")
	if err := idsvc.AcceptInvite(ctx, token, "senha-do-joao"); err != nil {
		t.Fatal(err)
	}
	sess, err := idsvc.Login(ctx, appidentity.Credentials{Login: "joao.pedro.6b", Password: "senha-do-joao"})
	if err != nil {
		t.Fatal(err)
	}
	rec = doJSON(h, http.MethodGet, "/v1/classes", nil, nil, "Bearer "+sess.AccessToken)
	if items := decode(t, rec)["items"].([]any); len(items) != 1 || items[0].(map[string]any)["id"] != classID {
		t.Fatalf("aluno vê = %s", rec.Body)
	}
}

func portsAuditAll() ports.AuditFilter { return ports.AuditFilter{} }

func backofficeTestProfile() school.Profile {
	return school.Profile{
		Name: "Escola A", LegalName: "Escola A Ltda", CNPJ: "11222333000181",
		Address: school.Address{CEP: "01310100", Street: "Av", Number: "1", District: "B", City: "SP", UF: "SP"},
		Contact: school.Contact{Name: "D", Email: "d@x.com", Phone: "11988887777"},
	}
}
