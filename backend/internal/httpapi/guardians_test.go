package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/corrections"
	appguardians "github.com/tonnarruda/didax/backend/internal/app/guardians"
	appidentity "github.com/tonnarruda/didax/backend/internal/app/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

type guardianAccounts struct{ repo *memrepo.Repo }

func (g guardianAccounts) CreatePendingUser(ctx context.Context, u domainid.User) (*domainid.User, error) {
	u.ID, u.Status = "usr_resp", domainid.StatusPending
	return &u, g.repo.InsertUser(ctx, &u)
}

func (g guardianAccounts) IssueInvite(ctx context.Context, id string, _ time.Duration) (*appidentity.IssuedInvite, error) {
	u, err := g.repo.FindUserByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &appidentity.IssuedInvite{Token: "tok", ExpiresAt: time.Now().Add(time.Hour), User: u.Public()}, nil
}

func guardianAPI(t *testing.T) *api {
	return newAPIWithDeps(t, nil, func(repo *memrepo.Repo, clock *sys.FixedClock, deps *httpapi.Deps) {
		c, _ := classroom.New("cls_7a", "sch_a", "usr_ana", "7º A", "7º ano", "Ciências", clock.T)
		c.Students = []classroom.Student{{ID: "s1", Name: "Bia"}, {ID: "s2", Name: "Caio"}}
		if err := repo.InsertClass(context.Background(), c); err != nil {
			t.Fatal(err)
		}
		deps.Guardians = appguardians.New(repo, repo, repo, guardianAccounts{repo}, clock, &sys.SeqIDGen{}).
			WithReaders(deps.Gradebook, assessments.New(repo, nil, clock, &sys.SeqIDGen{}, repo), corrections.New(repo, nil, clock, &sys.SeqIDGen{}, repo, repo, nil)).
			WithAudit(deps.History)
	})
}

var (
	adminH    = map[string]string{httpapi.HeaderUser: "usr_adm", httpapi.HeaderName: "Adm", httpapi.HeaderRole: "administrador", httpapi.HeaderTenant: "sch_a"}
	guardianH = map[string]string{httpapi.HeaderUser: "usr_resp", httpapi.HeaderName: "Resp", httpapi.HeaderRole: "responsavel", httpapi.HeaderTenant: "sch_a"}
)

// routes lê as rotas autenticadas do código (authed.HandleFunc), para o
// teste não depender de alguém lembrar de listar uma rota nova.
func routes(t *testing.T) [][2]string {
	t.Helper()
	files, _ := filepath.Glob("*.go")
	re := regexp.MustCompile(`authed\.HandleFunc\("([A-Z]+) (/[^"]+)"`)
	var out [][2]string
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range re.FindAllStringSubmatch(string(b), -1) {
			out = append(out, [2]string{m[1], m[2]})
		}
	}
	if len(out) < 150 {
		t.Fatalf("rotas lidas: %d", len(out))
	}
	return out
}

// R6 da revisão LGPD: o token de responsável só alcança o portal. Toda outra
// rota autenticada responde 403 antes do handler, inclusive as de leitura da
// escola (indicadores, turmas, observações) e as de escrita.
func TestGuardianReachesOnlyThePortal(t *testing.T) {
	a := guardianAPI(t)
	param := regexp.MustCompile(`\{[^}]+\}`)
	allowed := 0
	for _, r := range routes(t) {
		path := param.ReplaceAllString(r[1], "x")
		rec := a.doAs(r[0], path, map[string]any{}, guardianH)
		forbidden := rec.Code == http.StatusForbidden && strings.Contains(rec.Body.String(), "só ao portal")
		if httpapi.GuardianAllows(r[0], path) {
			allowed++
			if forbidden {
				t.Errorf("%s %s: liberada e recusada", r[0], r[1])
			}
			continue
		}
		if !forbidden {
			t.Errorf("%s %s: responsável recebeu %d", r[0], r[1], rec.Code)
		}
	}
	if allowed != 6 {
		t.Fatalf("rotas liberadas ao responsável: %d", allowed)
	}
}

func TestGuardianPortalEndpoints(t *testing.T) {
	a := guardianAPI(t)
	// Só a administração configura.
	if rec := a.do(http.MethodGet, "/v1/school/guardians", nil); rec.Code != http.StatusForbidden {
		t.Fatalf("professor = %d", rec.Code)
	}
	rec := a.doAs(http.MethodPost, "/v1/school/guardians/links", map[string]any{
		"guardian_name": "Mãe da Bia", "guardian_email": "mae@x.br", "class_id": "cls_7a", "student_id": "s1", "relationship": "mae"}, adminH)
	if rec.Code != http.StatusCreated || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("vincular = %d %s", rec.Code, rec.Body)
	}
	var created struct {
		Link   struct{ ID, Status string }
		Invite struct{ Token string }
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	if created.Invite.Token == "" || created.Link.Status != "active" {
		t.Fatalf("vínculo: %s", rec.Body)
	}
	// Sem chave de liga e desliga: com o vínculo, o portal já mostra o aluno
	// e as três seções.
	rec = a.doAs(http.MethodGet, "/v1/guardian/portal", nil, guardianH)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"sections":["report_card","activities","grades"]`) ||
		!strings.Contains(rec.Body.String(), `"student_id":"s1"`) || strings.Contains(rec.Body.String(), `"enabled"`) {
		t.Fatalf("portal com vínculo: %d %s", rec.Code, rec.Body)
	}
	// A rota de configuração não existe mais.
	if rec := a.doAs(http.MethodPut, "/v1/school/guardians/settings", map[string]any{"enabled": false}, adminH); rec.Code != http.StatusNotFound && rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("configuração do portal = %d", rec.Code)
	}
	for _, p := range []string{"/v1/guardian/students/s1/grades", "/v1/guardian/students/s1/activities", "/v1/guardian/students/s1/report-card?year=2026"} {
		if rec := a.doAs(http.MethodGet, p, nil, guardianH); rec.Code != http.StatusOK {
			t.Fatalf("%s = %d %s", p, rec.Code, rec.Body)
		}
	}
	// Aluno sem vínculo: 404.
	if rec := a.doAs(http.MethodGet, "/v1/guardian/students/s2/grades", nil, guardianH); rec.Code != http.StatusNotFound {
		t.Fatalf("sem vínculo = %d", rec.Code)
	}
	// Revogar vale na próxima requisição.
	if rec := a.doAs(http.MethodPost, "/v1/school/guardians/links/"+created.Link.ID+"/revoke", nil, adminH); rec.Code != http.StatusOK {
		t.Fatalf("revogar = %d %s", rec.Code, rec.Body)
	}
	if rec := a.doAs(http.MethodGet, "/v1/guardian/students/s1/grades", nil, guardianH); rec.Code != http.StatusNotFound {
		t.Fatalf("revogado = %d", rec.Code)
	}
	// O staff não entra no portal.
	if rec := a.doAs(http.MethodGet, "/v1/guardian/portal", nil, adminH); rec.Code != http.StatusForbidden {
		t.Fatalf("administração no portal = %d", rec.Code)
	}
	_ = lessonplan.RoleGuardian
}
