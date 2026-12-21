package corrections

import (
	"context"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// GetAttachment devolve bytes de um anexo da submissão.
func (s *Service) GetAttachment(ctx context.Context, actor lessonplan.Actor, id string, index int) ([]byte, string, error) {
	value, err := s.Get(ctx, actor, id)
	if err != nil {
		return nil, "", err
	}
	if index < 0 || index >= len(value.Attachments) {
		return nil, "", lessonplan.NotFound("anexo não encontrado")
	}
	if s.store == nil {
		return nil, "", lessonplan.Internal("armazenamento de scans indisponível", nil)
	}
	att := value.Attachments[index]
	data, _, err := s.store.Get(ctx, att.StorageKey)
	if err != nil {
		return nil, "", lessonplan.NotFound("anexo não encontrado")
	}
	ct := att.ContentType
	if ct == "" {
		ct = "application/octet-stream"
	}
	return data, ct, nil
}

// ClearAttachmentsByKeys remove anexos cujo blob foi purgado.
func (s *Service) ClearAttachmentsByKeys(ctx context.Context, keys []string) (int, error) {
	if len(keys) == 0 {
		return 0, nil
	}
	want := make(map[string]struct{}, len(keys))
	tenants := make(map[string]struct{})
	for _, k := range keys {
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		want[k] = struct{}{}
		if i := strings.IndexByte(k, '/'); i > 0 {
			tenants[k[:i]] = struct{}{}
		}
	}
	n := 0
	now := s.clock.Now()
	for tenant := range tenants {
		items, err := s.repo.ListSubmissions(ctx, tenant, "", ports.CorrectionFilter{})
		if err != nil {
			return n, err
		}
		for _, item := range items {
			kept := make([]correction.Attachment, 0, len(item.Attachments))
			removed := false
			for _, att := range item.Attachments {
				if _, ok := want[att.StorageKey]; ok {
					removed = true
					continue
				}
				kept = append(kept, att)
			}
			if !removed {
				continue
			}
			item.Attachments = kept
			item.UpdatedAt = now
			if err := s.repo.UpdateSubmission(ctx, item); err != nil {
				return n, err
			}
			n++
		}
	}
	return n, nil
}
