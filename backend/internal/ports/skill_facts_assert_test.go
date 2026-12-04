package ports_test

import (
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	mongoadapter "github.com/tonnarruda/didax/backend/internal/adapters/mongo"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

var (
	_ ports.SkillFactReader = (*mongoadapter.Repo)(nil)
	_ ports.SkillFactReader = (*memrepo.Repo)(nil)
)
