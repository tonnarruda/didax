// Package desk monta a home, os avisos, a dica do dia e a busca da Fase 3.
package desk

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/notice"
	"github.com/tonnarruda/didax/backend/internal/domain/search"
	"github.com/tonnarruda/didax/backend/internal/domain/tip"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

var (
	// ErrForbidden é ação fora do papel.
	ErrForbidden = errors.New("sem permissão")
	// ErrNotFound é registro inexistente nesta escola.
	ErrNotFound = errors.New("não encontrado")
	// ErrValidation é entrada recusada.
	ErrValidation = errors.New("dados inválidos")
)

const (
	noticeLimit = 50
	searchLimit = 20
	minQuery    = 2
)

// Store persiste avisos e documentos de busca, sempre com tenant.
type Store interface {
	InsertNotice(ctx context.Context, value notice.Notice) error
	UpdateNotice(ctx context.Context, value notice.Notice) error
	FindNotice(ctx context.Context, tenantID, id string) (notice.Notice, error)
	FindNoticeByKey(ctx context.Context, tenantID, key string) (notice.Notice, error)
	ListNotices(ctx context.Context, tenantID, userID string) ([]notice.Notice, error)
	InsertSearchDoc(ctx context.Context, value SearchDoc) error
	SearchDocs(ctx context.Context, tenantID, query string, limit int) ([]SearchDoc, error)
}

// SearchDoc é um plano, avaliação ou material indexado para a busca.
type SearchDoc = search.Doc

// ClassCard é a turma na home.
type ClassCard struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Grade string `json:"grade"`
}

// QueueItem é um item de fila pedagógica. Fica vazio até as fases 4 a 8.
type QueueItem struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	When  string `json:"when,omitempty"`
	Path  string `json:"path,omitempty"`
}

// Stats é o recorte numérico da escola ou do recorte visível.
type Stats struct {
	Classes  int `json:"classes"`
	Students int `json:"students"`
	Teachers int `json:"teachers"`
}

// Home é a página inicial do papel.
type Home struct {
	Role             string      `json:"role"`
	Greeting         string      `json:"greeting"`
	Classes          []ClassCard `json:"classes"`
	ToCorrect        []QueueItem `json:"to_correct"`
	ToPrepare        []QueueItem `json:"to_prepare"`
	Today            []QueueItem `json:"today"`
	PendingApprovals []QueueItem `json:"pending_approvals"`
	Stats            *Stats      `json:"stats,omitempty"`
	Tip              *tip.Tip    `json:"tip,omitempty"`
}

// Service executa as regras da Fase 3.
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

func canSearch(role identity.Role) bool {
	return role == identity.RoleProfessor || role == identity.RoleCoordinator || role == identity.RoleAdmin
}

func canTip(role identity.Role) bool {
	return role == identity.RoleProfessor || role == identity.RoleCoordinator || role == identity.RoleAdmin
}

// Home monta a página inicial do ator.
func (s *Service) Home(ctx context.Context, actor campus.Actor) (Home, error) {
	if actor.TenantID == "" || actor.UserID == "" {
		return Home{}, ErrForbidden
	}
	role := roleOf(actor)
	home := Home{
		Role:     string(actor.Role),
		Greeting: greeting(actor.Name),
		Classes:          []ClassCard{},
		ToCorrect:        []QueueItem{},
		ToPrepare:        []QueueItem{},
		Today:            []QueueItem{},
		PendingApprovals: []QueueItem{},
	}
	if actor.Support {
		home.Role = "administrador"
	}
	if role == identity.RoleGuardian {
		return home, nil
	}
	classes, err := s.campus.ListClasses(ctx, actor, false, 0)
	if err != nil {
		return Home{}, mapCampus(err)
	}
	home.Classes = classCards(classes)
	switch role {
	case identity.RoleProfessor:
		home.ToCorrect = []QueueItem{}
		home.ToPrepare = []QueueItem{}
		item := tip.ForDay(s.clock.Now())
		home.Tip = &item
	case identity.RoleCoordinator, identity.RoleAdmin:
		stats, err := s.stats(ctx, actor, classes)
		if err != nil {
			return Home{}, err
		}
		home.Stats = stats
		home.ToCorrect = []QueueItem{}
		home.PendingApprovals = []QueueItem{}
		item := tip.ForDay(s.clock.Now())
		home.Tip = &item
	case identity.RoleDirector:
		stats, err := s.stats(ctx, actor, classes)
		if err != nil {
			return Home{}, err
		}
		home.Stats = stats
	case identity.RoleStudent:
		home.Today = []QueueItem{}
	}
	return home, nil
}

func (s *Service) stats(ctx context.Context, actor campus.Actor, classes []classroom.Class) (*Stats, error) {
	students, err := s.campus.ListStudents(ctx, actor)
	if err != nil {
		return nil, mapCampus(err)
	}
	teachers := 0
	if roleOf(actor) != identity.RoleProfessor {
		list, err := s.campus.ListTeachers(ctx, actor)
		if err != nil && !errors.Is(err, campus.ErrForbidden) {
			return nil, mapCampus(err)
		}
		teachers = len(list)
	}
	return &Stats{Classes: len(classes), Students: len(students), Teachers: teachers}, nil
}

// ListNotices lista os avisos da pessoa e cria o de boas-vindas se ainda não houver.
func (s *Service) ListNotices(ctx context.Context, actor campus.Actor) ([]notice.Notice, error) {
	if actor.TenantID == "" || actor.UserID == "" {
		return nil, ErrForbidden
	}
	if err := s.ensureWelcome(ctx, actor); err != nil {
		return nil, err
	}
	items, err := s.store.ListNotices(ctx, actor.TenantID, actor.UserID)
	if err != nil {
		return nil, err
	}
	if len(items) > noticeLimit {
		items = items[:noticeLimit]
	}
	return items, nil
}

// MarkNoticeRead marca o aviso da própria pessoa.
func (s *Service) MarkNoticeRead(ctx context.Context, actor campus.Actor, id string) error {
	if actor.TenantID == "" || actor.UserID == "" {
		return ErrForbidden
	}
	item, err := s.store.FindNotice(ctx, actor.TenantID, id)
	if err != nil || item.UserID != actor.UserID {
		return ErrNotFound
	}
	item.MarkRead(s.clock.Now())
	return s.store.UpdateNotice(ctx, item)
}

// Tip devolve a dica do dia para professor e coordenação.
func (s *Service) Tip(ctx context.Context, actor campus.Actor) (tip.Tip, error) {
	if actor.TenantID == "" {
		return tip.Tip{}, ErrForbidden
	}
	if !canTip(roleOf(actor)) {
		return tip.Tip{}, ErrForbidden
	}
	return tip.ForDay(s.clock.Now()), nil
}

// Search busca planos, avaliações e materiais da escola.
func (s *Service) Search(ctx context.Context, actor campus.Actor, query string) ([]SearchDoc, error) {
	if actor.TenantID == "" {
		return nil, ErrForbidden
	}
	if !canSearch(roleOf(actor)) {
		return nil, ErrForbidden
	}
	query = strings.TrimSpace(query)
	if utf8.RuneCountInString(query) < minQuery {
		return []SearchDoc{}, nil
	}
	items, err := s.store.SearchDocs(ctx, actor.TenantID, query, searchLimit)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []SearchDoc{}
	}
	return items, nil
}

func (s *Service) ensureWelcome(ctx context.Context, actor campus.Actor) error {
	key := notice.Key(actor.UserID, "welcome")
	if _, err := s.store.FindNoticeByKey(ctx, actor.TenantID, key); err == nil {
		return nil
	}
	item, err := notice.New(sys.NewID(), actor.TenantID, actor.UserID, "welcome", notice.KindInfo, "Bem-vindo ao Didax", "A escola já está neste endereço. Os avisos da rotina aparecem aqui.", "primeiro acesso", "/", s.clock.Now())
	if err != nil {
		return err
	}
	return s.store.InsertNotice(ctx, *item)
}

func greeting(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "Olá."
	}
	return "Olá, " + name + "."
}

func classCards(items []classroom.Class) []ClassCard {
	out := make([]ClassCard, 0, len(items))
	for _, item := range items {
		out = append(out, ClassCard{ID: item.ID, Name: item.Name, Grade: item.Grade})
	}
	return out
}

func mapCampus(err error) error {
	switch {
	case errors.Is(err, campus.ErrForbidden):
		return ErrForbidden
	case errors.Is(err, campus.ErrNotFound):
		return ErrNotFound
	default:
		return err
	}
}
