package mongo_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"github.com/tonnarruda/didax/backend/internal/domain/ops"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// F0-07: eventos de erro gravados e agrupados por causa.
func TestOpsErrorEvents(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	ev := func(at time.Time, route, school, id string) ops.ErrorEvent {
		return ops.ErrorEvent{At: at, RequestID: id, Method: "GET", Route: route, Status: 500, Code: "internal", Message: "falha", TenantID: school,
			CauseType: "*net.OpError", CauseDetail: "dial tcp 127.0.0.1:9: connect: connection refused"}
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
	if err != nil || len(events) != 3 || events[0].RequestID != "r3" || events[0].CauseDetail != "dial tcp 127.0.0.1:9: connect: connection refused" {
		t.Fatalf("ocorrências, mais recente primeiro: %+v, %v", events, err)
	}
	if err := repo.Ping(ctx); err != nil {
		t.Fatalf("ping: %v", err)
	}
}

// F0-07: contagem dos 4xx somada entre gravações e agrupada na janela.
func TestOpsClientErrors(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	minute := t0.Truncate(time.Minute)
	b := func(m time.Time, route string, status, n int, schools ...string) ops.ClientErrorBucket {
		return ops.ClientErrorBucket{Minute: m, Method: "GET", Route: route, Status: status, Code: "unauthenticated", Count: n, Schools: schools, LastAt: m.Add(30 * time.Second)}
	}
	// O mesmo minuto em duas gravações (duas instâncias ou dois ciclos) soma.
	if err := repo.AddClientErrors(ctx, []ops.ClientErrorBucket{b(minute, "GET /v1/home", 401, 5, "sch_a")}); err != nil {
		t.Fatal(err)
	}
	if err := repo.AddClientErrors(ctx, []ops.ClientErrorBucket{
		b(minute, "GET /v1/home", 401, 3, "sch_a", "sch_b"),
		b(minute.Add(time.Minute), "GET /v1/home", 401, 2),
		b(minute, "GET /v1/turmas", 403, 1, "sch_c"),
		b(minute.Add(-48*time.Hour), "GET /v1/velho", 404, 50),
	}); err != nil {
		t.Fatal(err)
	}
	groups, total, err := repo.ClientErrorGroups(ctx, t0.Add(-time.Hour), 10)
	if err != nil || len(groups) != 2 || total != 11 {
		t.Fatalf("grupos na janela: %+v, total %d, %v", groups, total, err)
	}
	home := groups[0]
	if home.Route != "GET /v1/home" || home.Count != 10 || home.Schools != 2 || !home.LastAt.Equal(minute.Add(90*time.Second)) {
		t.Fatalf("mais frequente primeiro, somado: %+v", home)
	}
	// O total conta tudo mesmo com o limite cortando a lista.
	if g, total, _ := repo.ClientErrorGroups(ctx, t0.Add(-time.Hour), 1); len(g) != 1 || total != 11 {
		t.Fatalf("limite 1: %d grupos, total %d", len(g), total)
	}
}

// F0-06: histórico da escola no Mongo, com o vigia de isolamento ligado
// (setup reprova consulta sem tenant_id).
func TestSchoolAuditLog(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	e := func(id, tenant, action string, at time.Time, classes ...string) audit.Entry {
		return audit.Entry{ID: id, TenantID: tenant, At: at, ActorID: "usr_1", ActorName: "Prof. Ana", ActorRole: "professor", Action: action,
			ClassIDs: classes, Target: "x:" + id, Origin: audit.OriginApp, Changes: []audit.Change{{Field: "Nota", Before: "7", After: "8"}}}
	}
	for _, x := range []audit.Entry{
		e("h1", "sch_a", audit.GradeSet, t0, "cls_1"),
		e("h2", "sch_a", audit.PeriodClose, t0.Add(time.Minute), "cls_2"),
		e("h3", "sch_a", audit.TermChange, t0.Add(2*time.Minute)),
		e("h4", "sch_b", audit.GradeSet, t0, "cls_9"),
		e("h0", "sch_a", audit.GradeSet, t0.Add(-60*24*time.Hour), "cls_1"),
	} {
		if err := repo.AppendSchoolAudit(ctx, x); err != nil {
			t.Fatal(err)
		}
	}
	all, err := repo.ListSchoolAudit(ctx, "sch_a", ports.SchoolAuditFilter{Since: t0.Add(-time.Hour)})
	if err != nil || len(all) != 3 || all[0].ID != "h3" || all[2].Changes[0].After != "8" || len(all[0].ClassIDs) != 0 {
		t.Fatalf("escola A, mais recente primeiro: %+v, %v", all, err)
	}
	// Turma 1: as alterações dela e as da escola toda.
	cls, _ := repo.ListSchoolAudit(ctx, "sch_a", ports.SchoolAuditFilter{Since: t0.Add(-time.Hour), ClassIDs: []string{"cls_1"}})
	if len(cls) != 2 || cls[0].ID != "h3" || cls[1].ID != "h1" {
		t.Fatalf("turma 1 = %+v", cls)
	}
	grades, _ := repo.ListSchoolAudit(ctx, "sch_a", ports.SchoolAuditFilter{Since: t0.Add(-time.Hour), Actions: []string{audit.GradeSet}})
	if len(grades) != 1 || grades[0].ID != "h1" {
		t.Fatalf("só notas = %+v", grades)
	}
}
