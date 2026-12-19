package corrections_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/corrections"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestInvalidActorOnAllMethods(t *testing.T) {
	svc := corrections.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil, nil, nil)
	ctx := context.Background()
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	created, err := svc.Create(ctx, actor, correction.Input{AssessmentID: "asm_1", ClassID: "cls_1", StudentID: "stu_1", StudentName: "Ana"})
	if err != nil {
		t.Fatal(err)
	}
	bad := lessonplan.Actor{TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	tests := []struct {
		name string
		run  func() error
	}{
		{"Create", func() error {
			_, err := svc.Create(ctx, bad, correction.Input{AssessmentID: "asm_1", ClassID: "cls_1", StudentID: "stu_2", StudentName: "B"})
			return err
		}},
		{"Get", func() error { _, err := svc.Get(ctx, bad, created.ID); return err }},
		{"List", func() error { _, err := svc.List(ctx, bad, corrections.ListFilter{}); return err }},
		{"Grade", func() error { _, err := svc.Grade(ctx, bad, created.ID, 8, "ok"); return err }},
		{"AutoGrade", func() error { _, err := svc.AutoGrade(ctx, bad, created.ID); return err }},
		{"SuggestFeedback", func() error { _, err := svc.SuggestFeedback(ctx, bad, created.ID); return err }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if lessonplan.CodeOf(tt.run()) != lessonplan.CodeValidation {
				t.Fatalf("%s deveria rejeitar ator inválido", tt.name)
			}
		})
	}
}
