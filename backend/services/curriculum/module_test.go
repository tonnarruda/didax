package curriculum_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/services/curriculum"
	"github.com/tonnarruda/didax/backend/shared/mongox/mongotest"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

// O módulo montado: índices, seed idempotente e o client respondendo com dados reais.
func TestIntegrationModuleEndToEnd(t *testing.T) {
	ctx := context.Background()
	m := curriculum.New(mongotest.Database(t), sys.NewFixedClock(time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)))
	if err := m.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	first, err := m.Seed(ctx)
	if err != nil || first.BnccSkills != 1580 || first.GradeLevels != 17 {
		t.Fatalf("1º seed = %+v %v", first, err)
	}
	if again, err := m.Seed(ctx); err != nil || again != (curriculum.SeedResult{}) {
		t.Fatalf("2º seed = %+v %v", again, err)
	}

	c := m.Client()
	grades, err := c.GetGradeLevelsByIDs(ctx, nil)
	if err != nil || len(grades) != 0 {
		t.Fatalf("lote vazio: %v %v", grades, err)
	}
	if _, err := c.GetActiveGradeLevelByID(ctx, "não-é-id"); err == nil {
		t.Fatal("ID mal formado deveria falhar")
	}
}
