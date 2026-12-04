package memrepo

import (
	"context"
	"sort"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// AIContentSince devolve o conteúdo gerado pela IA a partir de since (F2-10).
func (r *Repo) AIContentSince(_ context.Context, since time.Time) ([]ports.AIContent, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	subs := map[string]int{}
	for _, s := range r.submissions {
		subs[s.AssessmentID]++
	}
	out := []ports.AIContent{}
	for _, a := range r.assessments {
		if a.Origin != assessment.OriginAI || a.CreatedAt.Before(since) {
			continue
		}
		f := usage.FeatureAssessment
		switch {
		case a.AITrack != nil && a.AITrack.Feature != "":
			f = usage.Feature(a.AITrack.Feature)
		case a.Recovery != nil:
			f = usage.FeatureRecovery
		}
		out = append(out, ports.AIContent{TenantID: a.TenantID, ID: a.ID, Kind: "assessment", Feature: f, Status: string(a.Status),
			CreatedAt: a.CreatedAt, Track: a.AITrack.Clone(), Submissions: subs[a.ID]})
	}
	for _, m := range r.materials {
		if m.Origin != material.OriginAI || m.CreatedAt.Before(since) {
			continue
		}
		out = append(out, ports.AIContent{TenantID: m.TenantID, ID: m.ID, Kind: "material", Feature: usage.FeatureMaterial,
			Status: string(m.Status), CreatedAt: m.CreatedAt, Track: m.AITrack.Clone()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}
