package assessment_test

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func novaAvaliacao(t *testing.T, kind assessment.Kind, counts *bool) *assessment.Assessment {
	t.Helper()
	got, err := assessment.New("a_1", "sch_a", "usr_ana", assessment.Input{
		Title: "Simulado", Subject: "Matemática", Grade: "9º ano", Kind: kind, CountsForGrade: counts,
		Items: []assessment.AssessmentItem{{Prompt: "2+2?", Type: "mcq", Choices: []string{"3", "4"}, Answer: "4", Points: 1}},
	}, assessment.OriginManual, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func boolPtr(v bool) *bool { return &v }

func TestCountsTowardGradeSegueOTipo(t *testing.T) {
	for kind, want := range map[assessment.Kind]bool{
		"": true, assessment.KindExam: true, assessment.KindAssignment: true,
		assessment.KindActivity: true, assessment.KindMock: false,
	} {
		if got := novaAvaliacao(t, kind, nil).CountsTowardGrade(); got != want {
			t.Fatalf("tipo %q: conta = %v, quer %v", kind, got, want)
		}
	}
}

func TestProfessorPodePontuarOSimulado(t *testing.T) {
	sim := novaAvaliacao(t, assessment.KindMock, boolPtr(true))
	if !sim.CountsTowardGrade() {
		t.Fatal("simulado marcado pelo professor deve contar")
	}
	prova := novaAvaliacao(t, assessment.KindExam, boolPtr(false))
	if prova.CountsTowardGrade() {
		t.Fatal("prova desmarcada pelo professor não deve contar")
	}
}

func TestUpdateTipoEEscolha(t *testing.T) {
	a := novaAvaliacao(t, assessment.KindExam, nil)
	mock := assessment.KindMock
	if err := a.Update(assessment.Patch{Kind: &mock}, time.Now()); err != nil {
		t.Fatal(err)
	}
	if a.CountsTowardGrade() {
		t.Fatal("virou simulado sem escolha explícita: não conta")
	}
	if err := a.Update(assessment.Patch{CountsForGrade: boolPtr(true)}, time.Now()); err != nil || !a.CountsTowardGrade() {
		t.Fatalf("professor decidiu pontuar: conta = %v, err = %v", a.CountsTowardGrade(), err)
	}
	// Mudar outro campo não apaga a escolha.
	title := "Simulado 2"
	if err := a.Update(assessment.Patch{Title: &title}, time.Now()); err != nil || !a.CountsTowardGrade() {
		t.Fatalf("escolha perdida ao editar título: %v", err)
	}
	if err := a.Update(assessment.Patch{ResetCountsForGrade: true}, time.Now()); err != nil || a.CountsTowardGrade() || a.CountsForGrade != nil {
		t.Fatalf("voltar ao padrão do tipo: conta = %v, err = %v", a.CountsTowardGrade(), err)
	}
}

func TestTipoInvalidoRecusado(t *testing.T) {
	_, err := assessment.New("a", "t", "u", assessment.Input{
		Title: "X", Kind: "recuperacao",
		Items: []assessment.AssessmentItem{{Prompt: "X", Type: "open", Points: 1}},
	}, assessment.OriginManual, time.Now())
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("New() tipo inválido = %v", err)
	}
	a := novaAvaliacao(t, "", nil)
	bad := assessment.Kind("x")
	if err := a.Update(assessment.Patch{Kind: &bad}, time.Now()); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Update() tipo inválido = %v", err)
	}
}
