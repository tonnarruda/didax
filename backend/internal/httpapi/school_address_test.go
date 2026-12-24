package httpapi_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

const testSchoolURL = "https://{slug}.didaxedu.app"

func createSchoolFor(t *testing.T, h *boHarness, auth string, id, name string, seed int) *httptest.ResponseRecorder {
	t.Helper()
	return doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", schoolPayload(id, name, seed), nil, auth)
}

func TestSchoolBySlugIsPublicAndReturnsOnlyTheName(t *testing.T) {
	h := newBOHarnessGated(t)
	auth := h.login(t)
	if rec := createSchoolFor(t, h, auth, "sch_colegio_azul", "Colégio Azul", 1); rec.Code != http.StatusCreated {
		t.Fatalf("criar = %d %s", rec.Code, rec.Body)
	}
	rec := doJSON(h.handler, http.MethodGet, "/v1/schools/by-slug/colegio-azul", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("by-slug = %d %s", rec.Code, rec.Body)
	}
	if got := decodeMap(t, rec); len(got) != 1 || got["name"] != "Colégio Azul" {
		t.Errorf("corpo = %v, quero só o nome", got)
	}
	for _, slug := range []string{"nao-existe", "x"} {
		if rec := doJSON(h.handler, http.MethodGet, "/v1/schools/by-slug/"+slug, nil, nil); rec.Code != http.StatusNotFound {
			t.Errorf("%s = %d, quero 404", slug, rec.Code)
		}
	}
	// sch_colegio-azul daria o mesmo endereço.
	if rec := createSchoolFor(t, h, auth, "sch_colegio-azul", "Outro Azul", 2); rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "endereço") {
		t.Errorf("duas escolas com o mesmo endereço: %d %s", rec.Code, rec.Body)
	}
	// Endereços do próprio Didax não podem ser de escola.
	for i, slug := range []string{"backoffice", "admin", "www", "app", "api"} {
		if rec := createSchoolFor(t, h, auth, "sch_"+slug, "Reservada "+slug, 3+i); rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "endereço") {
			t.Errorf("escola no endereço reservado %s: %d %s", slug, rec.Code, rec.Body)
		}
	}
}

func TestInviteLinkUsesTheSchoolAddress(t *testing.T) {
	h := newBOHarnessGated(t)
	auth := h.login(t)
	if rec := createSchoolFor(t, h, auth, "sch_colegio-azul", "Colégio Azul", 1); rec.Code != http.StatusCreated {
		t.Fatalf("criar = %d %s", rec.Code, rec.Body)
	}
	invite := func(email string) string {
		rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools/sch_colegio-azul/users",
			map[string]string{"role": "coordenador", "name": "Rita Lima", "email": email}, nil, auth)
		if rec.Code != http.StatusCreated {
			t.Fatalf("convite = %d %s", rec.Code, rec.Body)
		}
		link, _ := decodeMap(t, rec)["link"].(string)
		return link
	}
	if link := invite("rita@azul.com"); !strings.HasPrefix(link, "https://app.didax.com.br/convite#") {
		t.Errorf("sem modelo, link = %s", link)
	}
	h.server.SetSchoolURLTemplate(testSchoolURL + "/")
	if link := invite("rita2@azul.com"); !strings.HasPrefix(link, "https://colegio-azul.didaxedu.app/convite#") {
		t.Errorf("com modelo, link = %s", link)
	}
	rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/schools/sch_colegio-azul", nil, nil, auth)
	if !strings.Contains(rec.Body.String(), `"url":"https://colegio-azul.didaxedu.app"`) {
		t.Errorf("detalhe sem o endereço: %s", rec.Body)
	}
}

func TestSessionTellsTheSchoolAddress(t *testing.T) {
	h := newBOHarnessGated(t)
	sc, err := school.New("sch_a", "Escola A", h.clock.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := h.repo.InsertSchool(context.Background(), sc); err != nil {
		t.Fatal(err)
	}
	me := func() any {
		rec := doJSON(h.handler, http.MethodGet, "/v1/auth/me", nil, nil, "Bearer "+h.teacherToken)
		if rec.Code != http.StatusOK {
			t.Fatalf("me = %d %s", rec.Code, rec.Body)
		}
		return decodeMap(t, rec)["school_url"]
	}
	if got := me(); got != nil {
		t.Errorf("sem modelo, school_url = %v", got)
	}
	h.server.SetSchoolURLTemplate(testSchoolURL)
	if got := me(); got != "https://a.didaxedu.app" {
		t.Errorf("school_url = %v", got)
	}
}

func TestChosenSlugReplacesTheOneFromTheID(t *testing.T) {
	h := newBOHarnessGated(t)
	auth := h.login(t)
	h.server.SetSchoolURLTemplate("https://{slug}.didaxedu.app")
	sc, err := school.New("sch_didax_demo", "Escola Demo", h.clock.Now())
	if err != nil {
		t.Fatal(err)
	}
	sc.Slug = "escola-demo"
	if err := h.repo.InsertSchool(context.Background(), sc); err != nil {
		t.Fatal(err)
	}
	bySlug := func(slug string) int {
		return doJSON(h.handler, http.MethodGet, "/v1/schools/by-slug/"+slug, nil, nil).Code
	}
	if bySlug("escola-demo") != http.StatusOK || bySlug("didax-demo") != http.StatusNotFound {
		t.Errorf("novo = %d, antigo = %d", bySlug("escola-demo"), bySlug("didax-demo"))
	}
	rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools/sch_didax_demo/users",
		map[string]string{"role": "coordenador", "name": "Rita Lima", "email": "rita@demo.com"}, nil, auth)
	if link, _ := decodeMap(t, rec)["link"].(string); !strings.HasPrefix(link, "https://escola-demo.didaxedu.app/convite#") {
		t.Errorf("convite = %d %s", rec.Code, link)
	}
	if rec := createSchoolFor(t, h, auth, "sch_escola-demo", "Outra", 4); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("escola nova com endereço já escolhido: %d %s", rec.Code, rec.Body)
	}
}
