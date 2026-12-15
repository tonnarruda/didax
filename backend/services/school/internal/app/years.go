package app

import (
	"context"

	"github.com/tonnarruda/didax/backend/services/school/internal/domain"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

// ListAcademicYears é o GET …/academic-years (FR-38), para qualquer membro.
func (s *Service) ListAcademicYears(ctx context.Context, rc reqctx.RequestContext) ([]domain.AcademicYear, error) {
	schoolID, err := schoolScope(rc, domain.ActionViewAcademicYears)
	if err != nil {
		return nil, err
	}
	return s.Repo.ListAcademicYears(ctx, schoolID)
}

// CreateAcademicYear é o POST …/academic-years (FR-38): cria DRAFT. Ano repetido
// → 409 (DO-04, pelo índice).
func (s *Service) CreateAcademicYear(ctx context.Context, rc reqctx.RequestContext, year int) (domain.AcademicYear, error) {
	schoolID, err := schoolScope(rc, domain.ActionManageAcademicYear)
	if err != nil {
		return domain.AcademicYear{}, err
	}
	y, err := domain.NewAcademicYear(s.IDs.NewID(), schoolID, year, s.Clock.Now())
	if err != nil {
		return domain.AcademicYear{}, err
	}
	return s.Repo.InsertAcademicYear(ctx, y)
}

// ActivateAcademicYear faz DRAFT → ACTIVE (FR-39). Com outro ACTIVE → 409; a
// conferência daqui dá a mensagem, e o índice garante sob concorrência.
func (s *Service) ActivateAcademicYear(ctx context.Context, rc reqctx.RequestContext, id string) (domain.AcademicYear, error) {
	return s.transitionYear(ctx, rc, id, func(y *domain.AcademicYear) error {
		active, found, err := s.Repo.ActiveAcademicYear(ctx, y.SchoolID)
		if err != nil {
			return err
		}
		return y.Activate(found && active.ID != y.ID, s.Clock.Now())
	})
}

// CloseAcademicYear faz ACTIVE → CLOSED (FR-39). CLOSED é final.
func (s *Service) CloseAcademicYear(ctx context.Context, rc reqctx.RequestContext, id string) (domain.AcademicYear, error) {
	return s.transitionYear(ctx, rc, id, func(y *domain.AcademicYear) error { return y.Close(s.Clock.Now()) })
}

func (s *Service) transitionYear(ctx context.Context, rc reqctx.RequestContext, id string, apply func(*domain.AcademicYear) error) (domain.AcademicYear, error) {
	schoolID, err := schoolScope(rc, domain.ActionManageAcademicYear)
	if err != nil {
		return domain.AcademicYear{}, err
	}
	y, err := s.Repo.AcademicYearByID(ctx, schoolID, id)
	if err != nil {
		return domain.AcademicYear{}, err
	}
	from := y.Status
	if err := apply(&y); err != nil {
		return domain.AcademicYear{}, err
	}
	if err := s.Repo.UpdateAcademicYearStatus(ctx, y, from); err != nil {
		return domain.AcademicYear{}, err
	}
	return y, nil
}
