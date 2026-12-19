// Package aichat contém as entidades da conversa com a IA Didax.
package aichat

import (
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Role identifica o autor de uma mensagem.
type Role string

const (
	// RoleUser identifica uma mensagem do usuário.
	RoleUser Role = "user"
	// RoleAssistant identifica uma mensagem da assistente.
	RoleAssistant Role = "assistant"
)

// Message representa uma mensagem da conversa.
type Message struct {
	Role      Role      `json:"role"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

// Thread representa a conversa atual de um usuário.
type Thread struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"-"`
	OwnerID   string    `json:"-"`
	Title     string    `json:"title"`
	Messages  []Message `json:"messages"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Tip representa uma dica diária com ação opcional.
type Tip struct {
	Message  string `json:"message"`
	CTALabel string `json:"cta_label,omitempty"`
	CTAPath  string `json:"cta_path,omitempty"`
}

// NewThread cria uma conversa vazia.
func NewThread(id, tenantID, ownerID string, now time.Time) *Thread {
	return &Thread{ID: id, TenantID: tenantID, OwnerID: ownerID, Title: "Nova conversa", Messages: []Message{}, UpdatedAt: now}
}

// AddMessage valida e inclui uma mensagem.
func (t *Thread) AddMessage(role Role, content string, now time.Time) error {
	content = strings.TrimSpace(content)
	if (role != RoleUser && role != RoleAssistant) || content == "" {
		return lessonplan.Invalid("mensagem inválida", lessonplan.FieldError{Field: "content", Reason: "required"})
	}
	t.Messages = append(t.Messages, Message{Role: role, Content: content, CreatedAt: now})
	if role == RoleUser && (t.Title == "" || t.Title == "Nova conversa") {
		t.Title = content
		if len([]rune(t.Title)) > 60 {
			t.Title = string([]rune(t.Title)[:60])
		}
	}
	t.UpdatedAt = now
	return nil
}
