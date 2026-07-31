package aichat

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/calendar"
	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestPostMessageUsesKeywordReply(t *testing.T) {
	service := New(nil, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	thread, err := service.PostMessage(context.Background(), lessonplan.Actor{TenantID: "t", UserID: "u", Role: lessonplan.RoleProfessor}, "Quais são minhas turmas?")
	if err != nil {
		t.Fatalf("PostMessage() erro = %v", err)
	}
	if len(thread.Messages) != 2 || !strings.Contains(thread.Messages[1].Content, "turmas") {
		t.Fatalf("mensagens = %#v", thread.Messages)
	}
}

func TestEnsureThreadReusesCurrentThread(t *testing.T) {
	service := New(nil, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{TenantID: "t", UserID: "u", Role: lessonplan.RoleProfessor}
	first, _ := service.EnsureThread(context.Background(), actor)
	second, _ := service.EnsureThread(context.Background(), actor)
	if first.ID != second.ID {
		t.Fatalf("IDs = %q e %q", first.ID, second.ID)
	}
}

func TestListMessagesReturnsThread(t *testing.T) {
	service := New(nil, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{TenantID: "t", UserID: "u", Role: lessonplan.RoleProfessor}
	thread, err := service.ListMessages(context.Background(), actor)
	if err != nil || thread.ID == "" {
		t.Fatalf("ListMessages() = %+v, %v", thread, err)
	}
}

func TestPostMessageKeywordReplies(t *testing.T) {
	service := New(nil, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{TenantID: "t", UserID: "u", Role: lessonplan.RoleProfessor}
	cases := []struct {
		input  string
		needle string
	}{
		{"Quais eventos tenho?", "calendário"},
		{"Preciso de um plano", "plano"},
		{"Olá", "rotina pedagógica"},
	}
	for _, tc := range cases {
		thread, err := service.PostMessage(context.Background(), actor, tc.input)
		if err != nil || !strings.Contains(thread.Messages[len(thread.Messages)-1].Content, tc.needle) {
			t.Fatalf("PostMessage(%q) = %+v, %v", tc.input, thread, err)
		}
	}
}

func TestDailyTipWithoutCalendar(t *testing.T) {
	service := New(nil, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{TenantID: "t", UserID: "u", Role: lessonplan.RoleProfessor}
	tip, err := service.DailyTip(context.Background(), actor)
	if err != nil || tip.CTAPath != "/planos/novo" {
		t.Fatalf("DailyTip() = %+v, %v", tip, err)
	}
}

func TestDailyTipWithCalendar(t *testing.T) {
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	calSvc := calendar.New(memrepo.New(), &sys.FixedClock{T: now}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{TenantID: "sch_1", UserID: "usr_1", Role: lessonplan.RoleProfessor}
	service := New(calSvc, &sys.FixedClock{T: now}, &sys.SeqIDGen{})

	empty, err := service.DailyTip(context.Background(), actor)
	if err != nil || !strings.Contains(empty.Message, "livre") {
		t.Fatalf("agenda vazia = %+v, %v", empty, err)
	}
	_, err = calSvc.Create(context.Background(), actor, calendar.CreateInput{
		Title: "Prova", Kind: calevent.KindAssessment, StartsAt: now.Add(24 * time.Hour), EndsAt: now.Add(25 * time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	withEvent, err := service.DailyTip(context.Background(), actor)
	if err != nil || !strings.Contains(withEvent.Message, "Prova") {
		t.Fatalf("com evento = %+v, %v", withEvent, err)
	}
}

func TestInvalidActorRejected(t *testing.T) {
	service := New(nil, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	bad := lessonplan.Actor{TenantID: "t", Role: lessonplan.RoleProfessor}
	if _, err := service.PostMessage(context.Background(), bad, "oi"); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("PostMessage() = %v", err)
	}
}
