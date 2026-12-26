package memrepo

import (
	"context"
	"slices"
	"sort"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func cloneReadingText(t *literacy.ReadingText) *literacy.ReadingText {
	out := *t
	out.SkillCodes = append([]string(nil), t.SkillCodes...)
	return &out
}

func cloneReadingActivity(a *literacy.ReadingActivity) *literacy.ReadingActivity {
	out := *a
	out.ClassIDs = append([]string(nil), a.ClassIDs...)
	out.Words = append([]string(nil), a.Words...)
	out.Pseudowords = append([]string(nil), a.Pseudowords...)
	out.Questions = append([]literacy.ReadingQuestion(nil), a.Questions...)
	out.Text = *cloneReadingText(&a.Text)
	return &out
}

func cloneReadingParts(parts []literacy.ReadingPartResult) []literacy.ReadingPartResult {
	out := make([]literacy.ReadingPartResult, len(parts))
	for i, p := range parts {
		p.Words = append([]literacy.RecognizedWord(nil), p.Words...)
		p.Reviewed = append([]literacy.AlignedWord(nil), p.Reviewed...)
		if p.Metrics != nil {
			m := *p.Metrics
			m.ReviewReasons = append([]string(nil), p.Metrics.ReviewReasons...)
			if m.Confidence != nil {
				c := *m.Confidence
				m.Confidence = &c
			}
			p.Metrics = &m
		}
		if p.Analysis != nil {
			an := *p.Analysis
			p.Analysis = &an
		}
		out[i] = p
	}
	return out
}

func cloneReadingAttempt(t *literacy.ReadingAttempt) *literacy.ReadingAttempt {
	out := *t
	out.Parts = cloneReadingParts(t.Parts)
	if t.Diagnosis != nil {
		d := *t.Diagnosis
		out.Diagnosis = &d
	}
	out.Versions = append([]literacy.ReadingVersion(nil), t.Versions...)
	for i := range out.Versions {
		out.Versions[i].Parts = cloneReadingParts(out.Versions[i].Parts)
		out.Versions[i].Answers = append([]literacy.ReadingAnswer(nil), out.Versions[i].Answers...)
	}
	out.Answers = append([]literacy.ReadingAnswer(nil), t.Answers...)
	out.Adjustments = append([]literacy.Adjustment(nil), t.Adjustments...)
	out.Checks = append([]literacy.SampleCheck(nil), t.Checks...)
	return &out
}

func (r *Repo) InsertReadingText(_ context.Context, t *literacy.ReadingText) error {
	s := r.lit()
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.readingTexts[t.ID]; ok {
		return lessonplan.Conflict("texto já existe")
	}
	s.readingTexts[t.ID] = cloneReadingText(t)
	return nil
}

func (r *Repo) FindReadingText(_ context.Context, tenantID, id string) (*literacy.ReadingText, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.readingTexts[id]
	if !ok || (t.TenantID != "" && t.TenantID != tenantID) {
		return nil, lessonplan.NotFound("texto não encontrado")
	}
	return cloneReadingText(t), nil
}

func (r *Repo) ListReadingTexts(_ context.Context, tenantID string, f ports.ReadingTextFilter) ([]*literacy.ReadingText, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []*literacy.ReadingText{}
	for _, t := range s.readingTexts {
		if (t.TenantID != "" && t.TenantID != tenantID) || (f.Grade != "" && t.Grade != f.Grade) || (t.ArchivedAt != nil) != f.Archived || !readingMatches(t, f.Query) {
			continue
		}
		out = append(out, cloneReadingText(t))
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Grade.Index() < out[j].Grade.Index() || (out[i].Grade == out[j].Grade && out[i].Title < out[j].Title)
	})
	return out, nil
}

func readingMatches(t *literacy.ReadingText, q string) bool {
	tp := literacy.Topic{Theme: t.Title, Context: t.Content}
	return tp.Matches(q)
}

func (r *Repo) UpdateReadingText(_ context.Context, t *literacy.ReadingText) error {
	s := r.lit()
	s.mu.Lock()
	defer s.mu.Unlock()
	old, ok := s.readingTexts[t.ID]
	if !ok || old.TenantID != t.TenantID || t.Global() {
		return lessonplan.NotFound("texto não encontrado")
	}
	s.readingTexts[t.ID] = cloneReadingText(t)
	return nil
}

func (r *Repo) UsedReadingTexts(_ context.Context, tenantID string) (map[string]bool, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := map[string]bool{}
	for _, a := range s.readingActivities {
		if a.TenantID == tenantID {
			out[a.TextID] = true
		}
	}
	return out, nil
}

func (r *Repo) SeedReadingTexts(_ context.Context, ts []*literacy.ReadingText) error {
	s := r.lit()
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, t := range ts {
		if _, ok := s.readingTexts[t.ID]; !ok {
			s.readingTexts[t.ID] = cloneReadingText(t)
		}
	}
	return nil
}

func (r *Repo) InsertReadingActivity(_ context.Context, a *literacy.ReadingActivity) error {
	s := r.lit()
	s.mu.Lock()
	defer s.mu.Unlock()
	key := planKey(a.TenantID, a.ID)
	if _, ok := s.readingActivities[key]; ok {
		return lessonplan.Conflict("avaliação já existe")
	}
	s.readingActivities[key] = cloneReadingActivity(a)
	return nil
}

func (r *Repo) UpdateReadingActivity(_ context.Context, a *literacy.ReadingActivity) error {
	s := r.lit()
	s.mu.Lock()
	defer s.mu.Unlock()
	key := planKey(a.TenantID, a.ID)
	if _, ok := s.readingActivities[key]; !ok {
		return lessonplan.NotFound("avaliação não encontrada")
	}
	s.readingActivities[key] = cloneReadingActivity(a)
	return nil
}

func (r *Repo) FindReadingActivity(_ context.Context, tenantID, id string) (*literacy.ReadingActivity, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.readingActivities[planKey(tenantID, id)]
	if !ok {
		return nil, lessonplan.NotFound("avaliação não encontrada")
	}
	return cloneReadingActivity(a), nil
}

func (r *Repo) ListReadingActivities(_ context.Context, tenantID string, f ports.ActivityFilter) ([]*literacy.ReadingActivity, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []*literacy.ReadingActivity{}
	for _, a := range s.readingActivities {
		if a.TenantID != tenantID || (f.AuthorID != "" && a.AuthorID != f.AuthorID) || (f.Status != "" && a.Status != f.Status) {
			continue
		}
		if len(f.AnyClassIDs) > 0 && !slices.ContainsFunc(a.ClassIDs, func(c string) bool { return slices.Contains(f.AnyClassIDs, c) }) {
			continue
		}
		out = append(out, cloneReadingActivity(a))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (r *Repo) InsertReadingAttempt(_ context.Context, t *literacy.ReadingAttempt) error {
	s := r.lit()
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, o := range s.readingAttempts {
		if o.TenantID == t.TenantID && o.ActivityID == t.ActivityID && o.StudentID == t.StudentID {
			return lessonplan.Conflict("o aluno já tem leitura nesta avaliação")
		}
	}
	s.readingAttempts[planKey(t.TenantID, t.ID)] = cloneReadingAttempt(t)
	return nil
}

func (r *Repo) UpdateReadingAttempt(_ context.Context, t *literacy.ReadingAttempt) error {
	s := r.lit()
	s.mu.Lock()
	defer s.mu.Unlock()
	key := planKey(t.TenantID, t.ID)
	if _, ok := s.readingAttempts[key]; !ok {
		return lessonplan.NotFound("leitura não encontrada")
	}
	s.readingAttempts[key] = cloneReadingAttempt(t)
	return nil
}

func (r *Repo) FindReadingAttempt(_ context.Context, tenantID, id string) (*literacy.ReadingAttempt, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.readingAttempts[planKey(tenantID, id)]
	if !ok {
		return nil, lessonplan.NotFound("leitura não encontrada")
	}
	return cloneReadingAttempt(t), nil
}

func (r *Repo) FindStudentReadingAttempt(_ context.Context, tenantID, activityID, studentID string) (*literacy.ReadingAttempt, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, t := range s.readingAttempts {
		if t.TenantID == tenantID && t.ActivityID == activityID && t.StudentID == studentID {
			return cloneReadingAttempt(t), nil
		}
	}
	return nil, lessonplan.NotFound("leitura não encontrada")
}

func (r *Repo) ListReadingAttempts(_ context.Context, tenantID string, f ports.ReadingAttemptFilter) ([]*literacy.ReadingAttempt, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []*literacy.ReadingAttempt{}
	for _, t := range s.readingAttempts {
		if t.TenantID != tenantID || (f.ActivityID != "" && t.ActivityID != f.ActivityID) || (f.StudentID != "" && t.StudentID != f.StudentID) ||
			(f.Status != "" && t.Status != f.Status) || (f.IDs != nil && !slices.Contains(f.IDs, t.ID)) || (f.ActivityIDs != nil && !slices.Contains(f.ActivityIDs, t.ActivityID)) {
			continue
		}
		out = append(out, cloneReadingAttempt(t))
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].StudentName < out[j].StudentName || (out[i].StudentName == out[j].StudentName && out[i].CreatedAt.Before(out[j].CreatedAt))
	})
	return out, nil
}

// ListPublishedReadings lista as leituras aprovadas para o sorteio.
func (r *Repo) ListPublishedReadings(_ context.Context, tenantID string) ([]literacy.PublishedReading, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []literacy.PublishedReading{}
	for _, t := range s.readingAttempts {
		if t.TenantID == tenantID && t.Status == literacy.ReadingPublished && t.PublishedAt != nil {
			out = append(out, t.Published())
		}
	}
	return out, nil
}

// InsertReadingDraw grava um sorteio.
func (r *Repo) InsertReadingDraw(_ context.Context, d *literacy.ReadingDraw) error {
	s := r.lit()
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, o := range s.readingDraws {
		if o.TenantID == d.TenantID && o.Number == d.Number {
			return lessonplan.Conflict("outro sorteio acabou de ser feito; atualize a página")
		}
	}
	c := *d
	s.readingDraws = append(s.readingDraws, &c)
	return nil
}

// ListReadingDraws lista os sorteios da escola.
func (r *Repo) ListReadingDraws(_ context.Context, tenantID string) ([]*literacy.ReadingDraw, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []*literacy.ReadingDraw{}
	for _, d := range s.readingDraws {
		if d.TenantID == tenantID {
			c := *d
			out = append(out, &c)
		}
	}
	return out, nil
}
