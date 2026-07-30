// Package aichat orquestra a conversa com a IA Didax.
package aichat

import (
	"context"
	"strings"
	"sync"

	"github.com/tonnarruda/didax/backend/internal/app/calendar"
	domainchat "github.com/tonnarruda/didax/backend/internal/domain/aichat"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// Service gerencia a conversa atual e a dica diária.
type Service struct {
	mu       sync.Mutex
	threads  map[string]*domainchat.Thread
	calendar *calendar.Service
	clock    sys.Clock
	ids      sys.IDGen
}

// New monta o serviço de conversa.
func New(calendar *calendar.Service, clock sys.Clock, ids sys.IDGen) *Service {
	return &Service{threads: map[string]*domainchat.Thread{}, calendar: calendar, clock: clock, ids: ids}
}

// EnsureThread devolve ou cria a conversa atual do ator.
func (s *Service) EnsureThread(_ context.Context, actor lessonplan.Actor) (*domainchat.Thread, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	key := actor.TenantID + ":" + actor.UserID
	if thread := s.threads[key]; thread != nil {
		return cloneThread(thread), nil
	}
	thread := domainchat.NewThread(s.ids.NewID("thr"), actor.TenantID, actor.UserID, s.clock.Now())
	s.threads[key] = thread
	return cloneThread(thread), nil
}

// ListMessages devolve a conversa atual com suas mensagens.
func (s *Service) ListMessages(ctx context.Context, actor lessonplan.Actor) (*domainchat.Thread, error) {
	return s.EnsureThread(ctx, actor)
}

// PostMessage inclui a mensagem do usuário e uma resposta determinística.
func (s *Service) PostMessage(_ context.Context, actor lessonplan.Actor, content string) (*domainchat.Thread, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	key := actor.TenantID + ":" + actor.UserID
	thread := s.threads[key]
	if thread == nil {
		thread = domainchat.NewThread(s.ids.NewID("thr"), actor.TenantID, actor.UserID, s.clock.Now())
		s.threads[key] = thread
	}
	now := s.clock.Now()
	if err := thread.AddMessage(domainchat.RoleUser, content, now); err != nil {
		return nil, err
	}
	if err := thread.AddMessage(domainchat.RoleAssistant, fakeReply(content), now); err != nil {
		return nil, err
	}
	return cloneThread(thread), nil
}

// DailyTip devolve uma dica baseada nos próximos sete dias.
func (s *Service) DailyTip(ctx context.Context, actor lessonplan.Actor) (domainchat.Tip, error) {
	if err := actor.Validate(); err != nil {
		return domainchat.Tip{}, err
	}
	if s.calendar == nil {
		return domainchat.Tip{Message: "Organize seu próximo plano de aula.", CTALabel: "Criar plano", CTAPath: "/lesson-plans/new"}, nil
	}
	now := s.clock.Now()
	events, err := s.calendar.List(ctx, actor, now, now.AddDate(0, 0, 7))
	if err != nil {
		return domainchat.Tip{}, err
	}
	if len(events) == 0 {
		return domainchat.Tip{Message: "Sua agenda dos próximos sete dias está livre.", CTALabel: "Ver calendário", CTAPath: "/calendar"}, nil
	}
	return domainchat.Tip{Message: "Próximo compromisso: " + events[0].Title + ".", CTALabel: "Ver calendário", CTAPath: "/calendar"}, nil
}

func fakeReply(content string) string {
	value := strings.ToLower(content)
	switch {
	case strings.Contains(value, "turma"):
		return "Posso ajudar a acompanhar suas turmas e estudantes."
	case strings.Contains(value, "evento"):
		return "Consulte o calendário para organizar seus próximos eventos."
	case strings.Contains(value, "plano"):
		return "Posso ajudar você a criar ou revisar um plano de aula."
	default:
		return "Como posso ajudar com sua rotina pedagógica?"
	}
}

func cloneThread(value *domainchat.Thread) *domainchat.Thread {
	cloned := *value
	cloned.Messages = append([]domainchat.Message(nil), value.Messages...)
	return &cloned
}
