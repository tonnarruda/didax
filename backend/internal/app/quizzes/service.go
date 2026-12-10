// Package quizzes orquestra o quiz ao vivo enquanto documento (SPEC-020
// QZ-01 a QZ-05, QZ-10). A partida fica em app/live.
package quizzes

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Service gerencia os quizzes do professor.
type Service struct {
	repo      ports.QuizRepository
	questions ports.QuestionRepository
	clock     sys.Clock
	ids       sys.IDGen
	catalog   ports.SkillCatalog
	ai        ports.QuizAI
	qaccess   QuestionAccess
}

// QuestionAccess aplica a regra do banco de questões (por disciplina) ao
// importar no quiz. Sem ele, vale a regra de dono.
type QuestionAccess interface {
	CanView(ctx context.Context, actor lessonplan.Actor, v *question.Question) (bool, error)
}

// WithQuestionAccess liga a regra do banco por disciplina na importação.
func (s *Service) WithQuestionAccess(a QuestionAccess) *Service {
	s.qaccess = a
	return s
}

// New monta o serviço.
func New(repo ports.QuizRepository, questions ports.QuestionRepository, clock sys.Clock, ids sys.IDGen) *Service {
	return &Service{repo: repo, questions: questions, clock: clock, ids: ids}
}

// SetCatalog liga a checagem dos códigos BNCC: código fora do catálogo sai
// em silêncio, como nas sugestões da IA (o editor do quiz não tem campo de
// habilidade; os códigos vêm do banco ou da IA).
func (s *Service) SetCatalog(c ports.SkillCatalog) *Service {
	s.catalog = c
	return s
}

func (s *Service) questionID() string { return s.ids.NewID("qq") }

// Create cria um quiz em rascunho (QZ-03).
func (s *Service) Create(ctx context.Context, actor lessonplan.Actor, in quiz.Input) (*quiz.Quiz, error) {
	if err := s.canManage(actor, "criar"); err != nil {
		return nil, err
	}
	s.checkSkills(in.Questions)
	if err := s.checkImages(ctx, actor, in.Questions); err != nil {
		return nil, err
	}
	q, err := quiz.New(s.ids.NewID("quz"), actor.TenantID, actor.UserID, in, s.questionID, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if err := s.repo.InsertQuiz(ctx, q); err != nil {
		return nil, err
	}
	return q, nil
}

// Get devolve um quiz visível ao ator (QZ-01). Aluno nunca lê quiz: o
// gabarito está no documento.
func (s *Service) Get(ctx context.Context, actor lessonplan.Actor, id string) (*quiz.Quiz, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	q, err := s.repo.FindQuizByID(ctx, actor.TenantID, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	if !access.AllowsOn(actor, access.Quiz, access.View, q.OwnerID) {
		return nil, lessonplan.NotFound("quiz não encontrado")
	}
	return q, nil
}

// List lista os quizzes visíveis ao ator (QZ-10).
func (s *Service) List(ctx context.Context, actor lessonplan.Actor, filter ports.QuizFilter) ([]*quiz.Quiz, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.Quiz, access.View) {
		return nil, lessonplan.Forbidden("sem acesso a quizzes")
	}
	list, err := s.repo.ListQuizzes(ctx, actor.TenantID, access.ListOwner(actor, access.Quiz), filter)
	if err != nil {
		return nil, err
	}
	return access.InScope(actor, list, func(a lessonplan.Actor, v *quiz.Quiz) bool { return a.SeesOwner(v.OwnerID) }), nil
}

// Update aplica a edição do editor. expectedVersion é a versão que o editor
// leu; se outra aba gravou depois, 409 (QZ-03).
func (s *Service) Update(ctx context.Context, actor lessonplan.Actor, id string, expectedVersion int, p quiz.Patch) (*quiz.Quiz, error) {
	q, err := s.loadOwned(ctx, actor, id, "alterar")
	if err != nil {
		return nil, err
	}
	if q.Trashed() {
		return nil, lessonplan.Conflict("restaure o quiz da lixeira antes de editar")
	}
	if expectedVersion != q.Version {
		return nil, &lessonplan.Error{Code: lessonplan.CodeVersionConflict,
			Message: "o quiz foi alterado em outra aba: recarregue para ver a versão atual"}
	}
	if p.Questions != nil {
		s.checkSkills(*p.Questions)
		if err := s.checkImages(ctx, actor, *p.Questions); err != nil {
			return nil, err
		}
	}
	prev := q.Version
	if err := q.Update(p, s.questionID, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateQuiz(ctx, q, prev); err != nil {
		return nil, err
	}
	return q, nil
}

// Duplicate copia um quiz visível ao ator para o próprio ator (QZ-10).
func (s *Service) Duplicate(ctx context.Context, actor lessonplan.Actor, id string) (*quiz.Quiz, error) {
	if err := s.canManage(actor, "duplicar"); err != nil {
		return nil, err
	}
	src, err := s.Get(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	cp := src.Duplicate(s.ids.NewID("quz"), actor.UserID, s.questionID, s.clock.Now())
	if err := s.repo.InsertQuiz(ctx, cp); err != nil {
		return nil, err
	}
	return cp, nil
}

// Trash põe o quiz na lixeira (QZ-10).
func (s *Service) Trash(ctx context.Context, actor lessonplan.Actor, id string) (*quiz.Quiz, error) {
	return s.transition(ctx, actor, id, "excluir", (*quiz.Quiz).Trash)
}

// Restore tira o quiz da lixeira (QZ-10).
func (s *Service) Restore(ctx context.Context, actor lessonplan.Actor, id string) (*quiz.Quiz, error) {
	return s.transition(ctx, actor, id, "restaurar", (*quiz.Quiz).Restore)
}

// ImportResult diz o que entrou e o que ficou de fora da importação.
type ImportResult struct {
	Quiz    *quiz.Quiz
	Skipped []ImportSkip
}

// ImportSkip é uma questão do banco que não virou pergunta.
type ImportSkip struct {
	QuestionID string
	Reason     quiz.SkipReason
}

// ImportQuestions acrescenta ao fim do quiz as questões escolhidas do banco
// (QZ-05). A cópia é independente do banco.
func (s *Service) ImportQuestions(ctx context.Context, actor lessonplan.Actor, id string, expectedVersion int, questionIDs []string) (*ImportResult, error) {
	q, err := s.loadOwned(ctx, actor, id, "alterar")
	if err != nil {
		return nil, err
	}
	if len(questionIDs) == 0 {
		return nil, lessonplan.Invalid("escolha ao menos uma questão",
			lessonplan.FieldError{Field: "question_ids", Reason: "required"})
	}
	if expectedVersion != q.Version {
		return nil, &lessonplan.Error{Code: lessonplan.CodeVersionConflict,
			Message: "o quiz foi alterado em outra aba: recarregue para ver a versão atual"}
	}
	list := append([]quiz.Question(nil), q.Questions...)
	out := &ImportResult{Skipped: make([]ImportSkip, 0)}
	for _, qid := range questionIDs {
		src, err := s.questions.FindQuestionByID(ctx, actor.TenantID, strings.TrimSpace(qid))
		if err != nil {
			return nil, err
		}
		allowed := access.AllowsOn(actor, access.Question, access.View, src.OwnerID)
		if !allowed && s.qaccess != nil {
			if allowed, err = s.qaccess.CanView(ctx, actor, src); err != nil {
				return nil, err
			}
		}
		if !allowed {
			return nil, lessonplan.NotFound("questão não encontrada")
		}
		item, reason, ok := quiz.FromBank(src, s.questionID())
		if !ok {
			out.Skipped = append(out.Skipped, ImportSkip{QuestionID: src.ID, Reason: reason})
			continue
		}
		list = append(list, item)
	}
	if len(list) > quiz.MaxQuestions {
		return nil, lessonplan.Invalid("o quiz passaria de 50 perguntas",
			lessonplan.FieldError{Field: "question_ids", Reason: "max_50"})
	}
	prev := q.Version
	if err := q.Update(quiz.Patch{Questions: &list}, s.questionID, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateQuiz(ctx, q, prev); err != nil {
		return nil, err
	}
	out.Quiz = q
	return out, nil
}

// UploadImage grava a imagem de uma pergunta (QZ-04).
func (s *Service) UploadImage(ctx context.Context, actor lessonplan.Actor, data []byte) (*quiz.Image, error) {
	if err := s.canManage(actor, "enviar imagem para"); err != nil {
		return nil, err
	}
	img, err := quiz.NewImage(s.ids.NewID("qim"), actor.TenantID, actor.UserID, data, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if err := s.repo.InsertQuizImage(ctx, img); err != nil {
		return nil, err
	}
	return img, nil
}

// Image devolve uma imagem a quem pode ver quizzes do dono dela. O jogador da
// partida lê a imagem por app/live, não por aqui.
func (s *Service) Image(ctx context.Context, actor lessonplan.Actor, id string) (*quiz.Image, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	img, err := s.repo.FindQuizImage(ctx, actor.TenantID, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	if !access.AllowsOn(actor, access.Quiz, access.View, img.OwnerID) {
		return nil, lessonplan.NotFound("imagem não encontrada")
	}
	return img, nil
}

func (s *Service) transition(ctx context.Context, actor lessonplan.Actor, id, verb string, apply func(*quiz.Quiz, time.Time) error) (*quiz.Quiz, error) {
	q, err := s.loadOwned(ctx, actor, id, verb)
	if err != nil {
		return nil, err
	}
	prev := q.Version
	if err := apply(q, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateQuiz(ctx, q, prev); err != nil {
		return nil, err
	}
	return q, nil
}

func (s *Service) canManage(actor lessonplan.Actor, verb string) error {
	if err := actor.Validate(); err != nil {
		return err
	}
	if !access.Allows(actor, access.Quiz, access.Manage) {
		return lessonplan.Forbidden("apenas professores podem " + verb + " quizzes")
	}
	return nil
}

// loadOwned carrega um quiz que o ator pode alterar.
func (s *Service) loadOwned(ctx context.Context, actor lessonplan.Actor, id, verb string) (*quiz.Quiz, error) {
	if err := s.canManage(actor, verb); err != nil {
		return nil, err
	}
	q, err := s.Get(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if !access.AllowsOn(actor, access.Quiz, access.Manage, q.OwnerID) {
		return nil, lessonplan.Forbidden("apenas o dono pode " + verb + " o quiz")
	}
	return q, nil
}

// checkSkills tira os códigos BNCC fora do catálogo.
func (s *Service) checkSkills(list []quiz.Question) {
	for i := range list {
		list[i].SkillCodes, _ = ports.CheckSkillCodes(s.catalog, list[i].SkillCodes)
	}
}

// checkImages confere que cada imagem citada é da escola e de quem pode
// alterar o quiz: sem isso, um ID adivinhado puxaria imagem de outro professor.
func (s *Service) checkImages(ctx context.Context, actor lessonplan.Actor, list []quiz.Question) error {
	seen := map[string]bool{}
	for i, item := range list {
		id := strings.TrimSpace(item.ImageID)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		img, err := s.repo.FindQuizImage(ctx, actor.TenantID, id)
		if err != nil || !access.AllowsOn(actor, access.Quiz, access.Manage, img.OwnerID) {
			return lessonplan.Invalid("imagem não encontrada", lessonplan.FieldError{
				Field: "questions[" + strconv.Itoa(i) + "].image_id", Reason: "not_found"})
		}
	}
	return nil
}
