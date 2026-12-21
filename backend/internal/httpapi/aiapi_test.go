package httpapi_test

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

var (
	crCoord = map[string]string{
		httpapi.HeaderUser: "usr_coord", httpapi.HeaderName: "Coord", httpapi.HeaderRole: "coordenador", httpapi.HeaderTenant: "sch_a",
	}
	planBody = map[string]any{"subject": "Matemática", "grade": "9º ano", "theme": "Frações"}
)

// aiAPI é a escola sch_a com a professora usr_ana e a coordenadora
// usr_coord, para os testes das rotas de IA.
type aiAPI struct {
	*api
	repo *memrepo.Repo
}

func newAIAPI(t *testing.T, extra func(repo *memrepo.Repo, clock *sys.FixedClock, deps *httpapi.Deps)) *aiAPI {
	t.Helper()
	c := &aiAPI{}
	c.api = newAPIWithDeps(t, nil, func(repo *memrepo.Repo, clock *sys.FixedClock, deps *httpapi.Deps) {
		ctx := context.Background()
		sc, err := school.New("sch_a", "Escola A", clock.Now())
		if err != nil {
			t.Fatal(err)
		}
		if err := repo.InsertSchool(ctx, sc); err != nil {
			t.Fatal(err)
		}
		for _, u := range []*identity.User{
			{ID: "usr_ana", Username: "ana", Name: "Prof. Ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a", Status: identity.StatusActive},
			{ID: "usr_coord", Username: "coord", Name: "Coord", Role: lessonplan.RoleCoordinator, TenantID: "sch_a", Status: identity.StatusActive},
		} {
			u.CreatedAt = clock.Now()
			if err := repo.InsertUser(ctx, u); err != nil {
				t.Fatal(err)
			}
		}
		c.repo = repo
		if extra != nil {
			extra(repo, clock, deps)
		}
	})
	return c
}
