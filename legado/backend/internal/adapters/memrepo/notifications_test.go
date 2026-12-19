package memrepo_test

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestMarkNotificationReadRejectsMissingOwner(t *testing.T) {
	repo := memrepo.New()
	if err := repo.MarkNotificationRead(context.Background(), "sch_a", "", "n1"); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("owner vazio = %v", err)
	}
}
