package aichat

import (
	"testing"
	"time"
)

func TestThreadAddMessage(t *testing.T) {
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	thread := NewThread("thr_1", "tenant", "user", now)

	if err := thread.AddMessage(RoleUser, "  Minhas turmas  ", now); err != nil {
		t.Fatalf("AddMessage() erro = %v", err)
	}
	if got := thread.Messages[0].Content; got != "Minhas turmas" {
		t.Fatalf("Content = %q", got)
	}
	if thread.Title != "Minhas turmas" {
		t.Fatalf("Title = %q", thread.Title)
	}
}

func TestThreadAddMessageRejectsInvalidInput(t *testing.T) {
	thread := NewThread("thr_1", "tenant", "user", time.Now())
	if err := thread.AddMessage(Role("system"), "", time.Now()); err == nil {
		t.Fatal("AddMessage() deveria rejeitar papel e conteúdo inválidos")
	}
}
