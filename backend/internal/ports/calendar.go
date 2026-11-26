package ports

import (
	"context"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
)

// CalendarRepository persiste eventos de calendário.
type CalendarRepository interface {
	InsertCalendarEvent(ctx context.Context, event *calevent.Event) error
	FindCalendarEventByID(ctx context.Context, tenantID, id string) (*calevent.Event, error)
	ListCalendarEvents(ctx context.Context, tenantID, ownerID string, from, to time.Time) ([]*calevent.Event, error)
	// ListClassCalendarEvents lista os eventos das turmas dadas (visão do aluno).
	ListClassCalendarEvents(ctx context.Context, tenantID string, classIDs []string, from, to time.Time) ([]*calevent.Event, error)
	// ListCalendarEventsByRef lista os eventos que apontam para os registros
	// dados (ex.: as aulas de um plano), em ordem de início.
	ListCalendarEventsByRef(ctx context.Context, tenantID, refType string, refIDs []string) ([]*calevent.Event, error)
	UpdateCalendarEvent(ctx context.Context, event *calevent.Event) error
	DeleteCalendarEvent(ctx context.Context, tenantID, id string) error
}
