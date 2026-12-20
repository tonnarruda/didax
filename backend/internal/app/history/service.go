// Package history grava e lê o histórico de alterações da escola.
package history

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/domain/history"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

var (
	// ErrForbidden é leitura fora do papel.
	ErrForbidden = errors.New("sem permissão")
	// ErrValidation é filtro recusado.
	ErrValidation = errors.New("dados inválidos")
)

const maxList = 300

// Store persiste o histórico e o recorte da coordenação.
type Store interface {
	InsertHistory(ctx context.Context, value history.Entry) error
	ListHistory(ctx context.Context, tenantID string) ([]history.Entry, error)
	CoordinatorScope(ctx context.Context, tenantID, coordinatorID string) ([]string, error)
}

// Filter recorta a leitura.
type Filter struct {
	Group   string
	ClassID string
	Days    int
}

// Service executa as regras do histórico.
type Service struct {
	store  Store
	campus *campus.Service
	clock  sys.Clock
}

// New monta o serviço.
func New(store Store, campusSvc *campus.Service, clock sys.Clock) *Service {
	return &Service{store: store, campus: campusSvc, clock: clock}
}

func roleOf(actor campus.Actor) identity.Role {
	if actor.Support {
		return identity.RoleAdmin
	}
	return actor.Role
}

func canRead(actor campus.Actor) bool {
	role := roleOf(actor)
	return role == identity.RoleAdmin || role == identity.RoleDirector || role == identity.RoleCoordinator
}

// Record grava uma alteração feita pelo ator.
func (s *Service) Record(ctx context.Context, actor campus.Actor, action, targetLabel string, classIDs []string, changes []history.Change) error {
	entry, err := history.New(sys.NewID(), actor.TenantID, actor.UserID, actor.Name, string(roleOf(actor)), action, targetLabel, s.clock.Now())
	if err != nil {
		return err
	}
	if classIDs != nil {
		entry.ClassIDs = classIDs
	}
	if changes != nil {
		entry.Changes = changes
	}
	return s.store.InsertHistory(ctx, entry)
}

// List lê o histórico visível ao ator.
func (s *Service) List(ctx context.Context, actor campus.Actor, filter Filter) ([]history.Entry, error) {
	if !canRead(actor) {
		return nil, ErrForbidden
	}
	days := filter.Days
	if days == 0 {
		days = 30
	}
	if days < 1 || days > 365 {
		return nil, ErrValidation
	}
	items, err := s.store.ListHistory(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	since := s.clock.Now().Add(-time.Duration(days) * 24 * time.Hour)
	scope := map[string]bool{}
	if roleOf(actor) == identity.RoleCoordinator {
		ids, err := s.store.CoordinatorScope(ctx, actor.TenantID, actor.UserID)
		if err != nil {
			return nil, err
		}
		for _, id := range ids {
			scope[id] = true
		}
	}
	out := []history.Entry{}
	for _, item := range items {
		if item.At.Before(since) {
			continue
		}
		if filter.Group != "" && item.Group() != filter.Group {
			continue
		}
		if filter.ClassID != "" && !contains(item.ClassIDs, filter.ClassID) {
			continue
		}
		if len(scope) > 0 && !intersects(item.ClassIDs, scope) {
			continue
		}
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].At.After(out[j].At) })
	if len(out) > maxList {
		out = out[:maxList]
	}
	return out, nil
}

func contains(ids []string, id string) bool {
	for _, item := range ids {
		if item == id {
			return true
		}
	}
	return false
}

func intersects(ids []string, scope map[string]bool) bool {
	if len(ids) == 0 {
		return true
	}
	for _, id := range ids {
		if scope[id] {
			return true
		}
	}
	return false
}
