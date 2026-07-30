package aichat

import (
	"context"
	"strings"
	"testing"
	"time"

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
