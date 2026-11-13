package materials_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/materials"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestInvalidActorOnAllMethods(t *testing.T) {
	svc := materials.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	ctx := context.Background()
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	created, err := svc.Create(ctx, actor, material.Input{Title: "X", Type: material.TypeSlides})
	if err != nil {
		t.Fatal(err)
	}
	bad := lessonplan.Actor{TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	title := "Y"
	tests := []struct {
		name string
		run  func() error
	}{
		{"Create", func() error {
			_, err := svc.Create(ctx, bad, material.Input{Title: "X", Type: material.TypeSlides})
			return err
		}},
		{"Get", func() error { _, err := svc.Get(ctx, bad, created.ID); return err }},
		{"List", func() error { _, err := svc.List(ctx, bad, materials.ListFilter{}); return err }},
		{"Update", func() error { _, err := svc.Update(ctx, bad, created.ID, material.Patch{Title: &title}); return err }},
		{"Delete", func() error { return svc.Delete(ctx, bad, created.ID) }},
		{"Publish", func() error { _, err := svc.Publish(ctx, bad, created.ID); return err }},
		{"Generate", func() error {
			_, err := svc.Generate(ctx, bad, materials.GenerateInput{Title: "X", Type: material.TypeSlides, Subject: "Mat", Grade: "5º ano"})
			return err
		}},
		{"CreateFromHandoff", func() error {
			_, err := svc.CreateFromHandoff(ctx, bad, materials.HandoffSeed{SourcePlanID: "p_1", Title: "X"})
			return err
		}},
		{"ExportHTML", func() error { _, err := svc.ExportHTML(ctx, bad, created.ID); return err }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if lessonplan.CodeOf(tt.run()) != lessonplan.CodeValidation {
				t.Fatalf("%s deveria rejeitar ator inválido", tt.name)
			}
		})
	}
}

type materialRepoStub struct {
	*memrepo.Repo
	skipFindOnce bool
}

func (r *materialRepoStub) FindMaterialByIdempotencyKey(ctx context.Context, tenantID, ownerID, key string) (*material.Material, error) {
	if r.skipFindOnce {
		r.skipFindOnce = false
		return nil, lessonplan.NotFound("material não encontrado")
	}
	return r.Repo.FindMaterialByIdempotencyKey(ctx, tenantID, ownerID, key)
}

func TestCreateFromHandoffRecoversFromInsertConflict(t *testing.T) {
	ctx := context.Background()
	base := memrepo.New()
	repo := &materialRepoStub{Repo: base}
	svc := materials.New(repo, &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	seed := materials.HandoffSeed{SourcePlanID: "p_1", Title: "Slides", IdempotencyKey: "idem_conflict"}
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

func TestCreateFromHandoffDefaultsToSlides(t *testing.T) {
	svc := materials.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	got, err := svc.CreateFromHandoff(context.Background(), actor, materials.HandoffSeed{SourcePlanID: "p_1", Title: "Handoff"})
	if err != nil || got.Type != material.TypeSlides {
		t.Fatalf("CreateFromHandoff() = %+v, %v", got, err)
	}
}
