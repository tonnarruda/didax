package memrepo

import (
	"context"
	"sort"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// SearchUsers busca usuários de todas as escolas (backoffice §3.3), paginado.
func (r *Repo) SearchUsers(_ context.Context, f ports.UserSearchFilter) ([]*identity.User, int64, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	term := strings.ToLower(strings.TrimSpace(f.Query))
	all := make([]*identity.User, 0)
	for _, u := range r.usersByID {
		if f.TenantID != "" && u.TenantID != f.TenantID {
			continue
		}
		if f.Role != "" && string(u.Role) != f.Role {
			continue
		}
		if f.Status != "" {
			st := string(u.Status)
			if st == "" {
				st = string(identity.StatusActive)
			}
			if st != f.Status {
				continue
			}
		}
		if term != "" && !strings.Contains(strings.ToLower(u.Name), term) &&
			!strings.Contains(strings.ToLower(u.Email), term) && !strings.Contains(strings.ToLower(u.Username), term) {
			continue
		}
		cp := *u
		cp.PasswordHash = ""
		all = append(all, &cp)
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].Name != all[j].Name {
			return all[i].Name < all[j].Name
		}
		return all[i].ID < all[j].ID
	})
	total := int64(len(all))
	limit := f.Limit
	if limit <= 0 || limit > 100 {
		limit = 25
	}
	start := f.Offset
	if start < 0 {
		start = 0
	}
	if start > len(all) {
		start = len(all)
	}
	end := start + limit
	if end > len(all) {
		end = len(all)
	}
	return all[start:end], total, nil
}
