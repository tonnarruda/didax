// Package notifications sintetiza notificações do professor.
package notifications

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/aibudget"
	"github.com/tonnarruda/didax/backend/internal/app/analytics"
	"github.com/tonnarruda/didax/backend/internal/app/calendar"
	appsettings "github.com/tonnarruda/didax/backend/internal/app/settings"
	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/correctionpack"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/notification"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Item é uma notificação na tela. ID é a chave do aviso (F4-01): o mesmo
// aviso não se repete para a pessoa.
type Item struct {
	ID    string            `json:"id"`
	Kind  notification.Kind `json:"kind,omitempty"`
	Title string            `json:"title"`
	Body  string            `json:"body"`
	// Reason diz por que a pessoa recebeu; Link, para onde o aviso leva.
	Reason    string    `json:"reason,omitempty"`
	Link      string    `json:"link,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	Read      bool      `json:"read"`
}

// Service reúne avisos de calendário, correções e devolutivas.
type Service struct {
	calendar    *calendar.Service
	corrections ports.CorrectionRepository
	plans       ports.Repository
	reads       ports.NotificationRepository
	clock       sys.Clock
	// prefs é opcional: com ele, as preferências "Notificar sobre eventos" e
	// "Notificar sobre notas" passam a valer (B6). Ligado em main.go.
	prefs *appsettings.Service
	// packs é opcional: com ele, a gestão recebe o aviso do pacote de
	// correções do Letramento acabando, vencendo ou esgotado.
	packs PackBalances
	// budget é opcional: com ele, a gestão recebe o aviso da franquia de IA.
	budget AIBudgetStatus
	// billing é opcional: com ele, direção e administração veem o aviso de
	// mensalidade em atraso (SPEC-026 AV); whatsapp é o número do Didax.
	billing  BillingNotice
	whatsapp string
	// store grava as notificações (F4-01). Sem ele, o sino sintetiza na hora,
	// como antes.
	store ports.NotificationStore
	// analytics e users ligam os alertas novos (F4-01).
	analytics *analytics.Service
	users     ports.UserDirectory
	classes   ports.ClassRepository
	log       *slog.Logger
	// alertsAt é a última vez que os alertas calculados rodaram para cada
	// pessoa: no máximo uma vez por hora (decisão de 2026-12-05).
	mu       sync.Mutex
	alertsAt map[string]time.Time
	// running serializa o cálculo de cada pessoa: um segundo pedido
	// simultâneo (duas abas, ou a tela pedindo duas vezes) espera o
	// primeiro gravar, em vez de listar antes dos alertas existirem.
	running map[string]*sync.Mutex
}

// AlertsEvery é o intervalo mínimo entre dois cálculos dos alertas de uma pessoa.
const AlertsEvery = time.Hour

// listLimit é quantos avisos o sino mostra.
const listLimit = 50

// WithStore liga a gravação das notificações (F4-01).
func (s *Service) WithStore(st ports.NotificationStore) *Service {
	s.store = st
	return s
}

// WithAlerts liga os alertas calculados (turma abaixo do critério e
// dificuldade recorrente) e o aviso de intervenção concluída.
func (s *Service) WithAlerts(a *analytics.Service, users ports.UserDirectory, classes ports.ClassRepository, log *slog.Logger) *Service {
	s.analytics, s.users, s.classes, s.log = a, users, classes, log
	return s
}

// PackBalances lê o saldo do pacote de correções do Letramento.
type PackBalances interface {
	Balance(ctx context.Context, tenantID string) (correctionpack.Balance, error)
}

// AIBudgetStatus lê a franquia mensal de IA da escola.
type AIBudgetStatus interface {
	Status(ctx context.Context, tenantID string) (aibudget.Status, error)
}

// WithAIBudget liga o aviso da franquia de IA (80% e esgotada).
func (s *Service) WithAIBudget(b AIBudgetStatus) *Service {
	s.budget = b
	return s
}

// WithPacks liga o aviso do pacote de correções do Letramento.
func (s *Service) WithPacks(p PackBalances) *Service {
	s.packs = p
	return s
}

// BillingNotice diz se a escola tem mensalidade vencida há 5 dias ou mais e
// desde quando, sem valores (SPEC-026 AV-08). O backoffice implementa.
type BillingNotice interface {
	OverdueNotice(ctx context.Context, schoolID string) (chargeID, dueOn string, ok bool, err error)
}

// WithBilling liga o aviso de mensalidade em atraso. whatsapp: só dígitos,
// com DDI; vazio, o aviso sai sem link (AV-06).
func (s *Service) WithBilling(b BillingNotice, whatsapp string) *Service {
	s.billing, s.whatsapp = b, whatsapp
	return s
}

// WithPreferences liga as preferências de notificação do usuário.
func (s *Service) WithPreferences(prefs *appsettings.Service) *Service {
	s.prefs = prefs
	return s
}

// New monta o serviço de notificações.
func New(calendar *calendar.Service, corrections ports.CorrectionRepository, plans ports.Repository, clock sys.Clock) *Service {
	s := &Service{calendar: calendar, corrections: corrections, plans: plans, clock: clock,
		alertsAt: map[string]time.Time{}, running: map[string]*sync.Mutex{}}
	if r, ok := corrections.(ports.NotificationRepository); ok {
		s.reads = r
	}
	return s
}

// List devolve os avisos da pessoa. Os de hoje (eventos das próximas 48
// horas, correções pendentes, devolutivas e pacote do Letramento) são sintetizados e
// gravados sem repetir; os alertas calculados rodam no máximo uma vez por
// hora; a lista vem do que está gravado (F4-01), com o histórico.
func (s *Service) List(ctx context.Context, actor lessonplan.Actor) ([]Item, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	items, err := s.synthesize(ctx, actor)
	if err != nil {
		return nil, err
	}
	// O aviso de atraso não é gravado: some quando a escola paga (AV-04).
	billing, err := s.billingAlert(ctx, actor)
	if err != nil {
		return nil, err
	}
	if s.store == nil {
		return s.withReads(ctx, actor, append(append([]Item{}, billing...), items...))
	}
	now := s.clock.Now()
	for _, it := range items {
		at := it.CreatedAt
		if at.IsZero() {
			at = now
		}
		if _, err := s.store.AddNotification(ctx, &notification.Notification{TenantID: actor.TenantID, UserID: actor.UserID,
			Key: it.ID, Kind: it.Kind, Title: it.Title, Body: it.Body, Reason: it.Reason, Link: it.Link, CreatedAt: at, UpdatedAt: now}); err != nil {
			return nil, err
		}
	}
	if s.analytics != nil {
		lock := s.personLock(actor)
		lock.Lock()
		if s.alertsDue(actor, now) {
			if err := s.computeAlerts(ctx, actor); err != nil && s.log != nil {
				// O sino continua: o alerta calculado entra no próximo cálculo.
				s.log.WarnContext(ctx, "notificações: alertas calculados falharam", slog.String("error", err.Error()))
			}
		}
		lock.Unlock()
	}
	saved, err := s.store.ListNotifications(ctx, actor.TenantID, actor.UserID, listLimit)
	if err != nil {
		return nil, err
	}
	out := make([]Item, 0, len(saved)+len(billing))
	out = append(out, billing...)
	for _, n := range saved {
		out = append(out, Item{ID: n.Key, Kind: n.Kind, Title: n.Title, Body: n.Body, Reason: n.Reason, Link: n.Link, CreatedAt: n.CreatedAt})
	}
	return s.withReads(ctx, actor, out)
}

func (s *Service) withReads(ctx context.Context, actor lessonplan.Actor, items []Item) ([]Item, error) {
	items = byModule(ctx, items, notification.Kind.Module)
	if s.reads == nil {
		return items, nil
	}
	readIDs, err := s.reads.NotificationReadIDs(ctx, actor.TenantID, actor.UserID)
	if err != nil {
		return nil, err
	}
	for i := range items {
		items[i].Read = readIDs[items[i].ID]
	}
	return items, nil
}

func (s *Service) personLock(actor lessonplan.Actor) *sync.Mutex {
	k := actor.TenantID + "|" + actor.UserID
	s.mu.Lock()
	defer s.mu.Unlock()
	l := s.running[k]
	if l == nil {
		l = &sync.Mutex{}
		s.running[k] = l
	}
	return l
}

// alertsDue diz se os alertas calculados da pessoa devem rodar agora, e
// marca o horário.
func (s *Service) alertsDue(actor lessonplan.Actor, now time.Time) bool {
	if s.analytics == nil {
		return false
	}
	k := actor.TenantID + "|" + actor.UserID
	s.mu.Lock()
	defer s.mu.Unlock()
	if last, ok := s.alertsAt[k]; ok && now.Sub(last) < AlertsEvery {
		return false
	}
	s.alertsAt[k] = now
	return true
}

// synthesize monta os avisos de hoje: eventos das próximas 48 horas,
// correções pendentes, devolutivas e pacote de correções do Letramento.
func (s *Service) synthesize(ctx context.Context, actor lessonplan.Actor) ([]Item, error) {
	now := s.clock.Now()
	items := make([]Item, 0)
	notifyEvents, notifyGrades := true, true
	if s.prefs != nil {
		prefs, err := s.prefs.Get(ctx, actor)
		if err != nil {
			return nil, err
		}
		notifyEvents, notifyGrades = prefs.NotifyEvents, prefs.NotifyGrades
	}
	if s.calendar != nil && notifyEvents {
		events, err := s.calendar.List(ctx, actor, now, now.Add(48*time.Hour))
		if err != nil {
			return nil, err
		}
		for _, event := range events {
			items = append(items, Item{ID: "event-" + event.ID, Kind: notification.KindEvent, Title: event.Title, Body: "Evento próximo no calendário.",
				Reason: "O evento é nas próximas 48 horas.", Link: "/calendario", CreatedAt: event.StartsAt})
		}
	}
	pending, err := s.corrections.ListSubmissions(ctx, actor.TenantID, actor.UserID, ports.CorrectionFilter{Status: correction.StatusPending})
	if err != nil {
		return nil, err
	}
	if len(pending) > 0 && notifyGrades {
		// O ID muda a cada envio novo: marcar como lida vale para os envios
		// que já existiam, e o próximo acende o sino de novo. Com ID fixo, a
		// primeira leitura apagava o aviso para sempre (M5).
		latest := pending[0].CreatedAt
		for _, sub := range pending[1:] {
			if sub.CreatedAt.After(latest) {
				latest = sub.CreatedAt
			}
		}
		items = append(items, Item{
			ID:        fmt.Sprintf("pending-corrections-%d", latest.UnixNano()),
			Kind:      notification.KindPendingCorrections,
			Reason:    "Alunos enviaram atividades suas que ainda não têm nota.",
			Link:      "/correcoes",
			Title:     "Correções pendentes",
			Body:      fmt.Sprintf("%d atividade(s) aguardando correção.", len(pending)),
			CreatedAt: latest, Read: false,
		})
	}
	if s.plans != nil {
		page, err := s.plans.List(ctx, actor, lessonplan.Query{
			Statuses: []lessonplan.Status{lessonplan.StatusDraft},
			Limit:    lessonplan.MaxLimit,
		}.Normalize())
		if err != nil {
			return nil, err
		}
		for _, p := range page.Items {
			// Reenviado: a devolutiva já foi tratada e não deve continuar no sino.
			if p == nil || p.OwnerID != actor.UserID || p.AwaitingReview || p.ReviewComment == "" || p.ReviewedAt.IsZero() {
				continue
			}
			items = append(items, Item{
				// Uma devolutiva nova do mesmo plano tem outro ID e chega como
				// não lida (M5).
				ID:        fmt.Sprintf("plan-returned-%s-%d", p.ID, p.ReviewedAt.UnixNano()),
				Kind:      notification.KindPlanReturned,
				Reason:    "A coordenação devolveu o seu plano com um comentário.",
				Link:      "/planos/" + p.ID,
				Title:     "Plano devolvido para revisão",
				Body:      p.ReviewComment,
				CreatedAt: p.ReviewedAt,
				Read:      false,
			})
		}
	}
	if item, ok, err := s.budgetAlert(ctx, actor); err != nil {
		return nil, err
	} else if ok {
		item.Kind = notification.KindAIBudget
		item.Reason = "Você acompanha o uso de IA da escola."
		items = append(items, item)
	}
	if item, ok, err := s.packAlert(ctx, actor); err != nil {
		return nil, err
	} else if ok {
		item.Kind = notification.KindLiteracyPack
		item.Reason = "Você acompanha o Letramento da escola."
		items = append(items, item)
	}
	return items, nil
}

// billingAlert é o aviso de mensalidade em atraso para direção e
// administração (SPEC-026 AV-01..AV-06). O ID leva a mensalidade vencida mais
// antiga: lido, some até outra mensalidade passar a ser a mais antiga.
func (s *Service) billingAlert(ctx context.Context, actor lessonplan.Actor) ([]Item, error) {
	if s.billing == nil || !access.Allows(actor, access.SchoolBilling, access.View) {
		return nil, nil
	}
	chargeID, dueOn, ok, err := s.billing.OverdueNotice(ctx, actor.TenantID)
	if err != nil || !ok {
		return nil, err
	}
	due, err := time.Parse(time.DateOnly, dueOn)
	if err != nil {
		return nil, nil
	}
	body := fmt.Sprintf("Há uma mensalidade vencida desde %s. Se já foi paga, desconsidere. ", due.Format("02/01"))
	link := ""
	if s.whatsapp != "" {
		body += "Dúvidas: fale com o Didax pelo WhatsApp."
		link = "https://wa.me/" + s.whatsapp
	} else {
		body += "Dúvidas: fale com o Didax."
	}
	return []Item{{
		ID: "billing-overdue-" + chargeID, Kind: notification.KindBillingOverdue,
		Title: "Mensalidade do Didax em atraso", Body: body,
		Reason: "Você responde pela escola junto ao Didax.", Link: link,
		CreatedAt: due.AddDate(0, 0, 5).Add(12 * time.Hour),
	}}, nil
}

// packAlert é o aviso do pacote de correções do Letramento para a gestão:
// acabou (a correção para), restam 10% ou menos, ou vence em até 30 dias. O
// ID leva o estado e o vencimento: cada situação aparece uma vez.
func (s *Service) packAlert(ctx context.Context, actor lessonplan.Actor) (Item, bool, error) {
	if s.packs == nil || !access.Allows(actor, access.LiteracyPacks, access.View) {
		return Item{}, false, nil
	}
	b, err := s.packs.Balance(ctx, actor.TenantID)
	if err != nil {
		return Item{}, false, err
	}
	now := s.clock.Now()
	if b.Remaining == 0 {
		last := "nenhum"
		if len(b.Packs) > 0 {
			last = b.Packs[0].ID
		}
		return Item{ID: "literacy-pack-empty-" + last, Title: "Letramento: correções esgotadas",
			Body:      "A escola não tem correções do Letramento disponíveis. As redações enviadas aguardam até a Didax liberar um novo pacote.",
			CreatedAt: now}, true, nil
	}
	var total int
	for _, p := range b.Packs {
		if p.Usable(now) {
			total += p.Corrections
		}
	}
	if total > 0 && b.Remaining*10 <= total {
		return Item{ID: fmt.Sprintf("literacy-pack-low-%d", total), Title: "Letramento: correções acabando",
			Body:      fmt.Sprintf("Restam %d correções do Letramento. Fale com a Didax para contratar outro pacote.", b.Remaining),
			CreatedAt: now}, true, nil
	}
	if b.NextExpiry.Sub(now) <= 30*24*time.Hour {
		return Item{ID: "literacy-pack-expiring-" + b.NextExpiry.Format(time.DateOnly), Title: "Letramento: correções vencendo",
			Body:      fmt.Sprintf("%d correções do Letramento vencem em %s.", b.NextExpiryRemaining, b.NextExpiry.Format("02/01/2006")),
			CreatedAt: now}, true, nil
	}
	return Item{}, false, nil
}

// budgetAlert é o aviso da franquia mensal de IA para a gestão: passou de 80%
// ou acabou. O ID leva o mês e o nível: cada situação aparece uma vez por mês.
func (s *Service) budgetAlert(ctx context.Context, actor lessonplan.Actor) (Item, bool, error) {
	if s.budget == nil || !access.Allows(actor, access.AIBudget, access.View) {
		return Item{}, false, nil
	}
	st, err := s.budget.Status(ctx, actor.TenantID)
	if err != nil || !st.Configured {
		return Item{}, false, err
	}
	resets := st.ResetsOn
	if t, err := time.Parse(time.DateOnly, st.ResetsOn); err == nil {
		resets = t.Format("02/01")
	}
	link := "/"
	switch st.Level {
	case aibudget.LevelExhausted:
		return Item{ID: "ai-budget-exhausted-" + st.Month, Title: "IA da escola: limite do mês atingido",
			Body: fmt.Sprintf("A IA do Didax está pausada na escola até %s (o Letramento segue pelo pacote). Para liberar antes, fale com a Didax.", resets),
			Link: link, CreatedAt: s.clock.Now()}, true, nil
	case aibudget.LevelWarn:
		body := fmt.Sprintf("A escola já usou %d%% da IA do mês.", st.Percent)
		if st.ProjectedEndOn != "" {
			if t, err := time.Parse(time.DateOnly, st.ProjectedEndOn); err == nil {
				body += fmt.Sprintf(" No ritmo atual, acaba em %s.", t.Format("02/01"))
			}
		}
		body += fmt.Sprintf(" Renova em %s.", resets)
		return Item{ID: "ai-budget-warn-" + st.Month, Title: "IA da escola: limite do mês acabando",
			Body: body, Link: link, CreatedAt: s.clock.Now()}, true, nil
	}
	return Item{}, false, nil
}

// MarkRead marca uma notificação sintetizada como lida.
func (s *Service) MarkRead(ctx context.Context, actor lessonplan.Actor, id string) error {
	if err := actor.Validate(); err != nil {
		return err
	}
	if s.reads == nil {
		return lessonplan.Internal("persistência de notificações indisponível", nil)
	}
	return s.reads.MarkNotificationRead(ctx, actor.TenantID, actor.UserID, id)
}

// byModule tira os avisos de módulo que a escola não tem (SPEC-022 MD-25).
// Nada é apagado: religar o módulo devolve os avisos.
func byModule(ctx context.Context, items []Item, moduleOf func(notification.Kind) school.Module) []Item {
	out := items[:0:0]
	for _, it := range items {
		if m := moduleOf(it.Kind); m != "" && !school.ModuleEnabled(ctx, m) {
			continue
		}
		out = append(out, it)
	}
	return out
}
