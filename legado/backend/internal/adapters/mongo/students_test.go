package mongo_test

import (
	"context"
	"sync"
	"testing"

	mongoadapter "github.com/tonnarruda/didax/backend/internal/adapters/mongo"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// enrollRoster grava cadastro e matrícula ativa de cada aluno na turma
// (SPEC-025: a turma não guarda mais a lista; ela vem da matrícula). Aluno
// já cadastrado só ganha a matrícula.
func enrollRoster(t *testing.T, repo *mongoadapter.Repo, c *classroom.Class, list ...classroom.Student) {
	t.Helper()
	ctx := context.Background()
	for _, s := range list {
		if _, err := repo.FindStudent(ctx, c.TenantID, s.ID); err != nil {
			if err := repo.InsertStudent(ctx, &student.Student{ID: s.ID, TenantID: c.TenantID, Name: s.Name, Email: s.Email,
				Status: student.StatusActive, CreatedAt: t0, UpdatedAt: t0}); err != nil {
				t.Fatalf("cadastro %s: %v", s.ID, err)
			}
		}
		if err := repo.InsertEnrollment(ctx, &student.Enrollment{ID: "enr_" + c.ID + "_" + s.ID, TenantID: c.TenantID, StudentID: s.ID,
			ClassID: c.ID, SchoolYear: c.SchoolYear, Status: student.EnrollmentActive, StartedAt: t0}); err != nil {
			t.Fatalf("matrícula %s em %s: %v", s.ID, c.ID, err)
		}
	}
}

func newStudent(t *testing.T, id, name, code string) *student.Student {
	t.Helper()
	s, err := student.New(id, tenant, "usr_adm", student.Input{Name: name, RegistrationCode: code}, t0)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// T-06 / MT-02: duas matrículas ativas do mesmo aluno no mesmo ano, gravadas
// ao mesmo tempo, terminam com uma só; a outra recebe conflito.
func TestEnrollmentActivePerYearConcurrent(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	if err := repo.InsertStudent(ctx, newStudent(t, "stu_1", "Maria Clara", "")); err != nil {
		t.Fatal(err)
	}
	const n = 8
	var wg sync.WaitGroup
	errs := make([]error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			errs[i] = repo.InsertEnrollment(ctx, &student.Enrollment{ID: "enr_" + string(rune('a'+i)), TenantID: tenant, StudentID: "stu_1",
				ClassID: "cls_" + string(rune('a'+i)), SchoolYear: 2026, Status: student.EnrollmentActive, StartedAt: t0})
		}(i)
	}
	wg.Wait()
	ok, conflicts := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			ok++
		case lessonplan.CodeOf(err) == lessonplan.CodeConflict:
			conflicts++
		default:
			t.Fatalf("erro inesperado: %v", err)
		}
	}
	if ok != 1 || conflicts != n-1 {
		t.Fatalf("ok=%d conflitos=%d; quer 1 e %d", ok, conflicts, n-1)
	}
	act, err := repo.ListEnrollmentsByStudent(ctx, tenant, "stu_1")
	if err != nil || len(act) != 1 {
		t.Fatalf("matrículas = %d, %v", len(act), err)
	}
	// Encerrada libera o ano para a próxima; outro ano não conflita.
	e := act[0]
	if err := e.End(student.ReasonTransferred, "usr_adm", t0); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpdateEnrollment(ctx, e); err != nil {
		t.Fatal(err)
	}
	for _, x := range []*student.Enrollment{
		{ID: "enr_new", TenantID: tenant, StudentID: "stu_1", ClassID: "cls_z", SchoolYear: 2026, Status: student.EnrollmentActive, StartedAt: t0},
		{ID: "enr_next", TenantID: tenant, StudentID: "stu_1", ClassID: "cls_y", SchoolYear: 2027, Status: student.EnrollmentActive, StartedAt: t0},
	} {
		if err := repo.InsertEnrollment(ctx, x); err != nil {
			t.Fatalf("%s: %v", x.ID, err)
		}
	}
}

// AL-02: código de matrícula único na escola, sem diferenciar maiúsculas;
// vazio não conflita.
func TestStudentRegistrationCodeUnique(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	for _, s := range []*student.Student{newStudent(t, "stu_1", "Ana", "A-10"), newStudent(t, "stu_2", "Bia", ""), newStudent(t, "stu_3", "Caio", "")} {
		if err := repo.InsertStudent(ctx, s); err != nil {
			t.Fatalf("%s: %v", s.ID, err)
		}
	}
	if err := repo.InsertStudent(ctx, newStudent(t, "stu_4", "Duda", "a-10")); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("código repetido = %v; quer conflito", err)
	}
	got, err := repo.FindStudentByCode(ctx, tenant, student.Key("A-10"))
	if err != nil || got == nil || got.ID != "stu_1" {
		t.Fatalf("por código = %+v, %v", got, err)
	}
	b := newStudent(t, "stu_2", "Bia", "A-10")
	if err := repo.UpdateStudent(ctx, b); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("alterar para código repetido = %v", err)
	}
	// Outra escola usa o mesmo código.
	o := newStudent(t, "stu_9", "Outra", "A-10")
	o.TenantID = "sch_outra"
	if err := repo.InsertStudent(ctx, o); err != nil {
		t.Fatalf("outra escola: %v", err)
	}
}

// MT-08: a turma lê os alunos pela matrícula. Entra a ativa e a encerrada na
// virada do ano; a transferida e a de quem saiu da escola, não. A lista vem
// em ordem de nome, e gravar a turma não grava aluno.
func TestClassRosterFromEnrollments(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	c := moduleClass(t, "cls_1", "usr_ana", "6º A")
	c.Students = []classroom.Student{{ID: "stu_fantasma", Name: "Não grava"}}
	if err := repo.InsertClass(ctx, c); err != nil {
		t.Fatal(err)
	}
	students := []*student.Student{newStudent(t, "stu_z", "Zeca", ""), newStudent(t, "stu_a", "Ágata", ""),
		newStudent(t, "stu_t", "Teo", ""), newStudent(t, "stu_s", "Saulo", ""), newStudent(t, "stu_y", "Yara", "")}
	for _, s := range students {
		if err := repo.InsertStudent(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	enr := func(id, sid string, year int, reason student.EndReason) {
		e := &student.Enrollment{ID: id, TenantID: tenant, StudentID: sid, ClassID: "cls_1", SchoolYear: year, Status: student.EnrollmentActive, StartedAt: t0}
		if reason != "" {
			if err := e.End(reason, "usr_adm", t0); err != nil {
				t.Fatal(err)
			}
		}
		if err := repo.InsertEnrollment(ctx, e); err != nil {
			t.Fatal(err)
		}
	}
	enr("e1", "stu_z", 2026, "")
	enr("e2", "stu_a", 2026, "")
	enr("e3", "stu_t", 2025, student.ReasonYearClosed)
	enr("e4", "stu_s", 2026, student.ReasonTransferred)
	enr("e5", "stu_y", 2026, student.ReasonLeftSchool)

	got, err := repo.FindClassByID(ctx, tenant, "cls_1")
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{}
	for _, s := range got.Students {
		ids = append(ids, s.ID)
	}
	if len(ids) != 3 || ids[0] != "stu_a" || ids[1] != "stu_t" || ids[2] != "stu_z" {
		t.Fatalf("alunos da turma = %v; quer [stu_a stu_t stu_z]", ids)
	}
	list, err := repo.ListClasses(ctx, tenant, "usr_ana")
	if err != nil || len(list) != 1 || len(list[0].Students) != 3 {
		t.Fatalf("lista = %+v, %v", list, err)
	}
	if _, err := repo.FindStudent(ctx, tenant, "stu_fantasma"); err == nil {
		t.Fatal("InsertClass gravou aluno a partir de Class.Students")
	}
	// Renomear o cadastro aparece na turma.
	students[0].Name = "Zeca Silva"
	if err := repo.UpdateStudent(ctx, students[0]); err != nil {
		t.Fatal(err)
	}
	got, _ = repo.FindClassByID(ctx, tenant, "cls_1")
	if got.Students[2].Name != "Zeca Silva" {
		t.Fatalf("nome na turma = %q", got.Students[2].Name)
	}
}

// AL-05: busca e filtros do cadastro.
func TestListStudentsFilters(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	inactive := newStudent(t, "stu_3", "João Pedro", "")
	inactive.Status = student.StatusInactive
	for _, s := range []*student.Student{newStudent(t, "stu_1", "Maria Clara", "M-1"), newStudent(t, "stu_2", "Mário Souza", ""), inactive} {
		if err := repo.InsertStudent(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	names := func(f ports.StudentFilter) []string {
		t.Helper()
		got, err := repo.ListStudents(ctx, tenant, f)
		if err != nil {
			t.Fatal(err)
		}
		out := []string{}
		for _, x := range got {
			out = append(out, x.ID)
		}
		return out
	}
	eq := func(got []string, want ...string) bool {
		if len(got) != len(want) {
			return false
		}
		for i := range got {
			if got[i] != want[i] {
				return false
			}
		}
		return true
	}
	if got := names(ports.StudentFilter{}); len(got) != 3 {
		t.Fatalf("todos = %v", got)
	}
	// "mari" acha Maria e Mário (sem acento); "m-1" acha pelo código.
	if got := names(ports.StudentFilter{Query: "MARI"}); len(got) != 2 {
		t.Fatalf("busca por nome = %v", got)
	}
	if got := names(ports.StudentFilter{Query: "m-1"}); !eq(got, "stu_1") {
		t.Fatalf("busca por código = %v", got)
	}
	if got := names(ports.StudentFilter{Status: student.StatusInactive}); !eq(got, "stu_3") {
		t.Fatalf("inativos = %v", got)
	}
	if got := names(ports.StudentFilter{IDs: []string{"stu_2"}}); !eq(got, "stu_2") {
		t.Fatalf("por IDs = %v", got)
	}
	if got := names(ports.StudentFilter{IDs: []string{}}); len(got) != 0 {
		t.Fatalf("IDs vazio = %v", got)
	}
}

// TU-05: turma com matrícula (mesmo encerrada) ou registro não pode ser
// excluída.
func TestClassHasRecords(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	c := moduleClass(t, "cls_1", "usr_ana", "6º A")
	if err := repo.InsertClass(ctx, c); err != nil {
		t.Fatal(err)
	}
	if has, err := repo.ClassHasRecords(ctx, tenant, "cls_1"); err != nil || has {
		t.Fatalf("turma vazia = %v, %v", has, err)
	}
	enrollRoster(t, repo, c, classroom.Student{ID: "stu_1", Name: "Ana"})
	if has, err := repo.ClassHasRecords(ctx, tenant, "cls_1"); err != nil || !has {
		t.Fatalf("com matrícula = %v, %v", has, err)
	}
	if has, _ := repo.ClassHasRecords(ctx, "sch_outra", "cls_1"); has {
		t.Fatal("outra escola enxerga o registro")
	}
}
