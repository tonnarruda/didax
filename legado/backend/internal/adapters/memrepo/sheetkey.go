package memrepo

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/ports"
)

// LoadOrCreateSheetKey guarda a chave das folhas na memória do repositório.
func (r *Repo) LoadOrCreateSheetKey(_ context.Context, candidate []byte) ([]byte, error) {
	m := r.scans
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.sheetKey == nil {
		m.sheetKey = append([]byte(nil), candidate...)
	}
	return append([]byte(nil), m.sheetKey...), nil
}

var _ ports.SheetKeyStore = (*Repo)(nil)
