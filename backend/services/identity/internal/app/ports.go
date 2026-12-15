package app

import (
	"context"

	billingapi "github.com/tonnarruda/didax/backend/services/billing/api"
	"github.com/tonnarruda/didax/backend/services/identity/internal/domain"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

// SeatPolicy é a porta do billing para as vagas de professor (SPEC-003 FR-52,
// FR-54). É o billingapi.BillingClient.
type SeatPolicy interface {
	CheckSeatEntry(ctx context.Context, schoolID string, e billingapi.SeatEntry) error
}

// SchoolDirectory é a porta do school-service que diz se a escola existe
// (SPEC-003, fecha a FR-33). É o schoolapi.SchoolClient.
type SchoolDirectory interface {
	SchoolExists(ctx context.Context, schoolID string) (bool, error)
}

// SetPorts liga as portas depois da composição (SPEC-003 AR-09, D-22): o
// school-service depende do identity, e o identity, do school-service. Sem as
// portas (testes, modo isolado) o identity não confere vagas nem escola.
func (s *Service) SetPorts(seats SeatPolicy, schools SchoolDirectory) {
	s.seats, s.schools = seats, schools
}

// MsgSchoolNotFound é o 404 de escola inexistente nas rotas do backoffice (AC-55).
const MsgSchoolNotFound = "escola não encontrada"

// checkSchool recusa escola inexistente nas operações do backoffice (FR-33 da
// SPEC-002, fechada pela SPEC-003). Nas rotas da escola o gateway já conferiu o
// vínculo, o que prova que a escola existe.
func (s *Service) checkSchool(ctx context.Context, actor domain.Actor, schoolID string) error {
	if s.schools == nil || !actor.IsPlatformAdmin {
		return nil
	}
	ok, err := s.schools.SchoolExists(ctx, schoolID)
	switch {
	case err != nil:
		return err
	case !ok:
		return errs.NewNotFound(MsgSchoolNotFound)
	}
	return nil
}

// occupiesSeat diz se o vínculo ocupa vaga de professor agora (FR-51, D-19):
// TEACHER ACTIVE, ou INVITED com convite pendente. Convite revogado ou vencido
// libera a vaga.
func (s *Service) occupiesSeat(ctx context.Context, m domain.Membership) (bool, error) {
	switch {
	case m.Role != reqctx.RoleTeacher:
		return false, nil
	case m.Status == domain.StatusActive:
		return true, nil
	case m.Status == domain.StatusInvited && m.ID != "":
		return s.repo.HasPendingInvite(ctx, m.ID, s.clock.Now())
	}
	return false, nil
}

// checkSeats consulta o billing antes de uma entrada (FR-52, FR-54). before é o
// vínculo antes da operação (nil = não existia); after, como fica (um INVITED
// em after sempre vai ganhar um convite novo). As vagas ocupadas só são contadas
// quando a operação pode precisar de uma vaga nova.
func (s *Service) checkSeats(ctx context.Context, schoolID, kind string, before *domain.Membership, after domain.Membership) error {
	if s.seats == nil {
		return nil
	}
	e := billingapi.SeatEntry{
		Kind:      kind,
		AsTeacher: after.Role == reqctx.RoleTeacher && (after.Status == domain.StatusActive || after.Status == domain.StatusInvited),
	}
	if before != nil {
		occupies, err := s.occupiesSeat(ctx, *before)
		if err != nil {
			return err
		}
		e.OccupiesNow = occupies
	}
	if e.AsTeacher && !e.OccupiesNow {
		counts, err := s.repo.CountTeacherSeats(ctx, []string{schoolID}, s.clock.Now())
		if err != nil {
			return err
		}
		e.UsedSeats = counts[schoolID]
	}
	return s.seats.CheckSeatEntry(ctx, schoolID, e)
}
