package app

import (
	"context"

	"github.com/tonnarruda/didax/backend/services/curriculum/api"
	"github.com/tonnarruda/didax/backend/services/curriculum/internal/domain"
)

// Client implementa api.CurriculumClient sobre o Service, traduzindo o domínio
// para os tipos públicos (o domínio nunca sai do serviço).
type Client struct {
	svc *Service
}

var _ api.CurriculumClient = (*Client)(nil)

// NewClient cria o client em processo.
func NewClient(svc *Service) *Client { return &Client{svc: svc} }

// GetActiveGradeLevelByID implementa api.CurriculumClient.
func (c *Client) GetActiveGradeLevelByID(ctx context.Context, id string) (api.GradeLevel, error) {
	g, err := c.svc.ActiveGradeLevel(ctx, id)
	if err != nil {
		return api.GradeLevel{}, err
	}
	return toAPIGrade(g), nil
}

// ListSubjectsByGradeLevel implementa api.CurriculumClient.
func (c *Client) ListSubjectsByGradeLevel(ctx context.Context, gradeLevelID string) ([]api.GradeSubject, error) {
	subs, err := c.svc.SubjectsForGrade(ctx, gradeLevelID)
	if err != nil {
		return nil, err
	}
	out := make([]api.GradeSubject, len(subs))
	for i, s := range subs {
		out[i] = api.GradeSubject{Subject: toAPISubject(s.Subject), IsMandatory: s.IsMandatory, WeeklyLessonsDefault: s.WeeklyLessonsDefault}
	}
	return out, nil
}

// ValidateGradeAndSubjects implementa api.CurriculumClient.
func (c *Client) ValidateGradeAndSubjects(ctx context.Context, gradeLevelID string, subjectIDs []string) (api.Validation, error) {
	invalid, err := c.svc.Validate(ctx, gradeLevelID, subjectIDs)
	if err != nil {
		return api.Validation{}, err
	}
	out := api.Validation{Valid: len(invalid) == 0}
	for _, i := range invalid {
		out.Invalid = append(out.Invalid, api.InvalidSubject{SubjectID: i.SubjectID, Reason: api.InvalidReason(i.Reason)})
	}
	return out, nil
}

// GetSubjectsByIDs implementa api.CurriculumClient.
func (c *Client) GetSubjectsByIDs(ctx context.Context, ids []string) (map[string]api.Subject, error) {
	subs, err := c.svc.SubjectsByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[string]api.Subject, len(subs))
	for id, s := range subs {
		out[id] = toAPISubject(s)
	}
	return out, nil
}

// GetGradeLevelsByIDs implementa api.CurriculumClient.
func (c *Client) GetGradeLevelsByIDs(ctx context.Context, ids []string) (map[string]api.GradeLevel, error) {
	grades, err := c.svc.GradeLevelsByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[string]api.GradeLevel, len(grades))
	for id, g := range grades {
		out[id] = toAPIGrade(g)
	}
	return out, nil
}

// ListBnccSkills implementa api.CurriculumClient.
func (c *Client) ListBnccSkills(ctx context.Context, gradeLevelID, subjectID string) ([]api.BnccSkill, error) {
	skills, err := c.svc.BnccSkills(ctx, gradeLevelID, subjectID)
	if err != nil {
		return nil, err
	}
	out := make([]api.BnccSkill, len(skills))
	for i, s := range skills {
		out[i] = api.BnccSkill{ID: s.ID, Code: s.Code, Stage: s.Stage, BnccComponent: s.BnccComponent, AgeGroup: s.AgeGroup, Description: s.Description}
	}
	return out, nil
}

func toAPIGrade(g domain.GradeLevel) api.GradeLevel {
	return api.GradeLevel{
		ID: g.ID, Code: g.Code, Name: g.Name, EducationStage: string(g.EducationStage),
		AgeGroup: g.AgeGroup, SortOrder: g.SortOrder, IsActive: g.IsActive,
	}
}

func toAPISubject(s domain.Subject) api.Subject {
	return api.Subject{ID: s.ID, Code: s.Code, Name: s.Name, IsActive: s.IsActive}
}
