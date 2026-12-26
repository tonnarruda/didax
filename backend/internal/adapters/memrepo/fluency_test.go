package memrepo

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/fluency"
)

func TestFluencySessionIdempotencyIndex(t *testing.T) {
	r := New()
	now := time.Now().UTC()
	s, err := fluency.NewSession(fluency.SessionInput{
		ID: "sess_1", TenantID: "sch_a", SchoolID: "sch_a", ClassID: "cls_3a",
		StudentRef: "usr_al", TextVersionID: "txt_v1", Grade: 3, IdempotencyKey: "idem",
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.InsertFluencySession(context.Background(), s); err != nil {
		t.Fatal(err)
	}
	got, err := r.FindFluencySessionByIdempotency(context.Background(), "sch_a", "idem")
	if err != nil || got.ID != "sess_1" {
		t.Fatalf("busca por chave: %+v %v", got, err)
	}
	other := *s
	other.ID = "sess_2"
	if err := r.InsertFluencySession(context.Background(), &other); err == nil {
		t.Fatal("chave repetida deve falhar")
	}
}

func TestFluencyThresholdRoundTrip(t *testing.T) {
	r := New()
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	ver, err := fluency.NewThresholdVersion("thr_1", "sch_a", 1, fluency.DefaultThresholds(), now)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.InsertFluencyThreshold(context.Background(), ver); err != nil {
		t.Fatal(err)
	}
	got, err := r.FindLatestFluencyThreshold(context.Background(), "sch_a")
	if err != nil || got.VersionID != "thr_1" || got.Values.FluentAccuracy != 95 {
		t.Fatalf("limiar vigente: %+v %v", got, err)
	}
	if _, err := r.FindLatestFluencyThreshold(context.Background(), "sch_b"); err == nil {
		t.Fatal("outra escola não vê a tabela")
	}
}
