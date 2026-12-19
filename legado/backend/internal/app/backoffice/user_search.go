package backoffice

import (
	"context"
	"time"

	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// UserListItem é um usuário na busca global do backoffice (§3.3). Não carrega
// senha nem hash.
type UserListItem struct {
	ID          string
	Name        string
	Email       string
	Username    string
	Role        lessonplan.Role
	Status      domainid.Status
	SchoolID    string
	SchoolName  string
	CreatedAt   time.Time
	LastLoginAt *time.Time
}

// UserPage é uma página da busca.
type UserPage struct {
	Items  []UserListItem
	Total  int64
	Offset int
	Limit  int
}

// SearchUsers busca usuários de todas as escolas por nome, e-mail ou escola.
func (s *Service) SearchUsers(ctx context.Context, f ports.UserSearchFilter) (*UserPage, error) {
	searcher, ok := s.users.(ports.UserSearcher)
	if !ok {
		return nil, lessonplan.Internal("busca de usuários indisponível", nil)
	}
	if f.Limit <= 0 || f.Limit > 100 {
		f.Limit = 25
	}
	if f.Offset < 0 {
		f.Offset = 0
	}
	users, total, err := searcher.SearchUsers(ctx, f)
	if err != nil {
		return nil, err
	}
	names := map[string]string{}
	if schools, err := s.schools.ListSchools(ctx); err == nil {
		for _, sc := range schools {
			names[sc.ID] = sc.Name
		}
	}
	page := &UserPage{Items: make([]UserListItem, 0, len(users)), Total: total, Offset: f.Offset, Limit: f.Limit}
	for _, u := range users {
		status := u.Status
		if status == "" {
			status = domainid.StatusActive
		}
		page.Items = append(page.Items, UserListItem{
			ID: u.ID, Name: u.Name, Email: u.Email, Username: u.Username, Role: u.Role, Status: status,
			SchoolID: u.TenantID, SchoolName: names[u.TenantID], CreatedAt: u.CreatedAt, LastLoginAt: u.LastLoginAt,
		})
	}
	return page, nil
}

// ListAuditFiltered lê a auditoria com filtros de escola, operador e ação.
func (s *Service) ListAuditFiltered(ctx context.Context, f ports.AuditFilter) ([]operator.AuditEntry, error) {
	if s.audit == nil {
		return []operator.AuditEntry{}, nil
	}
	if f.Limit <= 0 || f.Limit > 500 {
		f.Limit = 200
	}
	return s.audit.ListAudit(ctx, f)
}
