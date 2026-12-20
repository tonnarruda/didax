package mongo

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
	"github.com/tonnarruda/didax/backend/internal/domain/history"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	collCalendar = "calendar_events"
	collHistory  = "history"
)

func (s *Store) phase9Ready() {
	if s.events == nil {
		s.events = s.db.Collection(collCalendar)
	}
	if s.history == nil {
		s.history = s.db.Collection(collHistory)
	}
}

// EnsurePhase9Indexes cria os índices da Fase 9.
func (s *Store) EnsurePhase9Indexes(ctx context.Context) error {
	s.phase9Ready()
	if _, err := s.events.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "tenantid", Value: 1}, {Key: "startsat", Value: 1}},
		Options: options.Index().SetName("calendar_tenant_start"),
	}); err != nil {
		return err
	}
	_, err := s.history.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "tenantid", Value: 1}, {Key: "at", Value: -1}},
		Options: options.Index().SetName("history_tenant_at"),
	})
	return err
}

// InsertCalendarEvent grava o evento.
func (s *Store) InsertCalendarEvent(ctx context.Context, value calevent.Event) error {
	s.phase9Ready()
	_, err := s.events.InsertOne(ctx, value)
	return err
}

// UpdateCalendarEvent substitui o evento.
func (s *Store) UpdateCalendarEvent(ctx context.Context, value calevent.Event) error {
	s.phase9Ready()
	res, err := s.events.ReplaceOne(ctx, bson.M{"id": value.ID, "tenantid": value.TenantID}, value)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

// FindCalendarEvent busca o evento na escola.
func (s *Store) FindCalendarEvent(ctx context.Context, tenantID, id string) (calevent.Event, error) {
	s.phase9Ready()
	var value calevent.Event
	err := s.events.FindOne(ctx, bson.M{"id": id, "tenantid": tenantID}).Decode(&value)
	return value, mapNotFound(err)
}

// ListCalendarEvents lista os eventos da escola.
func (s *Store) ListCalendarEvents(ctx context.Context, tenantID string) ([]calevent.Event, error) {
	s.phase9Ready()
	return findAll[calevent.Event](ctx, s.events, bson.M{"tenantid": tenantID})
}

// DeleteCalendarEvent apaga o evento.
func (s *Store) DeleteCalendarEvent(ctx context.Context, tenantID, id string) error {
	s.phase9Ready()
	res, err := s.events.DeleteOne(ctx, bson.M{"id": id, "tenantid": tenantID})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return ErrNotFound
	}
	return nil
}

// InsertHistory grava uma entrada do histórico.
func (s *Store) InsertHistory(ctx context.Context, value history.Entry) error {
	s.phase9Ready()
	_, err := s.history.InsertOne(ctx, value)
	return err
}

// ListHistory lista o histórico da escola.
func (s *Store) ListHistory(ctx context.Context, tenantID string) ([]history.Entry, error) {
	s.phase9Ready()
	return findAll[history.Entry](ctx, s.history, bson.M{"tenantid": tenantID})
}
