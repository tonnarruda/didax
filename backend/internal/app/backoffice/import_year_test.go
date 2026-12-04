package backoffice_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
)

// F1-18: o mesmo código importado em 2027 é outra turma. A de 2026 (já
// encerrada pela virada, por exemplo) não recebe os alunos de 2027; e a
// reimportação de 2026 continua caindo nas turmas antigas, de ID sem ano.
func TestImportClassesPerSchoolYear(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.mustImport(t, parseInput(t, classesCSV, usersCSV))
	id26 := backoffice.ClassID("sch_a", "5A")
	if got := backoffice.ClassIDForYear("sch_a", "5A", 2026); got != id26 {
		t.Fatalf("2026 mudou de ID: %s != %s", got, id26)
	}
	c26, err := e.repo.FindClassByID(ctx, "sch_a", id26)
	if err != nil || c26.Year() != 2026 || len(c26.Students) != 2 {
		t.Fatalf("turma de 2026 = %+v %v", c26, err)
	}

	e.clock.T = time.Date(2027, 2, 1, 12, 0, 0, 0, time.UTC)
	e.mustImport(t, parseInput(t, "codigo;nome;serie;disciplina;professor\n5A;5º ano A;5º ano;Português;marcia@escola.com\n",
		"papel;nome;usuario;turmas\naluno;Davi Nunes;davi.n;5A\n"))
	id27 := backoffice.ClassIDForYear("sch_a", "5A", 2027)
	if id27 == id26 {
		t.Fatal("2027 com o mesmo ID de 2026")
	}
	c27, err := e.repo.FindClassByID(ctx, "sch_a", id27)
	if err != nil || c27.Year() != 2027 || len(c27.Students) != 1 || c27.Students[0].Name != "Davi Nunes" {
		t.Fatalf("turma de 2027 = %+v %v", c27, err)
	}
	c26, _ = e.repo.FindClassByID(ctx, "sch_a", id26)
	if len(c26.Students) != 2 {
		t.Fatalf("a turma de 2026 recebeu aluno de 2027: %+v", c26.Students)
	}
}
