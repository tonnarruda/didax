package classes_test

import (
	"context"
	"errors"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/app/classes"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
)

// T-05: o aluno é um registro único: matricular de novo, transferir e passar
// de ano nunca criam outro cadastro.
func TestStudentIsSingleRecord(t *testing.T) {
	svc, ana := newSvc(t)
	ctx := context.Background()
	a := create(t, svc, ana, "6º A", "Matemática")
	b := create(t, svc, ana, "6º B", "Matemática")
	st, err := svc.CreateStudent(ctx, admin, classes.StudentInput{Name: "Lia Souza", RegistrationCode: "2026-001"})
	if err != nil {
		t.Fatal(err)
	}
	res, err := svc.EnrollStudents(ctx, admin, a.ID, []string{st.ID, st.ID, "stu_fantasma"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 2 || res[0].Outcome != classes.EnrollOK || res[1].Outcome != classes.EnrollNotFound {
		t.Fatalf("lote = %+v", res)
	}
	// Segunda matrícula no mesmo ano: recusada, com a turma atual.
	again, err := svc.EnrollStudents(ctx, admin, b.ID, []string{st.ID})
	if err != nil || again[0].Outcome != classes.EnrollAlreadyEnrolled || again[0].ClassName != "6º A" {
		t.Fatalf("já matriculado = %+v, %v", again, err)
	}
	moved, err := svc.Transfer(ctx, admin, res[0].Enrollment.ID, b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if moved.ClassID != b.ID || !moved.IsActive() {
		t.Fatalf("matrícula nova = %+v", moved)
	}
	detail, err := svc.GetStudent(ctx, admin, st.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(detail.History) != 2 || detail.History[1].Enrollment.EndReason != student.ReasonTransferred || detail.Enrollment.ClassID != b.ID {
		t.Fatalf("histórico = %+v", detail.History)
	}
	all, _ := svc.ListStudents(ctx, admin, classes.StudentListFilter{})
	if len(all) != 1 {
		t.Fatalf("um aluno só, veio %d", len(all))
	}
	// Transferir para turma de outro ano é recusado.
	next, err := svc.Create(ctx, admin, classes.CreateInput{Name: "7º A", Year: 2027})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Transfer(ctx, admin, moved.ID, next.ID); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("transferir para outro ano = %v", err)
	}
	// Falsificação: as turmas veem o aluno pela matrícula.
	gotA, _ := svc.Get(ctx, admin, a.ID)
	gotB, _ := svc.Get(ctx, admin, b.ID)
	if len(gotA.Students) != 0 || len(gotB.Students) != 1 || gotB.Students[0].ID != st.ID {
		t.Fatalf("turmas depois da transferência: A=%+v B=%+v", gotA.Students, gotB.Students)
	}
}

// T-07: código repetido é 409; homônimo pede confirmação.
func TestStudentCodeAndHomonym(t *testing.T) {
	svc, _ := newSvc(t)
	ctx := context.Background()
	first, err := svc.CreateStudent(ctx, admin, classes.StudentInput{Name: "João  Pedro Silva", RegistrationCode: "A-10"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateStudent(ctx, admin, classes.StudentInput{Name: "Outro", RegistrationCode: " a-10 "}); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("código repetido = %v", err)
	}
	_, err = svc.CreateStudent(ctx, admin, classes.StudentInput{Name: "joão pedro silva"})
	var dup *classes.DuplicateError
	if !errors.As(err, &dup) || len(dup.Candidates) != 1 || dup.Candidates[0].Student.ID != first.ID {
		t.Fatalf("homônimo = %v", err)
	}
	if _, err := svc.CreateStudent(ctx, admin, classes.StudentInput{Name: "joão pedro silva", ConfirmDuplicate: true}); err != nil {
		t.Fatalf("homônimo confirmado = %v", err)
	}
	// Editar o código para o de outro aluno também é 409.
	other, _ := svc.CreateStudent(ctx, admin, classes.StudentInput{Name: "Bia Lima", RegistrationCode: "B-20"})
	code := "A-10"
	if _, err := svc.UpdateStudent(ctx, admin, other.ID, classes.StudentPatch{RegistrationCode: &code}); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("editar para código repetido = %v", err)
	}
	if _, err := svc.CreateStudent(ctx, admin, classes.StudentInput{Name: "A"}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("nome curto = %v", err)
	}
}

// T-08: inativar encerra as matrículas com "saiu da escola"; o aluno sai da
// busca de matrícula e não é matriculado de novo.
func TestInactivateStudent(t *testing.T) {
	svc, ana := newSvc(t)
	ctx := context.Background()
	c := create(t, svc, ana, "5º A", "")
	id := enroll(t, svc, c.ID, "Caio Mendes")
	off := student.StatusInactive
	if _, err := svc.UpdateStudent(ctx, coord, id, classes.StudentPatch{Status: &off}); err != nil {
		t.Fatal(err)
	}
	d, err := svc.GetStudent(ctx, admin, id)
	if err != nil || d.Enrollment != nil || d.History[0].Enrollment.EndReason != student.ReasonLeftSchool {
		t.Fatalf("depois de inativar = %+v, %v", d, err)
	}
	res, err := svc.EnrollStudents(ctx, admin, c.ID, []string{id})
	if err != nil || res[0].Outcome != classes.EnrollInactive {
		t.Fatalf("matricular inativo = %+v, %v", res, err)
	}
	active, _ := svc.ListStudents(ctx, admin, classes.StudentListFilter{Status: student.StatusActive})
	if len(active) != 0 {
		t.Fatalf("inativo na busca de ativos: %+v", active)
	}
}

// D6: a coordenação com recorte vê todos os alunos, mas só altera quem está
// no recorte ou sem turma.
func TestCoordinatorStudentScope(t *testing.T) {
	svc, ana := newSvc(t)
	ctx := context.Background()
	mine := create(t, svc, ana, "6º A", "")
	other := create(t, svc, ana, "6º B", "")
	inMine := enroll(t, svc, mine.ID, "Ana Clara")
	inOther := enroll(t, svc, other.ID, "Bruno Dias")
	scoped := coord
	scoped.Scope = &lessonplan.ViewScope{Classes: map[string]bool{mine.ID: true}, Teachers: map[string]bool{}}
	all, err := svc.ListStudents(ctx, scoped, classes.StudentListFilter{})
	if err != nil || len(all) != 2 {
		t.Fatalf("coordenação vê todos: %d, %v", len(all), err)
	}
	name := "Ana Clara Souza"
	if _, err := svc.UpdateStudent(ctx, scoped, inMine, classes.StudentPatch{Name: &name}); err != nil {
		t.Fatalf("aluno do recorte = %v", err)
	}
	if _, err := svc.UpdateStudent(ctx, scoped, inOther, classes.StudentPatch{Name: &name}); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("aluno de outra coordenação = %v", err)
	}
	if _, err := svc.EnrollStudents(ctx, scoped, other.ID, []string{inMine}); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("matricular fora do recorte = %v", err)
	}
}

// Turma encerrada não recebe matrícula.
func TestEnrollRequiresActiveClass(t *testing.T) {
	svc, ana := newSvc(t)
	ctx := context.Background()
	c := create(t, svc, ana, "5º A", "")
	if _, err := svc.SetStatus(ctx, admin, c.ID, classroom.StatusEnded); err != nil {
		t.Fatal(err)
	}
	st, _ := svc.CreateStudent(ctx, admin, classes.StudentInput{Name: "Lia"})
	if _, err := svc.EnrollStudents(ctx, admin, c.ID, []string{st.ID}); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("matricular em turma encerrada = %v", err)
	}
}
