package reports

import (
	"context"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// SkillResult é o desempenho numa habilidade, com a descrição oficial.
type SkillResult struct {
	Code        string  `json:"code"`
	Description string  `json:"description"`
	Questions   int     `json:"questions"`
	Students    int     `json:"students"`
	Points      float64 `json:"points"`
	Max         float64 `json:"max"`
	Percent     float64 `json:"percent"`
}

// AssessmentSkillsResult é o resultado de uma avaliação por habilidade
// (F1-14).
type AssessmentSkillsResult struct {
	AssessmentID      string        `json:"assessment_id"`
	ClassID           string        `json:"class_id,omitempty"`
	Skills            []SkillResult `json:"skills"`
	Counted           int           `json:"counted"`
	WithoutDetail     int           `json:"without_detail"`
	Pending           int           `json:"pending"`
	ItemsWithoutSkill []int         `json:"items_without_skill"`
}

// WithCatalog liga a descrição oficial das habilidades no resultado.
func (s *Service) WithCatalog(c ports.SkillCatalog) *Service {
	s.catalog = c
	return s
}

// WithSaebCatalog liga a descrição dos descritores do Saeb no resultado.
func (s *Service) WithSaebCatalog(c ports.SkillCatalog) *Service {
	s.saeb = c
	return s
}

// AssessmentSaeb é AssessmentSkills pelos descritores do Saeb copiados em
// cada correção (SPEC-022 SA-03). Mesmas regras de acesso; ItemsWithoutSkill
// lista as questões sem descritor.
func (s *Service) AssessmentSaeb(ctx context.Context, actor lessonplan.Actor, assessmentID, classID string) (*AssessmentSkillsResult, error) {
	return s.assessmentResults(ctx, actor, assessmentID, classID, correction.SummarizeSaeb, s.saeb)
}

// AssessmentSkills soma o desempenho da avaliação por habilidade BNCC, a
// partir das correções com nota por questão (correction.SummarizeSkills).
// Aluno não vê o resultado da turma. Professor vê o das próprias avaliações;
// coordenação e administração, o da escola. classID vazio junta as turmas.
func (s *Service) AssessmentSkills(ctx context.Context, actor lessonplan.Actor, assessmentID, classID string) (*AssessmentSkillsResult, error) {
	return s.assessmentResults(ctx, actor, assessmentID, classID, correction.SummarizeSkills, s.catalog)
}

func (s *Service) assessmentResults(ctx context.Context, actor lessonplan.Actor, assessmentID, classID string,
	summarize func([]*correction.Submission) correction.SkillSummary, catalog ports.SkillCatalog) (*AssessmentSkillsResult, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if lessonplan.IsStudent(actor) {
		return nil, lessonplan.Forbidden("o resultado por habilidade é da turma")
	}
	asm, err := s.assessments.FindAssessmentByID(ctx, actor.TenantID, strings.TrimSpace(assessmentID))
	if err != nil {
		return nil, err
	}
	if !access.AllowsOn(actor, access.Assessment, access.View, asm.OwnerID) {
		return nil, lessonplan.NotFound("avaliação não encontrada")
	}
	classID = strings.TrimSpace(classID)
	subs, err := s.corrections.ListSubmissions(ctx, actor.TenantID, "", ports.CorrectionFilter{AssessmentID: asm.ID, ClassID: classID})
	if err != nil {
		return nil, err
	}
	sum := summarize(subs)
	out := &AssessmentSkillsResult{
		AssessmentID: asm.ID, ClassID: classID, Skills: make([]SkillResult, 0, len(sum.Skills)),
		Counted: sum.Counted, WithoutDetail: sum.WithoutDetail, Pending: sum.Pending,
		ItemsWithoutSkill: append([]int{}, sum.ItemsWithoutSkill...),
	}
	for _, r := range sum.Skills {
		item := SkillResult{Code: r.Code, Questions: r.Questions, Students: r.Students, Points: r.Points, Max: r.Max, Percent: r.Percent}
		if catalog != nil {
			if official, desc, ok := catalog.SkillDescription(r.Code); ok {
				item.Code, item.Description = official, desc
			}
		}
		out.Skills = append(out.Skills, item)
	}
	return out, nil
}
