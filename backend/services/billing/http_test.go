package billing

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/tonnarruda/didax/backend/gateway"
	"github.com/tonnarruda/didax/backend/services/billing/api"
	schoolapi "github.com/tonnarruda/didax/backend/services/school/api"
	"github.com/tonnarruda/didax/backend/shared/events"
	"github.com/tonnarruda/didax/backend/shared/mongox/mongotest"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

var t0 = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

type harness struct {
	t      *testing.T
	gw     *gateway.Gateway
	bus    *events.MemoryBus
	clock  *sys.FixedClock
	mu     sync.Mutex
	events []api.SubscriptionUpdated
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(io.Discard, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })
	clock := sys.NewFixedClock(t0)
	h := &harness{t: t, bus: events.NewMemoryBus(clock), clock: clock}
	m := New(mongotest.Database(t), clock, h.bus)
	if err := m.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	events.Subscribe(h.bus, api.TopicSubscriptionUpdated, "school.test", func(_ context.Context, ev events.Envelope[api.SubscriptionUpdated]) error {
		h.mu.Lock()
		defer h.mu.Unlock()
		h.events = append(h.events, ev.Payload)
		return nil
	})
	auth, err := gateway.NewDevHeaderAuthenticator("test")
	if err != nil {
		t.Fatal(err)
	}
	h.gw = gateway.New(gateway.Config{Auth: auth}, m)
	return h
}

var opsID = bson.NewObjectID().Hex()

func (h *harness) call(method, path, body string, platformAdmin bool) (int, string) {
	h.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set(gateway.DevUserHeader, opsID)
	if platformAdmin {
		req.Header.Set(gateway.DevPlatformAdminHeader, "true")
	}
	rec := httptest.NewRecorder()
	h.gw.ServeHTTP(rec, req)
	return rec.Code, strings.TrimSpace(rec.Body.String())
}

func (h *harness) school(seats int) string {
	h.t.Helper()
	id := bson.NewObjectID().Hex()
	if err := events.Publish(context.Background(), h.bus, schoolapi.TopicSchoolCreated, bson.NewObjectID().Hex(),
		schoolapi.SchoolCreated{SchoolID: id, CreatedByUserID: opsID, TeacherSeats: seats}); err != nil {
		h.t.Fatal(err)
	}
	return id
}

// FR-49: GET e PATCH pelo backoffice; SubscriptionUpdated a cada mudança.
func TestIntegrationSubscriptionHTTP(t *testing.T) {
	h := newHarness(t)
	school := h.school(10)
	path := "/api/v1/backoffice/schools/" + school + "/subscription"

	code, body := h.call("GET", path, "", true)
	if code != 200 {
		t.Fatalf("GET: %d %s", code, body)
	}
	var got map[string]any
	_ = json.Unmarshal([]byte(body), &got)
	if got["status"] != "ACTIVE" || got["teacherSeats"] != float64(10) || got["planCode"] != "PADRAO" || got["currentPeriodEnd"] != nil ||
		got["currentPeriodStart"] != "2026-12-15T12:00:00Z" || got["updatedBy"] != opsID {
		t.Fatalf("GET = %s", body)
	}

	// Só platform admin (BR-12).
	if code, _ := h.call("GET", path, "", false); code != 403 {
		t.Fatalf("sem platform admin: %d", code)
	}
	if code, _ := h.call("PATCH", path, `{"status":"SUSPENDED"}`, false); code != 403 {
		t.Fatalf("PATCH sem platform admin: %d", code)
	}

	// AC-54 (lado do billing): SUSPENDED e depois ACTIVE, com fim do período e apagando o fim.
	h.clock.Advance(time.Hour)
	code, body = h.call("PATCH", path, `{"status":"SUSPENDED","teacherSeats":3,"currentPeriodEnd":"2027-12-31T03:00:00Z"}`, true)
	if code != 200 || !strings.Contains(body, `"status":"SUSPENDED"`) || !strings.Contains(body, `"teacherSeats":3`) ||
		!strings.Contains(body, `"currentPeriodEnd":"2027-12-31T03:00:00Z"`) || !strings.Contains(body, `"updatedAt":"2026-12-15T13:00:00Z"`) ||
		!strings.Contains(body, `"updatedBy":"`+opsID+`"`) {
		t.Fatalf("PATCH: %d %s", code, body)
	}
	code, body = h.call("PATCH", path, `{"status":"ACTIVE","currentPeriodEnd":null}`, true)
	if code != 200 || !strings.Contains(body, `"currentPeriodEnd":null`) {
		t.Fatalf("PATCH null: %d %s", code, body)
	}
	if code, body := h.call("GET", path, "", true); code != 200 || !strings.Contains(body, `"status":"ACTIVE"`) || !strings.Contains(body, `"currentPeriodEnd":null`) {
		t.Fatalf("depois: %d %s", code, body)
	}
	want := []api.SubscriptionUpdated{
		{SchoolID: school, PlanCode: "PADRAO", Status: "SUSPENDED", TeacherSeats: 3},
		{SchoolID: school, PlanCode: "PADRAO", Status: "ACTIVE", TeacherSeats: 3},
	}
	h.mu.Lock()
	if len(h.events) != 2 || h.events[0] != want[0] || h.events[1] != want[1] {
		t.Fatalf("eventos = %+v", h.events)
	}
	h.mu.Unlock()

	// Erros: 422 de validação, tipo e campo desconhecido; 400 sem corpo; 404 sem assinatura.
	cases := []struct {
		path, body string
		code       int
		contains   string
	}{
		{path, `{"status":"TRIALING"}`, 422, `"field":"status"`},
		{path, `{"teacherSeats":5001}`, 422, `"field":"teacherSeats"`},
		{path, `{"currentPeriodEnd":"amanhã"}`, 422, `"field":"currentPeriodEnd","reason":"invalid_type"`},
		{path, `{"currentPeriodEnd":"2020-01-01T00:00:00Z"}`, 422, `"reason":"out_of_range"`},
		{path, `{}`, 422, `"field":"body"`},
		{path, `{"limits":{}}`, 422, `"reason":"unknown_field"`},
		{path, ``, 400, `BAD_REQUEST`},
		{"/api/v1/backoffice/schools/" + bson.NewObjectID().Hex() + "/subscription", `{"status":"ACTIVE"}`, 404, `assinatura não encontrada`},
		{"/api/v1/backoffice/schools/x/subscription", `{"status":"ACTIVE"}`, 404, `NOT_FOUND`},
	}
	for _, c := range cases {
		code, body := h.call("PATCH", c.path, c.body, true)
		if code != c.code || !strings.Contains(body, c.contains) {
			t.Errorf("PATCH %s %s → %d %s", c.path, c.body, code, body)
		}
	}
	if code, _ := h.call("GET", "/api/v1/backoffice/schools/"+bson.NewObjectID().Hex()+"/subscription", "", true); code != 404 {
		t.Fatalf("GET sem assinatura: %d", code)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.events) != 2 {
		t.Fatalf("erro publicou evento: %+v", h.events)
	}
}

// FR-48 pelo módulo: o SchoolCreated cria a assinatura; o client lê.
func TestIntegrationModuleClient(t *testing.T) {
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(io.Discard, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })
	clock := sys.NewFixedClock(t0)
	bus := events.NewMemoryBus(clock)
	m := New(mongotest.Database(t), clock, bus)
	_ = m.EnsureIndexes(context.Background())
	school := bson.NewObjectID().Hex()
	_ = events.Publish(context.Background(), bus, schoolapi.TopicSchoolCreated, "ev1", schoolapi.SchoolCreated{SchoolID: school, TeacherSeats: 7})
	seats, err := m.Client().TeacherSeats(context.Background(), school)
	if err != nil || seats != (api.TeacherSeats{Total: 7, Status: api.StatusActive}) {
		t.Fatal(seats, err)
	}
	// Sem bus: monta sem assinar.
	if New(mongotest.Database(t), clock, nil) == nil {
		t.Fatal("módulo nil")
	}
}
