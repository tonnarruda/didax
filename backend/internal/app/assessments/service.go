// Package assessments executa o ciclo da avaliação.
package assessments

import (
	"context"
	"errors"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

var (
	// ErrForbidden é ação fora do papel.
	ErrForbidden = errors.New("sem permissão")
	// ErrNotFound é avaliação inexistente nesta escola.
	ErrNotFound = errors.New("não encontrado")
	// ErrValidation é entrada recusada.
	ErrValidation = errors.New("dados inválidos")
	// ErrConflict é regra de negócio impedindo a ação.
	ErrConflict = errors.New("conflito")
)

// Store persiste avaliações, tentativas e folhas.
type Store interface {
	InsertAssessment(ctx context.Context, value assessment.Assessment) error
	UpdateAssessment(ctx context.Context, value assessment.Assessment) error
	FindAssessment(ctx context.Context, tenantID, id string) (assessment.Assessment, error)
	ListAssessments(ctx context.Context, tenantID string) ([]assessment.Assessment, error)
	DeleteAssessment(ctx context.Context, tenantID, id string) error
	UpsertAttempt(ctx context.Context, value assessment.Attempt) error
	FindAttempt(ctx context.Context, tenantID, assessmentID, studentID string) (assessment.Attempt, error)
	ListAttempts(ctx context.Context, tenantID, assessmentID string) ([]assessment.Attempt, error)
	InsertSheet(ctx context.Context, value assessment.Sheet) error
	ListSheets(ctx context.Context, tenantID, assessmentID string) ([]assessment.Sheet, error)
	ListStudents(ctx context.Context, tenantID string) ([]student.Student, error)
	ListEnrollments(ctx context.Context, tenantID string) ([]student.Enrollment, error)
}

// Query filtra a lista.
type Query struct {
	Text   string
	Status string
}

// GenerateInput é o pedido de geração com IA.
type GenerateInput struct {
	Title      string
	Subject    string
	Grade      string
	Theme      string
	Count      int
	ClassIDs   []string
	SkillCodes []string
}

// Service executa as regras da Fase 6.
type Service struct {
	store   Store
	campus  *campus.Service
	plans   *plans.Service
	catalog *bncc.Catalog
	ai      ai.QuestionEngine
	clock   sys.Clock
}

// New monta o serviço.
func New(store Store, campusSvc *campus.Service, planSvc *plans.Service, catalog *bncc.Catalog, engine ai.QuestionEngine, clock sys.Clock) *Service {
	if engine == nil {
		engine = ai.Fake{}
	}
	return &Service{store: store, campus: campusSvc, plans: planSvc, catalog: catalog, ai: engine, clock: clock}
}

func roleOf(actor campus.Actor) identity.Role {
	if actor.Support {
		return identity.RoleAdmin
	}
	return actor.Role
}

func canManage(actor campus.Actor) bool {
	role := roleOf(actor)
	return role == identity.RoleProfessor || role == identity.RoleCoordinator || role == identity.RoleAdmin
}

func canRead(actor campus.Actor) bool {
	return canManage(actor) || roleOf(actor) == identity.RoleDirector
}

func canSeeAll(actor campus.Actor) bool {
	role := roleOf(actor)
	return role == identity.RoleCoordinator || role == identity.RoleAdmin || role == identity.RoleDirector
}

// Create grava o rascunho.
func (s *Service) Create(ctx context.Context, actor campus.Actor, in assessment.Input) (assessment.Assessment, error) {
	if !canManage(actor) {
		return assessment.Assessment{}, ErrForbidden
	}
	if err := s.checkSkills(in); err != nil {
		return assessment.Assessment{}, err
	}
	item, err := assessment.New(sys.NewID(), actor.TenantID, actor.UserID, in, assessment.OriginManual, s.clock.Now())
	if err != nil {
		return assessment.Assessment{}, errors.Join(ErrValidation, err)
	}
	if err := s.store.InsertAssessment(ctx, *item); err != nil {
		return assessment.Assessment{}, err
	}
	return *item, nil
}

// List lista as avaliações visíveis.
func (s *Service) List(ctx context.Context, actor campus.Actor, query Query) ([]assessment.Assessment, error) {
	if !canRead(actor) && roleOf(actor) != identity.RoleStudent {
		return nil, ErrForbidden
	}
	items, err := s.store.ListAssessments(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	out := []assessment.Assessment{}
	for _, item := range items {
		ok, err := s.visible(ctx, actor, item)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		if query.Status != "" && string(item.Status) != query.Status {
			continue
		}
		if query.Text != "" && !strings.Contains(strings.ToLower(item.Title+" "+item.Subject), strings.ToLower(query.Text)) {
			continue
		}
		if roleOf(actor) == identity.RoleStudent {
			item = item.StudentView()
		}
		out = append(out, item)
	}
	return out, nil
}

// Get devolve a avaliação se o ator puder vê-la.
func (s *Service) Get(ctx context.Context, actor campus.Actor, id string) (assessment.Assessment, error) {
	item, err := s.store.FindAssessment(ctx, actor.TenantID, id)
	if err != nil {
		return assessment.Assessment{}, ErrNotFound
	}
	ok, err := s.visible(ctx, actor, item)
	if err != nil {
		return assessment.Assessment{}, err
	}
	if !ok {
		return assessment.Assessment{}, ErrNotFound
	}
	if roleOf(actor) == identity.RoleStudent {
		return item.StudentView(), nil
	}
	return item, nil
}

// Update edita o rascunho.
func (s *Service) Update(ctx context.Context, actor campus.Actor, id string, patch assessment.Patch) (assessment.Assessment, error) {
	item, err := s.owned(ctx, actor, id)
	if err != nil {
		return assessment.Assessment{}, err
	}
	if item.Status != assessment.StatusDraft {
		return assessment.Assessment{}, ErrConflict
	}
	if err := item.Update(patch, s.clock.Now()); err != nil {
		return assessment.Assessment{}, errors.Join(ErrValidation, err)
	}
	if err := s.store.UpdateAssessment(ctx, item); err != nil {
		return assessment.Assessment{}, err
	}
	return item, nil
}

// Delete apaga o rascunho.
func (s *Service) Delete(ctx context.Context, actor campus.Actor, id string) error {
	item, err := s.owned(ctx, actor, id)
	if err != nil {
		return err
	}
	if item.Status != assessment.StatusDraft {
		return ErrConflict
	}
	return s.store.DeleteAssessment(ctx, actor.TenantID, id)
}

// Generate cria a avaliação com IA.
func (s *Service) Generate(ctx context.Context, actor campus.Actor, in GenerateInput) (assessment.Assessment, error) {
	if !canManage(actor) {
		return assessment.Assessment{}, ErrForbidden
	}
	if strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.Subject) == "" || strings.TrimSpace(in.Grade) == "" || strings.TrimSpace(in.Theme) == "" || in.Count < 1 || in.Count > 20 {
		return assessment.Assessment{}, ErrValidation
	}
	generated, err := s.ai.GenerateQuestions(ctx, ai.QuestionInput{
		Subject: in.Subject, Grade: in.Grade, Theme: in.Theme, Count: in.Count,
		Type: question.TypeMCQ, SkillCodes: in.SkillCodes,
	})
	if err != nil {
		return assessment.Assessment{}, err
	}
	item, err := assessment.New(sys.NewID(), actor.TenantID, actor.UserID, assessment.Input{
		Title: in.Title, Subject: in.Subject, Grade: in.Grade, ClassIDs: in.ClassIDs, Items: itemsFromQuestions(generated),
	}, assessment.OriginAI, s.clock.Now())
	if err != nil {
		return assessment.Assessment{}, errors.Join(ErrValidation, err)
	}
	if err := s.store.InsertAssessment(ctx, *item); err != nil {
		return assessment.Assessment{}, err
	}
	return *item, nil
}

// CreateFromPlan monta a avaliação a partir do plano.
func (s *Service) CreateFromPlan(ctx context.Context, actor campus.Actor, planID string, classIDs []string) (assessment.Assessment, error) {
	if !canManage(actor) {
		return assessment.Assessment{}, ErrForbidden
	}
	if s.plans == nil {
		return assessment.Assessment{}, ErrValidation
	}
	plan, err := s.plans.Get(ctx, actor, planID)
	if err != nil {
		return assessment.Assessment{}, ErrNotFound
	}
	theme := plan.Info.Title
	if len(plan.Content.Objectives) > 0 {
		theme = plan.Content.Objectives[0]
	}
	codes := make([]string, 0, len(plan.Content.Skills))
	for _, skill := range plan.Content.Skills {
		codes = append(codes, skill.Code)
	}
	generated, err := s.ai.GenerateQuestions(ctx, ai.QuestionInput{
		Subject: plan.Info.Subject, Grade: plan.Info.Grade, Theme: theme, Count: 2,
		Type: question.TypeMCQ, SkillCodes: codes,
	})
	if err != nil {
		return assessment.Assessment{}, err
	}
	item, err := assessment.New(sys.NewID(), actor.TenantID, actor.UserID, assessment.Input{
		Title: plan.Info.Title, Subject: plan.Info.Subject, Grade: plan.Info.Grade,
		ClassIDs: classIDs, SourcePlanID: plan.ID, Items: itemsFromQuestions(generated),
	}, assessment.OriginPlan, s.clock.Now())
	if err != nil {
		return assessment.Assessment{}, errors.Join(ErrValidation, err)
	}
	if err := s.store.InsertAssessment(ctx, *item); err != nil {
		return assessment.Assessment{}, err
	}
	return *item, nil
}

// Publish libera a avaliação para a turma.
func (s *Service) Publish(ctx context.Context, actor campus.Actor, id string, mode assessment.Application) (assessment.Assessment, error) {
	item, err := s.owned(ctx, actor, id)
	if err != nil {
		return assessment.Assessment{}, err
	}
	if mode != "" {
		item.Application = mode
	}
	if err := item.Publish(s.clock.Now()); err != nil {
		return assessment.Assessment{}, errors.Join(ErrValidation, err)
	}
	if err := s.store.UpdateAssessment(ctx, item); err != nil {
		return assessment.Assessment{}, err
	}
	return item, nil
}

// SaveAttempt grava o rascunho ou o envio do aluno.
func (s *Service) SaveAttempt(ctx context.Context, actor campus.Actor, id string, answers []assessment.Answer, submit bool) (assessment.Attempt, error) {
	if roleOf(actor) != identity.RoleStudent {
		return assessment.Attempt{}, ErrForbidden
	}
	item, err := s.Get(ctx, actor, id)
	if err != nil {
		return assessment.Attempt{}, err
	}
	if item.Application == assessment.ApplicationPrint {
		return assessment.Attempt{}, ErrForbidden
	}
	st, err := s.studentOf(ctx, actor)
	if err != nil {
		return assessment.Attempt{}, err
	}
	current, err := s.store.FindAttempt(ctx, actor.TenantID, id, st.ID)
	if err == nil && current.Status == assessment.AttemptSubmitted {
		return assessment.Attempt{}, ErrConflict
	}
	status := assessment.AttemptDraft
	score := 0.0
	if submit {
		status = assessment.AttemptSubmitted
		full, findErr := s.store.FindAssessment(ctx, actor.TenantID, id)
		if findErr != nil {
			return assessment.Attempt{}, ErrNotFound
		}
		score = full.ScoreObjective(answers)
	}
	attempt := assessment.Attempt{
		ID: sys.NewID(), TenantID: actor.TenantID, AssessmentID: id, StudentID: st.ID,
		Answers: answers, Status: status, Score: score, UpdatedAt: s.clock.Now(),
	}
	if current.ID != "" {
		attempt.ID = current.ID
	}
	if err := s.store.UpsertAttempt(ctx, attempt); err != nil {
		return assessment.Attempt{}, err
	}
	return attempt, nil
}

// GetAttempt devolve a tentativa do aluno.
func (s *Service) GetAttempt(ctx context.Context, actor campus.Actor, id string) (assessment.Attempt, error) {
	if roleOf(actor) != identity.RoleStudent {
		return assessment.Attempt{}, ErrForbidden
	}
	if _, err := s.Get(ctx, actor, id); err != nil {
		return assessment.Attempt{}, err
	}
	st, err := s.studentOf(ctx, actor)
	if err != nil {
		return assessment.Attempt{}, err
	}
	attempt, err := s.store.FindAttempt(ctx, actor.TenantID, id, st.ID)
	if err != nil {
		return assessment.Attempt{}, ErrNotFound
	}
	return attempt, nil
}

// Sheets gera as folhas impressas com QR.
func (s *Service) Sheets(ctx context.Context, actor campus.Actor, id string) ([]assessment.Sheet, error) {
	item, err := s.Get(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if !canManage(actor) {
		return nil, ErrForbidden
	}
	if item.Status != assessment.StatusPublished {
		return nil, ErrConflict
	}
	if item.Application != assessment.ApplicationPrint && item.Application != assessment.ApplicationHybrid {
		return nil, ErrValidation
	}
	existing, err := s.store.ListSheets(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	if len(existing) > 0 {
		return existing, nil
	}
	students, err := s.store.ListStudents(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	enrollments, err := s.store.ListEnrollments(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	byID := map[string]student.Student{}
	for _, st := range students {
		byID[st.ID] = st
	}
	classSet := map[string]bool{}
	for _, classID := range item.ClassIDs {
		classSet[classID] = true
	}
	out := []assessment.Sheet{}
	seen := map[string]bool{}
	for _, enrollment := range enrollments {
		if enrollment.Status != student.EnrollmentActive || !classSet[enrollment.ClassID] || seen[enrollment.StudentID] {
			continue
		}
		st, ok := byID[enrollment.StudentID]
		if !ok {
			continue
		}
		seen[st.ID] = true
		token := sys.NewID()
		sheet := assessment.Sheet{
			Token: token, AssessmentID: id, StudentID: st.ID, StudentName: st.Name,
			ClassID: enrollment.ClassID, QRText: "didax:sheet:" + token,
		}
		if err := s.store.InsertSheet(ctx, sheet); err != nil {
			return nil, err
		}
		out = append(out, sheet)
	}
	return out, nil
}

// Export devolve a prova para impressão ou arquivo.
func (s *Service) Export(ctx context.Context, actor campus.Actor, id string) (assessment.Export, error) {
	if !canRead(actor) {
		return assessment.Export{}, ErrForbidden
	}
	item, err := s.Get(ctx, actor, id)
	if err != nil {
		return assessment.Export{}, err
	}
	return assessment.Export{Title: item.Title, Subject: item.Subject, Grade: item.Grade, Items: item.Items}, nil
}

// SkillResults agrega o resultado por habilidade.
func (s *Service) SkillResults(ctx context.Context, actor campus.Actor, id string) ([]assessment.SkillResult, error) {
	if !canRead(actor) {
		return nil, ErrForbidden
	}
	item, err := s.Get(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	attempts, err := s.store.ListAttempts(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	type agg struct{ total, correct int }
	byCode := map[string]*agg{}
	order := []string{}
	for _, questionItem := range item.Items {
		for _, code := range questionItem.SkillCodes {
			if _, ok := byCode[code]; !ok {
				byCode[code] = &agg{}
				order = append(order, code)
			}
		}
	}
	for _, attempt := range attempts {
		if attempt.Status != assessment.AttemptSubmitted {
			continue
		}
		answers := map[int]string{}
		for _, answer := range attempt.Answers {
			answers[answer.ItemIndex] = strings.TrimSpace(answer.Text)
		}
		for i, questionItem := range item.Items {
			if questionItem.Type == question.TypeOpen {
				continue
			}
			ok := strings.EqualFold(answers[i], strings.TrimSpace(questionItem.Answer))
			for _, code := range questionItem.SkillCodes {
				byCode[code].total++
				if ok {
					byCode[code].correct++
				}
			}
		}
	}
	out := make([]assessment.SkillResult, 0, len(order))
	for _, code := range order {
		out = append(out, assessment.SkillResult{Code: code, Total: byCode[code].total, Correct: byCode[code].correct})
	}
	return out, nil
}

func (s *Service) owned(ctx context.Context, actor campus.Actor, id string) (assessment.Assessment, error) {
	if !canManage(actor) {
		return assessment.Assessment{}, ErrForbidden
	}
	item, err := s.Get(ctx, actor, id)
	if err != nil {
		return assessment.Assessment{}, err
	}
	return item, nil
}

func (s *Service) visible(ctx context.Context, actor campus.Actor, item assessment.Assessment) (bool, error) {
	if item.TenantID != actor.TenantID {
		return false, nil
	}
	role := roleOf(actor)
	switch role {
	case identity.RoleStudent:
		if item.Status != assessment.StatusPublished {
			return false, nil
		}
		return s.studentSees(ctx, actor, item)
	case identity.RoleDirector:
		return item.Status == assessment.StatusPublished, nil
	case identity.RoleProfessor:
		return item.OwnerID == actor.UserID, nil
	case identity.RoleCoordinator, identity.RoleAdmin:
		return true, nil
	default:
		return false, nil
	}
}

func (s *Service) studentSees(ctx context.Context, actor campus.Actor, item assessment.Assessment) (bool, error) {
	st, err := s.studentOf(ctx, actor)
	if err != nil {
		return false, nil
	}
	enrollments, err := s.store.ListEnrollments(ctx, actor.TenantID)
	if err != nil {
		return false, err
	}
	classes := map[string]bool{}
	for _, classID := range item.ClassIDs {
		classes[classID] = true
	}
	for _, enrollment := range enrollments {
		if enrollment.StudentID == st.ID && enrollment.Status == student.EnrollmentActive && classes[enrollment.ClassID] {
			return true, nil
		}
	}
	return false, nil
}

func (s *Service) studentOf(ctx context.Context, actor campus.Actor) (student.Student, error) {
	students, err := s.store.ListStudents(ctx, actor.TenantID)
	if err != nil {
		return student.Student{}, err
	}
	for _, item := range students {
		if item.UserID == actor.UserID {
			return item, nil
		}
	}
	return student.Student{}, ErrNotFound
}

func (s *Service) checkSkills(in assessment.Input) error {
	if s.catalog == nil {
		return nil
	}
	for _, item := range in.Items {
		for _, code := range item.SkillCodes {
			if len(s.catalog.Search(code, "", "", 1)) == 0 {
				return ErrValidation
			}
		}
	}
	return nil
}

func itemsFromQuestions(in []question.Input) []assessment.Item {
	out := make([]assessment.Item, 0, len(in))
	for _, item := range in {
		out = append(out, assessment.Item{
			Prompt: item.Prompt, Type: item.Type, Choices: item.Choices, Answer: item.Answer,
			Points: 1, SkillCodes: item.SkillCodes,
		})
	}
	return out
}
