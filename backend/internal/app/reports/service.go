// Package reports agrega indicadores acadêmicos do professor.
package reports

import (
	"context"
	"fmt"
	"sort"

	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// AtRiskStudent representa um aluno com nota abaixo de seis.
type AtRiskStudent struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Score float64 `json:"score"`
}

// EvolutionPoint representa uma média na evolução da turma.
type EvolutionPoint struct {
	Label string  `json:"label"`
	Value float64 `json:"value"`
}

// SummaryResult contém os indicadores consolidados.
type SummaryResult struct {
	// AvgScore é nulo quando não há nenhuma nota: a tela mostra "—" em vez de
	// "0,0", que parecia "todos tiraram zero" (B4).
	AvgScore       *float64         `json:"avg_score"`
	AtRiskStudents []AtRiskStudent  `json:"at_risk_students"`
	HardTopics     []string         `json:"hard_topics"`
	ClassEvolution []EvolutionPoint `json:"class_evolution"`
}

// Service agrega dados de correções, avaliações, turmas e planos.
type Service struct {
	corrections ports.CorrectionRepository
	assessments ports.AssessmentRepository
	classes     ports.ClassRepository
	plans       ports.Repository
}

// New monta o serviço de relatórios.
func New(corrections ports.CorrectionRepository, assessments ports.AssessmentRepository, classes ports.ClassRepository) *Service {
	s := &Service{corrections: corrections, assessments: assessments, classes: classes}
	if p, ok := corrections.(ports.Repository); ok {
		s.plans = p
	}
	return s
}

// Summary consolida as correções avaliadas, opcionalmente por turma.
func (s *Service) Summary(ctx context.Context, actor lessonplan.Actor, classID string) (*SummaryResult, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	owner := lessonplan.ReadOwnerFilter(actor)
	if s.classes != nil {
		if _, err := s.classes.ListClasses(ctx, actor.TenantID, owner); err != nil {
			return nil, err
		}
	}
	submissions, err := s.corrections.ListSubmissions(ctx, actor.TenantID, owner, ports.CorrectionFilter{ClassID: classID, Status: correction.StatusGraded})
	if err != nil {
		return nil, err
	}
	assessments, err := s.assessments.ListAssessments(ctx, actor.TenantID, owner, ports.AssessmentFilter{})
	if err != nil {
		return nil, err
	}
	titles := make(map[string]string, len(assessments))
	for _, item := range assessments {
		titles[item.ID] = item.Title
	}
	sort.Slice(submissions, func(i, j int) bool { return submissions[i].UpdatedAt.Before(submissions[j].UpdatedAt) })
	result := &SummaryResult{AtRiskStudents: []AtRiskStudent{}, HardTopics: []string{}, ClassEvolution: []EvolutionPoint{}}
	seenTopics := map[string]bool{}
	var sum float64
	var count int
	for _, item := range submissions {
		if item.Score == nil || item.Status != correction.StatusGraded {
			continue
		}
		score := *item.Score
		sum += score
		count++
		if score < 6 {
			result.AtRiskStudents = append(result.AtRiskStudents, AtRiskStudent{ID: item.StudentID, Name: item.StudentName, Score: score})
			if title := titles[item.AssessmentID]; title != "" && !seenTopics[title] {
				result.HardTopics = append(result.HardTopics, title)
				seenTopics[title] = true
			}
		}
		result.ClassEvolution = append(result.ClassEvolution, EvolutionPoint{Label: fmt.Sprintf("%d", count), Value: score})
	}
	if count > 0 {
		avg := sum / float64(count)
		result.AvgScore = &avg
	}
	if len(result.ClassEvolution) > 10 {
		result.ClassEvolution = result.ClassEvolution[len(result.ClassEvolution)-10:]
	}
	return result, nil
}
