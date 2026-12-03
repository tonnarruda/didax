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
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func newSvc(t *testing.T) (*classes.Service, lessonplan.Actor) {
	t.Helper()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	svc := classes.New(memrepo.New(), clock, &sys.SeqIDGen{}, nil)
	actor := lessonplan.Actor{
		UserID: "usr_ana", Name: "Ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a",
	}
	return svc, actor
}

func TestCreateListAddRemoveStudent(t *testing.T) {
	svc, ana := newSvc(t)
	ctx := context.Background()

	c, err := svc.Create(ctx, ana, classes.CreateInput{Name: "9º A", Grade: "9º ano", Subject: "Matemática"})
	if err != nil {
		t.Fatal(err)
	}
	if c.ID == "" || c.Name != "9º A" {
		t.Fatalf("turma = %+v", c)
	}

	list, err := svc.List(ctx, ana)
	if err != nil || len(list) != 1 {
		t.Fatalf("list = %v err=%v", list, err)
	}

	c, err = svc.AddStudent(ctx, ana, c.ID, classes.AddStudentInput{Name: "Maria", Email: "maria@escola.com"})
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Students) != 1 || c.Students[0].Name != "Maria" {
		t.Fatalf("students = %+v", c.Students)
	}

	got, err := svc.Get(ctx, ana, c.ID)
	if err != nil || len(got.Students) != 1 {
		t.Fatalf("get = %+v err=%v", got, err)
	}

	c, err = svc.RemoveStudent(ctx, ana, c.ID, c.Students[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Students) != 0 {
		t.Fatal("aluno deveria ter sido removido")
	}

	if err := svc.Delete(ctx, ana, c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Get(ctx, ana, c.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("quer not_found após delete, veio %v", err)
	}
}

func TestOtherProfessorCannotAccess(t *testing.T) {
	svc, ana := newSvc(t)
	ctx := context.Background()
	c, err := svc.Create(ctx, ana, classes.CreateInput{Name: "Turma Ana"})
	if err != nil {
		t.Fatal(err)
	}
	bruno := lessonplan.Actor{
		UserID: "usr_bruno", Name: "Bruno", Role: lessonplan.RoleProfessor, TenantID: "sch_a",
	}
	if _, err := svc.Get(ctx, bruno, c.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("bruno não deveria ver: %v", err)
	}
}

func TestUpsertAndListAttendance(t *testing.T) {
	svc, actor := newSvc(t)
	ctx := context.Background()
	class, err := svc.Create(ctx, actor, classes.CreateInput{Name: "9º A"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = svc.AddStudent(ctx, actor, class.ID, classes.AddStudentInput{Name: "Maria"})
	if err != nil {
		t.Fatal(err)
	}
	stuID := class.Students[0].ID
	session, err := svc.UpsertAttendance(ctx, actor, class.ID, classes.AttendanceInput{
		Date: "2026-07-30", Marks: []attendance.Mark{{StudentID: stuID, Present: true}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if session.Date != "2026-07-30" {
		t.Fatalf("sessão = %+v", session)
	}
	items, err := svc.ListAttendance(ctx, actor, class.ID)
	if err != nil || len(items) != 1 {
		t.Fatalf("ListAttendance() = %+v, %v", items, err)
	}
}

func TestUpsertAttendanceRejectsUnknownStudent(t *testing.T) {
	svc, actor := newSvc(t)
	ctx := context.Background()
	class, err := svc.Create(ctx, actor, classes.CreateInput{Name: "9º A"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.UpsertAttendance(ctx, actor, class.ID, classes.AttendanceInput{
		Date: "2026-07-30", Marks: []attendance.Mark{{StudentID: "stu_fantasma", Present: true}},
	})
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("esperava validation, veio %v", err)
	}
}

func TestCoordinatorCannotCreateClass(t *testing.T) {
	svc, _ := newSvc(t)
	coord := lessonplan.Actor{
		UserID: "usr_coord", Name: "Coord", Role: lessonplan.RoleCoordinator, TenantID: "sch_a",
	}
	_, err := svc.Create(context.Background(), coord, classes.CreateInput{Name: "X"})
	if lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("esperava forbidden, veio %v", err)
	}
}

func TestCoordinatorListsTenantClasses(t *testing.T) {
	svc, ana := newSvc(t)
	ctx := context.Background()
	if _, err := svc.Create(ctx, ana, classes.CreateInput{Name: "9º A"}); err != nil {
		t.Fatal(err)
	}
	coord := lessonplan.Actor{
		UserID: "usr_coord", Name: "Coord", Role: lessonplan.RoleCoordinator, TenantID: "sch_a",
	}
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
	svc, actor := newSvc(t)
	ctx := context.Background()
	c, err := svc.Create(ctx, actor, classes.CreateInput{Name: "9º A", Grade: "9º ano", Subject: "Matemática"})
	if err != nil {
		t.Fatal(err)
	}
	name := "9º B"
	grade := "9º ano EF"
	subject := "História"
	updated, err := svc.Update(ctx, actor, c.ID, classes.UpdateInput{Name: &name, Grade: &grade, Subject: &subject})
	if err != nil || updated.Name != name || updated.Grade != grade || updated.SubjectLabel() != subject {
		t.Fatalf("Update() = %+v, %v", updated, err)
	}
}

func TestUpdateRejectsEmptyName(t *testing.T) {
	svc, actor := newSvc(t)
	ctx := context.Background()
	c, err := svc.Create(ctx, actor, classes.CreateInput{Name: "Turma"})
	if err != nil {
		t.Fatal(err)
	}
	empty := "  "
	if _, err := svc.Update(ctx, actor, c.ID, classes.UpdateInput{Name: &empty}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Update() = %v", err)
	}
}

func TestCoordinatorCannotMutateClass(t *testing.T) {
	svc, ana := newSvc(t)
	ctx := context.Background()
	c, err := svc.Create(ctx, ana, classes.CreateInput{Name: "Turma"})
	if err != nil {
		t.Fatal(err)
	}
	coord := lessonplan.Actor{UserID: "usr_coord", Role: lessonplan.RoleCoordinator, TenantID: "sch_a"}
	name := "X"
	tests := []struct {
		name string
		run  func() error
	}{
		{"Update", func() error { _, err := svc.Update(ctx, coord, c.ID, classes.UpdateInput{Name: &name}); return err }},
		{"Delete", func() error { return svc.Delete(ctx, coord, c.ID) }},
		// AddStudent saiu da lista: a coordenação matricula e cria a conta do
		// aluno (pedido de 2026-11-30); ver TestEnroll* em accounts_test.go.
		{"RemoveStudent", func() error { _, err := svc.RemoveStudent(ctx, coord, c.ID, "stu_x"); return err }},
		{"UpsertAttendance", func() error {
			_, err := svc.UpsertAttendance(ctx, coord, c.ID, classes.AttendanceInput{Date: "2026-07-30"})
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if lessonplan.CodeOf(tt.run()) != lessonplan.CodeForbidden {
				t.Fatalf("%s deveria ser forbidden", tt.name)
			}
		})
	}
}

func TestUpsertAttendanceUpdatesExistingSession(t *testing.T) {
	svc, actor := newSvc(t)
	ctx := context.Background()
	class, err := svc.Create(ctx, actor, classes.CreateInput{Name: "9º A"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = svc.AddStudent(ctx, actor, class.ID, classes.AddStudentInput{Name: "Maria"})
	if err != nil {
		t.Fatal(err)
	}
	stuID := class.Students[0].ID
	in := classes.AttendanceInput{
		Date:  "2026-07-30",
		Marks: []attendance.Mark{{StudentID: stuID, Present: true}},
	}
	first, err := svc.UpsertAttendance(ctx, actor, class.ID, in)
	if err != nil {
		t.Fatal(err)
	}
	in.Marks[0].Present = false
	second, err := svc.UpsertAttendance(ctx, actor, class.ID, in)
	if err != nil {
		t.Fatal(err)
	}
	if second.ID != first.ID || second.Marks[0].Present {
		t.Fatalf("upsert deveria reutilizar sessão: first=%+v second=%+v", first, second)
	}
}

func TestRemoveStudentNotFound(t *testing.T) {
	svc, actor := newSvc(t)
	ctx := context.Background()
	c, err := svc.Create(ctx, actor, classes.CreateInput{Name: "Turma"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RemoveStudent(ctx, actor, c.ID, "stu_inexistente"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("RemoveStudent() = %v", err)
	}
}

func TestAddStudentValidation(t *testing.T) {
	svc, actor := newSvc(t)
	ctx := context.Background()
	c, err := svc.Create(ctx, actor, classes.CreateInput{Name: "Turma"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddStudent(ctx, actor, c.ID, classes.AddStudentInput{Name: "  "}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("nome vazio = %v", err)
	}
	if _, err := svc.AddStudent(ctx, actor, c.ID, classes.AddStudentInput{Name: "Ana", Email: "invalido"}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("e-mail inválido = %v", err)
	}
}

func TestInvalidActorRejected(t *testing.T) {
	svc, _ := newSvc(t)
	ctx := context.Background()
	bad := lessonplan.Actor{UserID: "", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	if _, err := svc.List(ctx, bad); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("List() = %v", err)
	}
}

func TestCreateRejectsEmptyName(t *testing.T) {
	svc, actor := newSvc(t)
	if _, err := svc.Create(context.Background(), actor, classes.CreateInput{Name: "  "}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Create() = %v", err)
	}
}

func TestListAttendanceWithoutRepo(t *testing.T) {
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	svc := classes.New(classRepoOnly{memrepo.New()}, clock, &sys.SeqIDGen{}, nil)
	actor := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	ctx := context.Background()
	c, err := svc.Create(ctx, actor, classes.CreateInput{Name: "Turma"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ListAttendance(ctx, actor, c.ID); lessonplan.CodeOf(err) != lessonplan.CodeInternal {
		t.Fatalf("ListAttendance() = %v", err)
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

func TestUpsertAttendanceWithoutRepo(t *testing.T) {
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	svc := classes.New(classRepoOnly{memrepo.New()}, clock, &sys.SeqIDGen{}, nil)
	actor := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	ctx := context.Background()
	c, err := svc.Create(ctx, actor, classes.CreateInput{Name: "Turma"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UpsertAttendance(ctx, actor, c.ID, classes.AttendanceInput{Date: "2026-07-30"}); lessonplan.CodeOf(err) != lessonplan.CodeInternal {
		t.Fatalf("UpsertAttendance() = %v", err)
	}
}

func TestUpsertAttendanceInvalidDate(t *testing.T) {
	svc, actor := newSvc(t)
	ctx := context.Background()
	c, err := svc.Create(ctx, actor, classes.CreateInput{Name: "Turma"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UpsertAttendance(ctx, actor, c.ID, classes.AttendanceInput{Date: "invalid"}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("UpsertAttendance() = %v", err)
	}
}

func TestInvalidActorOnAllMethods(t *testing.T) {
	svc, actor := newSvc(t)
	ctx := context.Background()
	c, err := svc.Create(ctx, actor, classes.CreateInput{Name: "Turma"})
	if err != nil {
		t.Fatal(err)
	}
	bad := lessonplan.Actor{TenantID: "sch_a", Role: lessonplan.RoleProfessor}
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
		{"RemoveStudent", func() error { _, err := svc.RemoveStudent(ctx, bad, c.ID, "stu_x"); return err }},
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

func TestStudentListsOnlyEnrolledClasses(t *testing.T) {
	svc, ana := newSvc(t)
	ctx := context.Background()

	c1, err := svc.Create(ctx, ana, classes.CreateInput{Name: "9º A"})
	if err != nil {
		t.Fatal(err)
	}
	bruno := lessonplan.Actor{UserID: "usr_bruno", Name: "Bruno", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	c2, err := svc.Create(ctx, bruno, classes.CreateInput{Name: "8º B"})
	if err != nil {
		t.Fatal(err)
	}
	c1, err = svc.AddStudent(ctx, ana, c1.ID, classes.AddStudentInput{Name: "Maria"})
	if err != nil {
		t.Fatal(err)
	}
	stuID := c1.Students[0].ID
	c2, err = svc.AddStudent(ctx, bruno, c2.ID, classes.AddStudentInput{Name: "Pedro"})
	if err != nil {
		t.Fatal(err)
	}
	_ = c2

	stu := lessonplan.Actor{UserID: stuID, Name: "Maria", Role: lessonplan.RoleStudent, TenantID: "sch_a"}
	list, err := svc.List(ctx, stu)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != c1.ID {
		t.Fatalf("aluno deveria ver só turma matriculada: %+v", list)
	}
	if _, err := svc.Get(ctx, stu, c1.ID); err != nil {
		t.Fatalf("Get matriculado = %v", err)
	}
	if _, err := svc.Get(ctx, stu, c2.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("Get não matriculado = %v, quer not_found", err)
	}
}

// REG-01: o vínculo da conta troca o ID da matrícula (A1). As faltas gravadas
// com o ID antigo precisam seguir o aluno; senão a tela assume presença e a
// próxima gravação apaga a falta.
func TestLinkStudentAccountKeepsAttendance(t *testing.T) {
	svc, actor := newSvc(t)
	ctx := context.Background()
	class, err := svc.Create(ctx, actor, classes.CreateInput{Name: "9º A"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = svc.AddStudent(ctx, actor, class.ID, classes.AddStudentInput{Name: "Maria", Email: "maria@escola.didax"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = svc.AddStudent(ctx, actor, class.ID, classes.AddStudentInput{Name: "João"})
	if err != nil {
		t.Fatal(err)
	}
	mariaOld, joao := class.Students[0].ID, class.Students[1].ID
	for _, date := range []string{"2026-07-28", "2026-07-29"} {
		if _, err := svc.UpsertAttendance(ctx, actor, class.ID, classes.AttendanceInput{
			Date: date, Marks: []attendance.Mark{{StudentID: mariaOld, Present: false}, {StudentID: joao, Present: false}},
		}); err != nil {
			t.Fatal(err)
		}
	}

	link := func() {
		t.Helper()
		if err := svc.LinkStudentAccount(ctx, actor.TenantID, "usr_maria", " Maria@Escola.didax "); err != nil {
			t.Fatal(err)
		}
	}
	link()
	link() // idempotente

	got, err := svc.Get(ctx, actor, class.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Students[0].ID != "usr_maria" || got.Students[1].ID != joao {
		t.Fatalf("alunos = %+v", got.Students)
	}
	sessions, err := svc.ListAttendance(ctx, actor, class.ID)
	if err != nil || len(sessions) != 2 {
		t.Fatalf("ListAttendance() = %+v, %v", sessions, err)
	}
	for _, s := range sessions {
		marks := map[string]attendance.Mark{}
		for _, m := range s.Marks {
			marks[m.StudentID] = m
		}
		if len(s.Marks) != 2 {
			t.Fatalf("%s: marcações = %+v", s.Date, s.Marks)
		}
		if m, ok := marks["usr_maria"]; !ok || m.Present {
			t.Fatalf("%s: falta da Maria perdida: %+v", s.Date, s.Marks)
		}
		if _, ok := marks[mariaOld]; ok {
			t.Fatalf("%s: ID antigo continua gravado: %+v", s.Date, s.Marks)
		}
		// Falsificação: a marcação de outro aluno não pode mudar.
		if m, ok := marks[joao]; !ok || m.Present {
			t.Fatalf("%s: marcação do João alterada: %+v", s.Date, s.Marks)
		}
	}
	// Regravar a chamada com o ID novo continua aceito.
	if _, err := svc.UpsertAttendance(ctx, actor, class.ID, classes.AttendanceInput{
		Date: "2026-07-29", Marks: []attendance.Mark{{StudentID: "usr_maria", Present: false}, {StudentID: joao, Present: true}},
	}); err != nil {
		t.Fatal(err)
	}
}

// FIX-2: sessão que já tem o ID novo descarta a marcação antiga, e a do ID
// novo prevalece.
func TestLinkStudentAccountDropsOldMarkWhenNewExists(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	svc := classes.New(repo, clock, &sys.SeqIDGen{}, nil)
	c, err := classroom.New("cls_x", "sch_a", "usr_ana", "9º A", "", "", clock.T)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.AddStudent("stu_maria", "Maria", "maria@escola.didax", clock.T); err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertClass(ctx, c); err != nil {
		t.Fatal(err)
	}
	session, err := attendance.New("att_1", "sch_a", "cls_x", "", "usr_ana", "2026-07-28", []attendance.Mark{
		{StudentID: "stu_maria", Present: false}, {StudentID: "usr_maria", Present: true},
	}, clock.T)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.UpsertAttendance(ctx, session); err != nil {
		t.Fatal(err)
	}

	if err := svc.LinkStudentAccount(ctx, "sch_a", "usr_maria", "maria@escola.didax"); err != nil {
		t.Fatal(err)
	}
	items, err := repo.ListAttendance(ctx, "sch_a", "cls_x")
	if err != nil || len(items) != 1 {
		t.Fatalf("ListAttendance() = %+v, %v", items, err)
	}
	marks := items[0].Marks
	if len(marks) != 1 || marks[0].StudentID != "usr_maria" || !marks[0].Present {
		t.Fatalf("marcações = %+v; quer só usr_maria presente", marks)
	}
}

// Se um relinker falha, a turma não é gravada: o próximo login refaz tudo.
// Na ordem inversa os registros ficariam presos a um ID fora da turma.
func TestLinkStudentAccountKeepsClassWhenRelinkerFails(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	var calls []string
	fail := true
	svc := classes.New(repo, clock, &sys.SeqIDGen{}, nil).
		OnStudentRelinked(func(_ context.Context, tenantID, classID, oldID, newID string) error {
			calls = append(calls, tenantID+"/"+classID+"/"+oldID+"->"+newID)
			if fail {
				return lessonplan.Internal("falha simulada", nil)
			}
			return nil
		})
	c, err := classroom.New("cls_x", "sch_a", "usr_ana", "9º A", "", "", clock.T)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.AddStudent("stu_maria", "Maria", "maria@escola.didax", clock.T); err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertClass(ctx, c); err != nil {
		t.Fatal(err)
	}

	if err := svc.LinkStudentAccount(ctx, "sch_a", "usr_maria", "maria@escola.didax"); err == nil {
		t.Fatal("LinkStudentAccount deveria propagar a falha do relinker")
	}
	got, _ := repo.FindClassByID(ctx, "sch_a", "cls_x")
	if !got.HasStudent("stu_maria") || got.HasStudent("usr_maria") {
		t.Fatalf("turma gravada apesar da falha: %+v", got.Students)
	}

	fail = false
	if err := svc.LinkStudentAccount(ctx, "sch_a", "usr_maria", "maria@escola.didax"); err != nil {
		t.Fatal(err)
	}
	got, _ = repo.FindClassByID(ctx, "sch_a", "cls_x")
	if !got.HasStudent("usr_maria") {
		t.Fatalf("segunda tentativa não vinculou: %+v", got.Students)
	}
	want := "sch_a/cls_x/stu_maria->usr_maria"
	if len(calls) != 2 || calls[0] != want || calls[1] != want {
		t.Fatalf("relinker chamado com %v", calls)
	}
}

func TestUpdateSchedule(t *testing.T) {
	svc, ana := newSvc(t)
	ctx := context.Background()
	c, err := svc.Create(ctx, ana, classes.CreateInput{Name: "5º C", Grade: "5º ano", Subject: "Matemática"})
	if err != nil {
		t.Fatal(err)
	}
	days, start := []int{2, 4}, "13:00"
	if _, err := svc.Update(ctx, ana, c.ID, classes.UpdateInput{Weekdays: &days, StartTime: &start}); err != nil {
		t.Fatal(err)
	}
	// Só o nome muda: a grade fica.
	name := "5º C (tarde)"
	got, err := svc.Update(ctx, ana, c.ID, classes.UpdateInput{Name: &name})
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
