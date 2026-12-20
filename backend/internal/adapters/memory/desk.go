package memory

import (
	"context"
	"sort"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/notice"
	"github.com/tonnarruda/didax/backend/internal/domain/search"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// InsertNotice grava o aviso da pessoa.
func (s *Store) InsertNotice(_ context.Context, value notice.Notice) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !sys.ValidID(value.ID) || !sys.ValidID(value.TenantID) {
		return ErrNotFound
	}
	s.notices[value.ID] = value
	return nil
}

// UpdateNotice substitui o aviso.
func (s *Store) UpdateNotice(_ context.Context, value notice.Notice) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.notices[value.ID]
	if !ok || current.TenantID != value.TenantID {
		return ErrNotFound
	}
	s.notices[value.ID] = value
	return nil
}

// FindNotice busca o aviso na escola.
func (s *Store) FindNotice(_ context.Context, tenantID, id string) (notice.Notice, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.notices[id]
	if !ok || value.TenantID != tenantID {
		return notice.Notice{}, ErrNotFound
	}
	return value, nil
}

// FindNoticeByKey busca o aviso pela chave da pessoa.
func (s *Store) FindNoticeByKey(_ context.Context, tenantID, key string) (notice.Notice, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, value := range s.notices {
		if value.TenantID == tenantID && value.Key == key {
			return value, nil
		}
	}
	return notice.Notice{}, ErrNotFound
}

// ListNotices lista os avisos da pessoa, do mais novo para o mais antigo.
func (s *Store) ListNotices(_ context.Context, tenantID, userID string) ([]notice.Notice, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []notice.Notice{}
	for _, value := range s.notices {
		if value.TenantID == tenantID && value.UserID == userID {
			out = append(out, value)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

// InsertSearchDoc grava um documento de busca da escola.
func (s *Store) InsertSearchDoc(_ context.Context, value search.Doc) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !sys.ValidID(value.ID) || !sys.ValidID(value.TenantID) {
		return ErrNotFound
	}
	s.searchDocs[value.ID] = value
	return nil
}

// SearchDocs busca planos, avaliações e materiais da escola.
func (s *Store) SearchDocs(_ context.Context, tenantID, query string, limit int) ([]search.Doc, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	needle := strings.ToLower(strings.TrimSpace(query))
	out := []search.Doc{}
	for _, value := range s.searchDocs {
		if value.TenantID != tenantID {
			continue
		}
		if needle != "" && !strings.Contains(strings.ToLower(value.Title), needle) {
			continue
		}
		out = append(out, value)
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out, nil
}
