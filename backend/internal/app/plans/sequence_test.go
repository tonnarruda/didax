package plans_test

import (
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func (h *harness) countPlans() int {
	h.t.Helper()
	page, err := h.svc.List(h.ctx(), h.ana, lessonplan.Query{Limit: lessonplan.MaxLimit}.Normalize())
	if err != nil {
		h.t.Fatal(err)
	}
	return len(page.Items)
}

func TestGenerateSequenceCreatesDatedDrafts(t *testing.T) {
	h := newHarness(t)
	h.addClass("cls_7a", "usr_ana", []int{1, 3}, "09:00")
	annual, err := h.svc.Generate(h.ctx(), h.ana, annualWizard(lessonplan.PeriodBimester))
	if err != nil {
		t.Fatal(err)
	}
	unit := annual.Content.Annual.Periods[0].Units[1]

	res, err := h.svc.GenerateSequence(h.ctx(), h.ana, annual.ID, plans.SequenceRequest{
		PeriodIndex: 0, UnitIndex: 1, ClassID: "cls_7a",
		Dates: []string{"2026-06-08", "2026-06-01", "2026-06-03"}, // fora de ordem de propósito
	})
	if err != nil {
		t.Fatalf("GenerateSequence: %v", err)
	}
	if h.ai.SequenceCalls != 1 || h.ai.GenerateCalls != 1 {
		t.Errorf("chamadas: sequência %d, geração %d; quer 1 e 1 (a do anual)", h.ai.SequenceCalls, h.ai.GenerateCalls)
	}
	if len(res.Plans) != 3 || len(res.Lessons) != 3 {
		t.Fatalf("criou %d planos e %d aulas, quer 3 e 3", len(res.Plans), len(res.Lessons))
	}
	wantDays := []int{1, 3, 8}
	for i, p := range res.Plans {
		if p.Status != lessonplan.StatusDraft || p.Origin != lessonplan.OriginAI || p.Kind.OrLesson() != lessonplan.KindLesson {
			t.Errorf("aula %d: status %s origem %s tipo %s", i+1, p.Status, p.Origin, p.Kind)
		}
		q := p.Sequence
		if q == nil || q.AnnualPlanID != annual.ID || q.PeriodIndex != 0 || q.UnitIndex != 1 || q.Position != i+1 || q.Total != 3 || q.UnitTitle != unit.Title {
			t.Errorf("aula %d: sequência = %+v", i+1, q)
		}
		if len(p.Info.ClassIDs) != 1 || p.Info.ClassIDs[0] != "cls_7a" || p.Info.DurationMinutes != 50 {
			t.Errorf("aula %d: info = %+v", i+1, p.Info)
		}
		if len(p.Content.Skills) != 1 || p.Content.Skills[0].Code != unit.Skills[0].Code {
			t.Errorf("aula %d: habilidades = %v, quer as da unidade", i+1, p.Content.Skills)
		}
		ev := res.Lessons[i]
		want := time.Date(2026, 6, wantDays[i], 9, 0, 0, 0, calevent.SchoolZone)
		if !ev.StartsAt.Equal(want) || ev.RefID != p.ID || ev.ClassID != "cls_7a" {
			t.Errorf("aula %d: evento %s ref %s, quer %s ref %s", i+1, ev.StartsAt, ev.RefID, want, p.ID)
		}
	}
	// A aula do calendário aparece na lista de aulas do plano.
	if list, _ := h.svc.Lessons(h.ctx(), h.ana, res.Plans[2].ID); len(list) != 1 || list[0].ID != res.Lessons[2].ID {
		t.Errorf("Lessons do 3º rascunho = %v", list)
	}
}

func TestGenerateSequenceRejections(t *testing.T) {
	h := newHarness(t)
	h.addClass("cls_7a", "usr_ana", []int{1}, "")
	h.addClass("cls_8b", "usr_bruno", []int{1}, "")
	annual, _ := h.svc.Generate(h.ctx(), h.ana, annualWizard(lessonplan.PeriodBimester))
	lesson := h.createPlan()
	ok := plans.SequenceRequest{PeriodIndex: 0, UnitIndex: 0, ClassID: "cls_7a", Dates: []string{"2026-06-01"}}

	cases := map[string]struct {
		planID string
		mut    func(*plans.SequenceRequest)
		code   lessonplan.Code
	}{
		"plano de aula, não anual": {lesson.ID, func(*plans.SequenceRequest) {}, lessonplan.CodeValidation},
		"período inexistente":      {annual.ID, func(r *plans.SequenceRequest) { r.PeriodIndex = 9 }, lessonplan.CodeValidation},
		"unidade inexistente":      {annual.ID, func(r *plans.SequenceRequest) { r.UnitIndex = -1 }, lessonplan.CodeValidation},
		"sem datas":                {annual.ID, func(r *plans.SequenceRequest) { r.Dates = nil }, lessonplan.CodeValidation},
		"data repetida":            {annual.ID, func(r *plans.SequenceRequest) { r.Dates = []string{"2026-06-01", "2026-06-01"} }, lessonplan.CodeValidation},
		"data inválida":            {annual.ID, func(r *plans.SequenceRequest) { r.Dates = []string{"01/06"} }, lessonplan.CodeValidation},
		"turma de outro professor": {annual.ID, func(r *plans.SequenceRequest) { r.ClassID = "cls_8b" }, lessonplan.CodeValidation},
	}
	before := h.countPlans()
	for name, c := range cases {
		req := ok
		c.mut(&req)
		if _, err := h.svc.GenerateSequence(h.ctx(), h.ana, c.planID, req); lessonplan.CodeOf(err) != c.code {
			t.Errorf("%s: quer %s, veio %v", name, c.code, err)
		}
	}
	if h.ai.SequenceCalls != 0 {
		t.Errorf("recusas chamaram a IA %d vezes", h.ai.SequenceCalls)
	}

	// Falsificação: a IA devolveu aulas a menos ⇒ nada é criado.
	h.ai.ShortSequence = true
	req := ok
	req.Dates = []string{"2026-06-01", "2026-06-03"}
	if _, err := h.svc.GenerateSequence(h.ctx(), h.ana, annual.ID, req); lessonplan.CodeOf(err) != lessonplan.CodeAIInvalidOutput {
		t.Fatalf("sequência curta: quer ai_invalid_output, veio %v", err)
	}
	if got := h.countPlans(); got != before {
		t.Errorf("planos: %d → %d; recusas não podem criar rascunhos", before, got)
	}
}

func TestCompleteLessonFillsDraft(t *testing.T) {
	h := newHarness(t)
	h.addClass("cls_7a", "usr_ana", []int{1}, "")
	annual, _ := h.svc.Generate(h.ctx(), h.ana, annualWizard(lessonplan.PeriodBimester))
	res, err := h.svc.GenerateSequence(h.ctx(), h.ana, annual.ID, plans.SequenceRequest{
		ClassID: "cls_7a", Dates: []string{"2026-06-01", "2026-06-08"},
	})
	if err != nil {
		t.Fatal(err)
	}
	draft := res.Plans[1]
	if len(draft.Content.Stages) != 0 {
		t.Fatalf("rascunho já tem etapas: %v", draft.Content.Stages)
	}

	// Versão velha: conflito, e a IA não é chamada.
	calls := h.ai.GenerateCalls
	if _, err := h.svc.CompleteLesson(h.ctx(), h.ana, draft.ID, draft.Version+5); lessonplan.CodeOf(err) != lessonplan.CodeVersionConflict {
		t.Fatalf("versão velha: quer version_conflict, veio %v", err)
	}
	if h.ai.GenerateCalls != calls {
		t.Error("conflito de versão chamou a IA")
	}

	done, err := h.svc.CompleteLesson(h.ctx(), h.ana, draft.ID, draft.Version)
	if err != nil {
		t.Fatalf("CompleteLesson: %v", err)
	}
	if len(done.Content.Stages) == 0 || len(done.Content.Competencies) == 0 {
		t.Errorf("plano não foi completado: %+v", done.Content)
	}
	if done.Info.Title != draft.Info.Title || done.Sequence == nil || done.Sequence.Position != 2 {
		t.Errorf("título ou sequência mudaram: %q %+v", done.Info.Title, done.Sequence)
	}
	if done.Version != draft.Version+1 {
		t.Errorf("versão = %d, quer %d", done.Version, draft.Version+1)
	}
	v, err := h.svc.Version(h.ctx(), h.ana, draft.ID, done.Version)
	if err != nil || v.Reason != lessonplan.ReasonCompleted {
		t.Errorf("versão %d: motivo %v err=%v, quer %q", done.Version, v, err, lessonplan.ReasonCompleted)
	}
}

// QA IA-PROFESSOR A-14: completar a aula não reescreve nem apaga os objetivos
// do professor, e as habilidades dele continuam no plano.
func TestCompleteLessonKeepsTeacherObjectivesAndSkills(t *testing.T) {
	h := newHarness(t)
	h.addClass("cls_7a", "usr_ana", []int{1}, "")
	annual, _ := h.svc.Generate(h.ctx(), h.ana, annualWizard(lessonplan.PeriodBimester))
	res, err := h.svc.GenerateSequence(h.ctx(), h.ana, annual.ID, plans.SequenceRequest{
		ClassID: "cls_7a", Dates: []string{"2026-06-01"},
	})
	if err != nil {
		t.Fatal(err)
	}
	draft := res.Plans[0]
	objectives := append(append([]string(nil), draft.Content.Objectives...), "MARCA-QA-IA não apagar")
	edited, err := h.svc.Update(h.ctx(), h.ana, draft.ID, plans.UpdateInput{
		ExpectedVersion: draft.Version,
		Patch:           lessonplan.Patch{Content: &lessonplan.ContentPatch{Objectives: &objectives}},
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}

	done, err := h.svc.CompleteLesson(h.ctx(), h.ana, draft.ID, edited.Version)
	if err != nil {
		t.Fatalf("CompleteLesson: %v", err)
	}
	if strings.Join(done.Content.Objectives, "|") != strings.Join(objectives, "|") {
		t.Errorf("objetivos = %q, quer os do professor %q", done.Content.Objectives, objectives)
	}
	have := map[string]bool{}
	for _, sk := range done.Content.Skills {
		have[sk.Code] = true
	}
	for _, sk := range draft.Content.Skills {
		if !have[sk.Code] {
			t.Errorf("habilidade do professor %s sumiu", sk.Code)
		}
	}
}
