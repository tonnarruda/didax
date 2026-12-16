package quizzes

import (
	"context"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"strings"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Quiz com IA (SPEC-020 QZ-06, QZ-07). A cobrança fica na rota (limitAI); aqui
// toda saída que não vira quiz válido é ai_invalid_output, e o crédito volta
// pela regra CR-07.

// Limites do briefing (QZ-06) e do pedido de mudança (QZ-07).
const (
	MaxTheme       = 200
	MaxContext     = 1000
	MaxInstruction = 500
)

// QuizCounts são as quantidades de perguntas aceitas na geração.
var QuizCounts = []int{5, 8, 10, 15, 20}

// WithAI liga a geração e a edição por IA.
func (s *Service) WithAI(ai ports.QuizAI) *Service {
	s.ai = ai
	return s
}

// GenerateInput é o briefing do professor.
type GenerateInput = ports.QuizGeneration

// NormalizeGeneration aplica os padrões e confere o briefing (QZ-06). Fica
// exportado para a rota conferir antes de cobrar o crédito.
func NormalizeGeneration(in GenerateInput) (GenerateInput, error) {
	in.Theme = strings.TrimSpace(in.Theme)
	in.Grade = strings.TrimSpace(in.Grade)
	in.Subject = strings.TrimSpace(in.Subject)
	in.Context = strings.TrimSpace(in.Context)
	if in.Difficulty == "" {
		in.Difficulty = question.DifficultyMedium
	}
	if in.Count == 0 {
		in.Count = 10
	}
	if in.Language == "" {
		in.Language = lessonplan.LanguagePTBR
	}
	fields := make([]lessonplan.FieldError, 0)
	if in.Theme == "" {
		fields = append(fields, lessonplan.FieldError{Field: "theme", Reason: "required"})
	} else if utf8.RuneCountInString(in.Theme) > MaxTheme {
		fields = append(fields, lessonplan.FieldError{Field: "theme", Reason: "max_200"})
	}
	if in.Grade == "" {
		fields = append(fields, lessonplan.FieldError{Field: "grade", Reason: "required"})
	}
	switch in.Difficulty {
	case question.DifficultyEasy, question.DifficultyMedium, question.DifficultyHard:
	default:
		fields = append(fields, lessonplan.FieldError{Field: "difficulty", Reason: "invalid"})
	}
	if !containsInt(QuizCounts, in.Count) {
		fields = append(fields, lessonplan.FieldError{Field: "count", Reason: "invalid"})
	}
	if utf8.RuneCountInString(in.Context) > MaxContext {
		fields = append(fields, lessonplan.FieldError{Field: "context", Reason: "max_1000"})
	}
	if !in.Language.Valid() {
		fields = append(fields, lessonplan.FieldError{Field: "language", Reason: "invalid"})
	}
	if len(fields) > 0 {
		return in, lessonplan.Invalid("briefing do quiz inválido", fields...)
	}
	return in, nil
}

// Generate escreve e grava um quiz novo a partir do briefing (QZ-06).
func (s *Service) Generate(ctx context.Context, actor lessonplan.Actor, in GenerateInput) (*quiz.Quiz, error) {
	if err := s.canManage(actor, "gerar"); err != nil {
		return nil, err
	}
	in, err := NormalizeGeneration(in)
	if err != nil {
		return nil, err
	}
	if s.ai == nil {
		return nil, lessonplan.AIUnavailable(nil)
	}
	// BNCC como nas questões do banco (A-24): lista oficial da série; com a
	// série tratando do assunto, o código da lista entra; sem, a pergunta fica
	// sem (o quiz não guarda sugestão).
	in.AllowedSkills = ports.SkillOptionsForBriefing(s.catalog, nil, in.Theme, in.Subject, in.Grade)
	draft, err := s.ai.GenerateQuiz(ctx, in)
	if err != nil {
		return nil, lessonplan.PreserveAIError(err)
	}
	if len(draft.Questions) != in.Count {
		return nil, lessonplan.AIInvalidOutput("quantidade de perguntas divergente", nil)
	}
	title := strings.TrimSpace(draft.Title)
	if title == "" {
		title = "Quiz: " + in.Theme
	}
	questions := make([]quiz.Question, len(draft.Questions))
	for i, item := range draft.Questions {
		item.ID, item.ImageID = "", "" // a IA não escolhe ID nem imagem
		if !quiz.ValidTimeLimit(item.TimeLimit) {
			item.TimeLimit = quiz.DefaultTimeLimit
		}
		questions[i] = item
	}
	s.checkSkills(questions)
	keepAccepted(questions, ports.AcceptedSkillCodes(nil, in.AllowedSkills))
	q, err := quiz.New(s.ids.NewID("quz"), actor.TenantID, actor.UserID, quiz.Input{
		Title: truncateRunes(title, quiz.MaxTitle), Subject: in.Subject, Grade: in.Grade, Questions: questions,
	}, s.questionID, s.clock.Now())
	if err != nil {
		return nil, lessonplan.AIInvalidOutput("a IA devolveu um quiz inválido", err)
	}
	if len(q.ReadyToPlay()) > 0 {
		return nil, lessonplan.AIInvalidOutput("a IA devolveu perguntas incompletas", nil)
	}
	q.StartAITrack(string(usage.FeatureQuiz), s.clock.Now())
	if err := s.repo.InsertQuiz(ctx, q); err != nil {
		return nil, err
	}
	return q, nil
}

// Proposal é o quiz como ficaria depois da mudança pedida à IA (QZ-07). Não
// é gravado: o editor mostra o antes e o depois, e grava com PATCH se o
// professor confirmar, usando BaseVersion.
type Proposal struct {
	Quiz        *quiz.Quiz
	BaseVersion int
}

// AIEdit pede à IA uma mudança no quiz e devolve a proposta.
func (s *Service) AIEdit(ctx context.Context, actor lessonplan.Actor, id, instruction string) (*Proposal, error) {
	q, err := s.loadOwned(ctx, actor, id, "alterar")
	if err != nil {
		return nil, err
	}
	instruction = strings.TrimSpace(instruction)
	if instruction == "" || utf8.RuneCountInString(instruction) > MaxInstruction {
		return nil, lessonplan.Invalid("escreva o pedido em até 500 caracteres",
			lessonplan.FieldError{Field: "instruction", Reason: "between_1_and_500"})
	}
	if q.Trashed() {
		return nil, lessonplan.Conflict("restaure o quiz da lixeira antes de editar")
	}
	if s.ai == nil {
		return nil, lessonplan.AIUnavailable(nil)
	}
	var used []string
	for _, item := range q.Questions {
		used = append(used, item.SkillCodes...)
	}
	allowed := ports.PromotePlanSkills(s.catalog, ports.SkillOptionsForBriefing(s.catalog, nil, q.Title, q.Subject, q.Grade), used)
	draft, err := s.ai.EditQuiz(ctx, ports.QuizEdit{
		Title: q.Title, Subject: q.Subject, Grade: q.Grade, Questions: q.Questions, Instruction: instruction,
		AllowedSkills: allowed,
	})
	if err != nil {
		return nil, lessonplan.PreserveAIError(err)
	}
	// A IA não inventa imagem nem ID: só valem os que o quiz já tinha.
	images, ids := map[string]bool{}, map[string]bool{}
	for _, item := range q.Questions {
		ids[item.ID] = true
		if item.ImageID != "" {
			images[item.ImageID] = true
		}
	}
	seen := map[string]bool{}
	questions := make([]quiz.Question, len(draft.Questions))
	for i, item := range draft.Questions {
		if !ids[item.ID] || seen[item.ID] {
			item.ID = ""
		}
		seen[item.ID] = true
		if !images[item.ImageID] {
			item.ImageID = ""
		}
		if !quiz.ValidTimeLimit(item.TimeLimit) {
			item.TimeLimit = quiz.DefaultTimeLimit
		}
		questions[i] = item
	}
	s.checkSkills(questions)
	keepAccepted(questions, ports.AcceptedSkillCodes(nil, allowed))
	preview := *q
	title := strings.TrimSpace(draft.Title)
	if title == "" {
		title = q.Title
	}
	title = truncateRunes(title, quiz.MaxTitle)
	if err := preview.Update(quiz.Patch{Title: &title, Questions: &questions}, s.questionID, s.clock.Now()); err != nil {
		return nil, lessonplan.AIInvalidOutput("a IA devolveu um quiz inválido", err)
	}
	preview.Version = q.Version
	return &Proposal{Quiz: &preview, BaseVersion: q.Version}, nil
}

func containsInt(list []int, v int) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func truncateRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return strings.TrimSpace(string(r[:n]))
}

// keepAccepted deixa em cada pergunta só os códigos aceitos
// (ports.AcceptedSkillCodes): da lista oficial quando a série trata do
// assunto. O resto é palpite e sai: o quiz não tem campo de sugestão.
func keepAccepted(questions []quiz.Question, accepted []string) {
	ok := map[string]bool{}
	for _, c := range accepted {
		ok[strings.ToUpper(c)] = true
	}
	for i := range questions {
		kept := questions[i].SkillCodes[:0:0]
		for _, c := range questions[i].SkillCodes {
			if ok[strings.ToUpper(c)] {
				kept = append(kept, c)
			}
		}
		questions[i].SkillCodes = kept
	}
}
