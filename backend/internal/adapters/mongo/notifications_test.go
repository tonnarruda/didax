package mongo_test

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestMarkNotificationReadRejectsMissingOwner(t *testing.T) {
	repo := setup(t)
	if err := repo.MarkNotificationRead(context.Background(), tenant, "", "n1"); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("owner vazio = %v", err)
	}
}
