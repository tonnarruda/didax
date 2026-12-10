package plans_test

import (
	"testing"

	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

// F2-10 estendida: o plano gerado nasce com o acompanhamento da sua
// funcionalidade (aula, anual, aula da unidade). A aula da unidade completada
// pela IA recomeça o acompanhamento com o roteiro gerado, para a edição do
// professor não contar o que a própria IA escreveu. Publicar registra a
// mudança uma vez só.
func TestPlansStartAITrack(t *testing.T) {
	h := newHarness(t)
	lesson, err := h.svc.Generate(h.ctx(), h.ana, wizard())
	if err != nil {
		t.Fatal(err)
	}
	if lesson.AITrack == nil || lesson.AITrack.Feature != string(usage.FeaturePlanGenerate) || len(lesson.AITrack.Units) == 0 {
		t.Fatalf("plano de aula: %+v", lesson.AITrack)
	}
	h.addClass("cls_7a", "usr_ana", []int{1, 3}, "08:00")
	annual, err := h.svc.Generate(h.ctx(), h.ana, annualWizard(lessonplan.PeriodBimester))
	if err != nil {
		t.Fatal(err)
	}
	if annual.AITrack == nil || annual.AITrack.Feature != string(usage.FeaturePlanAnnual) {
		t.Fatalf("plano anual: %+v", annual.AITrack)
	}
	res, err := h.svc.GenerateSequence(h.ctx(), h.ana, annual.ID, plans.SequenceRequest{ClassID: "cls_7a", Dates: []string{"2026-05-18"}})
	if err != nil {
		t.Fatal(err)
	}
	draft := res.Plans[0]
	if draft.AITrack == nil || draft.AITrack.Feature != string(usage.FeaturePlanSequence) {
		t.Fatalf("aula da unidade: %+v", draft.AITrack)
	}
	done, err := h.svc.CompleteLesson(h.ctx(), h.ana, draft.ID, draft.Version)
	if err != nil {
		t.Fatal(err)
	}
	if done.AITrack == nil || done.AITrack.Feature != string(usage.FeaturePlanSequence) ||
		!sameUnits(done.AITrack.Units, lessonplan.PlanUnits(done.Content)) {
		t.Fatalf("aula completada: o gerado tem de ser o roteiro da IA: %+v", done.AITrack)
	}
	// A coordenação aprova (publica) a aula enviada pelo professor.
	h.submit(done.ID)
	pub, err := h.svc.Approve(h.ctx(), h.coord, done.ID)
	if err != nil {
		t.Fatal(err)
	}
	if pub.AITrack.PublishedAt == nil || pub.AITrack.Changed != 0 {
		t.Fatalf("publicada sem mudar: %+v", pub.AITrack)
	}
	// O plano manual não tem acompanhamento.
	if manual := h.createPlan(); manual.AITrack != nil {
		t.Fatalf("plano manual com acompanhamento: %+v", manual.AITrack)
	}
}

func sameUnits(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
