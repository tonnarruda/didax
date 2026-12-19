package main

import (
	"context"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	mongoadapter "github.com/tonnarruda/didax/backend/internal/adapters/mongo"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// SPEC-015 LG-05 / SC-04: o seed cria a escola demo uma vez e respeita a existente.
func TestSeedDemoSchool(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 11, 10, 9, 0, 0, 0, time.UTC)}
	ctx := context.Background()
	if err := seedDemoSchool(ctx, repo, clock); err != nil {
		t.Fatal(err)
	}
	sc, err := repo.FindSchool(ctx, "sch_a")
	if err != nil || !sc.Active() {
		t.Fatalf("escola demo = %+v %v", sc, err)
	}
	// Suspensa pelo operador: o seed não a reativa.
	_ = sc.SetStatus(school.StatusSuspended, clock.Now())
	_ = repo.UpdateSchool(ctx, sc)
	if err := seedDemoSchool(ctx, repo, clock); err != nil {
		t.Fatal(err)
	}
	again, _ := repo.FindSchool(ctx, "sch_a")
	if again.Active() {
		t.Fatal("seed não pode reativar escola suspensa")
	}
}

// T-15 (SPEC-025 SD-01): a escola demo sobe com uma turma por "6º ano A",
// várias disciplinas com professor, e alunos como cadastro único matriculado
// uma vez por ano. Rodar de novo não duplica nada. Roda no memrepo e, com
// MONGO_URI, no Mongo real (índice de uma matrícula ativa por ano).
func TestSeedDemoClasses(t *testing.T) {
	clock := &sys.FixedClock{T: time.Date(2026, 11, 10, 9, 0, 0, 0, time.UTC)}
	ctx := context.Background()
	repos := map[string]any{"memrepo": memrepo.New()}
	if uri := os.Getenv("MONGO_URI"); uri != "" {
		_, db, err := mongoadapter.Connect(ctx, uri, "didax_test_seed_demo")
		if err != nil {
			t.Fatal(err)
		}
		_ = db.Drop(ctx)
		t.Cleanup(func() { _ = db.Drop(context.Background()) })
		r := mongoadapter.NewRepo(db)
		if err := r.EnsureIndexes(ctx); err != nil {
			t.Fatal(err)
		}
		repos["mongo"] = r
	}
	for name, repo := range repos {
		t.Run(name, func(t *testing.T) {
			for i := 0; i < 2; i++ {
				if err := seedDemoClasses(ctx, repo, clock); err != nil {
					t.Fatalf("rodada %d: %v", i+1, err)
				}
			}
			classes := repo.(ports.ClassRepository)
			enr := repo.(ports.EnrollmentRepository)
			list, err := classes.ListClasses(ctx, "sch_a", "")
			if err != nil || len(list) != 2 {
				t.Fatalf("turmas = %d, %v", len(list), err)
			}
			for _, c := range list {
				if len(c.Teachers) < 2 {
					t.Errorf("%s com %d disciplinas; quer várias", c.Name, len(c.Teachers))
				}
				for _, a := range c.Teachers {
					if a.TeacherID == "" || a.Subject == "" {
						t.Errorf("%s: disciplina sem professor: %+v", c.Name, a)
					}
				}
				if len(c.Students) == 0 {
					t.Errorf("%s sem alunos", c.Name)
				}
			}
			all, err := enr.ListActiveEnrollments(ctx, "sch_a")
			if err != nil {
				t.Fatal(err)
			}
			perYear := map[string]int{}
			for _, e := range all {
				perYear[e.StudentID+"/"+strconv.Itoa(e.SchoolYear)]++
			}
			for k, n := range perYear {
				if n != 1 {
					t.Errorf("aluno/ano %s com %d matrículas ativas", k, n)
				}
			}
			if len(all) != 10 {
				t.Errorf("matrículas ativas = %d; quer 10", len(all))
			}
			ana, err := repo.(ports.StudentRepository).FindStudent(ctx, "sch_a", "stu_e582edf5eced3b15")
			if err != nil || ana.UserID != "stu_e582edf5eced3b15" {
				t.Fatalf("aluna com conta = %+v, %v", ana, err)
			}
		})
	}
}
