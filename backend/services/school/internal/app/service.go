// Package app contém os casos de uso do school-service (SPEC-003 §6.1..§6.4):
// cadastro da escola, anos letivos, turmas e disciplinas, e o SchoolClient.
package app

import (
	"context"
	"log/slog"
	"time"

	billingapi "github.com/tonnarruda/didax/backend/services/billing/api"
	curriculumapi "github.com/tonnarruda/didax/backend/services/curriculum/api"
	identityapi "github.com/tonnarruda/didax/backend/services/identity/api"
	"github.com/tonnarruda/didax/backend/services/school/internal/domain"
	"github.com/tonnarruda/didax/backend/services/school/internal/store"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/events"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

// Repository é o que os casos de uso precisam do store.
type Repository interface {
	CreateSchool(ctx context.Context, s domain.School, outbox []store.OutboxEvent) (domain.School, error)
	SchoolByID(ctx context.Context, id string) (domain.School, error)
	SchoolExists(ctx context.Context, id string) (bool, error)
	UpdateSchool(ctx context.Context, s domain.School) error
	SetSchoolStatus(ctx context.Context, id string, status domain.SchoolStatus, now time.Time) error
	ListSchools(ctx context.Context, f store.SchoolFilter) ([]domain.School, error)

	InsertAcademicYear(ctx context.Context, y domain.AcademicYear) (domain.AcademicYear, error)
	AcademicYearByID(ctx context.Context, schoolID, id string) (domain.AcademicYear, error)
	ListAcademicYears(ctx context.Context, schoolID string) ([]domain.AcademicYear, error)
	ActiveAcademicYear(ctx context.Context, schoolID string) (domain.AcademicYear, bool, error)
	UpdateAcademicYearStatus(ctx context.Context, y domain.AcademicYear, from domain.YearStatus) error
	DeleteAcademicYear(ctx context.Context, schoolID, id string) error

	InsertClassGroup(ctx context.Context, cg domain.ClassGroup) (domain.ClassGroup, error)
	ClassGroupByID(ctx context.Context, schoolID, id string) (domain.ClassGroup, error)
	UpdateClassGroup(ctx context.Context, cg domain.ClassGroup) error
	ListClassGroups(ctx context.Context, f store.ClassGroupFilter) ([]domain.ClassGroup, error)
	ClassGroupIDsForTeacher(ctx context.Context, schoolID, teacherUserID string) ([]string, error)
	SubjectsOf(ctx context.Context, schoolID string, classGroupIDs []string) ([]domain.ClassGroupSubject, error)
	SaveSubjects(ctx context.Context, subjects []domain.ClassGroupSubject) error
}

// Identity é o que o school-service pede ao identity (§3).
type Identity interface {
	VerifyMembership(ctx context.Context, userID, schoolID string) (identityapi.Membership, error)
	GetUsersByIDs(ctx context.Context, userIDs []string) (map[string]identityapi.User, error)
	InviteMember(ctx context.Context, req identityapi.InviteRequest) (identityapi.Invite, error)
}

// SeatCounter conta as vagas de professor ocupadas por escola (FR-51), para a
// listagem do backoffice (FR-36). Quem conta é o identity (T-08).
type SeatCounter interface {
	UsedTeacherSeats(ctx context.Context, schoolIDs []string) (map[string]int, error)
}

// OutboxFlusher publica o outbox na hora, para o efeito do SchoolCreated não
// esperar a próxima rodada do despachante (até 30 s). É o events.Dispatcher.
type OutboxFlusher interface {
	RunOnce(ctx context.Context) (events.RunResult, error)
}

// Deps são as dependências do serviço. Billing, Seats e Flusher podem ser nil:
// sem eles a listagem do backoffice sai sem assinatura e vagas, e o outbox
// espera o despachante.
type Deps struct {
	Repo       Repository
	Curriculum curriculumapi.CurriculumClient
	Identity   Identity
	Billing    billingapi.SubscriptionReader
	Seats      SeatCounter
	Bus        events.Bus
	Flusher    OutboxFlusher
	Clock      sys.Clock
	IDs        sys.IDGen
}

// Service reúne os casos de uso.
type Service struct {
	Deps
}

// New cria o serviço.
func New(d Deps) *Service { return &Service{Deps: d} }

func (s *Service) logger() *slog.Logger { return slog.Default() }

// schoolScope confere a permissão na escola ativa e devolve o ID dela.
func schoolScope(rc reqctx.RequestContext, a domain.Action) (string, error) {
	if rc.ActiveSchoolID == "" {
		return "", errs.NewForbidden("escola ativa não informada")
	}
	if err := domain.Require(rc.Role, a); err != nil {
		return "", err
	}
	return rc.ActiveSchoolID, nil
}
