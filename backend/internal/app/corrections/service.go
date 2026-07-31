// Package corrections orquestra correções de atividades.
package corrections

import (
	"context"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Service gerencia submissões do professor e envios do aluno.
type Service struct {
	repo        ports.CorrectionRepository
	assessments ports.AssessmentRepository
	classes     ports.ClassRepository
	ai          ports.CorrectionAI
	clock       sys.Clock
	ids         sys.IDGen
}

// ListFilter é o filtro de listagem.
type ListFilter = ports.CorrectionFilter

// New monta o serviço de correções.
// assessments e classes podem ser nil se o envio pelo aluno não for usado.
func New(repo ports.CorrectionRepository, ai ports.CorrectionAI, clock sys.Clock, ids sys.IDGen, assessments ports.AssessmentRepository, classes ports.ClassRepository) *Service {
	return &Service{repo: repo, ai: ai, clock: clock, ids: ids, assessments: assessments, classes: classes}
}

// Create cria uma submissão (professor) ou envio do aluno para si mesmo.
func (s *Service) Create(ctx context.Context, actor lessonplan.Actor, in correction.Input) (*correction.Submission, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if lessonplan.IsStudent(actor) {
		return s.createStudentSubmission(ctx, actor, in)
	}
	if !lessonplan.CanCreate(actor) {
		return nil, lessonplan.Forbidden("apenas professores podem criar correções")
	}
	value, err := correction.New(s.ids.NewID("sub"), actor.TenantID, actor.UserID, in, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if err := s.repo.InsertSubmission(ctx, value); err != nil {
		return nil, err
	}
	return value, nil
}

func (s *Service) createStudentSubmission(ctx context.Context, actor lessonplan.Actor, in correction.Input) (*correction.Submission, error) {
	if s.assessments == nil || s.classes == nil {
		return nil, lessonplan.Internal("módulo de envio do aluno indisponível", nil)
	}
	asm, err := s.assessments.FindAssessmentByID(ctx, actor.TenantID, strings.TrimSpace(in.AssessmentID))
	if err != nil {
		if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
			return nil, lessonplan.NotFound("avaliação não encontrada")
		}
		return nil, err
	}
	classIDs, err := s.studentClassIDs(ctx, actor)
	if err != nil {
		return nil, err
	}
	if asm.Status != assessment.StatusPublished || !hasClassOverlap(asm.ClassIDs, classIDs) {
		return nil, lessonplan.NotFound("avaliação não encontrada")
	}
	classID := strings.TrimSpace(in.ClassID)
	if classID == "" {
		classID = firstOverlap(asm.ClassIDs, classIDs)
	}
	if classID == "" || !containsID(classIDs, classID) || !containsID(asm.ClassIDs, classID) {
		return nil, lessonplan.NotFound("avaliação não encontrada")
	}

	existing, err := s.repo.ListSubmissions(ctx, actor.TenantID, "", ports.CorrectionFilter{
		AssessmentID: asm.ID, StudentID: actor.UserID,
	})
	if err != nil {
		return nil, err
	}
	if len(existing) > 0 {
		return nil, lessonplan.Conflict("você já enviou esta prova")
	}

	name := strings.TrimSpace(actor.Name)
	if name == "" {
		name = actor.UserID
	}
	in.AssessmentID = asm.ID
	in.ClassID = classID
	in.StudentID = actor.UserID
	in.StudentName = name

	value, err := correction.New(s.ids.NewID("sub"), actor.TenantID, asm.OwnerID, in, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if err := s.repo.InsertSubmission(ctx, value); err != nil {
		return nil, err
	}
	return value, nil
}

func (s *Service) studentClassIDs(ctx context.Context, actor lessonplan.Actor) ([]string, error) {
	all, err := s.classes.ListClasses(ctx, actor.TenantID, "")
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0)
	for _, c := range all {
		if c.HasStudent(actor.UserID) {
			ids = append(ids, c.ID)
		}
	}
	return ids, nil
}

func hasClassOverlap(a, b []string) bool {
	if len(a) == 0 || len(b) == 0 {
		return false
	}
	set := make(map[string]struct{}, len(b))
	for _, id := range b {
		set[id] = struct{}{}
	}
	for _, id := range a {
		if _, ok := set[id]; ok {
			return true
		}
	}
	return false
}

func firstOverlap(a, b []string) string {
	set := make(map[string]struct{}, len(b))
	for _, id := range b {
		set[id] = struct{}{}
	}
	for _, id := range a {
		if _, ok := set[id]; ok {
			return id
		}
	}
	return ""
}

func containsID(ids []string, want string) bool {
	for _, id := range ids {
		if id == want {
			return true
		}
	}
	return false
}

// Get busca uma submissão visível ao ator.
func (s *Service) Get(ctx context.Context, actor lessonplan.Actor, id string) (*correction.Submission, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	value, err := s.repo.FindSubmissionByID(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	if lessonplan.IsStudent(actor) {
		if value.StudentID == actor.UserID {
			return value, nil
		}
		return nil, lessonplan.NotFound("submissão não encontrada")
	}
	if value.OwnerID != actor.UserID && !lessonplan.CanViewTenant(actor) {
		return nil, lessonplan.NotFound("submissão não encontrada")
	}
	return value, nil
}

// List lista submissões visíveis ao ator.
func (s *Service) List(ctx context.Context, actor lessonplan.Actor, filter ListFilter) ([]*correction.Submission, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if lessonplan.IsStudent(actor) {
		filter.StudentID = actor.UserID
		return s.repo.ListSubmissions(ctx, actor.TenantID, "", filter)
	}
	return s.repo.ListSubmissions(ctx, actor.TenantID, lessonplan.ReadOwnerFilter(actor), filter)
}

// Grade corrige uma submissão.
func (s *Service) Grade(ctx context.Context, actor lessonplan.Actor, id string, score float64, feedback string) (*correction.Submission, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !lessonplan.CanCreate(actor) {
		return nil, lessonplan.Forbidden("apenas professores podem corrigir submissões")
	}
	value, err := s.Get(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if err := value.Grade(score, feedback, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateSubmission(ctx, value); err != nil {
		return nil, err
	}
	return value, nil
}

// AutoGrade corrige pelo gabarito da avaliação, na escala 0–10 conforme os pesos das questões.
func (s *Service) AutoGrade(ctx context.Context, actor lessonplan.Actor, id string) (*correction.Submission, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !lessonplan.CanCreate(actor) {
		return nil, lessonplan.Forbidden("apenas professores podem corrigir submissões")
	}
	if s.assessments == nil {
		return nil, lessonplan.Internal("módulo de avaliações indisponível", nil)
	}
	value, err := s.Get(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	asm, err := s.assessments.FindAssessmentByID(ctx, actor.TenantID, value.AssessmentID)
	if err != nil {
		return nil, err
	}
	keys := make([]correction.ItemKey, 0, len(asm.Items))
	for _, item := range asm.Items {
		keys = append(keys, correction.ItemKey{
			Points: item.Points,
			Answer: item.Answer,
			Type:   string(item.Type),
		})
	}
	score, detail := correction.ScoreOutOfTen(keys, value.Answers)
	feedback := value.Feedback
	if strings.TrimSpace(feedback) == "" {
		feedback = detail
	} else {
		feedback = strings.TrimSpace(feedback) + "\n\n" + detail
	}
	if err := value.Grade(score, feedback, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateSubmission(ctx, value); err != nil {
		return nil, err
	}
	return value, nil
}

// SuggestFeedback sugere feedback por IA sem alterar a submissão.
func (s *Service) SuggestFeedback(ctx context.Context, actor lessonplan.Actor, id string) (string, error) {
	if err := actor.Validate(); err != nil {
		return "", err
	}
	if !lessonplan.CanCreate(actor) {
		return "", lessonplan.Forbidden("apenas professores podem sugerir feedback")
	}
	value, err := s.Get(ctx, actor, id)
	if err != nil {
		return "", err
	}
	if s.ai == nil {
		return "", lessonplan.AIUnavailable(nil)
	}
	feedback, err := s.ai.SuggestFeedback(ctx, ports.FeedbackInput{StudentName: value.StudentName, Answers: value.Answers})
	if err != nil {
		return "", lessonplan.PreserveAIError(err)
	}
	return feedback, nil
}
