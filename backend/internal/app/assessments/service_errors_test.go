package assessments_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestInvalidActorOnAllMethods(t *testing.T) {
	ctx := context.Background()
	svc := assessments.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil)
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	created, err := svc.Create(ctx, actor, assessments.CreateInput{
		Title: "Prova", Items: []assessment.AssessmentItem{{Prompt: "Q", Type: "open", Points: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	bad := lessonplan.Actor{TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	title := "X"
	tests := []struct {
		name string
		run  func() error
	}{
		{"Create", func() error {
			_, err := svc.Create(ctx, bad, assessments.CreateInput{Title: "X", Items: []assessment.AssessmentItem{{Prompt: "Q", Type: "open", Points: 1}}})
			return err
		}},
		{"Get", func() error { _, err := svc.Get(ctx, bad, created.ID); return err }},
		{"List", func() error { _, err := svc.List(ctx, bad, assessments.ListFilter{}); return err }},
		{"Update", func() error {
			_, err := svc.Update(ctx, bad, created.ID, assessments.UpdateInput{Title: &title})
			return err
		}},
		{"Delete", func() error { return svc.Delete(ctx, bad, created.ID) }},
		{"Publish", func() error { _, err := svc.Publish(ctx, bad, created.ID); return err }},
		{"Generate", func() error {
			_, err := svc.Generate(ctx, bad, assessments.GenerateInput{Theme: "X", Subject: "Mat", Grade: "5º ano", Count: 1})
			return err
		}},
		{"CreateFromHandoff", func() error {
			_, err := svc.CreateFromHandoff(ctx, bad, assessments.HandoffSeed{SourcePlanID: "p_1", Title: "X"})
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

func TestUpdateRejectsInvalidPatch(t *testing.T) {
	ctx := context.Background()
	svc := assessments.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil)
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	created, err := svc.Create(ctx, actor, assessments.CreateInput{
		Title: "Prova", Items: []assessment.AssessmentItem{{Prompt: "Q", Type: "open", Points: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	empty := ""
	if _, err := svc.Update(ctx, actor, created.ID, assessments.UpdateInput{Title: &empty}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Update() = %v", err)
	}
}

type assessmentRepoStub struct {
	*memrepo.Repo
	skipFindOnce bool
}

func (r *assessmentRepoStub) FindAssessmentByIdempotencyKey(ctx context.Context, tenantID, ownerID, key string) (*assessment.Assessment, error) {
	if r.skipFindOnce {
		r.skipFindOnce = false
		return nil, lessonplan.NotFound("avaliação não encontrada")
	}
	return r.Repo.FindAssessmentByIdempotencyKey(ctx, tenantID, ownerID, key)
}

func TestCreateFromHandoffRecoversFromInsertConflict(t *testing.T) {
	ctx := context.Background()
	base := memrepo.New()
	repo := &assessmentRepoStub{Repo: base}
	svc := assessments.New(repo, &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil)
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	seed := assessments.HandoffSeed{
		SourcePlanID: "p_1", Title: "Frações", Subject: "Mat", Grade: "5º ano",
		Objectives: []string{"A"}, IdempotencyKey: "idem_conflict",
	}
	if _, err := svc.CreateFromHandoff(ctx, actor, seed); err != nil {
		t.Fatal(err)
	}
	repo.skipFindOnce = true
	second, err := svc.CreateFromHandoff(ctx, actor, seed)
	if err != nil {
		t.Fatal(err)
	}
	if second.IdempotencyKey != "idem_conflict" {
		t.Fatalf("handoff = %+v", second)
	}
}

func TestPublishAlreadyPublished(t *testing.T) {
	ctx := context.Background()
	svc := assessments.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil)
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	created, err := svc.Create(ctx, actor, assessments.CreateInput{
		Title: "Prova", Items: []assessment.AssessmentItem{{Prompt: "Q", Type: "open", Points: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Publish(ctx, actor, created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Publish(ctx, actor, created.ID); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("Publish() = %v", err)
	}
}
