package ports_test

import (
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func TestMemrepoImplementsNotificationRepository(t *testing.T) {
	var _ ports.NotificationRepository = memrepo.New()
}
