package memrepo

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/attendance"
	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	domainsettings "github.com/tonnarruda/didax/backend/internal/domain/settings"
)

// GetSettings busca as preferências de um usuário.
func (r *Repo) GetSettings(_ context.Context, tenantID, userID string) (*domainsettings.Settings, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	got, ok := r.settings[tenantID+"/"+userID]
	if !ok {
		return nil, lessonplan.NotFound("configurações não encontradas")
	}
	return cloneSettings(got), nil
}

// DisplayName devolve o nome de exibição que o usuário escolheu, ou "" quando
// ele segue o nome cadastrado no backoffice.
func (r *Repo) DisplayName(_ context.Context, tenantID, userID string) (string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if got, ok := r.settings[tenantID+"/"+userID]; ok {
		return strings.TrimSpace(got.DisplayName), nil
	}
	return "", nil
}

// DisplayNames devolve os nomes de exibição não vazios da escola, por usuário.
func (r *Repo) DisplayNames(_ context.Context, tenantID string) (map[string]string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := map[string]string{}
	for _, got := range r.settings {
		if n := strings.TrimSpace(got.DisplayName); got.TenantID == tenantID && n != "" {
			out[got.UserID] = n
		}
	}
	return out, nil
}

// UpsertSettings cria ou substitui as preferências.
func (r *Repo) UpsertSettings(_ context.Context, got *domainsettings.Settings) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.settings[got.TenantID+"/"+got.UserID] = cloneSettings(got)
	return nil
}

// InsertCalendarEvent grava um evento.
func (r *Repo) InsertCalendarEvent(_ context.Context, event *calevent.Event) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := event.TenantID + "/" + event.ID
	if _, ok := r.events[key]; ok {
		return lessonplan.Conflict("evento já existe")
	}
	r.events[key] = cloneEvent(event)
	return nil
}

// FindCalendarEventByID busca um evento.
func (r *Repo) FindCalendarEventByID(_ context.Context, tenantID, id string) (*calevent.Event, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	event, ok := r.events[tenantID+"/"+id]
	if !ok {
		return nil, lessonplan.NotFound("evento não encontrado")
	}
	return cloneEvent(event), nil
}

// ListCalendarEvents lista eventos que intersectam um intervalo.
func (r *Repo) ListCalendarEvents(_ context.Context, tenantID, ownerID string, from, to time.Time) ([]*calevent.Event, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*calevent.Event, 0)
	for _, event := range r.events {
		if event.TenantID == tenantID && event.OwnerID == ownerID &&
			event.StartsAt.Before(to) && event.EndsAt.After(from) {
			out = append(out, cloneEvent(event))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].StartsAt.Before(out[j].StartsAt) })
	return out, nil
}

// ListClassCalendarEvents lista os eventos das turmas que intersectam o intervalo.
func (r *Repo) ListClassCalendarEvents(_ context.Context, tenantID string, classIDs []string, from, to time.Time) ([]*calevent.Event, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	want := make(map[string]bool, len(classIDs))
	for _, id := range classIDs {
		want[id] = true
	}
	out := make([]*calevent.Event, 0)
	for _, event := range r.events {
		if event.TenantID == tenantID && event.ClassID != "" && want[event.ClassID] &&
			event.StartsAt.Before(to) && event.EndsAt.After(from) {
			out = append(out, cloneEvent(event))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].StartsAt.Before(out[j].StartsAt) })
	return out, nil
}

// ListCalendarEventsByRef lista os eventos que apontam para os registros dados.
func (r *Repo) ListCalendarEventsByRef(_ context.Context, tenantID, refType string, refIDs []string) ([]*calevent.Event, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	want := make(map[string]bool, len(refIDs))
	for _, id := range refIDs {
		want[id] = true
	}
	out := make([]*calevent.Event, 0)
	for _, event := range r.events {
		if event.TenantID == tenantID && event.RefType == refType && want[event.RefID] {
			out = append(out, cloneEvent(event))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].StartsAt.Before(out[j].StartsAt) })
	return out, nil
}

// UpdateCalendarEvent substitui um evento.
func (r *Repo) UpdateCalendarEvent(_ context.Context, event *calevent.Event) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := event.TenantID + "/" + event.ID
	if _, ok := r.events[key]; !ok {
		return lessonplan.NotFound("evento não encontrado")
	}
	r.events[key] = cloneEvent(event)
	return nil
}

// DeleteCalendarEvent remove um evento.
func (r *Repo) DeleteCalendarEvent(_ context.Context, tenantID, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := tenantID + "/" + id
	if _, ok := r.events[key]; !ok {
		return lessonplan.NotFound("evento não encontrado")
	}
	delete(r.events, key)
	return nil
}

// UpsertAttendance cria ou substitui a frequência por turma e data.
func (r *Repo) UpsertAttendance(_ context.Context, session *attendance.AttendanceSession) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := session.TenantID + "/" + session.ClassID + "/" + session.Subject + "/" + session.Date
	if current, ok := r.attendance[key]; ok {
		session.ID = current.ID
		session.CreatedAt = current.CreatedAt
	}
	r.attendance[key] = cloneAttendance(session)
	return nil
}

// ListAttendance lista as frequências da turma.
func (r *Repo) ListAttendance(_ context.Context, tenantID, classID string) ([]*attendance.AttendanceSession, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*attendance.AttendanceSession, 0)
	for _, session := range r.attendance {
		if session.TenantID == tenantID && session.ClassID == classID {
			out = append(out, cloneAttendance(session))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date > out[j].Date })
	return out, nil
}

func cloneSettings(in *domainsettings.Settings) *domainsettings.Settings {
	out := *in
	out.QuickActions = append([]string(nil), in.QuickActions...)
	return &out
}

func cloneEvent(in *calevent.Event) *calevent.Event {
	out := *in
	if in.Record != nil {
		r := *in.Record
		out.Record = &r
	}
	return &out
}

func cloneAttendance(in *attendance.AttendanceSession) *attendance.AttendanceSession {
	out := *in
	out.Marks = append([]attendance.Mark(nil), in.Marks...)
	return &out
}

// RelinkAttendanceStudent troca oldID por newID nas marcações da turma.
func (r *Repo) RelinkAttendanceStudent(_ context.Context, tenantID, classID, oldID, newID string, now time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, session := range r.attendance {
		if session.TenantID != tenantID || session.ClassID != classID {
			continue
		}
		hasNew, oldAt := false, -1
		for i, mark := range session.Marks {
			switch mark.StudentID {
			case newID:
				hasNew = true
			case oldID:
				oldAt = i
			}
		}
		if oldAt < 0 {
			continue
		}
		if hasNew {
			session.Marks = append(session.Marks[:oldAt:oldAt], session.Marks[oldAt+1:]...)
		} else {
			session.Marks[oldAt].StudentID = newID
		}
		session.UpdatedAt = now
	}
	return nil
}
