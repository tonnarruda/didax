package assessments_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// F2-10: salvar sem mudar nada (como o editor salva: a lista inteira de
// questões, ida e volta em JSON) não conta como edição; mudar uma questão
// conta 1.
func TestAITrackOnSaveAndPublish(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	svc := assessments.New(repo, &ai.Fake{}, &sys.FixedClock{T: time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)}, &sys.SeqIDGen{}, nil)
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	gen := func() *assessment.Assessment {
		a, err := svc.Generate(ctx, actor, assessments.GenerateInput{Theme: "Frações", Subject: "Matemática", Grade: "5º ano", Count: 3})
		if err != nil {
			t.Fatal(err)
		}
		if a.AITrack == nil || a.AITrack.Feature != "prova" || len(a.AITrack.Units) != 3 {
			t.Fatalf("acompanhamento = %+v", a.AITrack)
		}
		return a
	}
	roundTrip := func(items []assessment.AssessmentItem) []assessment.AssessmentItem {
		raw, _ := json.Marshal(items)
		var out []assessment.AssessmentItem
		_ = json.Unmarshal(raw, &out)
		return out
	}
	same := gen()
	items := roundTrip(same.Items)
	if _, err := svc.Update(ctx, actor, same.ID, assessments.UpdateInput{Items: &items}); err != nil {
		t.Fatal(err)
	}
	pub, err := svc.Publish(ctx, actor, same.ID)
	if err != nil {
		t.Fatal(err)
	}
	if e := pub.AITrack.Edited(); e == nil || *e || pub.AITrack.Total != 3 {
		t.Fatalf("salvo sem mudar = %+v", pub.AITrack)
	}

	changed := gen()
	items = roundTrip(changed.Items)
	items[1].Prompt = "Questão reescrita pelo professor."
	if _, err := svc.Update(ctx, actor, changed.ID, assessments.UpdateInput{Items: &items}); err != nil {
		t.Fatal(err)
	}
	pub, err = svc.Publish(ctx, actor, changed.ID)
	if err != nil {
		t.Fatal(err)
	}
	if e := pub.AITrack.Edited(); e == nil || !*e || pub.AITrack.Changed != 1 {
		t.Fatalf("uma reescrita = %+v", pub.AITrack)
	}
	// Gravado: o repositório devolve o mesmo acompanhamento.
	stored, _ := repo.FindAssessmentByID(ctx, "sch_a", changed.ID)
	if stored.AITrack == nil || stored.AITrack.Changed != 1 || stored.AITrack.PublishedAt == nil {
		t.Fatalf("gravado = %+v", stored.AITrack)
	}
}
