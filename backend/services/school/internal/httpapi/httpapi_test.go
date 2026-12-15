package httpapi

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/tonnarruda/didax/backend/gateway"
	billingapi "github.com/tonnarruda/didax/backend/services/billing/api"
	"github.com/tonnarruda/didax/backend/services/school/internal/app"
	"github.com/tonnarruda/didax/backend/services/school/internal/domain"
	"github.com/tonnarruda/didax/backend/services/school/internal/store"
	"github.com/tonnarruda/didax/backend/shared/errs"
)

// O fluxo completo é testado em cmd/api (TestIntegrationSchoolHTTP). Aqui ficam
// os mapeamentos que aquele teste não alcança sem o billing.

var t0 = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

// fakeService embute a interface: método não sobrescrito entra em pânico.
type fakeService struct {
	Service
	created app.CreateSchoolResult
	list    []app.SchoolSummary
	gotIn   app.CreateSchoolInput
}

func (f *fakeService) CreateSchool(_ context.Context, _ string, in app.CreateSchoolInput) (app.CreateSchoolResult, error) {
	f.gotIn = in
	return f.created, nil
}

func (f *fakeService) ListSchools(context.Context, store.SchoolFilter) ([]app.SchoolSummary, error) {
	return f.list, nil
}

type mountFunc func(*gateway.Router)

func (m mountFunc) Mount(r *gateway.Router) { m(r) }

func serve(t *testing.T, svc Service, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(io.Discard, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })
	auth, err := gateway.NewDevHeaderAuthenticator("test")
	if err != nil {
		t.Fatal(err)
	}
	g := gateway.New(gateway.Config{Auth: auth}, mountFunc(New(svc).Mount))
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set(gateway.DevUserHeader, bson.NewObjectID().Hex())
	req.Header.Set(gateway.DevPlatformAdminHeader, "true")
	rec := httptest.NewRecorder()
	g.ServeHTTP(rec, req)
	return rec
}

// FR-34: inviteErrors com o código do envelope; coordenador opcional repassado.
func TestCreateSchoolInviteErrors(t *testing.T) {
	f := &fakeService{created: app.CreateSchoolResult{
		School:       domain.School{ID: "s1", Name: "Escola", Status: domain.SchoolActive, CreatedAt: t0, UpdatedAt: t0},
		AcademicYear: domain.AcademicYear{ID: "y1", Year: 2026, Status: domain.YearActive, CreatedAt: t0, UpdatedAt: t0},
		InviteErrors: []app.InviteError{
			{Role: "COORDINATOR", Email: "c@x.test", Kind: errs.Conflict, Message: "conta desativada"},
			{Role: "SCHOOL_ADMIN", Email: "a@x.test", Kind: errs.Internal, Message: "Erro interno ao convidar."},
		},
	}}
	rec := serve(t, f, http.MethodPost, "/api/v1/backoffice/schools",
		`{"name":"Escola","teacherSeats":0,"aiMonthlyCredits":600,"admin":{"name":"A","email":"a@x.test"},"coordinator":{"name":"C","email":"c@x.test"}}`)
	if rec.Code != 201 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	body := rec.Body.String()
	for _, want := range []string{
		`"invites":[]`,
		`{"role":"COORDINATOR","email":"c@x.test","code":"CONFLICT","message":"conta desativada"}`,
		`{"role":"SCHOOL_ADMIN","email":"a@x.test","code":"INTERNAL","message":"Erro interno ao convidar."}`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("falta %s em %s", want, body)
		}
	}
	if f.gotIn.Coordinator == nil || f.gotIn.Coordinator.Email != "c@x.test" || f.gotIn.TeacherSeats != 0 {
		t.Fatalf("entrada = %+v", f.gotIn)
	}
	// Sem documento na escola, o campo some.
	if strings.Contains(body, `"document"`) {
		t.Fatalf("document vazio apareceu: %s", body)
	}
}

// FR-36: assinatura presente e ausente (null) na listagem.
func TestListSchoolsSubscription(t *testing.T) {
	f := &fakeService{list: []app.SchoolSummary{
		{School: domain.School{ID: "a", Name: "A", Document: "11222333000181", Status: domain.SchoolActive},
			Subscription: &billingapi.Subscription{PlanCode: "PADRAO", Status: "PAST_DUE", TeacherSeats: 10, AIMonthlyCredits: 720}, UsedSeats: 4},
		{School: domain.School{ID: "b", Name: "B", Status: domain.SchoolSuspended}},
	}}
	rec := serve(t, f, http.MethodGet, "/api/v1/backoffice/schools?status=ACTIVE&q=x", "")
	body := rec.Body.String()
	for _, want := range []string{
		`"document":"11222333000181"`,
		`"subscription":{"planCode":"PADRAO","status":"PAST_DUE","teacherSeats":10,"aiMonthlyCredits":720},"usedSeats":4`,
		`"subscription":null,"usedSeats":0`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("falta %s em %s", want, body)
		}
	}
}

// Corpo mal formado responde antes de chamar o caso de uso.
func TestBadBodies(t *testing.T) {
	f := &fakeService{}
	for _, c := range []struct{ method, path, body string }{
		{http.MethodPost, "/api/v1/backoffice/schools", `{`},
		{http.MethodPatch, "/api/v1/schools/current", `[]`},
	} {
		rec := serve(t, f, c.method, c.path, c.body)
		if rec.Code != 400 && rec.Code != 422 {
			t.Errorf("%s %s → %d", c.method, c.path, rec.Code)
		}
	}
}
