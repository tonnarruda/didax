package classes_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/classes"
	"github.com/tonnarruda/didax/backend/internal/domain/attendance"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// Atores da escola de teste (SPEC-025: a gestão monta a turma e matricula;
// o professor opera a turma em que dá aula).
var (
	admin = lessonplan.Actor{UserID: "usr_adm", Name: "Secretaria", Role: lessonplan.RoleAdmin, TenantID: "sch_a"}
	coord = lessonplan.Actor{UserID: "usr_coord", Name: "Coord", Role: lessonplan.RoleCoordinator, TenantID: "sch_a"}
	dir   = lessonplan.Actor{UserID: "usr_dir", Name: "Diretor", Role: lessonplan.RoleDirector, TenantID: "sch_a"}
)

func newSvc(t *testing.T) (*classes.Service, lessonplan.Actor) {
	t.Helper()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	svc := classes.New(memrepo.New(), clock, &sys.SeqIDGen{}, nil)
	ana := lessonplan.Actor{UserID: "usr_ana", Name: "Ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	return svc, ana
}

// create é a turma montada pela administração com o professor na disciplina.
func create(t *testing.T, svc *classes.Service, teacher lessonplan.Actor, name, subject string) *classroom.Class {
	t.Helper()
	if subject == "" {
		subject = "Matemática"
	}
	c, err := svc.Create(context.Background(), admin, classes.CreateInput{Name: name, Subject: subject, TeacherID: teacher.UserID})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// enroll cadastra e matricula pela administração; devolve o ID do aluno.
func enroll(t *testing.T, svc *classes.Service, classID, name string) string {
	t.Helper()
	c, err := svc.AddStudent(context.Background(), admin, classID, classes.AddStudentInput{Name: name})
	if err != nil {
		t.Fatal(err)
	}
	for _, st := range c.Students {
		if st.Name == name {
			return st.ID
		}
	}
	t.Fatalf("%s não matriculado: %+v", name, c.Students)
	return ""
}

// T-01: o professor não monta a turma nem mexe em aluno.
func TestProfessorCannotOrganizeClass(t *testing.T) {
	svc, ana := newSvc(t)
	ctx := context.Background()
	c := create(t, svc, ana, "9º A", "Matemática")
	stu := enroll(t, svc, c.ID, "Maria")
	name := "X"
	cases := []struct {
		name string
		run  func() error
	}{
		{"Create", func() error { _, err := svc.Create(ctx, ana, classes.CreateInput{Name: "Y"}); return err }},
		{"Update", func() error { _, err := svc.Update(ctx, ana, c.ID, classes.UpdateInput{Name: &name}); return err }},
		{"SetStatus", func() error { _, err := svc.SetStatus(ctx, ana, c.ID, classroom.StatusEnded); return err }},
		{"Delete", func() error { return svc.Delete(ctx, ana, c.ID) }},
		{"AssignTeacher", func() error {
			_, err := svc.AssignTeacher(ctx, ana, c.ID, classes.AssignInput{TeacherID: "usr_ana", Subject: "Artes"})
			return err
		}},
		{"AddStudent", func() error {
			_, err := svc.AddStudent(ctx, ana, c.ID, classes.AddStudentInput{Name: "Pedro"})
			return err
		}},
		{"EnrollStudents", func() error { _, err := svc.EnrollStudents(ctx, ana, c.ID, []string{stu}); return err }},
		{"CreateStudent", func() error { _, err := svc.CreateStudent(ctx, ana, classes.StudentInput{Name: "Pedro"}); return err }},
		{"ActiveEnrollmentIn", func() error { _, err := svc.ActiveEnrollmentIn(ctx, ana, c.ID, stu); return err }},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if code := lessonplan.CodeOf(tt.run()); code != lessonplan.CodeForbidden {
				t.Fatalf("%s: quer forbidden, veio %s", tt.name, code)
			}
		})
	}
	if classes.CanCreate(ana) {
		t.Fatal("professor não cria turma (can_create)")
	}
	// O professor continua operando a turma: vê os alunos e faz a chamada.
	got, err := svc.Get(ctx, ana, c.ID)
	if err != nil || len(got.Students) != 1 {
		t.Fatalf("Get(professor) = %+v, %v", got, err)
	}
	if _, err := svc.UpsertAttendance(ctx, ana, c.ID, classes.AttendanceInput{Date: "2026-07-30",
		Marks: []attendance.Mark{{StudentID: stu, Present: true}}}); err != nil {
		t.Fatalf("chamada do professor = %v", err)
	}
}

// T-02: a coordenação que cria passa a coordenar a turma, vendo a escola
// inteira ou não (D7, que substitui D2); com recorte, fora dele recebe 404.
func TestCoordinatorOrganizesInScope(t *testing.T) {
	svc, _ := newSvc(t)
	ctx := context.Background()
	free, err := svc.Create(ctx, coord, classes.CreateInput{Name: "6º A", Subject: "Ciências"})
	if err != nil {
		t.Fatal(err)
	}
	if len(free.Coordinators) != 1 || free.Coordinators[0] != coord.UserID {
		t.Fatalf("coordenação que vê a escola também coordena a turma criada: %v", free.Coordinators)
	}
	scoped := coord
	scoped.Scope = &lessonplan.ViewScope{Classes: map[string]bool{"cls_outra": true}, Teachers: map[string]bool{}}
	mine, err := svc.Create(ctx, scoped, classes.CreateInput{Name: "6º B"})
	if err != nil {
		t.Fatal(err)
	}
	if len(mine.Coordinators) != 1 || mine.Coordinators[0] != coord.UserID {
		t.Fatalf("coordenação com recorte coordena a turma criada: %v", mine.Coordinators)
	}
	scoped.Scope.Classes[mine.ID] = true
	name := "6º B (tarde)"
	if _, err := svc.Update(ctx, scoped, mine.ID, classes.UpdateInput{Name: &name}); err != nil {
		t.Fatalf("editar no recorte = %v", err)
	}
	if _, err := svc.AssignTeacher(ctx, scoped, mine.ID, classes.AssignInput{TeacherID: "usr_bia", Subject: "Artes"}); err != nil {
		t.Fatalf("vincular professor no recorte = %v", err)
	}
	if _, err := svc.Update(ctx, scoped, free.ID, classes.UpdateInput{Name: &name}); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("fora do recorte = %v, quer not_found", err)
	}
	// Arquivar e excluir são só da administração.
	if _, err := svc.SetStatus(ctx, coord, free.ID, classroom.StatusArchived); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("coordenação arquivando = %v", err)
	}
	if err := svc.Delete(ctx, coord, free.ID); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("coordenação excluindo = %v", err)
	}
	if _, err := svc.SetStatus(ctx, coord, free.ID, classroom.StatusEnded); err != nil {
		t.Fatalf("coordenação encerra = %v", err)
	}
}

// T-03: a direção matricula, mas não monta a turma.
func TestDirectorEnrollsButDoesNotOrganize(t *testing.T) {
	svc, ana := newSvc(t)
	ctx := context.Background()
	c := create(t, svc, ana, "8º A", "")
	st, err := svc.CreateStudent(ctx, dir, classes.StudentInput{Name: "Lia Souza"})
	if err != nil {
		t.Fatal(err)
	}
	res, err := svc.EnrollStudents(ctx, dir, c.ID, []string{st.ID})
	if err != nil || len(res) != 1 || res[0].Outcome != classes.EnrollOK {
		t.Fatalf("direção matriculando = %+v, %v", res, err)
	}
	name := "Z"
	if _, err := svc.Update(ctx, dir, c.ID, classes.UpdateInput{Name: &name}); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("direção editando turma = %v", err)
	}
	if _, err := svc.Create(ctx, dir, classes.CreateInput{Name: "Q"}); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("direção criando turma = %v", err)
	}
}

// T-04: excluir só turma sem dados, e só pela administração.
func TestDeleteOnlyEmptyClass(t *testing.T) {
	svc, ana := newSvc(t)
	ctx := context.Background()
	empty := create(t, svc, ana, "Vazia", "")
	if err := svc.Delete(ctx, admin, empty.ID); err != nil {
		t.Fatalf("excluir vazia = %v", err)
	}
	full := create(t, svc, ana, "Cheia", "")
	enroll(t, svc, full.ID, "Maria")
	if err := svc.Delete(ctx, admin, full.ID); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("excluir com matrícula = %v, quer conflict", err)
	}
	// Arquivar resolve.
	if _, err := svc.SetStatus(ctx, admin, full.ID, classroom.StatusArchived); err != nil {
		t.Fatal(err)
	}
}

func TestOtherProfessorCannotAccess(t *testing.T) {
	svc, ana := newSvc(t)
	c := create(t, svc, ana, "Turma Ana", "")
	bruno := lessonplan.Actor{UserID: "usr_bruno", Name: "Bruno", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	if _, err := svc.Get(context.Background(), bruno, c.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("bruno não deveria ver: %v", err)
	}
}

func TestUpsertAndListAttendance(t *testing.T) {
	svc, ana := newSvc(t)
	ctx := context.Background()
	class := create(t, svc, ana, "9º A", "")
	stuID := enroll(t, svc, class.ID, "Maria")
	session, err := svc.UpsertAttendance(ctx, ana, class.ID, classes.AttendanceInput{
		Date: "2026-07-30", Marks: []attendance.Mark{{StudentID: stuID, Present: true}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if session.Date != "2026-07-30" {
		t.Fatalf("sessão = %+v", session)
	}
	items, err := svc.ListAttendance(ctx, ana, class.ID)
	if err != nil || len(items) != 1 {
		t.Fatalf("ListAttendance() = %+v, %v", items, err)
	}
}

// A chamada só aceita aluno com matrícula ativa na turma: o transferido sai.
func TestAttendanceFollowsEnrollment(t *testing.T) {
	svc, ana := newSvc(t)
	ctx := context.Background()
	a := create(t, svc, ana, "9º A", "")
	b := create(t, svc, ana, "9º B", "")
	stu := enroll(t, svc, a.ID, "Maria")
	e, err := svc.ActiveEnrollmentIn(ctx, admin, a.ID, stu)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Transfer(ctx, admin, e.ID, b.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UpsertAttendance(ctx, ana, a.ID, classes.AttendanceInput{Date: "2026-07-30",
		Marks: []attendance.Mark{{StudentID: stu, Present: true}}}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("chamada do transferido na turma antiga = %v", err)
	}
	if _, err := svc.UpsertAttendance(ctx, ana, b.ID, classes.AttendanceInput{Date: "2026-07-30",
		Marks: []attendance.Mark{{StudentID: stu, Present: true}}}); err != nil {
		t.Fatalf("chamada na turma nova = %v", err)
	}
}

func TestUpsertAttendanceRejectsUnknownStudent(t *testing.T) {
	svc, ana := newSvc(t)
	class := create(t, svc, ana, "9º A", "")
	_, err := svc.UpsertAttendance(context.Background(), ana, class.ID, classes.AttendanceInput{
		Date: "2026-07-30", Marks: []attendance.Mark{{StudentID: "stu_fantasma", Present: true}},
	})
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("esperava validation, veio %v", err)
	}
}

func TestCoordinatorListsTenantClasses(t *testing.T) {
	svc, ana := newSvc(t)
	ctx := context.Background()
	create(t, svc, ana, "9º A", "")
	list, err := svc.List(ctx, coord)
	if err != nil || len(list) != 1 {
		t.Fatalf("List(coord) = %+v, %v", list, err)
	}
	got, err := svc.Get(ctx, coord, list[0].ID)
	if err != nil || got.Name != "9º A" {
		t.Fatalf("Get(coord) = %+v, %v", got, err)
	}
}

func TestUpdateClass(t *testing.T) {
	svc, ana := newSvc(t)
	c := create(t, svc, ana, "9º A", "Matemática")
	name, grade, subject := "9º B", "9º ano EF", "História"
	updated, err := svc.Update(context.Background(), admin, c.ID, classes.UpdateInput{Name: &name, Grade: &grade, Subject: &subject})
	if err != nil || updated.Name != name || updated.Grade != grade || updated.SubjectLabel() != subject {
		t.Fatalf("Update() = %+v, %v", updated, err)
	}
}

func TestUpdateRejectsEmptyName(t *testing.T) {
	svc, ana := newSvc(t)
	c := create(t, svc, ana, "Turma", "")
	empty := "  "
	if _, err := svc.Update(context.Background(), admin, c.ID, classes.UpdateInput{Name: &empty}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Update() = %v", err)
	}
}

func TestCoordinatorCannotDoAttendance(t *testing.T) {
	svc, ana := newSvc(t)
	c := create(t, svc, ana, "Turma", "")
	_, err := svc.UpsertAttendance(context.Background(), coord, c.ID, classes.AttendanceInput{Date: "2026-07-30"})
	if lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("chamada pela coordenação = %v", err)
	}
}

func TestUpsertAttendanceUpdatesExistingSession(t *testing.T) {
	svc, ana := newSvc(t)
	ctx := context.Background()
	class := create(t, svc, ana, "9º A", "")
	stuID := enroll(t, svc, class.ID, "Maria")
	in := classes.AttendanceInput{Date: "2026-07-30", Marks: []attendance.Mark{{StudentID: stuID, Present: true}}}
	first, err := svc.UpsertAttendance(ctx, ana, class.ID, in)
	if err != nil {
		t.Fatal(err)
	}
	in.Marks[0].Present = false
	second, err := svc.UpsertAttendance(ctx, ana, class.ID, in)
	if err != nil {
		t.Fatal(err)
	}
	if second.ID != first.ID || second.Marks[0].Present {
		t.Fatalf("upsert deveria reutilizar sessão: first=%+v second=%+v", first, second)
	}
}

func TestAddStudentValidation(t *testing.T) {
	svc, ana := newSvc(t)
	ctx := context.Background()
	c := create(t, svc, ana, "Turma", "")
	if _, err := svc.AddStudent(ctx, admin, c.ID, classes.AddStudentInput{Name: "  "}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("nome vazio = %v", err)
	}
	if _, err := svc.AddStudent(ctx, admin, c.ID, classes.AddStudentInput{Name: "Ana", Email: "invalido"}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("e-mail inválido = %v", err)
	}
}

func TestCreateRejectsEmptyName(t *testing.T) {
	svc, _ := newSvc(t)
	if _, err := svc.Create(context.Background(), admin, classes.CreateInput{Name: "  "}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Create() = %v", err)
	}
}

func TestListAttendanceWithoutRepo(t *testing.T) {
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	svc := classes.New(classRepoOnly{memrepo.New()}, clock, &sys.SeqIDGen{}, nil)
	ana := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	ctx := context.Background()
	c := create(t, svc, ana, "Turma", "")
	if _, err := svc.ListAttendance(ctx, ana, c.ID); lessonplan.CodeOf(err) != lessonplan.CodeInternal {
		t.Fatalf("ListAttendance() = %v", err)
	}
	if _, err := svc.UpsertAttendance(ctx, ana, c.ID, classes.AttendanceInput{Date: "2026-07-30"}); lessonplan.CodeOf(err) != lessonplan.CodeInternal {
		t.Fatalf("UpsertAttendance() = %v", err)
	}
}

type classRepoOnly struct{ inner *memrepo.Repo }

func (c classRepoOnly) InsertClass(ctx context.Context, class *classroom.Class) error {
	return c.inner.InsertClass(ctx, class)
}
func (c classRepoOnly) UpdateClass(ctx context.Context, class *classroom.Class) error {
	return c.inner.UpdateClass(ctx, class)
}
func (c classRepoOnly) FindClassByID(ctx context.Context, tenantID, id string) (*classroom.Class, error) {
	return c.inner.FindClassByID(ctx, tenantID, id)
}
func (c classRepoOnly) ListClasses(ctx context.Context, tenantID, ownerID string) ([]*classroom.Class, error) {
	return c.inner.ListClasses(ctx, tenantID, ownerID)
}
func (c classRepoOnly) DeleteClass(ctx context.Context, tenantID, id string) error {
	return c.inner.DeleteClass(ctx, tenantID, id)
}

func TestUpsertAttendanceInvalidDate(t *testing.T) {
	svc, ana := newSvc(t)
	c := create(t, svc, ana, "Turma", "")
	if _, err := svc.UpsertAttendance(context.Background(), ana, c.ID, classes.AttendanceInput{Date: "invalid"}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("UpsertAttendance() = %v", err)
	}
}

func TestInvalidActorOnAllMethods(t *testing.T) {
	svc, ana := newSvc(t)
	ctx := context.Background()
	c := create(t, svc, ana, "Turma", "")
	bad := lessonplan.Actor{TenantID: "sch_a", Role: lessonplan.RoleAdmin}
	name := "X"
	tests := []struct {
		name string
		run  func() error
	}{
		{"Create", func() error { _, err := svc.Create(ctx, bad, classes.CreateInput{Name: "X"}); return err }},
		{"List", func() error { _, err := svc.List(ctx, bad); return err }},
		{"Get", func() error { _, err := svc.Get(ctx, bad, c.ID); return err }},
		{"Update", func() error { _, err := svc.Update(ctx, bad, c.ID, classes.UpdateInput{Name: &name}); return err }},
		{"Delete", func() error { return svc.Delete(ctx, bad, c.ID) }},
		{"AddStudent", func() error { _, err := svc.AddStudent(ctx, bad, c.ID, classes.AddStudentInput{Name: "A"}); return err }},
		{"CreateStudent", func() error { _, err := svc.CreateStudent(ctx, bad, classes.StudentInput{Name: "A"}); return err }},
		{"UpsertAttendance", func() error {
			_, err := svc.UpsertAttendance(ctx, bad, c.ID, classes.AttendanceInput{Date: "2026-07-30"})
			return err
		}},
		{"ListAttendance", func() error { _, err := svc.ListAttendance(ctx, bad, c.ID); return err }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if lessonplan.CodeOf(tt.run()) != lessonplan.CodeValidation {
				t.Fatalf("esperava validation")
			}
		})
	}
}

// T-09 (serviço): o aluno vê só as turmas das matrículas ativas.
func TestStudentListsOnlyEnrolledClasses(t *testing.T) {
	svc, ana := newSvc(t)
	ctx := context.Background()
	c1 := create(t, svc, ana, "9º A", "")
	bruno := lessonplan.Actor{UserID: "usr_bruno", Name: "Bruno", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	c2 := create(t, svc, bruno, "8º B", "")
	stuID := enroll(t, svc, c1.ID, "Maria")
	enroll(t, svc, c2.ID, "Pedro")

	stu := lessonplan.Actor{UserID: stuID, Name: "Maria", Role: lessonplan.RoleStudent, TenantID: "sch_a"}
	list, err := svc.List(ctx, stu)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != c1.ID {
		t.Fatalf("aluno deveria ver só turma matriculada: %+v", list)
	}
	if _, err := svc.Get(ctx, stu, c2.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("Get não matriculado = %v, quer not_found", err)
	}
	ids, err := svc.EnrolledClassIDs(ctx, "sch_a", stuID)
	if err != nil || len(ids) != 1 || ids[0] != c1.ID {
		t.Fatalf("EnrolledClassIDs = %v, %v", ids, err)
	}
	// Encerrada por correção: some da turma e do aluno.
	e, err := svc.ActiveEnrollmentIn(ctx, admin, c1.ID, stuID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.EndEnrollment(ctx, admin, e.ID, student.ReasonCorrection); err != nil {
		t.Fatal(err)
	}
	if ids, _ := svc.EnrolledClassIDs(ctx, "sch_a", stuID); len(ids) != 0 {
		t.Fatalf("depois de encerrar: %v", ids)
	}
	got, _ := svc.Get(ctx, admin, c1.ID)
	if len(got.Students) != 0 {
		t.Fatalf("aluno encerrado continua na turma: %+v", got.Students)
	}
}

func TestUpdateSchedule(t *testing.T) {
	svc, ana := newSvc(t)
	ctx := context.Background()
	c := create(t, svc, ana, "5º C", "Matemática")
	days, start := []int{2, 4}, "13:00"
	if _, err := svc.Update(ctx, admin, c.ID, classes.UpdateInput{Weekdays: &days, StartTime: &start}); err != nil {
		t.Fatal(err)
	}
	name := "5º C (tarde)"
	got, err := svc.Update(ctx, admin, c.ID, classes.UpdateInput{Name: &name})
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != name || len(got.Weekdays) != 2 || got.Weekdays[0] != 2 || got.LessonStart() != "13:00" {
		t.Fatalf("turma = %+v", got)
	}
	again, _ := svc.Get(ctx, ana, c.ID)
	if len(again.Weekdays) != 2 || again.StartTime != "13:00" {
		t.Fatalf("grade não persistiu: %v %q", again.Weekdays, again.StartTime)
	}
}
