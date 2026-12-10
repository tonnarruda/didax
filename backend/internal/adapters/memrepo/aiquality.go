package memrepo

import (
	"context"
	"sort"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/live"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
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
	for _, p := range r.plans {
		if p.Origin != lessonplan.OriginAI || p.CreatedAt.Before(since) {
			continue
		}
		f := usage.FeaturePlanGenerate
		switch {
		case p.AITrack != nil && p.AITrack.Feature != "":
			f = usage.Feature(p.AITrack.Feature)
		case p.Kind == lessonplan.KindAnnual:
			f = usage.FeaturePlanAnnual
		}
		out = append(out, ports.AIContent{TenantID: p.TenantID, ID: p.ID, Kind: "plan", Feature: f, Status: string(p.Status),
			CreatedAt: p.CreatedAt, Track: p.AITrack.Clone()})
	}
	out = append(out, r.aiQuizzesSince(since)...)
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// aiQuizzesSince: o quiz gerado, com a primeira partida no lugar da
// publicação e as respostas como uso (mesma regra do Mongo).
func (r *Repo) aiQuizzesSince(since time.Time) []ports.AIContent {
	r.quizzes.mu.Lock()
	var gen []*quiz.Quiz
	for _, q := range r.quizzes.quizzes {
		if q.AITrack != nil && !q.CreatedAt.Before(since) {
			gen = append(gen, cloneQuiz(q))
		}
	}
	r.quizzes.mu.Unlock()
	r.live.mu.Lock()
	defer r.live.mu.Unlock()
	first := map[string]*live.Session{}
	quizOf := map[string]string{}
	for _, s := range r.live.sessions {
		quizOf[s.ID] = s.QuizID
		if f := first[s.QuizID]; f == nil || s.CreatedAt.Before(f.CreatedAt) {
			first[s.QuizID] = s
		}
	}
	answers := map[string]int{}
	for _, a := range r.live.answers {
		answers[quizOf[a.SessionID]]++
	}
	out := make([]ports.AIContent, 0, len(gen))
	for _, q := range gen {
		status, t := "draft", q.AITrack
		if s := first[q.ID]; s != nil {
			status = "published"
			t.Published(quiz.QuestionUnits(s.Questions), s.CreatedAt)
		}
		if q.DeletedAt != nil {
			status = "trashed"
		}
		out = append(out, ports.AIContent{TenantID: q.TenantID, ID: q.ID, Kind: "quiz", Feature: usage.FeatureQuiz,
			Status: status, CreatedAt: q.CreatedAt, Track: t, Submissions: answers[q.ID]})
	}
	return out
}
