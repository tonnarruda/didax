package memory

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
	"github.com/tonnarruda/didax/backend/internal/domain/history"
)

// InsertCalendarEvent grava o evento.
func (s *Store) InsertCalendarEvent(_ context.Context, value calevent.Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events[value.ID] = value
	return nil
}

// UpdateCalendarEvent substitui o evento.
func (s *Store) UpdateCalendarEvent(_ context.Context, value calevent.Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.events[value.ID]
	if !ok || current.TenantID != value.TenantID {
		return ErrNotFound
	}
	s.events[value.ID] = value
	return nil
}

// FindCalendarEvent busca o evento na escola.
func (s *Store) FindCalendarEvent(_ context.Context, tenantID, id string) (calevent.Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.events[id]
	if !ok || value.TenantID != tenantID {
		return calevent.Event{}, ErrNotFound
	}
	return value, nil
}

// ListCalendarEvents lista os eventos da escola.
func (s *Store) ListCalendarEvents(_ context.Context, tenantID string) ([]calevent.Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []calevent.Event{}
	for _, value := range s.events {
		if value.TenantID == tenantID {
			out = append(out, value)
		}
	}
	return out, nil
}

// DeleteCalendarEvent apaga o evento.
func (s *Store) DeleteCalendarEvent(_ context.Context, tenantID, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, ok := s.events[id]
	if !ok || value.TenantID != tenantID {
		return ErrNotFound
	}
	delete(s.events, id)
	return nil
}

// InsertHistory grava uma entrada do histórico.
func (s *Store) InsertHistory(_ context.Context, value history.Entry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.history[value.ID] = value
	return nil
}

// ListHistory lista o histórico da escola.
func (s *Store) ListHistory(_ context.Context, tenantID string) ([]history.Entry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []history.Entry{}
	for _, value := range s.history {
		if value.TenantID == tenantID {
			out = append(out, value)
		}
	}
	return out, nil
}
