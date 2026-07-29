package plans

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// ShareInput é o payload de compartilhamento — FR-27.
type ShareInput struct {
	Target   lessonplan.ShareTarget
	TargetID string
	Access   lessonplan.ShareAccess
}

// Share concede acesso a outro professor, a uma turma ou à escola — FR-27.
func (s *Service) Share(ctx context.Context, actor lessonplan.Actor, id string, in ShareInput) (*lessonplan.Share, error) {
	p, err := s.load(ctx, actor, id, lessonplan.CapShare)
	if err != nil {
		return nil, err
	}
	if p.Status == lessonplan.StatusTrashed {
		return nil, lessonplan.Conflict("plano na lixeira não pode ser compartilhado; restaure-o antes")
	}

	share := lessonplan.Share{
		ID:       s.ids.NewID("shr"),
		Target:   in.Target,
		TargetID: in.TargetID,
		Access:   in.Access,
		SharedBy: actor.UserID,
	}
	if err := p.AddShare(share, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.persistChange(ctx, p, false, "", actor); err != nil {
		return nil, err
	}

	// AddShare pode ter reaproveitado o ID de um compartilhamento anterior para o
	// mesmo alvo, então lemos de volta o que ficou persistido.
	saved := findShare(p, in.Target, in.TargetID)
	if saved == nil {
		return nil, lessonplan.Internal("compartilhamento não persistido", nil)
	}

	s.track(ctx, ports.EventShared, actor, p, map[string]any{
		"target":    string(saved.Target),
		"target_id": saved.TargetID,
		"access":    string(saved.Access),
	})
	return saved, nil
}

// Unshare revoga um compartilhamento — FR-28.
func (s *Service) Unshare(ctx context.Context, actor lessonplan.Actor, id, shareID string) error {
	p, err := s.load(ctx, actor, id, lessonplan.CapShare)
	if err != nil {
		return err
	}
	if err := p.RemoveShare(shareID, s.clock.Now()); err != nil {
		return err
	}
	return s.persistChange(ctx, p, false, "", actor)
}

func findShare(p *lessonplan.Plan, target lessonplan.ShareTarget, targetID string) *lessonplan.Share {
	for i := range p.Shares {
		if p.Shares[i].Target != target {
			continue
		}
		// Compartilhar com a escola sem alvo assume o tenant, então o alvo
		// persistido pode diferir do enviado.
		if p.Shares[i].TargetID == targetID ||
			(target == lessonplan.ShareTargetSchool && targetID == "") {
			return &p.Shares[i]
		}
	}
	return nil
}
