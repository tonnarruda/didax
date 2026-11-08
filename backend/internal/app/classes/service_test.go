package classes_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/classes"
	"github.com/tonnarruda/didax/backend/internal/domain/attendance"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// SPEC-017: turma é cadastro da escola, gerido pela coordenação.

var (
	ana   = lessonplan.Actor{UserID: "usr_ana", Name: "Ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	bruno = lessonplan.Actor{UserID: "usr_bruno", Name: "Bruno", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	coord = lessonplan.Actor{UserID: "usr_coord", Name: "Célia", Role: lessonplan.RoleCoordinator, TenantID: "sch_a"}
	admin = lessonplan.Actor{UserID: "usr_adm", Name: "Diretora", Role: lessonplan.RoleAdmin, TenantID: "sch_a"}
)

type fakeProvisioner struct {
	repo  *memrepo.Repo
	calls int
}

// ReissueAccess e ProvisionProfessor imitam o backoffice (regras reais em httpapi).
func (f *fakeProvisioner) ReissueAccess(_ context.Context, _ lessonplan.Actor, userID string) (*classes.StudentInvite, error) {
	f.calls++
	return &classes.StudentInvite{Login: userID, Token: "tok", ExpiresAt: time.Now().Add(time.Hour)}, nil
}

func (f *fakeProvisioner) ProvisionProfessor(_ context.Context, _ lessonplan.Actor, name, _, username string) (*classes.StudentInvite, error) {
	f.calls++
	return &classes.StudentInvite{Login: username, Name: name, Token: "tok", ExpiresAt: time.Now().Add(time.Hour)}, nil
}

// ProvisionStudent imita o backoffice: cria o usuário e matricula na turma.
func (f *fakeProvisioner) ProvisionStudent(ctx context.Context, actor lessonplan.Actor, classID, name, email, username string) (*classes.StudentInvite, error) {
	f.calls++
	if strings.TrimSpace(name) == "" {
		return nil, lessonplan.Invalid("nome é obrigatório")
	}
	id := "stu_novo"
	_ = f.repo.InsertUser(ctx, &identity.User{ID: id, Username: "novo.aluno", Name: name, Role: lessonplan.RoleStudent, TenantID: actor.TenantID, Status: identity.StatusPending, ClassIDs: []string{classID}})
	c, _ := f.repo.FindClassByID(ctx, actor.TenantID, classID)
	_, _ = c.AddStudent(id, name, email, time.Now())
	_ = f.repo.UpdateClass(ctx, c)
	return &classes.StudentInvite{Login: "novo.aluno", Name: name, Token: "tok", ExpiresAt: time.Now().Add(time.Hour)}, nil
}

type env struct {
	svc  *classes.Service
	repo *memrepo.Repo
	prov *fakeProvisioner
}

func newEnv(t *testing.T) env {
	t.Helper()
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	prov := &fakeProvisioner{repo: repo}
	svc := classes.New(repo, clock, &sys.SeqIDGen{}, nil).SetSchoolAdmin(repo, prov)
	ctx := context.Background()
	for _, u := range []identity.User{
		{ID: "usr_ana", Email: "ana@x.com", Name: "Ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"},
		{ID: "usr_bruno", Email: "bruno@x.com", Name: "Bruno", Role: lessonplan.RoleProfessor, TenantID: "sch_a"},
		{ID: "usr_adm", Email: "adm@x.com", Name: "Diretora", Role: lessonplan.RoleAdmin, TenantID: "sch_a"},
		{ID: "usr_off", Email: "off@x.com", Name: "Desligado", Role: lessonplan.RoleProfessor, TenantID: "sch_a", Status: identity.StatusDisabled},
		{ID: "usr_outra", Email: "outra@x.com", Name: "Outra Escola", Role: lessonplan.RoleProfessor, TenantID: "sch_b"},
		{ID: "stu_maria", Username: "maria.9a", Name: "Maria", Role: lessonplan.RoleStudent, TenantID: "sch_a"},
		{ID: "stu_pedro", Username: "pedro.9a", Name: "Pedro", Role: lessonplan.RoleStudent, TenantID: "sch_a"},
		{ID: "stu_fora", Username: "fora.9a", Name: "Fora", Role: lessonplan.RoleStudent, TenantID: "sch_b"},
	} {
		u := u
		if err := repo.InsertUser(ctx, &u); err != nil {
			t.Fatal(err)
		}
	}
	return env{svc: svc, repo: repo, prov: prov}
}

func (e env) classIDs(t *testing.T, userID string) []string {
	t.Helper()
	u, err := e.repo.FindUserByID(context.Background(), userID)
	if err != nil {
		t.Fatal(err)
	}
	return u.ClassIDs
}

func (e env) newClass(t *testing.T, name, owner string) *classroom.Class {
	t.Helper()
	c, err := e.svc.Create(context.Background(), coord, classes.CreateInput{Name: name, Grade: "9º ano", Subject: "Matemática", OwnerID: owner})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func has(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// TU-01, TU-02: coordenação cria com professor responsável; ClassIDs sincroniza.
func TestCoordinationCreatesClassWithOwner(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	c := e.newClass(t, "9º A", "usr_ana")
	if c.OwnerID != "usr_ana" || c.TenantID != "sch_a" {
		t.Fatalf("turma = %+v", c)
	}
	if !has(e.classIDs(t, "usr_ana"), c.ID) {
		t.Fatal("professor responsável não recebeu a turma em ClassIDs")
	}
	// Administrador também pode, e o responsável pode ser administrador.
	if _, err := e.svc.Create(ctx, admin, classes.CreateInput{Name: "8º B", OwnerID: "usr_adm"}); err != nil {
		t.Fatalf("administrador = %v", err)
	}
	// A professora vê a turma dela; o coordenador vê todas.
	mine, _ := e.svc.List(ctx, ana)
	if len(mine) != 1 || mine[0].ID != c.ID {
		t.Fatalf("professora vê = %+v", mine)
	}
	all, _ := e.svc.List(ctx, coord)
	if len(all) != 2 {
		t.Fatalf("coordenação vê = %d", len(all))
	}
}

// TU-02: responsável inválido.
func TestCreateRejectsInvalidOwner(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	cases := map[string]string{
		"":          "escolha o professor responsável",
		"usr_nao":   "não encontrado",
		"usr_outra": "não encontrado",
		"stu_maria": "precisa ser professor",
		"usr_off":   "desativado",
	}
	for owner, want := range cases {
		_, err := e.svc.Create(ctx, coord, classes.CreateInput{Name: "X", OwnerID: owner})
		if lessonplan.CodeOf(err) != lessonplan.CodeValidation || !strings.Contains(err.Error(), want) {
			t.Errorf("owner %q = %v, quer %q", owner, err, want)
		}
	}
	if _, err := e.svc.Create(ctx, coord, classes.CreateInput{Name: "  ", OwnerID: "usr_ana"}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("nome vazio = %v", err)
	}
	if list, _ := e.svc.List(ctx, coord); len(list) != 0 {
		t.Fatalf("gravou turma inválida: %d", len(list))
	}
}

// TU-01: professor e aluno não gerenciam turmas.
func TestProfessorCannotManageClasses(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	c := e.newClass(t, "9º A", "usr_ana")
	name := "Outro nome"
	stu := lessonplan.Actor{UserID: "stu_maria", Name: "Maria", Role: lessonplan.RoleStudent, TenantID: "sch_a"}
	for _, actor := range []lessonplan.Actor{ana, stu} {
		ops := map[string]func() error{
			"Create": func() error {
				_, err := e.svc.Create(ctx, actor, classes.CreateInput{Name: "X", OwnerID: "usr_ana"})
				return err
			},
			"Update": func() error { _, err := e.svc.Update(ctx, actor, c.ID, classes.UpdateInput{Name: &name}); return err },
			"Delete": func() error { return e.svc.Delete(ctx, actor, c.ID) },
			"AddStudent": func() error {
				_, _, err := e.svc.AddStudent(ctx, actor, c.ID, classes.AddStudentInput{UserID: "stu_maria"})
				return err
			},
			"RemoveStudent": func() error { _, err := e.svc.RemoveStudent(ctx, actor, c.ID, "stu_x"); return err },
			"People":        func() error { _, err := e.svc.People(ctx, actor, lessonplan.RoleStudent); return err },
		}
		for op, run := range ops {
			err := run()
			if lessonplan.CodeOf(err) != lessonplan.CodeForbidden || !strings.Contains(err.Error(), "coordenação") {
				t.Errorf("%s como %s = %v, quer forbidden", op, actor.Role, err)
			}
		}
	}
}

// TU-03: editar e trocar o responsável move ClassIDs.
func TestUpdateRenamesAndChangesOwner(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	c := e.newClass(t, "9º A", "usr_ana")
	name, owner := "9º A (manhã)", "usr_bruno"
	got, err := e.svc.Update(ctx, coord, c.ID, classes.UpdateInput{Name: &name, OwnerID: &owner})
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != name || got.OwnerID != "usr_bruno" {
		t.Fatalf("editada = %+v", got)
	}
	if has(e.classIDs(t, "usr_ana"), c.ID) || !has(e.classIDs(t, "usr_bruno"), c.ID) {
		t.Fatalf("ClassIDs: ana=%v bruno=%v", e.classIDs(t, "usr_ana"), e.classIDs(t, "usr_bruno"))
	}
	if list, _ := e.svc.List(ctx, ana); len(list) != 0 {
		t.Fatal("professora antiga ainda vê a turma")
	}
	bad := "stu_maria"
	if _, err := e.svc.Update(ctx, coord, c.ID, classes.UpdateInput{OwnerID: &bad}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("responsável aluno = %v", err)
	}
	empty := ""
	if _, err := e.svc.Update(ctx, coord, c.ID, classes.UpdateInput{Name: &empty}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("nome vazio = %v", err)
	}
}

// TU-05: matricular aluno existente nos dois lados; repetido é conflito.
func TestEnrollExistingStudent(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	c := e.newClass(t, "9º A", "usr_ana")
	got, inv, err := e.svc.AddStudent(ctx, coord, c.ID, classes.AddStudentInput{UserID: "stu_maria"})
	if err != nil || inv != nil {
		t.Fatalf("matrícula = %v %v", err, inv)
	}
	if !got.HasStudent("stu_maria") || !has(e.classIDs(t, "stu_maria"), c.ID) {
		t.Fatal("matrícula não gravou nos dois lados")
	}
	if _, _, err := e.svc.AddStudent(ctx, coord, c.ID, classes.AddStudentInput{UserID: "stu_maria"}); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("repetida = %v", err)
	}
	for _, id := range []string{"stu_fora", "usr_bruno", "nao_existe"} {
		if _, _, err := e.svc.AddStudent(ctx, coord, c.ID, classes.AddStudentInput{UserID: id}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
			t.Errorf("matricular %s = %v", id, err)
		}
	}
	// O aluno matriculado enxerga a turma.
	maria := lessonplan.Actor{UserID: "stu_maria", Name: "Maria", Role: lessonplan.RoleStudent, TenantID: "sch_a"}
	if list, _ := e.svc.List(ctx, maria); len(list) != 1 {
		t.Fatalf("aluna vê %d turmas", len(list))
	}
}

// TU-05: aluno novo nasce com login e convite.
func TestEnrollNewStudentProvisionsLogin(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	c := e.newClass(t, "9º A", "usr_ana")
	got, inv, err := e.svc.AddStudent(ctx, coord, c.ID, classes.AddStudentInput{Name: "Novo Aluno"})
	if err != nil {
		t.Fatal(err)
	}
	if inv == nil || inv.Login != "novo.aluno" || inv.Token == "" {
		t.Fatalf("convite = %+v", inv)
	}
	if !got.HasStudent("stu_novo") {
		t.Fatal("turma devolvida sem o aluno novo")
	}
	if _, _, err := e.svc.AddStudent(ctx, coord, c.ID, classes.AddStudentInput{Name: " "}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("nome vazio = %v", err)
	}
	// Sem provisionamento configurado, não cria aluno sem conta.
	noProv := classes.New(e.repo, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil).SetSchoolAdmin(e.repo, nil)
	if _, _, err := noProv.AddStudent(ctx, coord, c.ID, classes.AddStudentInput{Name: "X"}); lessonplan.CodeOf(err) != lessonplan.CodeInternal {
		t.Fatalf("sem provisionamento = %v", err)
	}
}

// TU-06: remover da turma nos dois lados; a conta continua.
func TestRemoveStudentBothSides(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	c := e.newClass(t, "9º A", "usr_ana")
	_, _, _ = e.svc.AddStudent(ctx, coord, c.ID, classes.AddStudentInput{UserID: "stu_maria"})
	got, err := e.svc.RemoveStudent(ctx, coord, c.ID, "stu_maria")
	if err != nil {
		t.Fatal(err)
	}
	if got.HasStudent("stu_maria") || has(e.classIDs(t, "stu_maria"), c.ID) {
		t.Fatal("remoção não limpou os dois lados")
	}
	if _, err := e.repo.FindUserByID(ctx, "stu_maria"); err != nil {
		t.Fatal("a conta do aluno não pode sumir")
	}
	if _, err := e.svc.RemoveStudent(ctx, coord, c.ID, "stu_inexistente"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("aluno fora da turma = %v", err)
	}
}

// TU-04: só exclui turma vazia.
func TestDeleteOnlyEmptyClass(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	c := e.newClass(t, "9º A", "usr_ana")
	_, _, _ = e.svc.AddStudent(ctx, coord, c.ID, classes.AddStudentInput{UserID: "stu_maria"})
	if err := e.svc.Delete(ctx, coord, c.ID); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("excluir com alunos = %v", err)
	}
	_, _ = e.svc.RemoveStudent(ctx, coord, c.ID, "stu_maria")
	if err := e.svc.Delete(ctx, coord, c.ID); err != nil {
		t.Fatal(err)
	}
	if has(e.classIDs(t, "usr_ana"), c.ID) {
		t.Fatal("ClassIDs do professor ficou com turma excluída")
	}
	if _, err := e.svc.Get(ctx, coord, c.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("turma excluída = %v", err)
	}
}

// TU-07: seletores da coordenação.
func TestPeople(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	profs, err := e.svc.People(ctx, coord, lessonplan.RoleProfessor)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, p := range profs {
		names = append(names, p.Name)
	}
	if strings.Join(names, ",") != "Ana,Bruno,Diretora" {
		t.Fatalf("professores = %v (sem desativado, sem outra escola)", names)
	}
	stus, _ := e.svc.People(ctx, coord, lessonplan.RoleStudent)
	if len(stus) != 2 || stus[0].Login != "maria.9a" {
		t.Fatalf("alunos = %+v", stus)
	}
}

// Isolamento: outro professor e outra escola não veem a turma.
func TestOtherProfessorAndSchoolCannotSee(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	c := e.newClass(t, "9º A", "usr_ana")
	if _, err := e.svc.Get(ctx, bruno, c.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("outro professor = %v", err)
	}
	other := lessonplan.Actor{UserID: "usr_x", Name: "X", Role: lessonplan.RoleCoordinator, TenantID: "sch_b"}
	if _, err := e.svc.Get(ctx, other, c.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("outra escola = %v", err)
	}
	if _, _, err := e.svc.AddStudent(ctx, other, c.ID, classes.AddStudentInput{UserID: "stu_fora"}); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("coordenação de outra escola matriculando = %v", err)
	}
}

// Frequência continua com o professor responsável.
func TestAttendanceByOwner(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	c := e.newClass(t, "9º A", "usr_ana")
	_, _, _ = e.svc.AddStudent(ctx, coord, c.ID, classes.AddStudentInput{UserID: "stu_maria"})
	in := classes.AttendanceInput{Date: "2026-07-30", Marks: []attendance.Mark{{StudentID: "stu_maria", Present: true}}}
	first, err := e.svc.UpsertAttendance(ctx, ana, c.ID, in)
	if err != nil {
		t.Fatal(err)
	}
	in.Marks[0].Present = false
	second, err := e.svc.UpsertAttendance(ctx, ana, c.ID, in)
	if err != nil || second.ID != first.ID || second.Marks[0].Present {
		t.Fatalf("upsert = %+v %v", second, err)
	}
	items, err := e.svc.ListAttendance(ctx, ana, c.ID)
	if err != nil || len(items) != 1 {
		t.Fatalf("ListAttendance = %+v %v", items, err)
	}
	if _, err := e.svc.UpsertAttendance(ctx, ana, c.ID, classes.AttendanceInput{Date: "2026-07-30", Marks: []attendance.Mark{{StudentID: "stu_fantasma", Present: true}}}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("aluno desconhecido = %v", err)
	}
	if _, err := e.svc.UpsertAttendance(ctx, ana, c.ID, classes.AttendanceInput{Date: "invalida"}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("data inválida = %v", err)
	}
}

func TestAttendanceWithoutRepo(t *testing.T) {
	repo := memrepo.New()
	svc := classes.New(classRepoOnly{repo}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil)
	ctx := context.Background()
	c, _ := classroom.New("cls_1", "sch_a", "usr_ana", "Turma", "", "", time.Now())
	_ = repo.InsertClass(ctx, c)
	if _, err := svc.ListAttendance(ctx, ana, c.ID); lessonplan.CodeOf(err) != lessonplan.CodeInternal {
		t.Fatalf("ListAttendance = %v", err)
	}
	if _, err := svc.UpsertAttendance(ctx, ana, c.ID, classes.AttendanceInput{Date: "2026-07-30"}); lessonplan.CodeOf(err) != lessonplan.CodeInternal {
		t.Fatalf("UpsertAttendance = %v", err)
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

func TestInvalidActorOnAllMethods(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	c := e.newClass(t, "Turma", "usr_ana")
	bad := lessonplan.Actor{TenantID: "sch_a", Role: lessonplan.RoleCoordinator}
	name := "X"
	tests := map[string]func() error{
		"Create": func() error { _, err := e.svc.Create(ctx, bad, classes.CreateInput{Name: "X"}); return err },
		"List":   func() error { _, err := e.svc.List(ctx, bad); return err },
		"Get":    func() error { _, err := e.svc.Get(ctx, bad, c.ID); return err },
		"Update": func() error { _, err := e.svc.Update(ctx, bad, c.ID, classes.UpdateInput{Name: &name}); return err },
		"Delete": func() error { return e.svc.Delete(ctx, bad, c.ID) },
		"AddStudent": func() error {
			_, _, err := e.svc.AddStudent(ctx, bad, c.ID, classes.AddStudentInput{Name: "A"})
			return err
		},
		"RemoveStudent": func() error { _, err := e.svc.RemoveStudent(ctx, bad, c.ID, "stu_x"); return err },
		"People":        func() error { _, err := e.svc.People(ctx, bad, lessonplan.RoleStudent); return err },
		"UpsertAttendance": func() error {
			_, err := e.svc.UpsertAttendance(ctx, bad, c.ID, classes.AttendanceInput{Date: "2026-07-30"})
			return err
		},
		"ListAttendance": func() error { _, err := e.svc.ListAttendance(ctx, bad, c.ID); return err },
	}
	for name, run := range tests {
		if lessonplan.CodeOf(run()) != lessonplan.CodeValidation {
			t.Errorf("%s: esperava validation", name)
		}
	}
}

// BACKLOG P0-1: aluno vê só a própria presença, nunca a dos colegas.
func TestStudentSeesOnlyOwnAttendance(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	c := e.newClass(t, "9º A", "usr_ana")
	_, _, _ = e.svc.AddStudent(ctx, coord, c.ID, classes.AddStudentInput{UserID: "stu_maria"})
	_, _, _ = e.svc.AddStudent(ctx, coord, c.ID, classes.AddStudentInput{UserID: "stu_pedro"})
	for _, day := range []string{"2026-07-29", "2026-07-30"} {
		if _, err := e.svc.UpsertAttendance(ctx, ana, c.ID, classes.AttendanceInput{Date: day, Marks: []attendance.Mark{
			{StudentID: "stu_maria", Present: day == "2026-07-30"},
			{StudentID: "stu_pedro", Present: false},
		}}); err != nil {
			t.Fatal(err)
		}
	}
	maria := lessonplan.Actor{UserID: "stu_maria", Name: "Maria", Role: lessonplan.RoleStudent, TenantID: "sch_a"}
	got, err := e.svc.ListAttendance(ctx, maria, c.ID)
	if err != nil || len(got) != 2 {
		t.Fatalf("aluna = %d sessões, %v", len(got), err)
	}
	for _, session := range got {
		if len(session.Marks) != 1 || session.Marks[0].StudentID != "stu_maria" {
			t.Fatalf("aluna viu marcações de colegas: %+v", session.Marks)
		}
	}
	// O professor continua vendo a turma toda, e a sessão gravada não foi alterada.
	full, _ := e.svc.ListAttendance(ctx, ana, c.ID)
	if len(full) != 2 || len(full[0].Marks) != 2 {
		t.Fatalf("professora = %+v", full)
	}
}
