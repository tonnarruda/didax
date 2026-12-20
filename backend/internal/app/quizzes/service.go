// Package quizzes executa o quiz ao vivo.
package quizzes

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

var (
	// ErrForbidden é ação fora do papel ou módulo.
	ErrForbidden = errors.New("sem permissão")
	// ErrNotFound é quiz ou sala inexistente nesta escola.
	ErrNotFound = errors.New("não encontrado")
	// ErrValidation é entrada recusada.
	ErrValidation = errors.New("dados inválidos")
)

// Store persiste quizzes e partidas.
type Store interface {
	FindSchoolByID(ctx context.Context, id string) (school.School, error)
	FindQuestion(ctx context.Context, tenantID, id string) (question.Question, error)
	InsertQuiz(ctx context.Context, value quiz.Quiz) error
	UpdateQuiz(ctx context.Context, value quiz.Quiz) error
	FindQuiz(ctx context.Context, tenantID, id string) (quiz.Quiz, error)
	ListQuizzes(ctx context.Context, tenantID string) ([]quiz.Quiz, error)
	InsertQuizSession(ctx context.Context, value quiz.Session) error
	UpdateQuizSession(ctx context.Context, value quiz.Session) error
	FindQuizSession(ctx context.Context, tenantID, id string) (quiz.Session, error)
	FindQuizSessionByID(ctx context.Context, id string) (quiz.Session, error)
	FindQuizSessionByCode(ctx context.Context, tenantID, code string) (quiz.Session, error)
}

// Input é o pedido de criação ou edição.
type Input struct {
	Title     string
	Subject   string
	Grade     string
	Questions []quiz.Question
}

// JoinResult é o jogador que entrou na sala.
type JoinResult struct {
	SessionID string `json:"session_id"`
	PlayerID  string `json:"player_id"`
	Code      string `json:"code"`
	Status    string `json:"status"`
}

// Report é o relatório da partida.
type Report struct {
	SessionID string        `json:"session_id"`
	Players   int           `json:"players"`
	Scores    []quiz.Player `json:"scores"`
}

// Service executa as regras da Fase 12.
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

func canRead(actor campus.Actor) bool {
	return canWrite(actor) || roleOf(actor) == identity.RoleDirector
}

func (s *Service) ready(ctx context.Context, actor campus.Actor) error {
	sch, err := s.store.FindSchoolByID(ctx, actor.TenantID)
	if err != nil {
		return ErrNotFound
	}
	if !sch.HasModule(school.ModuleGestao) {
		return ErrForbidden
	}
	return nil
}

func (s *Service) owned(ctx context.Context, actor campus.Actor, id string) (quiz.Quiz, error) {
	item, err := s.store.FindQuiz(ctx, actor.TenantID, id)
	if err != nil {
		return quiz.Quiz{}, ErrNotFound
	}
	if roleOf(actor) == identity.RoleProfessor && item.OwnerID != actor.UserID && !actor.Support {
		return quiz.Quiz{}, ErrNotFound
	}
	return item, nil
}

// Create cria o quiz.
func (s *Service) Create(ctx context.Context, actor campus.Actor, in Input) (quiz.Quiz, error) {
	if err := s.ready(ctx, actor); err != nil {
		return quiz.Quiz{}, err
	}
	if !canWrite(actor) {
		return quiz.Quiz{}, ErrForbidden
	}
	item, err := quiz.New(sys.NewID(), actor.TenantID, actor.UserID, in.Title, s.clock.Now())
	if err != nil {
		return quiz.Quiz{}, errors.Join(ErrValidation, err)
	}
	item.Subject = strings.TrimSpace(in.Subject)
	item.Grade = strings.TrimSpace(in.Grade)
	if len(in.Questions) > 0 {
		item.Questions = in.Questions
	}
	return *item, s.store.InsertQuiz(ctx, *item)
}

// List lista os quizzes da escola.
func (s *Service) List(ctx context.Context, actor campus.Actor, trashed bool) ([]quiz.Quiz, error) {
	if err := s.ready(ctx, actor); err != nil {
		return nil, err
	}
	if !canRead(actor) {
		return nil, ErrForbidden
	}
	items, err := s.store.ListQuizzes(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	out := []quiz.Quiz{}
	for _, item := range items {
		if (item.DeletedAt != nil) != trashed {
			continue
		}
		if roleOf(actor) == identity.RoleProfessor && item.OwnerID != actor.UserID && !actor.Support {
			continue
		}
		out = append(out, item)
	}
	return out, nil
}

// Get devolve o quiz.
func (s *Service) Get(ctx context.Context, actor campus.Actor, id string) (quiz.Quiz, error) {
	if err := s.ready(ctx, actor); err != nil {
		return quiz.Quiz{}, err
	}
	if !canRead(actor) {
		return quiz.Quiz{}, ErrForbidden
	}
	return s.owned(ctx, actor, id)
}

// Update grava título e perguntas.
func (s *Service) Update(ctx context.Context, actor campus.Actor, id string, in Input) (quiz.Quiz, error) {
	if !canWrite(actor) {
		return quiz.Quiz{}, ErrForbidden
	}
	item, err := s.owned(ctx, actor, id)
	if err != nil {
		return quiz.Quiz{}, err
	}
	if strings.TrimSpace(in.Title) != "" {
		item.Title = strings.TrimSpace(in.Title)
	}
	if in.Subject != "" {
		item.Subject = in.Subject
	}
	if in.Grade != "" {
		item.Grade = in.Grade
	}
	if in.Questions != nil {
		item.Questions = in.Questions
	}
	item.Version++
	item.UpdatedAt = s.clock.Now()
	return item, s.store.UpdateQuiz(ctx, item)
}

// Generate cria um quiz com IA determinística.
func (s *Service) Generate(ctx context.Context, actor campus.Actor, theme, grade string) (quiz.Quiz, error) {
	theme = strings.TrimSpace(theme)
	if theme == "" {
		theme = "Frações"
	}
	item, err := s.Create(ctx, actor, Input{Title: "Quiz de " + theme, Subject: "Matemática", Grade: grade})
	if err != nil {
		return quiz.Quiz{}, err
	}
	item.Questions = []quiz.Question{{
		ID: sys.NewID(), Type: quiz.TypeQuiz, Prompt: "Sobre " + theme + ": qual alternativa está correta?",
		Choices: []string{"A primeira", "A segunda", "A terceira"}, Correct: 1, TimeLimit: 20,
	}}
	item.UpdatedAt = s.clock.Now()
	return item, s.store.UpdateQuiz(ctx, item)
}

// Duplicate copia o quiz.
func (s *Service) Duplicate(ctx context.Context, actor campus.Actor, id string) (quiz.Quiz, error) {
	item, err := s.Get(ctx, actor, id)
	if err != nil {
		return quiz.Quiz{}, err
	}
	return s.Create(ctx, actor, Input{Title: item.Title + " (cópia)", Subject: item.Subject, Grade: item.Grade, Questions: item.Questions})
}

// Trash manda o quiz para a lixeira.
func (s *Service) Trash(ctx context.Context, actor campus.Actor, id string) error {
	if !canWrite(actor) {
		return ErrForbidden
	}
	item, err := s.owned(ctx, actor, id)
	if err != nil {
		return err
	}
	item.Trash(s.clock.Now())
	return s.store.UpdateQuiz(ctx, item)
}

// Restore tira o quiz da lixeira.
func (s *Service) Restore(ctx context.Context, actor campus.Actor, id string) (quiz.Quiz, error) {
	if !canWrite(actor) {
		return quiz.Quiz{}, ErrForbidden
	}
	item, err := s.owned(ctx, actor, id)
	if err != nil {
		return quiz.Quiz{}, err
	}
	item.Restore(s.clock.Now())
	return item, s.store.UpdateQuiz(ctx, item)
}

// ImportQuestions traz questões do banco.
func (s *Service) ImportQuestions(ctx context.Context, actor campus.Actor, id string, ids []string) (quiz.Quiz, error) {
	item, err := s.Get(ctx, actor, id)
	if err != nil {
		return quiz.Quiz{}, err
	}
	if !canWrite(actor) {
		return quiz.Quiz{}, ErrForbidden
	}
	for _, qid := range ids {
		src, err := s.store.FindQuestion(ctx, actor.TenantID, qid)
		if err != nil {
			continue
		}
		correct := 0
		for i, choice := range src.Choices {
			if choice == src.Answer {
				correct = i
			}
		}
		item.Questions = append(item.Questions, quiz.Question{
			ID: sys.NewID(), Type: quiz.TypeQuiz, Prompt: src.Prompt, Choices: src.Choices, Correct: correct, TimeLimit: 20,
		})
	}
	item.Version++
	item.UpdatedAt = s.clock.Now()
	return item, s.store.UpdateQuiz(ctx, item)
}

// AttachImage grava a imagem da pergunta.
func (s *Service) AttachImage(ctx context.Context, actor campus.Actor, id, questionID, imageID string) (quiz.Quiz, error) {
	item, err := s.Get(ctx, actor, id)
	if err != nil {
		return quiz.Quiz{}, err
	}
	if !canWrite(actor) {
		return quiz.Quiz{}, ErrForbidden
	}
	for i := range item.Questions {
		if item.Questions[i].ID == questionID {
			item.Questions[i].ImageID = strings.TrimSpace(imageID)
		}
	}
	item.UpdatedAt = s.clock.Now()
	return item, s.store.UpdateQuiz(ctx, item)
}

// OpenSession abre a sala.
func (s *Service) OpenSession(ctx context.Context, actor campus.Actor, quizID string) (quiz.Session, error) {
	item, err := s.Get(ctx, actor, quizID)
	if err != nil {
		return quiz.Session{}, err
	}
	if !canWrite(actor) {
		return quiz.Session{}, ErrForbidden
	}
	code := strings.ToUpper(strings.ReplaceAll(sys.NewID(), "-", "")[:6])
	session, err := quiz.OpenSession(sys.NewID(), item, code, s.clock.Now())
	if err != nil {
		return quiz.Session{}, errors.Join(ErrValidation, err)
	}
	session.HostID = actor.UserID
	return *session, s.store.InsertQuizSession(ctx, *session)
}

// Host devolve a sala para o professor.
func (s *Service) Host(ctx context.Context, actor campus.Actor, id string) (quiz.Session, error) {
	if err := s.ready(ctx, actor); err != nil {
		return quiz.Session{}, err
	}
	if !canRead(actor) {
		return quiz.Session{}, ErrForbidden
	}
	item, err := s.store.FindQuizSession(ctx, actor.TenantID, id)
	if err != nil {
		return quiz.Session{}, ErrNotFound
	}
	return item, nil
}

// Command executa start, next ou end.
func (s *Service) Command(ctx context.Context, actor campus.Actor, id, command string) error {
	if !canWrite(actor) {
		return ErrForbidden
	}
	item, err := s.store.FindQuizSession(ctx, actor.TenantID, id)
	if err != nil {
		return ErrNotFound
	}
	now := s.clock.Now()
	switch command {
	case "start":
		if err := item.Start(now); err != nil {
			return errors.Join(ErrValidation, err)
		}
	case "next":
		item.Next(now)
	case "end":
		item.End(now)
	default:
		return ErrValidation
	}
	return s.store.UpdateQuizSession(ctx, item)
}

// Join entra na sala pelo código. Não exige login.
func (s *Service) Join(ctx context.Context, tenantID, code, name, userID string) (JoinResult, error) {
	sch, err := s.store.FindSchoolByID(ctx, tenantID)
	if err != nil || !sch.HasModule(school.ModuleGestao) {
		return JoinResult{}, ErrNotFound
	}
	item, err := s.store.FindQuizSessionByCode(ctx, tenantID, strings.ToUpper(strings.TrimSpace(code)))
	if err != nil {
		return JoinResult{}, ErrNotFound
	}
	playerID := sys.NewID()
	if err := item.Join(playerID, name, s.clock.Now()); err != nil {
		return JoinResult{}, errors.Join(ErrValidation, err)
	}
	if userID != "" {
		for i := range item.Players {
			if item.Players[i].ID == playerID {
				item.Players[i].UserID = userID
			}
		}
	}
	if err := s.store.UpdateQuizSession(ctx, item); err != nil {
		return JoinResult{}, err
	}
	return JoinResult{SessionID: item.ID, PlayerID: playerID, Code: item.Code, Status: item.Status}, nil
}

// Answer grava a resposta do jogador.
func (s *Service) Answer(ctx context.Context, sessionID, playerID string, choice int) error {
	item, err := s.store.FindQuizSessionByID(ctx, sessionID)
	if err != nil {
		return ErrNotFound
	}
	return s.AnswerInTenant(ctx, item.TenantID, sessionID, playerID, choice)
}

// AnswerInTenant grava a resposta no tenant do host.
func (s *Service) AnswerInTenant(ctx context.Context, tenantID, sessionID, playerID string, choice int) error {
	item, err := s.store.FindQuizSession(ctx, tenantID, sessionID)
	if err != nil {
		return ErrNotFound
	}
	if err := item.Answer(playerID, choice, s.clock.Now()); err != nil {
		return errors.Join(ErrValidation, err)
	}
	return s.store.UpdateQuizSession(ctx, item)
}

// SessionForPlayer devolve a sala para o celular.
func (s *Service) SessionForPlayer(ctx context.Context, tenantID, sessionID string) (quiz.Session, error) {
	item, err := s.store.FindQuizSession(ctx, tenantID, sessionID)
	if err != nil {
		return quiz.Session{}, ErrNotFound
	}
	return item, nil
}

// Report monta o relatório.
func (s *Service) Report(ctx context.Context, actor campus.Actor, id string) (Report, error) {
	item, err := s.Host(ctx, actor, id)
	if err != nil {
		return Report{}, err
	}
	return Report{SessionID: item.ID, Players: len(item.Players), Scores: item.Players}, nil
}

// ReportCSV exporta o relatório.
func (s *Service) ReportCSV(ctx context.Context, actor campus.Actor, id string) (string, error) {
	report, err := s.Report(ctx, actor, id)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("jogador,pontos\n")
	for _, player := range report.Scores {
		fmt.Fprintf(&b, "%s,%d\n", player.Name, player.Score)
	}
	return b.String(), nil
}

// ExportPDF exporta o quiz em texto.
func (s *Service) ExportPDF(ctx context.Context, actor campus.Actor, id string) (string, error) {
	item, err := s.Get(ctx, actor, id)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", item.Title)
	for i, question := range item.Questions {
		fmt.Fprintf(&b, "%d. %s\n", i+1, question.Prompt)
	}
	return b.String(), nil
}
