// Package reports agrega indicadores acadêmicos do professor.
package reports

import (
	"context"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/analytics"
	"github.com/tonnarruda/didax/backend/internal/app/terms"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// AtRiskStudent é um aluno em atenção (abaixo da média mínima do ano
// letivo, F1-07); Score é a média dele.
type AtRiskStudent struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Score float64 `json:"score"`
}

// EvolutionPoint é a média de um período do ano letivo (I-08).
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
	// MinGrade é o corte de "aluno em atenção": a média mínima do ano letivo (F1-07).
	MinGrade float64 `json:"min_grade"`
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
	// saeb dá a descrição dos descritores do Saeb (SPEC-022 SA-03).
	saeb ports.SkillCatalog
	// analytics é o serviço único de indicadores (F1-08).
	analytics *analytics.Service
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
	// Indicadores (F1-08) com o ano letivo do próprio repositório; main liga
	// o serviço completo (nomes dos professores) com WithAnalytics.
	if sr, ok := corrections.(ports.ScoreReader); ok {
		if tr, ok := corrections.(ports.TermRepository); ok {
			s.analytics = analytics.New(classes, assessments, sr, terms.New(tr, assessments, nowClock{s})).
				WithClock(func() time.Time { return s.now() })
			if fr, ok := corrections.(ports.SkillFactReader); ok {
				s.analytics.WithSkillFacts(fr) // diagnóstico por habilidade (F2-02)
			}
		}
	}
	return s
}

// nowClock é o relógio do serviço, para o ano letivo seguir WithClock.
type nowClock struct{ s *Service }

func (c nowClock) Now() time.Time { return c.s.now().UTC() }

// Analytics é o serviço único de indicadores (F1-08); nil sem ele.
func (s *Service) Analytics() *analytics.Service { return s.analytics }

// WithClock fixa o "agora" usado para saber se uma aula já aconteceu.
func (s *Service) WithClock(now func() time.Time) *Service {
	s.now = now
	return s
}

// WithAnalytics liga o serviço único de indicadores (F1-08), de onde o
// resumo sai.
func (s *Service) WithAnalytics(a *analytics.Service) *Service {
	s.analytics = a
	return s
}

// Summary é o resumo do ano letivo atual, opcionalmente de uma turma, no
// formato antigo das telas (Relatórios, aba Desempenho da turma, telas
// iniciais). Desde a F1-08 é só um recorte do serviço de indicadores: as
// contas são as do catálogo, num lugar só.
func (s *Service) Summary(ctx context.Context, actor lessonplan.Actor, classID string) (*SummaryResult, error) {
	if s.analytics == nil {
		return nil, lessonplan.Internal("serviço de indicadores indisponível", nil)
	}
	r, err := s.analytics.Compute(ctx, actor, analytics.Query{WholeYear: true, ClassID: classID})
	if err != nil {
		return nil, err
	}
	return FromAnalytics(r), nil
}

// FromAnalytics converte os indicadores no resumo antigo.
func FromAnalytics(r *analytics.Result) *SummaryResult {
	out := &SummaryResult{AvgScore: r.Overview.Average, MinGrade: r.MinGrade, AtRiskStudents: []AtRiskStudent{}, HardTopics: []string{}, ClassEvolution: []EvolutionPoint{}}
	for _, st := range r.Attention {
		out.AtRiskStudents = append(out.AtRiskStudents, AtRiskStudent{ID: st.ID, Name: st.Name, Score: st.Average})
	}
	for _, a := range r.Difficult {
		out.HardTopics = append(out.HardTopics, a.Title)
	}
	for _, p := range r.Evolution {
		if p.Average != nil {
			out.ClassEvolution = append(out.ClassEvolution, EvolutionPoint{Label: p.Name, Value: *p.Average})
		}
	}
	return out
}
