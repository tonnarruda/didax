package aichat

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/calendar"
	domainchat "github.com/tonnarruda/didax/backend/internal/domain/aichat"
	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func newTestService(t *testing.T, cal *calendar.Service) *Service {
	t.Helper()
	return New(memrepo.New(), cal, &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
}

func TestPostMessageUsesSameProvider(t *testing.T) {
	service := newTestService(t, nil)
	thread, err := service.PostMessage(context.Background(), lessonplan.Actor{TenantID: "t", UserID: "u", Role: lessonplan.RoleProfessor}, "Quais são minhas turmas?")
	if err != nil {
		t.Fatalf("PostMessage() erro = %v", err)
	}
	if len(thread.Messages) != 2 || !strings.Contains(thread.Messages[1].Content, "turmas") {
		t.Fatalf("mensagens = %#v", thread.Messages)
	}
}

func TestEnsureThreadReusesCurrentThread(t *testing.T) {
	service := newTestService(t, nil)
	actor := lessonplan.Actor{TenantID: "t", UserID: "u", Role: lessonplan.RoleProfessor}
	first, _ := service.EnsureThread(context.Background(), actor)
	second, _ := service.EnsureThread(context.Background(), actor)
	if first.ID != second.ID {
		t.Fatalf("IDs = %q e %q", first.ID, second.ID)
	}
}

func TestListMessagesReturnsThread(t *testing.T) {
	service := newTestService(t, nil)
	actor := lessonplan.Actor{TenantID: "t", UserID: "u", Role: lessonplan.RoleProfessor}
	thread, err := service.ListMessages(context.Background(), actor)
	if err != nil || thread.ID == "" {
		t.Fatalf("ListMessages() = %+v, %v", thread, err)
	}
}

func TestPostMessageKeywordReplies(t *testing.T) {
	service := newTestService(t, nil)
	actor := lessonplan.Actor{TenantID: "t", UserID: "u", Role: lessonplan.RoleProfessor}
	cases := []struct {
		input  string
		needle string
	}{
		{"Quais eventos tenho?", "calendário"},
		{"Preciso de um plano", "plano"},
		{"Explique a habilidade EF09LP01", "BNCC"},
		{"Quero montar uma prova", "prova"},
		{"Olá", "Tuco"},
	}
	for _, tc := range cases {
		thread, err := service.PostMessage(context.Background(), actor, tc.input)
		if err != nil || !strings.Contains(thread.Messages[len(thread.Messages)-1].Content, tc.needle) {
			t.Fatalf("PostMessage(%q) = %+v, %v", tc.input, thread, err)
		}
	}
}

func TestPostMessagePersistsAcrossServices(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Now()}
	ids := &sys.SeqIDGen{}
	actor := lessonplan.Actor{TenantID: "t", UserID: "u", Role: lessonplan.RoleProfessor}
	first := New(repo, nil, &ai.Fake{}, clock, ids)
	if _, err := first.PostMessage(context.Background(), actor, "Preciso de um plano"); err != nil {
		t.Fatal(err)
	}
	second := New(repo, nil, &ai.Fake{}, clock, ids)
	thread, err := second.ListMessages(context.Background(), actor)
	if err != nil || len(thread.Messages) != 2 {
		t.Fatalf("persistência = %+v %v", thread, err)
	}
}

func TestPostMessageNilAI(t *testing.T) {
	service := New(memrepo.New(), nil, nil, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{TenantID: "t", UserID: "u", Role: lessonplan.RoleProfessor}
	if _, err := service.PostMessage(context.Background(), actor, "oi"); lessonplan.CodeOf(err) != lessonplan.CodeAIUnavailable {
		t.Fatalf("PostMessage sem IA = %v", err)
	}
}

func TestEnsureThreadNilRepo(t *testing.T) {
	service := New(nil, nil, &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{TenantID: "t", UserID: "u", Role: lessonplan.RoleProfessor}
	if _, err := service.EnsureThread(context.Background(), actor); lessonplan.CodeOf(err) != lessonplan.CodeInternal {
		t.Fatalf("EnsureThread sem repo = %v", err)
	}
}

func TestDailyTipWithoutCalendar(t *testing.T) {
	service := newTestService(t, nil)
	actor := lessonplan.Actor{TenantID: "t", UserID: "u", Role: lessonplan.RoleProfessor}
	tip, err := service.DailyTip(context.Background(), actor)
	if err != nil || tip.CTAPath != "/ia-didax" || tip.CTALabel != "Conversar com o Tuco" {
		t.Fatalf("DailyTip() = %+v, %v", tip, err)
	}
}

func TestDailyTipWithCalendar(t *testing.T) {
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	calSvc := calendar.New(memrepo.New(), &sys.FixedClock{T: now}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{TenantID: "sch_1", UserID: "usr_1", Role: lessonplan.RoleProfessor}
	service := New(memrepo.New(), calSvc, &ai.Fake{}, &sys.FixedClock{T: now}, &sys.SeqIDGen{})

	empty, err := service.DailyTip(context.Background(), actor)
	if err != nil || !strings.Contains(empty.Message, "livre") || empty.CTAPath != "/ia-didax" {
		t.Fatalf("agenda vazia = %+v, %v", empty, err)
	}
	_, err = calSvc.Create(context.Background(), actor, calendar.CreateInput{
		Title: "Prova", Kind: calevent.KindAssessment, StartsAt: now.Add(24 * time.Hour), EndsAt: now.Add(25 * time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	withEvent, err := service.DailyTip(context.Background(), actor)
	if err != nil || !strings.Contains(withEvent.Message, "Prova") || withEvent.CTAPath != "/ia-didax" {
		t.Fatalf("com evento = %+v, %v", withEvent, err)
	}
}

func TestInvalidActorRejected(t *testing.T) {
	service := newTestService(t, nil)
	bad := lessonplan.Actor{TenantID: "t", Role: lessonplan.RoleProfessor}
	if _, err := service.PostMessage(context.Background(), bad, "oi"); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("PostMessage() = %v", err)
	}
}

// racingRepo simula quem perde a corrida: não acha a conversa, a gravação
// colide e, na releitura, a conversa de quem venceu já existe.
type racingRepo struct {
	finds  int
	winner *domainchat.Thread
}

func (r *racingRepo) FindAIChatThread(_ context.Context, tenantID, ownerID string) (*domainchat.Thread, error) {
	r.finds++
	if r.finds == 1 {
		return nil, lessonplan.NotFound("conversa não encontrada")
	}
	return r.winner, nil
}

func (r *racingRepo) UpsertAIChatThread(context.Context, *domainchat.Thread) error {
	return lessonplan.Internal("falha ao gravar conversa", errors.New("E11000 duplicate key"))
}

// BACKLOG P0-8: abrir o Tuco duas vezes ao mesmo tempo não dá 500.
func TestEnsureThreadSurvivesConcurrentCreation(t *testing.T) {
	winner := domainchat.NewThread("thr_vencedora", "t", "u", time.Now())
	repo := &racingRepo{winner: winner}
	svc := New(repo, nil, &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	got, err := svc.EnsureThread(context.Background(), lessonplan.Actor{TenantID: "t", UserID: "u", Role: lessonplan.RoleProfessor})
	if err != nil {
		t.Fatalf("perdedor da corrida = %v, quer a conversa vencedora", err)
	}
	if got.ID != "thr_vencedora" {
		t.Fatalf("conversa = %q", got.ID)
	}
}
