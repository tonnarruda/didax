package aichat

import (
	"context"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/app/calendar"
	domainchat "github.com/tonnarruda/didax/backend/internal/domain/aichat"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

const chatHistoryLimit = 16

const (
	// O chat do Tuco está escondido (decisão do Ton, 2026-12-16): a dica leva
	// a criar um plano, não ao chat.
	tucoCTALabel = "Criar plano de aula"
	tucoCTAPath  = "/planos/novo"
)

// Service gerencia a conversa persistida e a dica diária.
type Service struct {
	repo     ports.AIChatRepository
	calendar *calendar.Service
	ai       ports.ChatAI
	clock    sys.Clock
	ids      sys.IDGen
	plans    PlanSummarizer
	catalog  SkillCatalog
}

// New monta o serviço de conversa. repo e ai podem ser nil só para a dica diária.
func New(repo ports.AIChatRepository, calendar *calendar.Service, ai ports.ChatAI, clock sys.Clock, ids sys.IDGen) *Service {
	return &Service{repo: repo, calendar: calendar, ai: ai, clock: clock, ids: ids}
}

// EnsureThread devolve ou cria a conversa atual do ator.
func (s *Service) EnsureThread(ctx context.Context, actor lessonplan.Actor) (*domainchat.Thread, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if s.repo == nil {
		return nil, lessonplan.Internal("conversa indisponível", nil)
	}
	thread, err := s.repo.FindAIChatThread(ctx, actor.TenantID, actor.UserID)
	if err == nil {
		return thread, nil
	}
	if lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		return nil, err
	}
	thread = domainchat.NewThread(s.ids.NewID("thr"), actor.TenantID, actor.UserID, s.clock.Now())
	if err := s.repo.UpsertAIChatThread(ctx, thread); err != nil {
		// Duas requisições simultâneas na primeira visita (a tela lê a conversa
		// duas vezes) tentam criar a mesma conversa; o índice único
		// (tenant_id, owner_id) recusa a segunda. A conversa existe: devolve ela.
		if existing, findErr := s.repo.FindAIChatThread(ctx, actor.TenantID, actor.UserID); findErr == nil {
			return existing, nil
		}
		return nil, err
	}
	return thread, nil
}

// ListMessages devolve a conversa atual com suas mensagens.
func (s *Service) ListMessages(ctx context.Context, actor lessonplan.Actor) (*domainchat.Thread, error) {
	return s.EnsureThread(ctx, actor)
}

// PlanSummarizer resume um plano para o Tuco (P3.4). É o serviço de planos,
// que confere se o ator pode ver o plano.
type PlanSummarizer interface {
	PlanSummary(ctx context.Context, actor lessonplan.Actor, planID string) (string, error)
}

// WithPlans liga o contexto do plano aberto às conversas.
func (s *Service) WithPlans(p PlanSummarizer) *Service {
	s.plans = p
	return s
}

// MessageOptions são extras de uma mensagem.
type MessageOptions struct {
	// PlanID é o plano aberto no editor; o Tuco responde sabendo dele.
	PlanID string
}

// PostMessage inclui a mensagem do usuário e a resposta do mesmo provedor dos planos.
func (s *Service) PostMessage(ctx context.Context, actor lessonplan.Actor, content string) (*domainchat.Thread, error) {
	return s.PostMessageWith(ctx, actor, content, MessageOptions{})
}

// PostMessageWith é PostMessage com o plano aberto como contexto.
func (s *Service) PostMessageWith(ctx context.Context, actor lessonplan.Actor, content string, opts MessageOptions) (*domainchat.Thread, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if s.ai == nil {
		return nil, lessonplan.AIUnavailable(nil)
	}
	planContext := ""
	if opts.PlanID != "" && s.plans != nil {
		// Plano que o ator não vê responde como inexistente, sem vazar nada.
		summary, err := s.plans.PlanSummary(ctx, actor, opts.PlanID)
		if err != nil {
			return nil, err
		}
		planContext = summary
	}
	thread, err := s.EnsureThread(ctx, actor)
	if err != nil {
		return nil, err
	}
	now := s.clock.Now()
	if err := thread.AddMessage(domainchat.RoleUser, content, now); err != nil {
		return nil, err
	}
	reply, err := s.ai.Chat(ctx, ports.ChatInput{Messages: chatTurns(thread.Messages), PlanContext: planContext})
	if err != nil {
		return nil, lessonplan.PreserveAIError(err)
	}
	// O professor só vê habilidade BNCC com o texto oficial do catálogo.
	reply = groundSkills(reply, s.catalog)
	if err := thread.AddMessage(domainchat.RoleAssistant, reply, now); err != nil {
		return nil, err
	}
	if err := s.repo.UpsertAIChatThread(ctx, thread); err != nil {
		return nil, err
	}
	return thread, nil
}

// DailyTip devolve uma dica baseada nos próximos sete dias, com CTA para criar um plano.
func (s *Service) DailyTip(ctx context.Context, actor lessonplan.Actor) (domainchat.Tip, error) {
	if err := actor.Validate(); err != nil {
		return domainchat.Tip{}, err
	}
	tip := domainchat.Tip{CTALabel: tucoCTALabel, CTAPath: tucoCTAPath}
	if s.calendar == nil {
		tip.Message = "Monte o próximo plano de aula ou a próxima prova com a ajuda da IA."
		return tip, nil
	}
	now := s.clock.Now()
	events, err := s.calendar.List(ctx, actor, now, now.AddDate(0, 0, 7))
	if err != nil {
		return domainchat.Tip{}, err
	}
	if len(events) == 0 {
		tip.Message = "Sua agenda dos próximos sete dias está livre. Bom momento para montar o próximo plano ou a próxima prova."
		return tip, nil
	}
	tip.Message = "Próximo compromisso: " + events[0].Title + ". Prepare o plano ou o material com a ajuda da IA."
	return tip, nil
}

func chatTurns(messages []domainchat.Message) []ports.ChatTurn {
	if len(messages) > chatHistoryLimit {
		messages = messages[len(messages)-chatHistoryLimit:]
	}
	out := make([]ports.ChatTurn, 0, len(messages))
	for _, m := range messages {
		out = append(out, ports.ChatTurn{Role: string(m.Role), Content: strings.TrimSpace(m.Content)})
	}
	return out
}
