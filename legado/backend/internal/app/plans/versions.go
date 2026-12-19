package plans

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Versions lista o histórico do plano — FR-15.
func (s *Service) Versions(ctx context.Context, actor lessonplan.Actor, id string) ([]*lessonplan.Version, error) {
	p, err := s.load(ctx, actor, id, lessonplan.CapView)
	if err != nil {
		return nil, err
	}
	return s.repo.ListVersions(ctx, p.TenantID, p.ID)
}

// Version devolve um snapshot pelo número — FR-15.
func (s *Service) Version(ctx context.Context, actor lessonplan.Actor, id string, number int) (*lessonplan.Version, error) {
	p, err := s.load(ctx, actor, id, lessonplan.CapView)
	if err != nil {
		return nil, err
	}
	if number <= 0 {
		return nil, lessonplan.NotFound("versão não encontrada")
	}
	return s.repo.FindVersion(ctx, p.TenantID, p.ID, number)
}

// RestoreVersion torna o conteúdo de uma versão o conteúdo atual — FR-16.
//
// A restauração é ela mesma uma alteração: gera uma versão nova, com motivo
// "restored:<n>". O histórico nunca perde nada (BR-04, BR-09).
func (s *Service) RestoreVersion(ctx context.Context, actor lessonplan.Actor, id string, number int) (*lessonplan.Plan, error) {
	p, err := s.load(ctx, actor, id, lessonplan.CapEdit)
	if err != nil {
		return nil, err
	}
	if err := p.EnsureMutable(); err != nil {
		return nil, err
	}
	if number <= 0 {
		return nil, lessonplan.NotFound("versão não encontrada")
	}
	if number == p.Version {
		return nil, lessonplan.Conflict("esta já é a versão atual do plano")
	}

	target, err := s.repo.FindVersion(ctx, p.TenantID, p.ID, number)
	if err != nil {
		return nil, err
	}

	p.ApplySnapshot(target.Snapshot(), s.clock.Now())
	if err := s.persistChange(ctx, p, true, lessonplan.ReasonRestored(number), actor); err != nil {
		return nil, err
	}

	s.track(ctx, ports.EventVersionRestored, actor, p, map[string]any{
		"restored_from": number,
		"new_version":   p.Version,
	})
	return p, nil
}

// VersionDiff é o resultado da comparação entre duas versões — FR-17.
type VersionDiff struct {
	From    int
	To      int
	Changes []lessonplan.Change
}

// DiffVersions compara duas versões do plano — FR-17.
func (s *Service) DiffVersions(ctx context.Context, actor lessonplan.Actor, id string, from, to int) (VersionDiff, error) {
	p, err := s.load(ctx, actor, id, lessonplan.CapView)
	if err != nil {
		return VersionDiff{}, err
	}

	if from <= 0 || to <= 0 {
		return VersionDiff{}, lessonplan.Invalid("versões inválidas",
			lessonplan.FieldError{Field: "from", Reason: "must_be_positive"},
			lessonplan.FieldError{Field: "to", Reason: "must_be_positive"})
	}
	if from == to {
		return VersionDiff{From: from, To: to, Changes: nil}, nil
	}

	a, err := s.repo.FindVersion(ctx, p.TenantID, p.ID, from)
	if err != nil {
		return VersionDiff{}, err
	}
	b, err := s.repo.FindVersion(ctx, p.TenantID, p.ID, to)
	if err != nil {
		return VersionDiff{}, err
	}

	return VersionDiff{
		From:    from,
		To:      to,
		Changes: lessonplan.DiffSnapshots(a.Snapshot(), b.Snapshot()),
	}, nil
}
