package memrepo

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/aichat"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func threadKey(tenantID, ownerID string) string { return tenantID + "/" + ownerID }

// FindAIChatThread busca a conversa atual do usuário.
func (r *Repo) FindAIChatThread(_ context.Context, tenantID, ownerID string) (*aichat.Thread, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	thread, ok := r.aiThreads[threadKey(tenantID, ownerID)]
	if !ok {
		return nil, lessonplan.NotFound("conversa não encontrada")
	}
	return cloneAIThread(thread), nil
}

// UpsertAIChatThread grava a conversa atual.
func (r *Repo) UpsertAIChatThread(_ context.Context, thread *aichat.Thread) error {
	if thread == nil {
		return lessonplan.Invalid("conversa inválida", lessonplan.FieldError{Field: "thread", Reason: "required"})
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.aiThreads[threadKey(thread.TenantID, thread.OwnerID)] = cloneAIThread(thread)
	return nil
}

func cloneAIThread(thread *aichat.Thread) *aichat.Thread {
	if thread == nil {
		return nil
	}
	out := *thread
	out.Messages = append([]aichat.Message(nil), thread.Messages...)
	return &out
}
