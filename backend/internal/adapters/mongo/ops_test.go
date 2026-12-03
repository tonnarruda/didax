package mongo_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/ops"
)

// F0-07: eventos de erro gravados e agrupados por causa.
func TestOpsErrorEvents(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	ev := func(at time.Time, route, school, id string) ops.ErrorEvent {
		return ops.ErrorEvent{At: at, RequestID: id, Method: "GET", Route: route, Status: 500, Code: "internal", Message: "falha", TenantID: school}
	}
	if err := repo.InsertErrorEvents(ctx, []ops.ErrorEvent{
		ev(t0, "GET /v1/a", "sch_a", "r1"),
		ev(t0.Add(time.Minute), "GET /v1/a", "sch_b", "r2"),
		ev(t0.Add(2*time.Minute), "GET /v1/a", "sch_b", "r3"),
		ev(t0.Add(3*time.Minute), "GET /v1/b", "", "r4"),
		ev(t0.Add(-48*time.Hour), "GET /v1/velho", "sch_a", "r0"),
	}); err != nil {
		t.Fatal(err)
	}
	groups, err := repo.ErrorGroups(ctx, t0.Add(-time.Hour), 10)
	if err != nil || len(groups) != 2 {
		t.Fatalf("grupos na janela: %+v, %v", groups, err)
	}
	b, a := groups[0], groups[1]
	if b.Route != "GET /v1/b" || b.Count != 1 || b.Schools != 0 {
		t.Fatalf("mais recente primeiro: %+v", b)
	}
	if a.Count != 3 || a.Schools != 2 || a.LastRequestID != "r3" || !a.FirstAt.Equal(t0) {
		t.Fatalf("grupo de /v1/a: %+v", a)
	}
	events, err := repo.ErrorEvents(ctx, a.Fingerprint, t0.Add(-time.Hour), 10)
	if err != nil || len(events) != 3 || events[0].RequestID != "r3" {
		t.Fatalf("ocorrências, mais recente primeiro: %+v, %v", events, err)
	}
	if err := repo.Ping(ctx); err != nil {
		t.Fatalf("ping: %v", err)
	}
}
