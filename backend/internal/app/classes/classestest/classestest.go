// Package classestest monta turmas como fixture de teste em outros módulos
// (avaliações, correções, fluência, início). Grava direto no repositório: a
// regra de quem pode criar turma (SPEC-017) é testada no pacote classes.
package classestest

import (
	"context"
	"strconv"
	"sync"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/classes"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

var (
	mu  sync.Mutex
	seq int
)

// Create grava uma turma com o professor responsável.
func Create(ctx context.Context, repo ports.ClassRepository, owner lessonplan.Actor, in classes.CreateInput) (*classroom.Class, error) {
	c, err := classroom.New(fixtureID("cls"), owner.TenantID, owner.UserID, in.Name, in.Grade, in.Subject, time.Date(2026, 5, 20, 14, 0, 0, 0, time.UTC))
	if err != nil {
		return nil, err
	}
	return c, repo.InsertClass(ctx, c)
}

// AddStudent matricula um aluno de fixture (sem conta) na turma.
func AddStudent(ctx context.Context, repo ports.ClassRepository, owner lessonplan.Actor, classID string, in classes.AddStudentInput) (*classroom.Class, error) {
	c, err := repo.FindClassByID(ctx, owner.TenantID, classID)
	if err != nil {
		return nil, err
	}
	id := in.UserID
	if id == "" {
		id = fixtureID("stu")
	}
	if _, err := c.AddStudent(id, in.Name, in.Email, time.Date(2026, 5, 20, 14, 0, 0, 0, time.UTC)); err != nil {
		return nil, err
	}
	return c, repo.UpdateClass(ctx, c)
}

func fixtureID(prefix string) string {
	mu.Lock()
	defer mu.Unlock()
	seq++
	return prefix + "_fx" + strconv.Itoa(seq)
}
