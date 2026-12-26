package mongo_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/fluency"
)

func TestFluencySessionRoundTrip(t *testing.T) {
	repo := setup(t)
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	s, err := fluency.NewSession(fluency.SessionInput{
		ID: "sess_m1", TenantID: tenant, SchoolID: tenant, ClassID: "cls_3a",
		StudentRef: "usr_al", TextVersionID: "txt_v1", Grade: 3, IdempotencyKey: "idem-m1",
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertFluencySession(context.Background(), s); err != nil {
		t.Fatal(err)
	}
	got, err := repo.FindFluencySessionByIdempotency(context.Background(), tenant, "idem-m1")
	if err != nil || got.ID != "sess_m1" {
		t.Fatalf("ida e volta: %+v %v", got, err)
	}
}

func TestFluencyAuditRequiresTenant(t *testing.T) {
	repo := setup(t)
	err := repo.InsertFluencyAudit(context.Background(), fluency.AuditLog{
		ID: "aud_1", TenantID: tenant, SessionID: "sess_m1", ActorID: "usr_al",
		ActorRole: "aluno", Action: "FluencySessionCreated", Timestamp: time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("auditoria com tenant_id: %v", err)
	}
	logs, err := repo.ListFluencyAudit(context.Background(), tenant, "sess_m1")
	if err != nil || len(logs) != 1 || logs[0].TenantID != tenant {
		t.Fatalf("trilha: %+v %v", logs, err)
	}
}

func TestFluencyJobQueriesAreCrossTenant(t *testing.T) {
	repo := setup(t)
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	s, err := fluency.NewSession(fluency.SessionInput{
		ID: "sess_job", TenantID: tenant, SchoolID: tenant, ClassID: "cls_3a",
		StudentRef: "usr_al", TextVersionID: "txt_v1", Grade: 3, IdempotencyKey: "idem-job",
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	s.State = fluency.StateFailedRetryable
	if err := repo.InsertFluencySession(context.Background(), s); err != nil {
		t.Fatal(err)
	}
	list, err := repo.ListFluencySessionsByState(context.Background(), fluency.StateFailedRetryable)
	if err != nil {
		t.Fatalf("job por estado: %v", err)
	}
	if len(list) == 0 {
		t.Fatal("job deve achar a sessão failed_retryable")
	}
	if _, err := repo.ListFluencySessionsDuePurge(context.Background(), now); err != nil {
		t.Fatalf("job de expurgo: %v", err)
	}
}

func TestFluencyThresholdRoundTrip(t *testing.T) {
	repo := setup(t)
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	ver, err := fluency.NewThresholdVersion("thr_m1", tenant, 1, fluency.DefaultThresholds(), now)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertFluencyThreshold(context.Background(), ver); err != nil {
		t.Fatal(err)
	}
	got, err := repo.FindLatestFluencyThreshold(context.Background(), tenant)
	if err != nil || got.VersionID != "thr_m1" || got.TenantID != tenant {
		t.Fatalf("ida e volta: %+v %v", got, err)
	}
}
