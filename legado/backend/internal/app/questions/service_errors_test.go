package questions_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/questions"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestInvalidActorOnAllMethods(t *testing.T) {
	ctx := context.Background()
	svc := questions.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	created, err := svc.Create(ctx, actor, questions.CreateInput{Prompt: "Q", Type: question.TypeOpen, Difficulty: question.DifficultyEasy})
	if err != nil {
		t.Fatal(err)
	}
	bad := lessonplan.Actor{TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	prompt := "X"
	tests := []struct {
		name string
		run  func() error
	}{
		{"Create", func() error {
			_, err := svc.Create(ctx, bad, questions.CreateInput{Prompt: "Q", Type: question.TypeOpen, Difficulty: question.DifficultyEasy})
			return err
		}},
		{"Get", func() error { _, err := svc.Get(ctx, bad, created.ID); return err }},
		{"List", func() error { _, err := svc.List(ctx, bad, questions.ListFilter{}); return err }},
		{"Update", func() error {
			_, err := svc.Update(ctx, bad, created.ID, questions.UpdateInput{Prompt: &prompt})
			return err
		}},
		{"Delete", func() error { return svc.Delete(ctx, bad, created.ID) }},
		{"Generate", func() error {
			_, err := svc.Generate(ctx, bad, questions.GenerateInput{Theme: "X", Subject: "Mat", Grade: "5º ano", Count: 1})
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if lessonplan.CodeOf(tt.run()) != lessonplan.CodeValidation {
				t.Fatalf("%s deveria rejeitar ator inválido", tt.name)
			}
		})
	}
}
