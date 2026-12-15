package memrepo

import (
	"context"
	"slices"
	"sort"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// InsertQuestion grava uma questão.
func (r *Repo) InsertQuestion(_ context.Context, value *question.Question) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := value.TenantID + "/" + value.ID
	if _, ok := r.questions[key]; ok {
		return lessonplan.Conflict("questão já existe")
	}
	r.questions[key] = cloneQuestion(value)
	return nil
}

// UpdateQuestion substitui uma questão.
func (r *Repo) UpdateQuestion(_ context.Context, value *question.Question) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := value.TenantID + "/" + value.ID
	if _, ok := r.questions[key]; !ok {
		return lessonplan.NotFound("questão não encontrada")
	}
	r.questions[key] = cloneQuestion(value)
	return nil
}

// FindQuestionByID busca uma questão.
func (r *Repo) FindQuestionByID(_ context.Context, tenantID, id string) (*question.Question, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	value, ok := r.questions[tenantID+"/"+id]
	if !ok {
		return nil, lessonplan.NotFound("questão não encontrada")
	}
	return cloneQuestion(value), nil
}

// ListQuestions lista questões com filtros.
func (r *Repo) ListQuestions(_ context.Context, tenantID, ownerID string, filter ports.QuestionFilter) ([]*question.Question, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*question.Question, 0)
	for _, value := range r.questions {
		if value.TenantID != tenantID || (ownerID != "" && value.OwnerID != ownerID) {
			continue
		}
		if filter.Subject != "" && !strings.EqualFold(value.Subject, filter.Subject) {
			continue
		}
		if filter.Grade != "" && !strings.EqualFold(value.Grade, filter.Grade) {
			continue
		}
		if filter.Text != "" && !strings.Contains(strings.ToLower(value.Prompt), strings.ToLower(filter.Text)) {
			continue
		}
		if filter.MissingSkills && len(value.SkillCodes) > 0 {
			continue
		}
		out = append(out, cloneQuestion(value))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt.After(out[j].UpdatedAt) })
	return out, nil
}

// DeleteQuestion remove uma questão.
func (r *Repo) DeleteQuestion(_ context.Context, tenantID, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := tenantID + "/" + id
	if _, ok := r.questions[key]; !ok {
		return lessonplan.NotFound("questão não encontrada")
	}
	delete(r.questions, key)
	return nil
}

// InsertAssessment grava uma avaliação.
func (r *Repo) InsertAssessment(_ context.Context, value *assessment.Assessment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := value.TenantID + "/" + value.ID
	if _, ok := r.assessments[key]; ok {
		return lessonplan.Conflict("avaliação já existe")
	}
	if ik := strings.TrimSpace(value.IdempotencyKey); ik != "" {
		for _, existing := range r.assessments {
			if existing.TenantID == value.TenantID && existing.OwnerID == value.OwnerID && existing.IdempotencyKey == ik {
				return lessonplan.Conflict("avaliação já existe")
			}
		}
	}
	r.assessments[key] = cloneAssessment(value)
	return nil
}

// UpdateAssessment substitui uma avaliação.
func (r *Repo) UpdateAssessment(_ context.Context, value *assessment.Assessment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := value.TenantID + "/" + value.ID
	if _, ok := r.assessments[key]; !ok {
		return lessonplan.NotFound("avaliação não encontrada")
	}
	r.assessments[key] = cloneAssessment(value)
	return nil
}

// FindAssessmentByID busca uma avaliação.
func (r *Repo) FindAssessmentByID(_ context.Context, tenantID, id string) (*assessment.Assessment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	value, ok := r.assessments[tenantID+"/"+id]
	if !ok {
		return nil, lessonplan.NotFound("avaliação não encontrada")
	}
	return cloneAssessment(value), nil
}

// FindAssessmentByIdempotencyKey busca uma avaliação pela chave de idempotência.
func (r *Repo) FindAssessmentByIdempotencyKey(_ context.Context, tenantID, ownerID, key string) (*assessment.Assessment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, lessonplan.NotFound("avaliação não encontrada")
	}
	for _, value := range r.assessments {
		if value.TenantID == tenantID && value.OwnerID == ownerID && value.IdempotencyKey == key {
			return cloneAssessment(value), nil
		}
	}
	return nil, lessonplan.NotFound("avaliação não encontrada")
}

// ListAssessments lista avaliações com filtros (ownerID vazio = tenant inteiro).
func (r *Repo) ListAssessments(_ context.Context, tenantID, ownerID string, filter ports.AssessmentFilter) ([]*assessment.Assessment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*assessment.Assessment, 0)
	for _, value := range r.assessments {
		if value.TenantID != tenantID {
			continue
		}
		if ownerID != "" && value.OwnerID != ownerID {
			continue
		}
		if filter.Subject != "" && !strings.EqualFold(value.Subject, filter.Subject) {
			continue
		}
		if filter.Grade != "" && !strings.EqualFold(value.Grade, filter.Grade) {
			continue
		}
		if filter.Status != "" && value.Status != filter.Status {
			continue
		}
		if filter.Text != "" && !strings.Contains(strings.ToLower(value.Title), strings.ToLower(filter.Text)) {
			continue
		}
		if filter.ClassID != "" && !slices.Contains(value.ClassIDs, filter.ClassID) {
			continue
		}
		out = append(out, cloneAssessment(value))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt.After(out[j].UpdatedAt) })
	return out, nil
}

// DeleteAssessment remove uma avaliação.
func (r *Repo) DeleteAssessment(_ context.Context, tenantID, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := tenantID + "/" + id
	if _, ok := r.assessments[key]; !ok {
		return lessonplan.NotFound("avaliação não encontrada")
	}
	delete(r.assessments, key)
	return nil
}

func cloneQuestion(value *question.Question) *question.Question {
	out := *value
	out.Choices = append([]string(nil), value.Choices...)
	out.SkillCodes = append([]string(nil), value.SkillCodes...)
	out.SuggestedSkillCodes = append([]string(nil), value.SuggestedSkillCodes...)
	out.SaebCodes = append([]string(nil), value.SaebCodes...)
	out.SuggestedSaebCodes = append([]string(nil), value.SuggestedSaebCodes...)
	out.Tags = append([]string(nil), value.Tags...)
	return &out
}

func cloneAssessment(value *assessment.Assessment) *assessment.Assessment {
	out := *value
	out.ClassIDs = append([]string(nil), value.ClassIDs...)
	out.StudentIDs = append([]string(nil), value.StudentIDs...)
	out.Recovery = value.Recovery.Clone()
	out.AITrack = value.AITrack.Clone()
	out.Items = make([]assessment.AssessmentItem, len(value.Items))
	for i, item := range value.Items {
		out.Items[i] = item
		out.Items[i].Choices = append([]string(nil), item.Choices...)
		out.Items[i].SkillCodes = append([]string(nil), item.SkillCodes...)
		out.Items[i].SuggestedSkillCodes = append([]string(nil), item.SuggestedSkillCodes...)
		out.Items[i].SaebCodes = append([]string(nil), item.SaebCodes...)
		out.Items[i].SuggestedSaebCodes = append([]string(nil), item.SuggestedSaebCodes...)
	}
	if value.CountsForGrade != nil {
		counts := *value.CountsForGrade
		out.CountsForGrade = &counts
	}
	return &out
}
