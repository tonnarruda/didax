package assessment

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

// F2-06: atividade direcionada a alguns alunos.
func TestTargetedAssessment(t *testing.T) {
	now := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	in := Input{Title: "Recuperação de frações", ClassIDs: []string{"cls_7a"}, StudentIDs: []string{" s1 ", "s2", "s1", ""},
		Items: []AssessmentItem{{Prompt: "q", Type: question.TypeOpen, Points: 1}}}
	a, err := New("asm_1", "sch_a", "usr_ana", in, OriginManual, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.StudentIDs) != 2 || a.StudentIDs[0] != "s1" || a.StudentIDs[1] != "s2" || !a.Targeted() {
		t.Fatalf("alunos = %v", a.StudentIDs)
	}
	if !a.VisibleTo("s1") || a.VisibleTo("s3") {
		t.Fatal("VisibleTo")
	}
	// Sem turma, aluno não faz sentido.
	in.ClassIDs = nil
	if _, err := New("asm_2", "sch_a", "usr_ana", in, OriginManual, now); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("alunos sem turma: %v", err)
	}
	// Voltar à turma inteira.
	empty := []string{}
	if err := a.Update(Patch{StudentIDs: &empty}, now); err != nil || a.Targeted() || !a.VisibleTo("s3") {
		t.Fatalf("turma inteira = %v, %v", a.StudentIDs, err)
	}
	// Mudar outro campo não mexe nos alunos.
	again := []string{"s3"}
	if err := a.Update(Patch{StudentIDs: &again}, now); err != nil {
		t.Fatal(err)
	}
	title := "Outro título"
	if err := a.Update(Patch{Title: &title}, now); err != nil || len(a.StudentIDs) != 1 || a.StudentIDs[0] != "s3" {
		t.Fatalf("depois de trocar o título = %v, %v", a.StudentIDs, err)
	}
	// Uma avaliação sem lista é da turma toda.
	var nilA *Assessment
	if nilA.VisibleTo("s1") || nilA.Targeted() {
		t.Fatal("nil")
	}
}
