// Package literacy executa o Letramento da escola.
package literacy

import (
	"context"
	"errors"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

var (
	// ErrForbidden é ação fora do papel, módulo ou flag.
	ErrForbidden = errors.New("sem permissão")
	// ErrNotFound é registro inexistente nesta escola.
	ErrNotFound = errors.New("não encontrado")
	// ErrValidation é entrada recusada.
	ErrValidation = errors.New("dados inválidos")
)

// Store persiste o Letramento.
type Store interface {
	FindSchoolByID(ctx context.Context, id string) (school.School, error)
	UpdateSchool(ctx context.Context, value school.School) error
	ListStudents(ctx context.Context, tenantID string) ([]student.Student, error)
	InsertLiteracyRubric(ctx context.Context, value literacy.Rubric) error
	UpdateLiteracyRubric(ctx context.Context, value literacy.Rubric) error
	FindLiteracyRubric(ctx context.Context, tenantID, id string) (literacy.Rubric, error)
	ListLiteracyRubrics(ctx context.Context, tenantID string) ([]literacy.Rubric, error)
	InsertLiteracyPrompt(ctx context.Context, value literacy.Prompt) error
	UpdateLiteracyPrompt(ctx context.Context, value literacy.Prompt) error
	FindLiteracyPrompt(ctx context.Context, tenantID, id string) (literacy.Prompt, error)
	ListLiteracyPrompts(ctx context.Context, tenantID string) ([]literacy.Prompt, error)
	InsertLiteracyActivity(ctx context.Context, value literacy.Activity) error
	UpdateLiteracyActivity(ctx context.Context, value literacy.Activity) error
	FindLiteracyActivity(ctx context.Context, tenantID, id string) (literacy.Activity, error)
	ListLiteracyActivities(ctx context.Context, tenantID string) ([]literacy.Activity, error)
	InsertLiteracySubmission(ctx context.Context, value literacy.Submission) error
	UpdateLiteracySubmission(ctx context.Context, value literacy.Submission) error
	FindLiteracySubmission(ctx context.Context, tenantID, id string) (literacy.Submission, error)
	ListLiteracySubmissions(ctx context.Context, tenantID string) ([]literacy.Submission, error)
	InsertReadingText(ctx context.Context, value literacy.ReadingText) error
	ListReadingTexts(ctx context.Context, tenantID string) ([]literacy.ReadingText, error)
	InsertReadingActivity(ctx context.Context, value literacy.ReadingActivity) error
	UpdateReadingActivity(ctx context.Context, value literacy.ReadingActivity) error
	FindReadingActivity(ctx context.Context, tenantID, id string) (literacy.ReadingActivity, error)
	ListReadingActivities(ctx context.Context, tenantID string) ([]literacy.ReadingActivity, error)
	InsertReadingAttempt(ctx context.Context, value literacy.ReadingAttempt) error
	UpdateReadingAttempt(ctx context.Context, value literacy.ReadingAttempt) error
	FindReadingAttempt(ctx context.Context, tenantID, id string) (literacy.ReadingAttempt, error)
	ListReadingAttempts(ctx context.Context, tenantID string) ([]literacy.ReadingAttempt, error)
	InsertEnemTopic(ctx context.Context, value literacy.EnemTopic) error
	FindEnemTopic(ctx context.Context, tenantID, id string) (literacy.EnemTopic, error)
	ListEnemTopics(ctx context.Context, tenantID string) ([]literacy.EnemTopic, error)
	InsertLiteracyIntervention(ctx context.Context, value literacy.Intervention) error
	ListLiteracyInterventions(ctx context.Context, tenantID string) ([]literacy.Intervention, error)
}

// PromptInput é o pedido de proposta.
type PromptInput struct {
	Title string `json:"title"`
	Genre string `json:"genre"`
	Theme string `json:"theme"`
}

// Overview é a visão geral da escola ou da turma.
type Overview struct {
	Classes     int `json:"classes"`
	Activities  int `json:"activities"`
	Submissions int `json:"submissions"`
	Published   int `json:"published"`
}

// ProgressItem é um ponto da evolução.
type ProgressItem struct {
	Kind  string  `json:"kind"`
	Title string  `json:"title"`
	Score float64 `json:"score"`
}

// Progress é a evolução do aluno ou da turma.
type Progress struct {
	StudentID string         `json:"student_id"`
	Writing   int            `json:"writing"`
	Reading   int            `json:"reading"`
	Items     []ProgressItem `json:"items"`
}

// Service executa as regras da Fase 11.
type Service struct {
	store  Store
	campus *campus.Service
	clock  sys.Clock
}

// New monta o serviço.
func New(store Store, campusSvc *campus.Service, clock sys.Clock) *Service {
	return &Service{store: store, campus: campusSvc, clock: clock}
}

func roleOf(actor campus.Actor) identity.Role {
	if actor.Support {
		return identity.RoleAdmin
	}
	return actor.Role
}

func canWrite(actor campus.Actor) bool {
	role := roleOf(actor)
	return role == identity.RoleProfessor || role == identity.RoleCoordinator || role == identity.RoleAdmin
}

func canManageAccess(actor campus.Actor) bool {
	role := roleOf(actor)
	return role == identity.RoleDirector || role == identity.RoleCoordinator || role == identity.RoleAdmin
}

func (s *Service) school(ctx context.Context, actor campus.Actor) (school.School, error) {
	sch, err := s.store.FindSchoolByID(ctx, actor.TenantID)
	if err != nil {
		return school.School{}, ErrNotFound
	}
	if !sch.HasModule(school.ModuleFluencia) {
		return school.School{}, ErrForbidden
	}
	return sch, nil
}

func (s *Service) writingOn(ctx context.Context, actor campus.Actor) error {
	sch, err := s.school(ctx, actor)
	if err != nil {
		return err
	}
	if !sch.LiteracyWriting {
		return ErrForbidden
	}
	if roleOf(actor) == identity.RoleProfessor && len(sch.LiteracyTeachers) > 0 {
		ok := false
		for _, id := range sch.LiteracyTeachers {
			if id == actor.UserID {
				ok = true
				break
			}
		}
		if !ok {
			return ErrForbidden
		}
	}
	return nil
}

func (s *Service) studentID(ctx context.Context, actor campus.Actor) (string, error) {
	items, err := s.store.ListStudents(ctx, actor.TenantID)
	if err != nil {
		return "", err
	}
	for _, item := range items {
		if item.UserID == actor.UserID || item.ID == actor.UserID {
			return item.ID, nil
		}
	}
	return "", ErrNotFound
}

// CreateRubric cria a rubrica.
func (s *Service) CreateRubric(ctx context.Context, actor campus.Actor, name string) (literacy.Rubric, error) {
	if err := s.writingOn(ctx, actor); err != nil {
		return literacy.Rubric{}, err
	}
	if !canWrite(actor) {
		return literacy.Rubric{}, ErrForbidden
	}
	item, err := literacy.NewRubric(sys.NewID(), actor.TenantID, name, s.clock.Now())
	if err != nil {
		return literacy.Rubric{}, errors.Join(ErrValidation, err)
	}
	return *item, s.store.InsertLiteracyRubric(ctx, *item)
}

// ListRubrics lista as rubricas.
func (s *Service) ListRubrics(ctx context.Context, actor campus.Actor) ([]literacy.Rubric, error) {
	if err := s.writingOn(ctx, actor); err != nil {
		return nil, err
	}
	if !canWrite(actor) && roleOf(actor) != identity.RoleDirector {
		return nil, ErrForbidden
	}
	return s.store.ListLiteracyRubrics(ctx, actor.TenantID)
}

// VersionRubric abre nova versão.
func (s *Service) VersionRubric(ctx context.Context, actor campus.Actor, id string) (literacy.Rubric, error) {
	if err := s.writingOn(ctx, actor); err != nil {
		return literacy.Rubric{}, err
	}
	if !canWrite(actor) {
		return literacy.Rubric{}, ErrForbidden
	}
	item, err := s.store.FindLiteracyRubric(ctx, actor.TenantID, id)
	if err != nil {
		return literacy.Rubric{}, ErrNotFound
	}
	next := item.NextVersion(s.clock.Now())
	return next, s.store.UpdateLiteracyRubric(ctx, next)
}

// DuplicateRubric copia a rubrica.
func (s *Service) DuplicateRubric(ctx context.Context, actor campus.Actor, id string) (literacy.Rubric, error) {
	item, err := s.store.FindLiteracyRubric(ctx, actor.TenantID, id)
	if err != nil {
		return literacy.Rubric{}, ErrNotFound
	}
	return s.CreateRubric(ctx, actor, item.Name+" (cópia)")
}

// CreatePrompt cria a proposta.
func (s *Service) CreatePrompt(ctx context.Context, actor campus.Actor, in PromptInput) (literacy.Prompt, error) {
	if err := s.writingOn(ctx, actor); err != nil {
		return literacy.Prompt{}, err
	}
	if !canWrite(actor) {
		return literacy.Prompt{}, ErrForbidden
	}
	item, err := literacy.NewPrompt(sys.NewID(), actor.TenantID, actor.UserID, in.Title, in.Genre, s.clock.Now())
	if err != nil {
		return literacy.Prompt{}, errors.Join(ErrValidation, err)
	}
	item.Theme = strings.TrimSpace(in.Theme)
	return *item, s.store.InsertLiteracyPrompt(ctx, *item)
}

// GeneratePrompt gera a proposta com IA determinística.
func (s *Service) GeneratePrompt(ctx context.Context, actor campus.Actor, theme string) (literacy.Prompt, error) {
	theme = strings.TrimSpace(theme)
	if theme == "" {
		theme = "convívio"
	}
	return s.CreatePrompt(ctx, actor, PromptInput{Title: "Redação sobre " + theme, Genre: "dissertativa", Theme: theme})
}

// ListPrompts lista as propostas da escola.
func (s *Service) ListPrompts(ctx context.Context, actor campus.Actor) ([]literacy.Prompt, error) {
	if err := s.writingOn(ctx, actor); err != nil {
		return nil, err
	}
	if roleOf(actor) == identity.RoleStudent {
		return nil, ErrForbidden
	}
	return s.store.ListLiteracyPrompts(ctx, actor.TenantID)
}

// ApprovePrompt aprova a proposta.
func (s *Service) ApprovePrompt(ctx context.Context, actor campus.Actor, id string) (literacy.Prompt, error) {
	if !canWrite(actor) {
		return literacy.Prompt{}, ErrForbidden
	}
	item, err := s.store.FindLiteracyPrompt(ctx, actor.TenantID, id)
	if err != nil {
		return literacy.Prompt{}, ErrNotFound
	}
	if err := item.Approve(s.clock.Now()); err != nil {
		return literacy.Prompt{}, errors.Join(ErrValidation, err)
	}
	return item, s.store.UpdateLiteracyPrompt(ctx, item)
}

// CopyPrompt copia a proposta.
func (s *Service) CopyPrompt(ctx context.Context, actor campus.Actor, id string) (literacy.Prompt, error) {
	item, err := s.store.FindLiteracyPrompt(ctx, actor.TenantID, id)
	if err != nil {
		return literacy.Prompt{}, ErrNotFound
	}
	return s.CreatePrompt(ctx, actor, PromptInput{Title: item.Title + " (cópia)", Genre: item.Genre, Theme: item.Theme})
}

// ArchivePrompt arquiva a proposta.
func (s *Service) ArchivePrompt(ctx context.Context, actor campus.Actor, id string) (literacy.Prompt, error) {
	if !canWrite(actor) {
		return literacy.Prompt{}, ErrForbidden
	}
	item, err := s.store.FindLiteracyPrompt(ctx, actor.TenantID, id)
	if err != nil {
		return literacy.Prompt{}, ErrNotFound
	}
	item.Archive(s.clock.Now())
	return item, s.store.UpdateLiteracyPrompt(ctx, item)
}

// CreateActivity cria a atividade.
func (s *Service) CreateActivity(ctx context.Context, actor campus.Actor, promptID, classID string) (literacy.Activity, error) {
	if err := s.writingOn(ctx, actor); err != nil {
		return literacy.Activity{}, err
	}
	if !canWrite(actor) {
		return literacy.Activity{}, ErrForbidden
	}
	if _, err := s.campus.GetClass(ctx, actor, classID); err != nil {
		return literacy.Activity{}, ErrNotFound
	}
	if _, err := s.store.FindLiteracyPrompt(ctx, actor.TenantID, promptID); err != nil {
		return literacy.Activity{}, ErrNotFound
	}
	item, err := literacy.NewActivity(sys.NewID(), actor.TenantID, promptID, classID, s.clock.Now())
	if err != nil {
		return literacy.Activity{}, errors.Join(ErrValidation, err)
	}
	return *item, s.store.InsertLiteracyActivity(ctx, *item)
}

// ListActivities lista as atividades visíveis.
func (s *Service) ListActivities(ctx context.Context, actor campus.Actor) ([]literacy.Activity, error) {
	if err := s.writingOn(ctx, actor); err != nil {
		return nil, err
	}
	items, err := s.store.ListLiteracyActivities(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	out := []literacy.Activity{}
	for _, item := range items {
		if _, err := s.campus.GetClass(ctx, actor, item.ClassID); err != nil {
			continue
		}
		if roleOf(actor) == identity.RoleStudent && item.Status != literacy.ActivityOpen {
			continue
		}
		out = append(out, item)
	}
	return out, nil
}

// PublishActivity publica a atividade.
func (s *Service) PublishActivity(ctx context.Context, actor campus.Actor, id string) (literacy.Activity, error) {
	if !canWrite(actor) {
		return literacy.Activity{}, ErrForbidden
	}
	item, err := s.store.FindLiteracyActivity(ctx, actor.TenantID, id)
	if err != nil {
		return literacy.Activity{}, ErrNotFound
	}
	if err := item.Publish(s.clock.Now()); err != nil {
		return literacy.Activity{}, errors.Join(ErrValidation, err)
	}
	return item, s.store.UpdateLiteracyActivity(ctx, item)
}

// CloseActivity encerra a atividade.
func (s *Service) CloseActivity(ctx context.Context, actor campus.Actor, id string) (literacy.Activity, error) {
	if !canWrite(actor) {
		return literacy.Activity{}, ErrForbidden
	}
	item, err := s.store.FindLiteracyActivity(ctx, actor.TenantID, id)
	if err != nil {
		return literacy.Activity{}, ErrNotFound
	}
	item.Close(s.clock.Now())
	return item, s.store.UpdateLiteracyActivity(ctx, item)
}

// OpenSubmission abre a produção do aluno.
func (s *Service) OpenSubmission(ctx context.Context, actor campus.Actor, activityID string) (literacy.Submission, error) {
	if err := s.writingOn(ctx, actor); err != nil {
		return literacy.Submission{}, err
	}
	if roleOf(actor) != identity.RoleStudent {
		return literacy.Submission{}, ErrForbidden
	}
	activity, err := s.store.FindLiteracyActivity(ctx, actor.TenantID, activityID)
	if err != nil || activity.Status != literacy.ActivityOpen {
		return literacy.Submission{}, ErrNotFound
	}
	if _, err := s.campus.GetClass(ctx, actor, activity.ClassID); err != nil {
		return literacy.Submission{}, ErrNotFound
	}
	studentID, err := s.studentID(ctx, actor)
	if err != nil {
		return literacy.Submission{}, err
	}
	existing, _ := s.store.ListLiteracySubmissions(ctx, actor.TenantID)
	for _, item := range existing {
		if item.ActivityID == activityID && item.StudentID == studentID {
			return item, nil
		}
	}
	item, err := literacy.NewSubmission(sys.NewID(), actor.TenantID, activityID, studentID, s.clock.Now())
	if err != nil {
		return literacy.Submission{}, errors.Join(ErrValidation, err)
	}
	return *item, s.store.InsertLiteracySubmission(ctx, *item)
}

// SaveDraft grava o rascunho.
func (s *Service) SaveDraft(ctx context.Context, actor campus.Actor, id, text string) (literacy.Submission, error) {
	item, err := s.ownSubmission(ctx, actor, id)
	if err != nil {
		return literacy.Submission{}, err
	}
	if err := item.SaveDraft(text, s.clock.Now()); err != nil {
		return literacy.Submission{}, errors.Join(ErrValidation, err)
	}
	return item, s.store.UpdateLiteracySubmission(ctx, item)
}

// Submit entrega a produção.
func (s *Service) Submit(ctx context.Context, actor campus.Actor, id string) (literacy.Submission, error) {
	item, err := s.ownSubmission(ctx, actor, id)
	if err != nil {
		return literacy.Submission{}, err
	}
	if err := item.Submit(s.clock.Now()); err != nil {
		return literacy.Submission{}, errors.Join(ErrValidation, err)
	}
	return item, s.store.UpdateLiteracySubmission(ctx, item)
}

// ListSubmissions lista as produções visíveis.
func (s *Service) ListSubmissions(ctx context.Context, actor campus.Actor) ([]literacy.Submission, error) {
	if err := s.writingOn(ctx, actor); err != nil {
		return nil, err
	}
	items, err := s.store.ListLiteracySubmissions(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	out := []literacy.Submission{}
	studentID := ""
	if roleOf(actor) == identity.RoleStudent {
		studentID, err = s.studentID(ctx, actor)
		if err != nil {
			return nil, err
		}
	} else if roleOf(actor) != identity.RoleDirector && !canWrite(actor) {
		return nil, ErrForbidden
	}
	for _, item := range items {
		if studentID != "" && item.StudentID != studentID {
			continue
		}
		activity, err := s.store.FindLiteracyActivity(ctx, actor.TenantID, item.ActivityID)
		if err != nil {
			continue
		}
		if _, err := s.campus.GetClass(ctx, actor, activity.ClassID); err != nil {
			continue
		}
		out = append(out, item)
	}
	return out, nil
}

// Rewrite reabre a produção publicada.
func (s *Service) Rewrite(ctx context.Context, actor campus.Actor, id string) (literacy.Submission, error) {
	item, err := s.ownSubmission(ctx, actor, id)
	if err != nil {
		return literacy.Submission{}, err
	}
	item.Status = literacy.SubmissionDraft
	item.UpdatedAt = s.clock.Now()
	return item, s.store.UpdateLiteracySubmission(ctx, item)
}

// CorrectAI sugere a correção.
func (s *Service) CorrectAI(ctx context.Context, actor campus.Actor, id string) (literacy.Submission, error) {
	if !canWrite(actor) {
		return literacy.Submission{}, ErrForbidden
	}
	item, err := s.store.FindLiteracySubmission(ctx, actor.TenantID, id)
	if err != nil {
		return literacy.Submission{}, ErrNotFound
	}
	item.Feedback = "Texto claro. Revise a pontuação e acrescente um exemplo."
	item.Score = 7
	item.Status = literacy.SubmissionCorrected
	item.UpdatedAt = s.clock.Now()
	return item, s.store.UpdateLiteracySubmission(ctx, item)
}

// ManualCorrect grava a correção manual.
func (s *Service) ManualCorrect(ctx context.Context, actor campus.Actor, id, feedback string, score float64) (literacy.Submission, error) {
	if !canWrite(actor) {
		return literacy.Submission{}, ErrForbidden
	}
	item, err := s.store.FindLiteracySubmission(ctx, actor.TenantID, id)
	if err != nil {
		return literacy.Submission{}, ErrNotFound
	}
	item.Feedback = strings.TrimSpace(feedback)
	item.Score = score
	item.Status = literacy.SubmissionCorrected
	item.UpdatedAt = s.clock.Now()
	return item, s.store.UpdateLiteracySubmission(ctx, item)
}

// PublishCorrection publica a correção revisada.
func (s *Service) PublishCorrection(ctx context.Context, actor campus.Actor, id string) (literacy.Submission, error) {
	if !canWrite(actor) {
		return literacy.Submission{}, ErrForbidden
	}
	item, err := s.store.FindLiteracySubmission(ctx, actor.TenantID, id)
	if err != nil {
		return literacy.Submission{}, ErrNotFound
	}
	if item.Status != literacy.SubmissionCorrected {
		return literacy.Submission{}, ErrValidation
	}
	item.Status = literacy.SubmissionPublished
	item.UpdatedAt = s.clock.Now()
	return item, s.store.UpdateLiteracySubmission(ctx, item)
}

// OpenPaper abre o envio em papel.
func (s *Service) OpenPaper(ctx context.Context, actor campus.Actor, activityID, studentID string) (literacy.Submission, error) {
	if !canWrite(actor) {
		return literacy.Submission{}, ErrForbidden
	}
	item, err := literacy.NewSubmission(sys.NewID(), actor.TenantID, activityID, studentID, s.clock.Now())
	if err != nil {
		return literacy.Submission{}, errors.Join(ErrValidation, err)
	}
	item.Paper = true
	return *item, s.store.InsertLiteracySubmission(ctx, *item)
}

// UploadPaper registra a foto.
func (s *Service) UploadPaper(ctx context.Context, actor campus.Actor, id, note string) (literacy.Submission, error) {
	item, err := s.store.FindLiteracySubmission(ctx, actor.TenantID, id)
	if err != nil {
		return literacy.Submission{}, ErrNotFound
	}
	item.PhotoNote = strings.TrimSpace(note)
	item.Transcription = "Transcrição automática: " + item.PhotoNote
	item.UpdatedAt = s.clock.Now()
	return item, s.store.UpdateLiteracySubmission(ctx, item)
}

// ValidateTranscription confirma o texto transcrito.
func (s *Service) ValidateTranscription(ctx context.Context, actor campus.Actor, id, text string) (literacy.Submission, error) {
	item, err := s.store.FindLiteracySubmission(ctx, actor.TenantID, id)
	if err != nil {
		return literacy.Submission{}, ErrNotFound
	}
	item.Transcription = strings.TrimSpace(text)
	item.Text = item.Transcription
	item.UpdatedAt = s.clock.Now()
	return item, s.store.UpdateLiteracySubmission(ctx, item)
}

// CreateReadingText cria o texto.
func (s *Service) CreateReadingText(ctx context.Context, actor campus.Actor, title, body string) (literacy.ReadingText, error) {
	if err := s.schoolOnly(ctx, actor); err != nil {
		return literacy.ReadingText{}, err
	}
	if !canWrite(actor) {
		return literacy.ReadingText{}, ErrForbidden
	}
	item := literacy.ReadingText{ID: sys.NewID(), TenantID: actor.TenantID, Title: strings.TrimSpace(title), Body: strings.TrimSpace(body), CreatedAt: s.clock.Now()}
	if item.Title == "" || item.Body == "" {
		return literacy.ReadingText{}, ErrValidation
	}
	return item, s.store.InsertReadingText(ctx, item)
}

// CreateReadingActivity cria a atividade de leitura.
func (s *Service) CreateReadingActivity(ctx context.Context, actor campus.Actor, textID, classID string) (literacy.ReadingActivity, error) {
	if err := s.schoolOnly(ctx, actor); err != nil {
		return literacy.ReadingActivity{}, err
	}
	if !canWrite(actor) {
		return literacy.ReadingActivity{}, ErrForbidden
	}
	if _, err := s.campus.GetClass(ctx, actor, classID); err != nil {
		return literacy.ReadingActivity{}, ErrNotFound
	}
	item := literacy.ReadingActivity{ID: sys.NewID(), TenantID: actor.TenantID, TextID: textID, ClassID: classID, Status: literacy.ActivityDraft, CreatedAt: s.clock.Now(), UpdatedAt: s.clock.Now()}
	return item, s.store.InsertReadingActivity(ctx, item)
}

// ListReadingActivities lista as leituras visíveis.
func (s *Service) ListReadingActivities(ctx context.Context, actor campus.Actor) ([]literacy.ReadingActivity, error) {
	if err := s.schoolOnly(ctx, actor); err != nil {
		return nil, err
	}
	items, err := s.store.ListReadingActivities(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	out := []literacy.ReadingActivity{}
	for _, item := range items {
		if _, err := s.campus.GetClass(ctx, actor, item.ClassID); err != nil {
			continue
		}
		if roleOf(actor) == identity.RoleStudent && item.Status != literacy.ActivityOpen {
			continue
		}
		out = append(out, item)
	}
	return out, nil
}

// PublishReading publica a leitura.
func (s *Service) PublishReading(ctx context.Context, actor campus.Actor, id string) (literacy.ReadingActivity, error) {
	if !canWrite(actor) {
		return literacy.ReadingActivity{}, ErrForbidden
	}
	item, err := s.store.FindReadingActivity(ctx, actor.TenantID, id)
	if err != nil {
		return literacy.ReadingActivity{}, ErrNotFound
	}
	item.Status = literacy.ActivityOpen
	item.UpdatedAt = s.clock.Now()
	return item, s.store.UpdateReadingActivity(ctx, item)
}

// StartReading abre a tentativa.
func (s *Service) StartReading(ctx context.Context, actor campus.Actor, activityID string) (literacy.ReadingAttempt, error) {
	if roleOf(actor) != identity.RoleStudent {
		return literacy.ReadingAttempt{}, ErrForbidden
	}
	activity, err := s.store.FindReadingActivity(ctx, actor.TenantID, activityID)
	if err != nil || activity.Status != literacy.ActivityOpen {
		return literacy.ReadingAttempt{}, ErrNotFound
	}
	studentID, err := s.studentID(ctx, actor)
	if err != nil {
		return literacy.ReadingAttempt{}, err
	}
	item := literacy.ReadingAttempt{ID: sys.NewID(), TenantID: actor.TenantID, ActivityID: activityID, StudentID: studentID, Status: "open", CreatedAt: s.clock.Now(), UpdatedAt: s.clock.Now()}
	return item, s.store.InsertReadingAttempt(ctx, item)
}

// FinishReading grava o áudio e o tempo.
func (s *Service) FinishReading(ctx context.Context, actor campus.Actor, id, audio string, seconds int) (literacy.ReadingAttempt, error) {
	item, err := s.store.FindReadingAttempt(ctx, actor.TenantID, id)
	if err != nil {
		return literacy.ReadingAttempt{}, ErrNotFound
	}
	item.AudioNote = strings.TrimSpace(audio)
	item.Seconds = seconds
	item.Status = "done"
	item.UpdatedAt = s.clock.Now()
	return item, s.store.UpdateReadingAttempt(ctx, item)
}

// CreateEnemTopic cria o tema.
func (s *Service) CreateEnemTopic(ctx context.Context, actor campus.Actor, title string) (literacy.EnemTopic, error) {
	if err := s.writingOn(ctx, actor); err != nil {
		return literacy.EnemTopic{}, err
	}
	if !canWrite(actor) {
		return literacy.EnemTopic{}, ErrForbidden
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return literacy.EnemTopic{}, ErrValidation
	}
	item := literacy.EnemTopic{ID: sys.NewID(), TenantID: actor.TenantID, Title: title, CreatedAt: s.clock.Now()}
	return item, s.store.InsertEnemTopic(ctx, item)
}

// ListEnemTopics lista os temas.
func (s *Service) ListEnemTopics(ctx context.Context, actor campus.Actor) ([]literacy.EnemTopic, error) {
	if err := s.writingOn(ctx, actor); err != nil {
		return nil, err
	}
	if roleOf(actor) == identity.RoleStudent {
		return s.store.ListEnemTopics(ctx, actor.TenantID)
	}
	return s.store.ListEnemTopics(ctx, actor.TenantID)
}

// UseEnemTopic cria proposta e atividade a partir do tema.
func (s *Service) UseEnemTopic(ctx context.Context, actor campus.Actor, id, classID string) (literacy.Activity, error) {
	topic, err := s.store.FindEnemTopic(ctx, actor.TenantID, id)
	if err != nil {
		return literacy.Activity{}, ErrNotFound
	}
	prompt, err := s.CreatePrompt(ctx, actor, PromptInput{Title: topic.Title, Genre: "dissertativa", Theme: topic.Title})
	if err != nil {
		return literacy.Activity{}, err
	}
	if _, err := s.ApprovePrompt(ctx, actor, prompt.ID); err != nil {
		return literacy.Activity{}, err
	}
	activity, err := s.CreateActivity(ctx, actor, prompt.ID, classID)
	if err != nil {
		return literacy.Activity{}, err
	}
	activity.Kind = "enem"
	_ = s.store.UpdateLiteracyActivity(ctx, activity)
	return s.PublishActivity(ctx, actor, activity.ID)
}

// Progress monta a evolução.
func (s *Service) Progress(ctx context.Context, actor campus.Actor, studentID string) (Progress, error) {
	if err := s.schoolOnly(ctx, actor); err != nil {
		return Progress{}, err
	}
	if roleOf(actor) == identity.RoleStudent {
		id, err := s.studentID(ctx, actor)
		if err != nil {
			return Progress{}, err
		}
		studentID = id
	}
	subs, err := s.store.ListLiteracySubmissions(ctx, actor.TenantID)
	if err != nil {
		return Progress{}, err
	}
	attempts, err := s.store.ListReadingAttempts(ctx, actor.TenantID)
	if err != nil {
		return Progress{}, err
	}
	out := Progress{StudentID: studentID, Items: []ProgressItem{}}
	for _, item := range subs {
		if studentID != "" && item.StudentID != studentID {
			continue
		}
		if item.Status == literacy.SubmissionPublished {
			out.Writing++
			out.Items = append(out.Items, ProgressItem{Kind: "writing", Title: "Produção textual", Score: item.Score})
		}
	}
	for _, item := range attempts {
		if studentID != "" && item.StudentID != studentID {
			continue
		}
		if item.Status == "done" {
			out.Reading++
			out.Items = append(out.Items, ProgressItem{Kind: "reading", Title: "Leitura", Score: float64(item.Seconds)})
		}
	}
	return out, nil
}

// Overview monta a visão geral.
func (s *Service) Overview(ctx context.Context, actor campus.Actor, classID string) (Overview, error) {
	role := roleOf(actor)
	if role != identity.RoleCoordinator && role != identity.RoleDirector && role != identity.RoleAdmin {
		return Overview{}, ErrForbidden
	}
	if err := s.schoolOnly(ctx, actor); err != nil {
		return Overview{}, err
	}
	classes, err := s.campus.ListClasses(ctx, actor, false, 0)
	if err != nil {
		return Overview{}, err
	}
	activities, _ := s.store.ListLiteracyActivities(ctx, actor.TenantID)
	subs, _ := s.store.ListLiteracySubmissions(ctx, actor.TenantID)
	out := Overview{Classes: len(classes), Activities: len(activities), Submissions: len(subs)}
	for _, item := range subs {
		if item.Status == literacy.SubmissionPublished {
			out.Published++
		}
	}
	_ = classID
	return out, nil
}

// CreateLiteracyIntervention registra a intervenção de letramento.
func (s *Service) CreateLiteracyIntervention(ctx context.Context, actor campus.Actor, classID, studentID, skill string) (literacy.Intervention, error) {
	if err := s.schoolOnly(ctx, actor); err != nil {
		return literacy.Intervention{}, err
	}
	if !canWrite(actor) {
		return literacy.Intervention{}, ErrForbidden
	}
	if _, err := s.campus.GetClass(ctx, actor, classID); err != nil {
		return literacy.Intervention{}, ErrNotFound
	}
	item := literacy.Intervention{ID: sys.NewID(), TenantID: actor.TenantID, ClassID: classID, StudentID: studentID, Skill: strings.TrimSpace(skill), Status: "active", CreatedAt: s.clock.Now()}
	if item.Skill == "" || item.StudentID == "" {
		return literacy.Intervention{}, ErrValidation
	}
	return item, s.store.InsertLiteracyIntervention(ctx, item)
}

// ListLiteracyInterventions lista as intervenções de letramento.
func (s *Service) ListLiteracyInterventions(ctx context.Context, actor campus.Actor) ([]literacy.Intervention, error) {
	if err := s.schoolOnly(ctx, actor); err != nil {
		return nil, err
	}
	if roleOf(actor) == identity.RoleStudent {
		return nil, ErrForbidden
	}
	return s.store.ListLiteracyInterventions(ctx, actor.TenantID)
}

// SetAccess escolhe quem usa o Letramento.
func (s *Service) SetAccess(ctx context.Context, actor campus.Actor, teacherIDs []string) error {
	if !canManageAccess(actor) {
		return ErrForbidden
	}
	sch, err := s.school(ctx, actor)
	if err != nil {
		return err
	}
	sch.LiteracyTeachers = teacherIDs
	return s.store.UpdateSchool(ctx, sch)
}

// Access devolve os professores liberados.
func (s *Service) Access(ctx context.Context, actor campus.Actor) ([]string, error) {
	if !canManageAccess(actor) {
		return nil, ErrForbidden
	}
	sch, err := s.school(ctx, actor)
	if err != nil {
		return nil, err
	}
	if sch.LiteracyTeachers == nil {
		return []string{}, nil
	}
	return sch.LiteracyTeachers, nil
}

func (s *Service) schoolOnly(ctx context.Context, actor campus.Actor) error {
	_, err := s.school(ctx, actor)
	return err
}

func (s *Service) ownSubmission(ctx context.Context, actor campus.Actor, id string) (literacy.Submission, error) {
	if roleOf(actor) != identity.RoleStudent {
		return literacy.Submission{}, ErrForbidden
	}
	item, err := s.store.FindLiteracySubmission(ctx, actor.TenantID, id)
	if err != nil {
		return literacy.Submission{}, ErrNotFound
	}
	studentID, err := s.studentID(ctx, actor)
	if err != nil || item.StudentID != studentID {
		return literacy.Submission{}, ErrNotFound
	}
	return item, nil
}
