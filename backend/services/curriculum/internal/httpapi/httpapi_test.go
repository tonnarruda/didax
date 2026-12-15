package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/gateway"
	"github.com/tonnarruda/didax/backend/services/curriculum/internal/domain"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/httpx"
)

// fakeService grava o que recebeu e devolve o que o teste mandar.
type fakeService struct {
	gotGrade, gotSubject, gotCode string
	gotGradeIn                    domain.GradeLevelInput
	gotSubjectIn                  domain.SubjectInput
	gotMatrix                     domain.MatrixInput
	created                       bool
	err                           error
}

func (f *fakeService) ListGradeLevels(context.Context) ([]domain.GradeLevel, error) {
	return []domain.GradeLevel{
		{ID: "g1", Code: "EI_INF5", Name: "Infantil 5", EducationStage: domain.StageEI, AgeGroup: "03", SortOrder: 5, IsActive: true},
		{ID: "g2", Code: "EF2_06", Name: "6º ano", EducationStage: domain.StageEF2, SortOrder: 11, IsActive: true},
	}, f.err
}
func (f *fakeService) SubjectsForGrade(_ context.Context, id string) ([]domain.SubjectInGrade, error) {
	f.gotGrade = id
	return []domain.SubjectInGrade{{Subject: domain.Subject{ID: "s1", Code: "ER", Name: "Ensino Religioso", IsActive: true}, IsMandatory: false, WeeklyLessonsDefault: 1}}, f.err
}
func (f *fakeService) BnccSkills(_ context.Context, g, s string) ([]domain.BnccSkill, error) {
	f.gotGrade, f.gotSubject = g, s
	return []domain.BnccSkill{
		{ID: "k1", Code: "EF07ER01", Stage: "EF", BnccComponent: "ER", Description: "d", Targets: []domain.Target{{GradeLevelID: "g", SubjectID: "s"}}},
	}, f.err
}
func (f *fakeService) UpsertGradeLevel(_ context.Context, code string, in domain.GradeLevelInput) (domain.GradeLevel, bool, error) {
	f.gotCode, f.gotGradeIn = code, in
	return domain.GradeLevel{ID: "g9", Code: code, Name: in.Name, EducationStage: in.EducationStage, SortOrder: in.SortOrder, IsActive: in.IsActive}, f.created, f.err
}
func (f *fakeService) UpsertSubject(_ context.Context, code string, in domain.SubjectInput) (domain.Subject, bool, error) {
	f.gotCode, f.gotSubjectIn = code, in
	return domain.Subject{ID: "s9", Code: code, Name: in.Name, IsActive: in.IsActive}, f.created, f.err
}
func (f *fakeService) UpsertMatrix(_ context.Context, in domain.MatrixInput) (domain.GradeSubject, bool, error) {
	f.gotMatrix = in
	return domain.GradeSubject{ID: "m1", GradeLevelID: "g1", SubjectID: "s1", IsMandatory: in.IsMandatory, WeeklyLessonsDefault: in.WeeklyLessonsDefault, IsActive: in.IsActive}, f.created, f.err
}

type mountFunc func(*gateway.Router)

func (m mountFunc) Mount(r *gateway.Router) { m(r) }

func newGateway(t *testing.T, svc Service) *gateway.Gateway {
	t.Helper()
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(io.Discard, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })
	auth, err := gateway.NewDevHeaderAuthenticator("test")
	if err != nil {
		t.Fatal(err)
	}
	return gateway.New(gateway.Config{Auth: auth}, mountFunc(New(svc).Mount))
}

var (
	teacher = map[string]string{gateway.DevUserHeader: "u1"}
	admin   = map[string]string{gateway.DevUserHeader: "ops", gateway.DevPlatformAdminHeader: "true"}
)

func call(g http.Handler, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	var r io.Reader
	if body != "" {
		r = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, r)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	g.ServeHTTP(rec, req)
	return rec
}

func details(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var b httpx.ErrorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &b); err != nil {
		t.Fatalf("corpo não é envelope de erro: %s", rec.Body.String())
	}
	var out []string
	for _, d := range b.Error.Details {
		out = append(out, d.Field+":"+d.Reason)
	}
	return b.Error.Code + " " + strings.Join(out, ",")
}

// --- consultas ------------------------------------------------------------------------

func TestListGradeLevelsJSON(t *testing.T) {
	g := newGateway(t, &fakeService{})
	rec := call(g, "GET", "/api/v1/curriculum/grade-levels", "", teacher)
	want := `{"items":[{"id":"g1","code":"EI_INF5","name":"Infantil 5","educationStage":"EI","ageGroup":"03","sortOrder":5,"isActive":true},` +
		`{"id":"g2","code":"EF2_06","name":"6º ano","educationStage":"EF2","sortOrder":11,"isActive":true}]}`
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != want {
		t.Fatalf("%d %s\nquero %s", rec.Code, rec.Body.String(), want)
	}
}

func TestListGradeSubjectsPassesPathID(t *testing.T) {
	f := &fakeService{}
	g := newGateway(t, f)
	rec := call(g, "GET", "/api/v1/curriculum/grade-levels/abc123/subjects", "", teacher)
	want := `{"items":[{"id":"s1","code":"ER","name":"Ensino Religioso","isMandatory":false,"weeklyLessonsDefault":1}]}`
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != want || f.gotGrade != "abc123" {
		t.Fatalf("%d %s (id recebido %q)", rec.Code, rec.Body.String(), f.gotGrade)
	}
}

func TestListBnccSkillsQueryAndJSON(t *testing.T) {
	f := &fakeService{}
	g := newGateway(t, f)
	rec := call(g, "GET", "/api/v1/curriculum/bncc-skills?gradeLevelId=G&subjectId=S&extra=1", "", teacher)
	want := `{"items":[{"id":"k1","code":"EF07ER01","stage":"EF","bnccComponent":"ER","description":"d"}]}`
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != want {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	if f.gotGrade != "G" || f.gotSubject != "S" {
		t.Fatalf("parâmetros = %q %q", f.gotGrade, f.gotSubject)
	}
	if strings.Contains(rec.Body.String(), "targets") {
		t.Fatal("alvos internos vazaram na resposta")
	}
}

func TestEmptyListIsArrayNotNull(t *testing.T) {
	g := newGateway(t, &emptyService{})
	rec := call(g, "GET", "/api/v1/curriculum/bncc-skills?gradeLevelId=G", "", teacher)
	if strings.TrimSpace(rec.Body.String()) != `{"items":[]}` {
		t.Fatalf("lista vazia = %s", rec.Body.String())
	}
}

type emptyService struct{ fakeService }

func (*emptyService) BnccSkills(context.Context, string, string) ([]domain.BnccSkill, error) {
	return nil, nil
}

func TestServiceErrorsUseEnvelope(t *testing.T) {
	cases := []struct {
		err    error
		status int
	}{
		{errs.NewNotFound("série não encontrada"), 404},
		{errs.NewInvalid("gradeLevelId", errs.ReasonRequired), 422},
		{errors.New("mongo fora"), 500},
	}
	for _, c := range cases {
		g := newGateway(t, &fakeService{err: c.err})
		for _, p := range []string{"/api/v1/curriculum/grade-levels", "/api/v1/curriculum/grade-levels/x/subjects", "/api/v1/curriculum/bncc-skills"} {
			rec := call(g, "GET", p, "", teacher)
			if rec.Code != c.status || strings.Contains(rec.Body.String(), "mongo fora") {
				t.Errorf("%s com %v: %d %s", p, c.err, rec.Code, rec.Body.String())
			}
		}
	}
}

// --- backoffice -------------------------------------------------------------------------

func TestUpsertGradeLevel(t *testing.T) {
	f := &fakeService{created: true}
	g := newGateway(t, f)
	body := `{"name":"Infantil 5","educationStage":"EI","sortOrder":5,"isActive":false}`
	rec := call(g, "PUT", "/api/v1/backoffice/curriculum/grade-levels/EI_INF5", body, admin)
	if rec.Code != 201 {
		t.Fatalf("criação: %d %s", rec.Code, rec.Body.String())
	}
	if f.gotCode != "EI_INF5" || f.gotGradeIn != (domain.GradeLevelInput{Name: "Infantil 5", EducationStage: domain.StageEI, SortOrder: 5, IsActive: false}) {
		t.Fatalf("serviço recebeu %q %+v", f.gotCode, f.gotGradeIn)
	}
	f.created = false
	if rec := call(g, "PUT", "/api/v1/backoffice/curriculum/grade-levels/EI_INF5", body, admin); rec.Code != 200 {
		t.Fatalf("atualização: %d", rec.Code)
	}
}

// Campo ausente é 422 required: um PUT sem isActive não desativa nada em silêncio.
func TestUpsertRequiresAllFields(t *testing.T) {
	g := newGateway(t, &fakeService{})
	cases := []struct {
		path, body, want string
	}{
		{"/api/v1/backoffice/curriculum/grade-levels/EF2_06", `{"name":"6º ano"}`,
			"UNPROCESSABLE educationStage:required,sortOrder:required,isActive:required"},
		{"/api/v1/backoffice/curriculum/subjects/MAT", `{"name":"Matemática"}`, "UNPROCESSABLE isActive:required"},
		{"/api/v1/backoffice/curriculum/matrix", `{"gradeLevelCode":"EF1_01","subjectCode":"MAT"}`,
			"UNPROCESSABLE isMandatory:required,weeklyLessonsDefault:required,isActive:required"},
		{"/api/v1/backoffice/curriculum/subjects/MAT", `{"name":"x","isActive":true,"code":"POR"}`, "UNPROCESSABLE code:unknown_field"},
		{"/api/v1/backoffice/curriculum/subjects/MAT", `{"name":"x","isActive":"sim"}`, "UNPROCESSABLE isActive:invalid_type"},
		{"/api/v1/backoffice/curriculum/subjects/MAT", `{"name":`, "BAD_REQUEST "},
		{"/api/v1/backoffice/curriculum/matrix", ``, "BAD_REQUEST "},
	}
	for _, c := range cases {
		rec := call(g, "PUT", c.path, c.body, admin)
		if got := details(t, rec); got != c.want {
			t.Errorf("%s %s:\n  obtido %q\n  quero  %q", c.path, c.body, got, c.want)
		}
	}
}

func TestUpsertSubjectAndMatrix(t *testing.T) {
	f := &fakeService{created: true}
	g := newGateway(t, f)
	rec := call(g, "PUT", "/api/v1/backoffice/curriculum/subjects/ER", `{"name":"Ensino Religioso","isActive":true}`, admin)
	if rec.Code != 201 || strings.TrimSpace(rec.Body.String()) != `{"id":"s9","code":"ER","name":"Ensino Religioso","isActive":true}` {
		t.Fatalf("disciplina: %d %s", rec.Code, rec.Body.String())
	}
	rec = call(g, "PUT", "/api/v1/backoffice/curriculum/matrix",
		`{"gradeLevelCode":"EF1_03","subjectCode":"ER","isMandatory":false,"weeklyLessonsDefault":1,"isActive":true}`, admin)
	want := `{"id":"m1","gradeLevelId":"g1","subjectId":"s1","gradeLevelCode":"EF1_03","subjectCode":"ER","isMandatory":false,"weeklyLessonsDefault":1,"isActive":true}`
	if rec.Code != 201 || strings.TrimSpace(rec.Body.String()) != want {
		t.Fatalf("matriz: %d %s", rec.Code, rec.Body.String())
	}
	if f.gotMatrix != (domain.MatrixInput{GradeLevelCode: "EF1_03", SubjectCode: "ER", IsMandatory: false, WeeklyLessonsDefault: 1, IsActive: true}) {
		t.Fatalf("serviço recebeu %+v", f.gotMatrix)
	}
}

func TestUpsertServiceErrors(t *testing.T) {
	g := newGateway(t, &fakeService{err: errs.NewInvalid("code", errs.ReasonNotAllowed)})
	for _, c := range []struct{ path, body string }{
		{"/api/v1/backoffice/curriculum/grade-levels/X", `{"name":"x","educationStage":"EF1","sortOrder":1,"isActive":true}`},
		{"/api/v1/backoffice/curriculum/subjects/X", `{"name":"x","isActive":true}`},
		{"/api/v1/backoffice/curriculum/matrix", `{"gradeLevelCode":"X","subjectCode":"Y","isMandatory":true,"weeklyLessonsDefault":1,"isActive":true}`},
	} {
		if got := details(t, call(g, "PUT", c.path, c.body, admin)); got != "UNPROCESSABLE code:not_allowed" {
			t.Errorf("%s: %q", c.path, got)
		}
	}
}

// AC-07: backoffice sem platform admin → 403, sem chegar ao serviço.
func TestAC07BackofficeRequiresAdmin(t *testing.T) {
	f := &fakeService{}
	g := newGateway(t, f)
	rec := call(g, "PUT", "/api/v1/backoffice/curriculum/subjects/MAT", `{"name":"x","isActive":true}`, teacher)
	if got := details(t, rec); rec.Code != 403 || got != "FORBIDDEN " {
		t.Fatalf("%d %q", rec.Code, got)
	}
	if f.gotCode != "" {
		t.Fatal("o serviço foi chamado apesar do 403")
	}
}

// AC-15: nenhum DELETE no catálogo nem no backoffice do catálogo.
func TestAC15NoDeleteRoutes(t *testing.T) {
	g := newGateway(t, &fakeService{})
	routes := g.Routes()
	var catalog int
	for _, r := range routes {
		if strings.Contains(r, "/api/v1/curriculum") || strings.Contains(r, "/api/v1/backoffice/curriculum") {
			catalog++
			if strings.HasPrefix(r, "DELETE ") {
				t.Errorf("rota de remoção: %s", r)
			}
		}
	}
	if catalog != 6 {
		t.Fatalf("%d rotas do catálogo, quero 6: %v", catalog, routes)
	}
	// E um DELETE numa rota existente é 405, não 404 nem 200.
	rec := call(g, "DELETE", "/api/v1/backoffice/curriculum/subjects/MAT", "", admin)
	if rec.Code != 405 {
		t.Fatalf("DELETE: %d", rec.Code)
	}
	if allow := rec.Header().Get("Allow"); allow != "PUT" {
		t.Fatalf("Allow = %q", allow)
	}
}
