package backoffice

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Chamados de suporte (RF-009, D-17).
const (
	KindTickets         = "support_tickets"
	ActionTicketCreate  = "chamado.criar"
	ActionTicketUpdate  = "chamado.alterar"
	ActionTicketComment = "chamado.observacao"
)

// Status e prioridades do chamado.
const (
	TicketOpen            = "open"
	TicketInProgress      = "in_progress"
	TicketWaitingCustomer = "waiting_customer"
	TicketResolved        = "resolved"
	TicketClosed          = "closed"

	PriorityLow      = "low"
	PriorityMedium   = "medium"
	PriorityHigh     = "high"
	PriorityCritical = "critical"
)

var (
	ticketStatuses   = []string{TicketOpen, TicketInProgress, TicketWaitingCustomer, TicketResolved, TicketClosed}
	ticketPriorities = []string{PriorityLow, PriorityMedium, PriorityHigh, PriorityCritical}
	// TicketCategories são as categorias do chamado.
	TicketCategories = []string{"acesso", "uso_da_plataforma", "ia", "correcao", "financeiro", "cadastro", "integracao", "outro"}
)

func oneOf(v string, list []string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// TicketEvent é um item do histórico do chamado.
type TicketEvent struct {
	At     time.Time `json:"at"`
	By     string    `json:"by"`
	Kind   string    `json:"kind"` // criado, status, prioridade, responsavel, observacao, edicao
	Detail string    `json:"detail"`
}

// Ticket é um chamado.
type Ticket struct {
	ID             string        `json:"id"`
	Number         int           `json:"number"`
	Title          string        `json:"title"`
	Description    string        `json:"description"`
	Category       string        `json:"category"`
	OrganizationID string        `json:"organization_id"`
	SchoolID       string        `json:"school_id"`
	UserID         string        `json:"user_id"`
	UserName       string        `json:"user_name"`
	Assignee       string        `json:"assignee"`
	Priority       string        `json:"priority"`
	Status         string        `json:"status"`
	OpenedAt       time.Time     `json:"opened_at"`
	OpenedBy       string        `json:"opened_by"`
	ResolvedAt     *time.Time    `json:"resolved_at,omitempty"`
	UpdatedAt      time.Time     `json:"updated_at"`
	Events         []TicketEvent `json:"events"`
}

// TicketInput cria ou edita o chamado.
type TicketInput struct {
	Title, Description, Category string
	OrganizationID, SchoolID     string
	UserID                       string
	Assignee                     string
	Priority                     string
}

func (s *Service) validateTicket(ctx context.Context, in *TicketInput) error {
	in.Title = strings.TrimSpace(in.Title)
	in.Description = strings.TrimSpace(in.Description)
	in.Assignee = strings.TrimSpace(strings.ToLower(in.Assignee))
	var fe []lessonplan.FieldError
	add := func(f, r string) { fe = append(fe, lessonplan.FieldError{Field: f, Reason: r}) }
	if in.Title == "" || utf8.RuneCountInString(in.Title) > 160 {
		add("title", "invalid")
	}
	if utf8.RuneCountInString(in.Description) > 10_000 {
		add("description", "too_long")
	}
	if !oneOf(in.Category, TicketCategories) {
		add("category", "invalid")
	}
	if in.Priority == "" {
		in.Priority = PriorityMedium
	}
	if !oneOf(in.Priority, ticketPriorities) {
		add("priority", "invalid")
	}
	if in.SchoolID != "" {
		if _, err := s.schools.FindSchool(ctx, in.SchoolID); err != nil {
			add("school_id", "invalid")
		} else if in.OrganizationID == "" {
			if orgOf, err := s.SchoolOrganizations(ctx); err == nil {
				in.OrganizationID = orgOf[in.SchoolID]
			}
		}
	}
	if in.OrganizationID != "" {
		if _, err := s.FindOrganization(ctx, in.OrganizationID); err != nil {
			add("organization_id", "invalid")
		}
	}
	if in.UserID != "" {
		u, err := s.users.FindUserByID(ctx, in.UserID)
		if err != nil || (in.SchoolID != "" && u.TenantID != in.SchoolID) {
			add("user_id", "invalid")
		}
	}
	if in.Assignee != "" && s.operators != nil {
		if _, err := s.operators.FindOperatorByEmail(ctx, in.Assignee); err != nil {
			add("assignee", "invalid")
		}
	}
	if len(fe) > 0 {
		return lessonplan.Invalid("confira os campos do chamado", fe...)
	}
	return nil
}

// ListTickets lista os chamados, abertos e mais urgentes primeiro.
func (s *Service) ListTickets(ctx context.Context) ([]Ticket, error) {
	if err := s.needRecords(); err != nil {
		return nil, err
	}
	var list []Ticket
	if err := s.records.ListRecords(ctx, KindTickets, &list); err != nil {
		return nil, err
	}
	rank := func(t Ticket) int {
		if t.Status == TicketResolved || t.Status == TicketClosed {
			return 10
		}
		for i, p := range ticketPriorities {
			if p == t.Priority {
				return 4 - i
			}
		}
		return 5
	}
	sort.SliceStable(list, func(i, j int) bool {
		if ri, rj := rank(list[i]), rank(list[j]); ri != rj {
			return ri < rj
		}
		return list[i].OpenedAt.After(list[j].OpenedAt)
	})
	return list, nil
}

// FindTicket lê um chamado.
func (s *Service) FindTicket(ctx context.Context, id string) (*Ticket, error) {
	if err := s.needRecords(); err != nil {
		return nil, err
	}
	var t Ticket
	if err := s.records.GetRecord(ctx, KindTickets, id, &t); err != nil {
		if isNotFound(err) {
			return nil, lessonplan.NotFound("chamado não encontrado")
		}
		return nil, err
	}
	return &t, nil
}

// CreateTicket abre um chamado.
func (s *Service) CreateTicket(ctx context.Context, in TicketInput) (*Ticket, error) {
	if err := s.needRecords(); err != nil {
		return nil, err
	}
	if err := s.validateTicket(ctx, &in); err != nil {
		return nil, err
	}
	s.orgMu.Lock()
	defer s.orgMu.Unlock()
	list, err := s.ListTickets(ctx)
	if err != nil {
		return nil, err
	}
	number := 1
	for _, t := range list {
		if t.Number >= number {
			number = t.Number + 1
		}
	}
	now := s.clock.Now()
	by := s.actor(ctx)
	t := Ticket{
		ID: s.ids.NewID("tkt"), Number: number, Title: in.Title, Description: in.Description, Category: in.Category,
		OrganizationID: in.OrganizationID, SchoolID: in.SchoolID, UserID: in.UserID, Assignee: in.Assignee,
		Priority: in.Priority, Status: TicketOpen, OpenedAt: now, OpenedBy: by, UpdatedAt: now,
		Events: []TicketEvent{{At: now, By: by, Kind: "criado", Detail: "chamado aberto"}},
	}
	if in.UserID != "" {
		if u, err := s.users.FindUserByID(ctx, in.UserID); err == nil {
			t.UserName = u.Name
		}
	}
	if err := s.records.InsertRecord(ctx, KindTickets, t.ID, t); err != nil {
		return nil, err
	}
	return &t, s.record(ctx, ActionTicketCreate, t.SchoolID, t.ID, fmt.Sprintf("#%d %s (%s)", t.Number, t.Title, t.Priority))
}

// TicketUpdate altera status, prioridade, responsável ou cadastro.
type TicketUpdate struct {
	Status   *string
	Priority *string
	Assignee *string
	Edit     *TicketInput
	// Note é uma observação interna; não vai para a escola.
	Note string
}

// UpdateTicket aplica a alteração e registra cada mudança no histórico.
func (s *Service) UpdateTicket(ctx context.Context, id string, u TicketUpdate) (*Ticket, error) {
	t, err := s.FindTicket(ctx, id)
	if err != nil {
		return nil, err
	}
	now := s.clock.Now()
	by := s.actor(ctx)
	var events []TicketEvent
	ev := func(kind, detail string) {
		events = append(events, TicketEvent{At: now, By: by, Kind: kind, Detail: detail})
	}
	if u.Edit != nil {
		in := *u.Edit
		in.Priority = t.Priority
		in.Assignee = t.Assignee
		if err := s.validateTicket(ctx, &in); err != nil {
			return nil, err
		}
		var changed []string
		if in.Title != t.Title {
			changed = append(changed, "título")
		}
		if in.Description != t.Description {
			changed = append(changed, "descrição")
		}
		if in.Category != t.Category {
			changed = append(changed, fmt.Sprintf("categoria %s → %s", t.Category, in.Category))
		}
		if in.SchoolID != t.SchoolID || in.OrganizationID != t.OrganizationID || in.UserID != t.UserID {
			changed = append(changed, "vínculos")
		}
		t.Title, t.Description, t.Category, t.SchoolID, t.OrganizationID, t.UserID = in.Title, in.Description, in.Category, in.SchoolID, in.OrganizationID, in.UserID
		if len(changed) > 0 {
			ev("edicao", strings.Join(changed, "; "))
		}
	}
	if u.Priority != nil && *u.Priority != t.Priority {
		if !oneOf(*u.Priority, ticketPriorities) {
			return nil, lessonplan.Invalid("prioridade inválida", lessonplan.FieldError{Field: "priority", Reason: "invalid"})
		}
		ev("prioridade", t.Priority+" → "+*u.Priority)
		t.Priority = *u.Priority
	}
	if u.Assignee != nil {
		a := strings.TrimSpace(strings.ToLower(*u.Assignee))
		if a != t.Assignee {
			if a != "" && s.operators != nil {
				if _, err := s.operators.FindOperatorByEmail(ctx, a); err != nil {
					return nil, lessonplan.Invalid("responsável inválido", lessonplan.FieldError{Field: "assignee", Reason: "invalid"})
				}
			}
			ev("responsavel", orDash(t.Assignee)+" → "+orDash(a))
			t.Assignee = a
		}
	}
	if u.Status != nil && *u.Status != t.Status {
		if !oneOf(*u.Status, ticketStatuses) {
			return nil, lessonplan.Invalid("status inválido", lessonplan.FieldError{Field: "status", Reason: "invalid"})
		}
		if t.Status == TicketClosed && *u.Status != TicketOpen {
			return nil, lessonplan.Conflict("chamado fechado só pode ser reaberto")
		}
		ev("status", t.Status+" → "+*u.Status)
		t.Status = *u.Status
		switch t.Status {
		case TicketResolved, TicketClosed:
			if t.ResolvedAt == nil {
				r := now
				t.ResolvedAt = &r
			}
		default:
			t.ResolvedAt = nil
		}
	}
	note := strings.TrimSpace(u.Note)
	if note != "" {
		if utf8.RuneCountInString(note) > 5_000 {
			return nil, lessonplan.Invalid("observação longa demais", lessonplan.FieldError{Field: "note", Reason: "too_long"})
		}
		ev("observacao", note)
	}
	if len(events) == 0 {
		return t, nil
	}
	t.UpdatedAt = now
	t.Events = append(t.Events, events...)
	if err := s.records.PutRecord(ctx, KindTickets, t.ID, t); err != nil {
		return nil, err
	}
	var parts []string
	action := ActionTicketUpdate
	for _, e := range events {
		if e.Kind == "observacao" {
			if len(events) == 1 {
				action = ActionTicketComment
			}
			parts = append(parts, "observação interna")
			continue
		}
		parts = append(parts, e.Kind+": "+e.Detail)
	}
	return t, s.record(ctx, action, t.SchoolID, t.ID, fmt.Sprintf("#%d %s", t.Number, strings.Join(parts, "; ")))
}
