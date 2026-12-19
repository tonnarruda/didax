package plans_test

import (
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// P3.1: registro pós-aula e uso dele na aula seguinte da sequência.
func TestRecordLessonFeedsNextLesson(t *testing.T) {
	h := newHarness(t) // relógio em 2026-05-20 14:00 UTC
	h.addClass("cls_7a", "usr_ana", []int{1, 3}, "08:00")
	annual, _ := h.svc.Generate(h.ctx(), h.ana, annualWizard(lessonplan.PeriodBimester))
	res, err := h.svc.GenerateSequence(h.ctx(), h.ana, annual.ID, plans.SequenceRequest{
		ClassID: "cls_7a", Dates: []string{"2026-05-18", "2026-05-25"}, // uma passada, uma futura
	})
	if err != nil {
		t.Fatal(err)
	}
	first, second := res.Plans[0], res.Plans[1]
	pastLesson, futureLesson := res.Lessons[0], res.Lessons[1]

	// Falsificação: aula futura não tem "como foi".
	if _, err := h.svc.RecordLesson(h.ctx(), h.ana, second.ID, futureLesson.ID, plans.RecordInput{Outcome: calevent.OutcomeComplete}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("aula futura: quer validation, veio %v", err)
	}
	// Desfecho inválido e aula de outro plano.
	if _, err := h.svc.RecordLesson(h.ctx(), h.ana, first.ID, pastLesson.ID, plans.RecordInput{Outcome: "otima"}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("desfecho inválido: %v", err)
	}
	if _, err := h.svc.RecordLesson(h.ctx(), h.ana, second.ID, pastLesson.ID, plans.RecordInput{Outcome: calevent.OutcomePartial}); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("aula de outro plano: %v", err)
	}
	// Outro professor não registra.
	if _, err := h.svc.RecordLesson(h.ctx(), h.bruno, first.ID, pastLesson.ID, plans.RecordInput{Outcome: calevent.OutcomePartial}); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("outro professor: %v", err)
	}

	ev, err := h.svc.RecordLesson(h.ctx(), h.ana, first.ID, pastLesson.ID, plans.RecordInput{
		Outcome: calevent.OutcomePartial, Carryover: " Fechamento com a tira de papel ", Notes: "Faltou tempo",
	})
	if err != nil {
		t.Fatalf("RecordLesson: %v", err)
	}
	if ev.Record == nil || ev.Record.Outcome != calevent.OutcomePartial || ev.Record.Carryover != "Fechamento com a tira de papel" || ev.Record.RecordedBy != "usr_ana" {
		t.Fatalf("registro = %+v", ev.Record)
	}
	// Rascunho só fica visível à coordenação depois de enviado.
	h.submit(first.ID)
	list, _ := h.svc.Lessons(h.ctx(), h.coord, first.ID) // coordenação vê o registro
	if len(list) != 1 || list[0].Record == nil {
		t.Fatalf("coordenação não vê o registro: %+v", list)
	}

	// A aula 2 completa sabendo do que ficou da aula 1.
	if _, err := h.svc.CompleteLesson(h.ctx(), h.ana, second.ID, second.Version); err != nil {
		t.Fatal(err)
	}
	ko := h.ai.LastGenerate.KnowledgeObjects
	for _, want := range []string{"aula anterior", "deu só parte do planejado", "Fechamento com a tira de papel", "Faltou tempo"} {
		if !strings.Contains(ko, want) {
			t.Errorf("briefing da aula 2 sem %q:\n%s", want, ko)
		}
	}
	// A aula 1 não tem anterior: nada de registro no briefing dela.
	if _, err := h.svc.CompleteLesson(h.ctx(), h.ana, first.ID, first.Version); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(h.ai.LastGenerate.KnowledgeObjects, "aula anterior") {
		t.Error("aula 1 recebeu registro de aula anterior")
	}
	_ = time.Now
}
