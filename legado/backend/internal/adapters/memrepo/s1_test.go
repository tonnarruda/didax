package memrepo_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/attendance"
	domainsettings "github.com/tonnarruda/didax/backend/internal/domain/settings"
)

func TestSettingsAndAttendance(t *testing.T) {
	repo := memrepo.New()
	now := time.Now()
	want := domainsettings.New("usr_1", "sch_1", "Ana", now)
	if err := repo.UpsertSettings(context.Background(), want); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.GetSettings(context.Background(), "sch_1", "usr_1"); err != nil {
		t.Fatal(err)
	}
	session, _ := attendance.New("att_1", "sch_1", "cls_1", "", "usr_1", "2026-07-30", nil, now)
	if err := repo.UpsertAttendance(context.Background(), session); err != nil {
		t.Fatal(err)
	}
	items, err := repo.ListAttendance(context.Background(), "sch_1", "cls_1")
	if err != nil || len(items) != 1 {
		t.Fatalf("ListAttendance() = %+v, %v", items, err)
	}
}
