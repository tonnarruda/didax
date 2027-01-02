package skilllinks

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/skilllink"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func newService(t *testing.T) *Service {
	t.Helper()
	c, err := bncc.Load("../../../data/bncc.json")
	if err != nil {
		t.Fatal(err)
	}
	return New(memrepo.New(), c, &ai.Fake{}, &sys.FixedClock{T: time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)})
}

// A carga cobre as 59 habilidades, entra sem aprovação, não fecha volta e não
// passa por cima de uma revisão.
func TestSeedIsOnlyASuggestion(t *testing.T) {
	s, ctx := newService(t), context.Background()
	n, err := s.Seed(ctx)
	if err != nil || n == 0 {
		t.Fatalf("carga = %d, %v", n, err)
	}
	list, _ := s.List(ctx, "")
	covered := map[string]bool{}
	for _, l := range list {
		if l.Status != skilllink.StatusSuggested || l.SkillText == "" || l.RequiresText == "" {
			t.Fatalf("ligação = %+v", l.Link)
		}
		covered[l.Skill] = true
	}
	if len(covered) != 59 {
		t.Fatalf("habilidades cobertas = %d, quer 59", len(covered))
	}
	for _, l := range list {
		if _, err := s.Review(ctx, l.ID, "rev@didax", ReviewInput{Status: skilllink.StatusApproved, Type: l.Type, Justification: l.Justification}); err != nil {
			t.Fatalf("%s: %v", l.ID, err)
		}
	}
	if _, err := s.Review(ctx, list[0].ID, "rev@didax", ReviewInput{Status: skilllink.StatusRejected, Type: list[0].Type, Justification: "Não é necessária."}); err != nil {
		t.Fatal(err)
	}
	if n, err := s.Seed(ctx); n != 0 || err != nil {
		t.Fatalf("segunda carga = %d, %v", n, err)
	}
	if rejected, _ := s.List(ctx, skilllink.StatusRejected); len(rejected) != 1 {
		t.Fatalf("a carga desfez a recusa: %d", len(rejected))
	}
}

func TestReviewRefusesCycleAndUnknownSkill(t *testing.T) {
	s, ctx := newService(t), context.Background()
	mk := func(a, b string) string {
		it, err := s.Create(ctx, Input{Skill: a, Requires: b, Type: skilllink.TypePrerequisite, Justification: "x"})
		if err != nil {
			t.Fatal(err)
		}
		return it.ID
	}
	ab, ba := mk("ef06ma03", "EF05MA08"), mk("EF05MA08", "EF06MA03")
	ok := ReviewInput{Status: skilllink.StatusApproved, Type: skilllink.TypePrerequisite, Justification: "x"}
	if _, err := s.Review(ctx, ab, "r", ok); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Review(ctx, ba, "r", ok); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("volta aceita: %v", err)
	}
	if _, err := s.Create(ctx, Input{Skill: "EF99XX99", Requires: "EF05MA08", Type: skilllink.TypePrerequisite, Justification: "x"}); err == nil {
		t.Fatal("aceitou código que não existe")
	}
	if n, err := s.Suggest(ctx, "EF06MA10"); err != nil || n != 1 {
		t.Fatalf("sugestão = %d, %v", n, err)
	}
	if list, _ := s.List(ctx, skilllink.StatusSuggested); len(list) != 2 {
		t.Fatalf("esperando revisão = %d, quer 2", len(list))
	}
}
