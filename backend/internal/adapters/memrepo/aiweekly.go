package memrepo

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/ports"
)

var _ ports.WeeklyAIActions = (*Repo)(nil)

// AddWeeklyAIAction soma 1 se o total da semana está abaixo de limit.
func (r *Repo) AddWeeklyAIAction(_ context.Context, tenantID, userID, week string, limit int) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.weekly == nil {
		r.weekly = map[string]int{}
	}
	k := tenantID + "|" + userID + "|" + week
	if r.weekly[k] >= limit {
		return false, nil
	}
	r.weekly[k]++
	return true, nil
}

// UndoWeeklyAIAction desconta 1.
func (r *Repo) UndoWeeklyAIAction(_ context.Context, tenantID, userID, week string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	k := tenantID + "|" + userID + "|" + week
	if r.weekly[k] > 0 {
		r.weekly[k]--
	}
	return nil
}
