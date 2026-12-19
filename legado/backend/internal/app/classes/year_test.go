package classes_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/classes"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// F1-18: virada interrompida (a turma nova gravada, a antiga não marcada)
// é completada ao rodar de novo, sem criar a turma duas vezes.
func TestRolloverResumesWithoutDuplicating(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	svc := classes.New(repo, &sys.FixedClock{T: now}, &sys.SeqIDGen{}, nil)
	admin := lessonplan.Actor{UserID: "usr_adm", Name: "Adm", Role: lessonplan.RoleAdmin, TenantID: "sch_a"}

	old, _ := classroom.New("cls_7a", "sch_a", "usr_ana", "7º A", "7º ano", "Ciências", now)
	_ = repo.InsertClass(ctx, old)
	half, _ := old.Promote("cls_8a", "8º A", "8º ano", 2027, classroom.PromoteOptions{Teachers: true}, now)
	_ = repo.InsertClass(ctx, half) // a antiga não foi gravada: a virada parou aqui

	res, err := svc.Rollover(ctx, admin, classes.RolloverInput{FromYear: 2026,
		Classes: []classes.RolloverClass{{ClassID: "cls_7a", Name: "8º A", Grade: "8º ano"}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Created) != 1 || res.Created[0].ID != "cls_8a" {
		t.Fatalf("retomada = %+v", res.Created)
	}
	all, _ := repo.ListClasses(ctx, "sch_a", "")
	if len(all) != 2 {
		t.Fatalf("turmas = %d, quer 2 (sem duplicar)", len(all))
	}
	got, _ := repo.FindClassByID(ctx, "sch_a", "cls_7a")
	if got.PromotedTo != "cls_8a" {
		t.Fatalf("antiga não marcada: %+v", got)
	}
}

// T-12 (SPEC-025 VA): a virada rematricula os alunos marcados na turma nova,
// fecha a matrícula antiga com o fim do ano e não cria aluno novo; os
// desmarcados ficam sem matrícula no ano novo.
func TestRolloverReenrolls(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	svc := classes.New(repo, &sys.FixedClock{T: now}, &sys.SeqIDGen{}, nil)
	admin := lessonplan.Actor{UserID: "usr_adm", Name: "Adm", Role: lessonplan.RoleAdmin, TenantID: "sch_a"}
	old, err := svc.Create(ctx, admin, classes.CreateInput{Name: "6º A", Grade: "6º ano", Subject: "Ciências", TeacherID: "usr_ana"})
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{}
	for _, n := range []string{"Ana", "Bruno", "Caio"} {
		st, err := svc.CreateStudent(ctx, admin, classes.StudentInput{Name: n + " Silva"})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, st.ID)
	}
	if _, err := svc.EnrollStudents(ctx, admin, old.ID, ids); err != nil {
		t.Fatal(err)
	}
	res, err := svc.Rollover(ctx, admin, classes.RolloverInput{FromYear: 2026,
		Copy:    classroom.PromoteOptions{Teachers: true, Students: true},
		Classes: []classes.RolloverClass{{ClassID: old.ID, Name: "7º A", Grade: "7º ano", SkipStudents: []string{ids[2]}}}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Reenrolled != 2 {
		t.Fatalf("rematriculados = %d, quer 2", res.Reenrolled)
	}
	next, _ := svc.Get(ctx, admin, res.Created[0].ID)
	if len(next.Students) != 2 {
		t.Fatalf("turma nova = %+v", next.Students)
	}
	// O ano antigo segue em aula: a turma de 2026 continua com os três
	// ativos (chamada, transferência) até a administração encerrar o ano.
	roster, err := svc.ClassRoster(ctx, admin, old.ID)
	if err != nil || len(roster) != 3 {
		t.Fatalf("turma antiga depois da virada = %+v, %v", roster, err)
	}
	caio, _ := svc.GetStudent(ctx, admin, ids[2])
	if caio.Enrollment == nil || caio.Enrollment.ClassID != old.ID {
		t.Fatalf("desmarcado deveria seguir em 2026: %+v", caio.Enrollment)
	}
	students, _ := svc.ListStudents(ctx, admin, classes.StudentListFilter{})
	if len(students) != 3 {
		t.Fatalf("alunos = %d, quer 3 (nenhum novo)", len(students))
	}
	// Encerrar as turmas do ano fecha as matrículas de 2026 com year_closed;
	// a turma antiga ainda mostra os três como histórico, e a lista ativa
	// fica vazia.
	if _, err := svc.Rollover(ctx, admin, classes.RolloverInput{FromYear: 2026, EndOld: true}); err != nil {
		t.Fatal(err)
	}
	prev, _ := svc.Get(ctx, admin, old.ID)
	if len(prev.Students) != 3 {
		t.Fatalf("turma antiga encerrada = %+v", prev.Students)
	}
	ana, _ := svc.GetStudent(ctx, admin, ids[0])
	closed := 0
	for _, h := range ana.History {
		if h.Enrollment.ClassID == old.ID && h.Enrollment.EndReason == "year_closed" {
			closed++
		}
	}
	if len(ana.History) != 2 || closed != 1 {
		t.Fatalf("histórico da Ana = %+v", ana.History)
	}
}
