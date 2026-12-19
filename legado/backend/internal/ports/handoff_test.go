package ports_test

import (
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func TestMemrepoImplementsHandoffAndNotificationRepos(t *testing.T) {
	var _ ports.HandoffRepository = memrepo.New()
	var _ ports.NotificationRepository = memrepo.New()
}
