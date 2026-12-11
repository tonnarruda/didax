package literacy

import (
	"context"
	"sort"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Redação ENEM (SPEC-023 Fase 2).

// EnemRubricID é a matriz ENEM DIDAX.
const EnemRubricID = "rub_didax_enem"

func (s *Service) topicsReady() error {
	if s.topics == nil {
		return lessonplan.Internal("banco de temas ENEM indisponível", nil)
	}
	return nil
}

// ListTopics lista o banco de temas (DIDAX e da escola).
func (s *Service) ListTopics(ctx context.Context, actor lessonplan.Actor, f ports.TopicFilter) ([]*lit.Topic, error) {
	if err := s.topicsReady(); err != nil {
		return nil, err
	}
	if err := canView(actor); err != nil {
		return nil, err
	}
	return s.topics.ListTopics(ctx, actor.TenantID, f)
}

// GetTopic devolve um tema.
func (s *Service) GetTopic(ctx context.Context, actor lessonplan.Actor, id string) (*lit.Topic, error) {
	if err := s.topicsReady(); err != nil {
		return nil, err
	}
	if err := canView(actor); err != nil {
		return nil, err
	}
	return s.topics.FindTopic(ctx, actor.TenantID, id)
}

// CreateTopic cria um tema da escola.
func (s *Service) CreateTopic(ctx context.Context, actor lessonplan.Actor, in lit.TopicInput) (*lit.Topic, error) {
	if err := s.topicsReady(); err != nil {
		return nil, err
	}
	if err := canManage(actor); err != nil {
		return nil, err
	}
	t, err := lit.NewTopic(s.ids.NewID("top"), actor.TenantID, actor.UserID, in, s.clock.Now())
	if err != nil {
		return nil, err
	}
	return t, s.topics.InsertTopic(ctx, t)
}

// UseTopic cria na biblioteca do professor uma proposta em rascunho a partir
// do tema, com a matriz ENEM (EN-06).
func (s *Service) UseTopic(ctx context.Context, actor lessonplan.Actor, topicID string, grade lit.Grade) (*lit.WritingPrompt, error) {
	if err := s.topicsReady(); err != nil {
		return nil, err
	}
	if err := s.promptsReady(); err != nil {
		return nil, err
	}
	if err := canManage(actor); err != nil {
		return nil, err
	}
	t, err := s.topics.FindTopic(ctx, actor.TenantID, topicID)
	if err != nil {
		return nil, err
	}
	if lit.EnemModeFor(grade) == "" {
		return nil, lessonplan.Invalid("a trilha ENEM vai do 9º ano ao 3º ano do Ensino Médio", lessonplan.FieldError{Field: "grade", Reason: "invalid"})
	}
	p, err := lit.NewPrompt(s.ids.NewID("wpr"), actor.TenantID, actor.UserID, t.ToPrompt(grade, EnemRubricID), lit.OriginManual, s.clock.Now())
	if err != nil {
		return nil, err
	}
	p.CopiedFrom = t.ID
	return p, s.prompts.InsertPrompt(ctx, p)
}

// EnemProgress é a evolução ENEM do aluno, com as recomendações (EN-07, EN-08).
type EnemProgress struct {
	StudentID       string
	Points          []lit.EnemPoint
	Recommendations []lit.Recommendation
	Grade           lit.Grade
}

// canSeeStudent: o próprio aluno; professor de uma turma do aluno; a gestão.
func (s *Service) canSeeStudent(ctx context.Context, actor lessonplan.Actor, studentID string) (lit.Grade, error) {
	classes, err := s.classes.ListClasses(ctx, actor.TenantID, "")
	if err != nil {
		return "", err
	}
	var grade lit.Grade
	teaches := false
	for _, c := range classes {
		if !c.HasStudent(studentID) {
			continue
		}
		if g, ok := lit.ParseGrade(c.Grade); ok && (grade == "" || g.Index() > grade.Index()) {
			grade = g
		}
		if c.HasTeacher(actor.UserID) {
			teaches = true
		}
	}
	switch {
	case actor.Role == lessonplan.RoleStudent && actor.UserID == studentID:
	case actor.Role == lessonplan.RoleStudent:
		return "", lessonplan.NotFound("aluno não encontrado")
	case access.ScopeOf(actor.Role, access.Literacy, access.View) == access.Tenant:
	case teaches:
	default:
		return "", lessonplan.NotFound("aluno não encontrado")
	}
	return grade, nil
}

// StudentEnemProgress monta a evolução com as correções ENEM publicadas.
func (s *Service) StudentEnemProgress(ctx context.Context, actor lessonplan.Actor, studentID string) (*EnemProgress, error) {
	if err := s.submissionsReady(); err != nil {
		return nil, err
	}
	grade, err := s.canSeeStudent(ctx, actor, studentID)
	if err != nil {
		return nil, err
	}
	results, err := s.results.ListLiteracyResults(ctx, actor.TenantID, ports.ResultFilter{StudentID: studentID, Status: lit.ReviewPublished})
	if err != nil {
		return nil, err
	}
	names := map[string]string{}
	var points []lit.EnemPoint
	for _, r := range results {
		if r.EnemTotal == nil || r.PublishedAt == nil {
			continue
		}
		p := lit.EnemPoint{ResultID: r.ID, ActivityID: r.ActivityID, Total: *r.EnemTotal, Competency: map[string]int{}, Levels: map[string]string{}, PublishedAt: *r.PublishedAt}
		if a, err := s.activities.FindActivity(ctx, actor.TenantID, r.ActivityID); err == nil {
			p.Title = a.Prompt.Title
		}
		for _, c := range r.Final.Criteria {
			p.Competency[c.Key], p.Levels[c.Key] = c.Points, c.LevelLabel
			names[c.Key] = c.Name
		}
		points = append(points, p)
	}
	sort.Slice(points, func(i, j int) bool { return points[i].PublishedAt.Before(points[j].PublishedAt) })
	return &EnemProgress{StudentID: studentID, Points: points, Recommendations: lit.Recommend(points, names), Grade: grade}, nil
}
