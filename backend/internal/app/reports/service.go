// Package reports agrega indicadores acadêmicos do professor.
package reports

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// riskThreshold é a média abaixo da qual aluno e avaliação viram alerta.
const riskThreshold = 6.0

// mean acumula uma média simples.
type mean struct {
	name  string
	sum   float64
	count int
}

func (m *mean) add(v float64) { m.sum += v; m.count++ }

func (m *mean) value() float64 {
	if m.count == 0 {
		return 0
	}
	return m.sum / float64(m.count)
}

// AtRiskStudent é um aluno com média abaixo de seis; Score é a média dele.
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
	// calendar e now datam a cobertura pelas aulas agendadas (P1.3).
	calendar ports.CalendarRepository
	now      func() time.Time
	// catalog dá a descrição oficial no resultado por habilidade (F1-14).
	catalog ports.SkillCatalog
}

// New monta o serviço de relatórios.
func New(corrections ports.CorrectionRepository, assessments ports.AssessmentRepository, classes ports.ClassRepository) *Service {
	s := &Service{corrections: corrections, assessments: assessments, classes: classes}
	if p, ok := corrections.(ports.Repository); ok {
		s.plans = p
	}
	if c, ok := corrections.(ports.CalendarRepository); ok {
		s.calendar = c
	}
	s.now = time.Now
	return s
}

// WithClock fixa o "agora" usado para saber se uma aula já aconteceu.
func (s *Service) WithClock(now func() time.Time) *Service {
	s.now = now
	return s
}

// Summary consolida as correções avaliadas, opcionalmente por turma.
func (s *Service) Summary(ctx context.Context, actor lessonplan.Actor, classID string) (*SummaryResult, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	owner := access.ListOwner(actor, access.Correction)
	// Turma encerrada ou arquivada sai dos indicadores (F1-03); pedida pelo
	// nome (classID), continua: é consulta do histórico dela.
	inactive := map[string]bool{}
	if s.classes != nil {
		classes, err := s.classes.ListClasses(ctx, actor.TenantID, owner)
		if err != nil {
			return nil, err
		}
		for _, c := range classes {
			if !c.IsActive() {
				inactive[c.ID] = true
			}
		}
	}
	all, err := s.corrections.ListSubmissions(ctx, actor.TenantID, owner, ports.CorrectionFilter{ClassID: classID, Status: correction.StatusGraded})
	if err != nil {
		return nil, err
	}
	submissions := all[:0:0]
	for _, sub := range all {
		if classID == "" && inactive[sub.ClassID] {
			continue
		}
		submissions = append(submissions, sub)
	}
	assessments, err := s.assessments.ListAssessments(ctx, actor.TenantID, owner, ports.AssessmentFilter{})
	if err != nil {
		return nil, err
	}
	titles := make(map[string]string, len(assessments))
	// Fora da média: simulado (padrão) ou o que o professor desmarcou. Nota
	// de avaliação desconhecida continua contando, como antes.
	outOfGrade := map[string]bool{}
	for _, item := range assessments {
		titles[item.ID] = item.Title
		if !item.CountsTowardGrade() {
			outOfGrade[item.ID] = true
		}
	}
	sort.Slice(submissions, func(i, j int) bool { return submissions[i].UpdatedAt.Before(submissions[j].UpdatedAt) })
	result := &SummaryResult{AtRiskStudents: []AtRiskStudent{}, HardTopics: []string{}, ClassEvolution: []EvolutionPoint{}}
	// Aluno e avaliação entram uma vez, pela média. Antes cada prova abaixo de
	// 6 era um "aluno em risco" (quem ia mal em duas contava dois) e qualquer
	// nota baixa marcava a avaliação inteira como difícil.
	students := map[string]*mean{}
	studentOrder := []string{}
	topics := map[string]*mean{}
	topicOrder := []string{}
	var sum float64
	var count int
	for _, item := range submissions {
		if item.Score == nil || item.Status != correction.StatusGraded {
			continue
		}
		score := *item.Score
		// Conteúdo difícil olha todas as notas, simulado inclusive: mede onde
		// a turma erra, não a nota final.
		if title := titles[item.AssessmentID]; title != "" {
			m, ok := topics[title]
			if !ok {
				m = &mean{name: title}
				topics[title] = m
				topicOrder = append(topicOrder, title)
			}
			m.add(score)
		}
		if outOfGrade[item.AssessmentID] {
			continue
		}
		sum += score
		count++
		if item.StudentID != "" {
			m, ok := students[item.StudentID]
			if !ok {
				m = &mean{}
				students[item.StudentID] = m
				studentOrder = append(studentOrder, item.StudentID)
			}
			m.add(score)
			if item.StudentName != "" {
				m.name = item.StudentName
			}
		}
		result.ClassEvolution = append(result.ClassEvolution, EvolutionPoint{Label: fmt.Sprintf("%d", count), Value: score})
	}
	for _, id := range studentOrder {
		if m := students[id]; m.value() < riskThreshold {
			result.AtRiskStudents = append(result.AtRiskStudents, AtRiskStudent{ID: id, Name: m.name, Score: m.value()})
		}
	}
	// Pior primeiro: é por onde o professor começa.
	sort.SliceStable(result.AtRiskStudents, func(i, j int) bool {
		return result.AtRiskStudents[i].Score < result.AtRiskStudents[j].Score
	})
	hard := make([]*mean, 0, len(topicOrder))
	for _, title := range topicOrder {
		if m := topics[title]; m.value() < riskThreshold {
			hard = append(hard, m)
		}
	}
	sort.SliceStable(hard, func(i, j int) bool { return hard[i].value() < hard[j].value() })
	for _, m := range hard {
		result.HardTopics = append(result.HardTopics, m.name)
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
