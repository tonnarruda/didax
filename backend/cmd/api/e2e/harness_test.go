// Package e2e são os testes de ponta a ponta da API (SPEC-003 T-13): HTTP real
// contra a montagem real (cmd/api/compose), com Mongo descartável por teste. Não
// é teste de navegador: o frontend entra na SPEC-005. Rodar só estes:
// make test-e2e.
package e2e

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/tonnarruda/didax/backend/cmd/api/compose"
	"github.com/tonnarruda/didax/backend/config"
	"github.com/tonnarruda/didax/backend/gateway"
	"github.com/tonnarruda/didax/backend/services/identity"
	"github.com/tonnarruda/didax/backend/shared/mongox/mongotest"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

// Este arquivo é o harness: sobe a API e oferece os passos comuns (login,
// convite aceito, escola pronta). Os roteiros ficam nos outros arquivos.

const e2ePw = "Senha-forte-1"

type e2e struct {
	t      *testing.T
	app    *compose.Services
	db     *mongo.Database
	srv    *httptest.Server
	ops    string // token do platform admin
	grades map[string]string
	subs   map[string]string
}

type reply struct {
	status int
	body   map[string]any
	raw    string
}

func (r reply) str(path ...string) string {
	var cur any = r.body
	for _, p := range path {
		switch v := cur.(type) {
		case map[string]any:
			cur = v[p]
		case []any:
			var i int
			_, _ = fmt.Sscanf(p, "%d", &i)
			if i < len(v) {
				cur = v[i]
			} else {
				cur = nil
			}
		}
	}
	if s, ok := cur.(string); ok {
		return s
	}
	if cur == nil {
		return ""
	}
	b, _ := json.Marshal(cur)
	return string(b)
}

func (r reply) items() []any {
	if v, ok := r.body["items"].([]any); ok {
		return v
	}
	return nil
}

func (e *e2e) do(method, path, token, school, body string) reply {
	e.t.Helper()
	var rd io.Reader
	if body != "" {
		rd = strings.NewReader(body)
	}
	req, _ := http.NewRequest(method, e.srv.URL+path, rd)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if school != "" {
		req.Header.Set(gateway.SchoolHeader, school)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	out := reply{status: res.StatusCode, raw: string(raw)}
	_ = json.Unmarshal(raw, &out.body)
	return out
}

func (e *e2e) want(r reply, status int) reply {
	e.t.Helper()
	if r.status != status {
		e.t.Fatalf("status %d, quero %d: %s", r.status, status, r.raw)
	}
	return r
}

// accept aceita o convite do link com senha e devolve o token de acesso.
func (e *e2e) accept(link string) string {
	e.t.Helper()
	token := link[strings.LastIndex(link, "/")+1:]
	r := e.want(e.do("POST", "/api/v1/auth/invites/"+token+"/accept", "", "", `{"password":"`+e2ePw+`"}`), 200)
	return r.str("token")
}

func newE2E(t *testing.T) *e2e {
	t.Helper()
	return newE2EWithAI(t, config.AI{})
}

// newE2EWithAI sobe a API com a configuração de IA dada (SPEC-004: o mock da
// Anthropic entra pela URL, como em make run-jwt-mock).
func newE2EWithAI(t *testing.T, ai config.AI) *e2e {
	t.Helper()
	ctx := context.Background()
	db := mongotest.Database(t)
	clock := sys.SystemClock{}
	// A mesma montagem do main: se faltar uma ligação lá, estes testes falham.
	// Intervalo do despachante de 1 h: só a publicação imediata e RunOnce contam.
	app := compose.New(db, clock, identity.Config{
		Issuer: "didax", Audience: "didax-api", AccessTTL: 15 * time.Minute, RefreshTTL: 168 * time.Hour,
		InviteTTL: 336 * time.Hour, BcryptCost: 4, AppBaseURL: "https://app.didax.test",
	}, ai, time.Hour)
	catalog, people := app.Catalog, app.People
	if err := app.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := catalog.Seed(ctx); err != nil {
		t.Fatal(err)
	}
	if _, _, err := people.EnsurePlatformAdmin(ctx, "ops@didax.test", "Ops Didax", e2ePw, false); err != nil {
		t.Fatal(err)
	}
	gw := gateway.New(gateway.Config{Auth: people.Authenticator(), Memberships: people.MembershipVerifier()}, app.Modules()...)
	srv := httptest.NewServer(gw)
	t.Cleanup(srv.Close)

	e := &e2e{t: t, app: app, db: db, srv: srv, grades: map[string]string{}, subs: map[string]string{}}
	e.ops = e.want(e.do("POST", "/api/v1/auth/login", "", "", `{"login":"ops.didax","password":"`+e2ePw+`"}`), 200).str("token")
	for _, g := range e.want(e.do("GET", "/api/v1/curriculum/grade-levels", e.ops, "", ""), 200).items() {
		m := g.(map[string]any)
		e.grades[m["code"].(string)] = m["id"].(string)
	}
	for _, code := range []string{"EF1_01", "EF2_06", "EM_01"} {
		for _, s := range e.want(e.do("GET", "/api/v1/curriculum/grade-levels/"+e.grades[code]+"/subjects", e.ops, "", ""), 200).items() {
			m := s.(map[string]any)
			e.subs[m["code"].(string)] = m["id"].(string)
		}
	}
	return e
}

type schoolE2E struct {
	id, year                      string
	admin, coord, teacher, t2     string // tokens
	teacherID, t2ID, coordID, adm string
}

// newSchool cadastra pelo backoffice com 10 vagas, aceita os convites e convida
// dois professores.
func (e *e2e) newSchool(name, emailDomain string) schoolE2E {
	e.t.Helper()
	r := e.want(e.do("POST", "/api/v1/backoffice/schools", e.ops, "", fmt.Sprintf(
		`{"name":%q,"teacherSeats":10,"aiMonthlyCredits":600,"admin":{"name":"Diretora Ana","email":"ana@%s"},"coordinator":{"name":"Coord Bia","email":"bia@%s"}}`,
		name, emailDomain, emailDomain)), 201)
	s := schoolE2E{id: r.str("school", "id"), year: r.str("academicYear", "id")}
	s.admin = e.accept(r.str("invites", "0", "link"))
	s.coord = e.accept(r.str("invites", "1", "link"))
	s.adm = e.want(e.do("GET", "/api/v1/auth/me", s.admin, "", ""), 200).str("user", "id")
	s.coordID = e.want(e.do("GET", "/api/v1/auth/me", s.coord, "", ""), 200).str("user", "id")
	for i, who := range []string{"caio", "duda"} {
		inv := e.want(e.do("POST", "/api/v1/schools/current/invites", s.coord, s.id,
			fmt.Sprintf(`{"email":"%s@%s","name":"Prof %s","role":"TEACHER"}`, who, emailDomain, who)), 201)
		tok := e.accept(inv.str("link"))
		id := e.want(e.do("GET", "/api/v1/auth/me", tok, "", ""), 200).str("user", "id")
		if i == 0 {
			s.teacher, s.teacherID = tok, id
		} else {
			s.t2, s.t2ID = tok, id
		}
	}
	return s
}

// userID devolve o ID do usuário do token.
func (e *e2e) userID(token string) string {
	e.t.Helper()
	return e.want(e.do("GET", "/api/v1/auth/me", token, "", ""), 200).str("user", "id")
}
