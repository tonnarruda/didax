package memrepo

import (
	"context"
	"sort"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

type aiUsageKey struct {
	tenantID, userID, day string
	feature               usage.Feature
	model                 string
}

type aiUsageCount struct {
	count, errors, unpriced int
	tokens                  usage.Tokens
	cost, errorCost         int64
}

// RecordAICall soma uma chamada ao modelo, com tokens e custo (BO-15).
func (r *Repo) RecordAICall(_ context.Context, call ports.AICall) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	k := aiUsageKey{tenantID: call.TenantID, userID: call.UserID, day: usage.Day(call.At), feature: call.Feature, model: call.Model}
	c := r.aiUsage[k]
	c.count++
	if !call.OK {
		c.errors++
		c.errorCost += call.CostMicroUSD
	}
	if !call.Priced {
		c.unpriced++
	}
	c.tokens = c.tokens.Add(call.Tokens)
	c.cost += call.CostMicroUSD
	r.aiUsage[k] = c
	r.aiCallLog = append(r.aiCallLog, call)
	return nil
}

// AICostSince soma o custo das chamadas a partir do instante since (inclusive).
func (r *Repo) AICostSince(_ context.Context, since time.Time) (ports.AICost, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out ports.AICost
	for _, c := range r.aiCallLog {
		if c.At.Before(since) {
			continue
		}
		out.Calls++
		out.CostMicroUSD += c.CostMicroUSD
		if c.Partial {
			out.Partial++
		}
		if !c.Priced {
			out.Unpriced++
		}
	}
	return out, nil
}

// AIUsageSince devolve os totais por escola, usuário, dia, funcionalidade e modelo a partir de fromDay.
func (r *Repo) AIUsageSince(_ context.Context, fromDay string) ([]ports.AIUsageDay, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]ports.AIUsageDay, 0)
	for k, c := range r.aiUsage {
		if k.day >= fromDay {
			out = append(out, ports.AIUsageDay{
				TenantID: k.tenantID, UserID: k.userID, Day: k.day, Feature: k.feature, Model: k.model,
				Count: c.count, Errors: c.errors, Tokens: c.tokens, CostMicroUSD: c.cost, Unpriced: c.unpriced, ErrorCostMicroUSD: c.errorCost,
			})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Day != b.Day {
			return a.Day < b.Day
		}
		if a.TenantID != b.TenantID {
			return a.TenantID < b.TenantID
		}
		if a.UserID != b.UserID {
			return a.UserID < b.UserID
		}
		if a.Feature != b.Feature {
			return a.Feature < b.Feature
		}
		return a.Model < b.Model
	})
	return out, nil
}
