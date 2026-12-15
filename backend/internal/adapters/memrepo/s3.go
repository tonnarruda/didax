package memrepo

import (
	"context"
	"slices"
	"sort"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func (r *Repo) InsertMaterial(_ context.Context, value *material.Material) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := value.TenantID + "/" + value.ID
	if _, ok := r.materials[key]; ok {
		return lessonplan.Conflict("material já existe")
	}
	if ik := strings.TrimSpace(value.IdempotencyKey); ik != "" {
		for _, existing := range r.materials {
			if existing.TenantID == value.TenantID && existing.OwnerID == value.OwnerID && existing.IdempotencyKey == ik {
				return lessonplan.Conflict("material já existe")
			}
		}
	}
	r.materials[key] = cloneMaterial(value)
	return nil
}
func (r *Repo) UpdateMaterial(_ context.Context, value *material.Material) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := value.TenantID + "/" + value.ID
	if _, ok := r.materials[key]; !ok {
		return lessonplan.NotFound("material não encontrado")
	}
	r.materials[key] = cloneMaterial(value)
	return nil
}
func (r *Repo) FindMaterialByID(_ context.Context, tenantID, id string) (*material.Material, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	value, ok := r.materials[tenantID+"/"+id]
	if !ok {
		return nil, lessonplan.NotFound("material não encontrado")
	}
	return cloneMaterial(value), nil
}

func (r *Repo) FindMaterialByIdempotencyKey(_ context.Context, tenantID, ownerID, key string) (*material.Material, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, lessonplan.NotFound("material não encontrado")
	}
	for _, value := range r.materials {
		if value.TenantID == tenantID && value.OwnerID == ownerID && value.IdempotencyKey == key {
			return cloneMaterial(value), nil
		}
	}
	return nil, lessonplan.NotFound("material não encontrado")
}
func (r *Repo) DeleteMaterial(_ context.Context, tenantID, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := tenantID + "/" + id
	if _, ok := r.materials[key]; !ok {
		return lessonplan.NotFound("material não encontrado")
	}
	delete(r.materials, key)
	return nil
}

func (r *Repo) ListMaterials(_ context.Context, tenantID, ownerID string, filter ports.MaterialFilter) ([]*material.Material, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*material.Material, 0)
	for _, v := range r.materials {
		if v.TenantID != tenantID {
			continue
		}
		if ownerID != "" && v.OwnerID != ownerID {
			continue
		}
		if filter.Type != "" && v.Type != filter.Type || filter.Status != "" && v.Status != filter.Status || filter.Subject != "" && !strings.EqualFold(v.Subject, filter.Subject) || filter.Grade != "" && !strings.EqualFold(v.Grade, filter.Grade) || filter.ClassID != "" && !has(v.ClassIDs, filter.ClassID) || filter.SourcePlanID != "" && v.SourcePlanID != filter.SourcePlanID || filter.Text != "" && !strings.Contains(strings.ToLower(v.Title), strings.ToLower(filter.Text)) {
			continue
		}
		out = append(out, cloneMaterial(v))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt.After(out[j].UpdatedAt) })
	return out, nil
}

func (r *Repo) InsertSubmission(_ context.Context, value *correction.Submission) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := value.TenantID + "/" + value.ID
	if _, ok := r.submissions[key]; ok {
		return lessonplan.Conflict("submissão já existe")
	}
	r.submissions[key] = cloneSubmission(value)
	return nil
}
func (r *Repo) UpdateSubmission(_ context.Context, value *correction.Submission) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := value.TenantID + "/" + value.ID
	if _, ok := r.submissions[key]; !ok {
		return lessonplan.NotFound("submissão não encontrada")
	}
	r.submissions[key] = cloneSubmission(value)
	return nil
}
func (r *Repo) FindSubmissionByID(_ context.Context, tenantID, id string) (*correction.Submission, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.submissions[tenantID+"/"+id]
	if !ok {
		return nil, lessonplan.NotFound("submissão não encontrada")
	}
	return cloneSubmission(v), nil
}
func (r *Repo) ListSubmissions(_ context.Context, tenantID, ownerID string, filter ports.CorrectionFilter) ([]*correction.Submission, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*correction.Submission, 0)
	for _, v := range r.submissions {
		if v.TenantID != tenantID {
			continue
		}
		if ownerID != "" && v.OwnerID != ownerID {
			continue
		}
		if filter.AssessmentID != "" && v.AssessmentID != filter.AssessmentID || filter.ClassID != "" && v.ClassID != filter.ClassID || filter.StudentID != "" && v.StudentID != filter.StudentID || filter.Status != "" && v.Status != filter.Status {
			continue
		}
		out = append(out, cloneSubmission(v))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt.After(out[j].UpdatedAt) })
	return out, nil
}

func cloneMaterial(v *material.Material) *material.Material {
	out := *v
	out.ClassIDs = append([]string(nil), v.ClassIDs...)
	out.StudentIDs = append([]string(nil), v.StudentIDs...)
	out.Outline = append([]string(nil), v.Outline...)
	out.AITrack = v.AITrack.Clone()
	return &out
}
func cloneSubmission(v *correction.Submission) *correction.Submission {
	out := *v
	out.Answers = append([]correction.Answer(nil), v.Answers...)
	out.Attachments = append([]correction.Attachment(nil), v.Attachments...)
	if v.ItemScores != nil {
		out.ItemScores = append([]correction.ItemScore(nil), v.ItemScores...)
		for i := range out.ItemScores {
			if out.ItemScores[i].SkillCodes != nil {
				out.ItemScores[i].SkillCodes = append([]string(nil), out.ItemScores[i].SkillCodes...)
			}
			if out.ItemScores[i].SaebCodes != nil {
				out.ItemScores[i].SaebCodes = append([]string(nil), out.ItemScores[i].SaebCodes...)
			}
		}
	}
	if out.Origin == "" {
		out.Origin = correction.OriginOnline
	}
	if out.Attachments == nil {
		out.Attachments = []correction.Attachment{}
	}
	if v.Score != nil {
		s := *v.Score
		out.Score = &s
	}
	return &out
}
func has(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}

// RelinkSubmissionsStudent troca oldID por newID nas submissões da turma.
func (r *Repo) RelinkSubmissionsStudent(_ context.Context, tenantID, classID, oldID, newID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, v := range r.submissions {
		if v.TenantID == tenantID && v.ClassID == classID && v.StudentID == oldID {
			v.StudentID = newID
		}
	}
	return nil
}

// ListScores devolve os envios das avaliações, só com os campos dos indicadores (F1-08).
func (r *Repo) ListScores(_ context.Context, tenantID string, assessmentIDs []string) ([]ports.ScoreRow, error) {
	want := map[string]bool{}
	for _, id := range assessmentIDs {
		want[id] = true
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []ports.ScoreRow{}
	for _, v := range r.submissions {
		if v.TenantID != tenantID || !want[v.AssessmentID] {
			continue
		}
		row := ports.ScoreRow{ID: v.ID, AssessmentID: v.AssessmentID, ClassID: v.ClassID, StudentID: v.StudentID, StudentName: v.StudentName, Status: v.Status}
		if v.Score != nil {
			s := *v.Score
			row.Score = &s
		}
		out = append(out, row)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// ListSkillFacts calcula os fatos por habilidade (F2-01) na hora, a partir
// das correções guardadas: aqui não há coleção derivada para manter.
func (r *Repo) ListSkillFacts(_ context.Context, tenantID string, f ports.SkillFactFilter) ([]correction.SkillFact, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	in := func(values []string, v string) bool {
		return len(values) == 0 || slices.Contains(values, v)
	}
	out := []correction.SkillFact{}
	for _, s := range r.submissions {
		if s.TenantID != tenantID {
			continue
		}
		for _, fact := range correction.SkillFacts(s) {
			if in(f.AssessmentIDs, fact.AssessmentID) && in(f.ClassIDs, fact.ClassID) &&
				in(f.StudentIDs, fact.StudentID) && in(f.SkillCodes, fact.SkillCode) {
				out = append(out, fact)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}
