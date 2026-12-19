// Package quiz contém as regras do quiz ao vivo enquanto documento (SPEC-020
// QZ-01 a QZ-05): perguntas, alternativas, resposta certa e tempo. A partida
// (sala, jogadores, placar) fica em domain/live.
//
// Há dois níveis de validação. O rascunho aceita o que o editor salva enquanto
// o professor digita (alternativa vazia, pergunta sem resposta marcada), mas
// nunca uma estrutura impossível (cinco alternativas, tempo fora da lista,
// resposta certa fora do intervalo). ReadyToPlay é a régua para abrir sala.
package quiz

import (
	"fmt"
	"github.com/tonnarruda/didax/backend/internal/domain/aiquality"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// QuestionType é o formato de uma pergunta do quiz (QZ-02).
type QuestionType string

const (
	// TypeQuiz tem de 2 a 4 alternativas e exatamente uma correta.
	TypeQuiz QuestionType = "quiz"
	// TypeTrueFalse tem as alternativas fixas Verdadeiro e Falso.
	TypeTrueFalse QuestionType = "true_false"
	// TypePoll é enquete: sem correta, nunca pontua.
	TypePoll QuestionType = "poll"
)

// Limites de QZ-01 e QZ-02.
const (
	MaxTitle         = 120
	MaxPrompt        = 300
	MaxChoice        = 120
	MinChoices       = 2
	MaxChoices       = 4
	MaxQuestions     = 50
	DefaultTimeLimit = 20
	// NoCorrect marca pergunta sem alternativa correta (enquete, ou rascunho
	// em que o professor ainda não marcou).
	NoCorrect = -1
	// DefaultTitle é o título do quiz criado do zero.
	DefaultTitle = "Meu quiz"
)

// TimeLimits são os tempos de resposta aceitos, em segundos (QZ-02).
var TimeLimits = []int{5, 10, 20, 30, 60, 90}

// TrueFalseChoices são as alternativas de TypeTrueFalse, nesta ordem.
var TrueFalseChoices = []string{"Verdadeiro", "Falso"}

// Question é uma pergunta do quiz.
type Question struct {
	ID         string
	Type       QuestionType
	Prompt     string
	Choices    []string
	Correct    int
	TimeLimit  int
	ImageID    string
	SkillCodes []string
}

// Quiz é o documento editável.
type Quiz struct {
	ID        string
	TenantID  string
	OwnerID   string
	Title     string
	Subject   string
	Grade     string
	Questions []Question
	// Version cresce a cada gravação; o editor manda a versão que leu e
	// recebe 409 se outra aba gravou antes (QZ-03).
	Version   int
	DeletedAt *time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
	// AITrack acompanha o quiz gerado pela IA (F2-10): as impressões das
	// perguntas geradas. Nil no quiz manual e no gerado antes disso.
	AITrack *aiquality.Track
}

// Input são os dados editáveis de um quiz.
type Input struct {
	Title     string
	Subject   string
	Grade     string
	Questions []Question
}

// Patch é uma atualização parcial. Questions, quando vem, substitui a lista
// inteira: o editor sempre manda o quiz como está na tela.
type Patch struct {
	Title     *string
	Subject   *string
	Grade     *string
	Questions *[]Question
}

// IDFunc gera o ID de uma pergunta nova.
type IDFunc func() string

// StarterQuestion é a pergunta-modelo do quiz criado do zero (QZ-03).
func StarterQuestion(id string) Question {
	return Question{
		ID: id, Type: TypeQuiz, Prompt: "",
		Choices: []string{"", "", "", ""}, Correct: 0, TimeLimit: DefaultTimeLimit,
	}
}

// New cria um quiz em rascunho. Sem perguntas, nasce com a pergunta-modelo.
func New(id, tenantID, ownerID string, in Input, newID IDFunc, now time.Time) (*Quiz, error) {
	if strings.TrimSpace(in.Title) == "" {
		in.Title = DefaultTitle
	}
	if len(in.Questions) == 0 {
		in.Questions = []Question{StarterQuestion(newID())}
	}
	in = normalize(in, newID)
	if err := validate(in); err != nil {
		return nil, err
	}
	return &Quiz{
		ID: id, TenantID: tenantID, OwnerID: ownerID, Title: in.Title,
		Subject: in.Subject, Grade: in.Grade, Questions: in.Questions,
		Version: 1, CreatedAt: now, UpdatedAt: now,
	}, nil
}

// Update aplica uma atualização parcial e incrementa a versão.
func (q *Quiz) Update(p Patch, newID IDFunc, now time.Time) error {
	in := Input{Title: q.Title, Subject: q.Subject, Grade: q.Grade, Questions: q.Questions}
	if p.Title != nil {
		in.Title = *p.Title
	}
	if p.Subject != nil {
		in.Subject = *p.Subject
	}
	if p.Grade != nil {
		in.Grade = *p.Grade
	}
	if p.Questions != nil {
		in.Questions = *p.Questions
	}
	in = normalize(in, newID)
	if err := validate(in); err != nil {
		return err
	}
	q.Title, q.Subject, q.Grade, q.Questions = in.Title, in.Subject, in.Grade, in.Questions
	q.Version++
	q.UpdatedAt = now
	return nil
}

// Duplicate copia o quiz com IDs novos, inclusive das perguntas.
func (q *Quiz) Duplicate(id, ownerID string, newID IDFunc, now time.Time) *Quiz {
	title := truncate("Cópia de "+q.Title, MaxTitle)
	questions := make([]Question, len(q.Questions))
	for i, item := range q.Questions {
		item = cloneQuestion(item)
		item.ID = newID()
		questions[i] = item
	}
	return &Quiz{
		ID: id, TenantID: q.TenantID, OwnerID: ownerID, Title: title,
		Subject: q.Subject, Grade: q.Grade, Questions: questions,
		Version: 1, CreatedAt: now, UpdatedAt: now,
	}
}

// Trash põe o quiz na lixeira.
func (q *Quiz) Trash(now time.Time) error {
	if q.DeletedAt != nil {
		return lessonplan.Conflict("o quiz já está na lixeira")
	}
	q.DeletedAt = &now
	q.Version++
	q.UpdatedAt = now
	return nil
}

// Restore tira o quiz da lixeira.
func (q *Quiz) Restore(now time.Time) error {
	if q.DeletedAt == nil {
		return lessonplan.Conflict("o quiz não está na lixeira")
	}
	q.DeletedAt = nil
	q.Version++
	q.UpdatedAt = now
	return nil
}

// Trashed diz se o quiz está na lixeira.
func (q *Quiz) Trashed() bool { return q.DeletedAt != nil }

// ImageIDs lista as imagens usadas pelas perguntas, sem repetição.
func (q *Quiz) ImageIDs() []string {
	seen := map[string]bool{}
	out := make([]string, 0)
	for _, item := range q.Questions {
		if item.ImageID != "" && !seen[item.ImageID] {
			seen[item.ImageID] = true
			out = append(out, item.ImageID)
		}
	}
	return out
}

// Problem é o que impede uma pergunta de ir para a partida.
type Problem struct {
	// Question é a posição da pergunta (0 em diante); -1 é o quiz inteiro.
	Question int
	Field    string
	Reason   string
}

// ReadyToPlay diz o que falta para abrir sala (QZ-01, QZ-02). Lista vazia =
// pronto.
func (q *Quiz) ReadyToPlay() []Problem {
	out := make([]Problem, 0)
	if len(q.Questions) == 0 {
		out = append(out, Problem{Question: -1, Field: "questions", Reason: "min_1"})
	}
	for i, item := range q.Questions {
		if item.Prompt == "" {
			out = append(out, Problem{Question: i, Field: "prompt", Reason: "required"})
		}
		for j, choice := range item.Choices {
			if choice == "" {
				out = append(out, Problem{Question: i, Field: fmt.Sprintf("choices[%d]", j), Reason: "required"})
			}
		}
		if item.Type != TypePoll && item.Correct == NoCorrect {
			out = append(out, Problem{Question: i, Field: "correct", Reason: "required"})
		}
	}
	return out
}

// ValidTimeLimit diz se o tempo está na lista de QZ-02.
func ValidTimeLimit(seconds int) bool {
	for _, v := range TimeLimits {
		if v == seconds {
			return true
		}
	}
	return false
}

func normalize(in Input, newID IDFunc) Input {
	in.Title = strings.TrimSpace(in.Title)
	in.Subject = strings.TrimSpace(in.Subject)
	in.Grade = strings.TrimSpace(in.Grade)
	out := make([]Question, len(in.Questions))
	for i, item := range in.Questions {
		out[i] = NormalizeQuestion(item, newID)
	}
	in.Questions = out
	return in
}

// NormalizeQuestion apara textos, completa o que tem padrão e impõe as regras
// fixas de cada tipo: verdadeiro ou falso tem sempre as duas alternativas da
// lista, e enquete nunca tem correta.
func NormalizeQuestion(item Question, newID IDFunc) Question {
	item = cloneQuestion(item)
	if strings.TrimSpace(item.ID) == "" && newID != nil {
		item.ID = newID()
	}
	item.ID = strings.TrimSpace(item.ID)
	item.Prompt = strings.TrimSpace(item.Prompt)
	item.ImageID = strings.TrimSpace(item.ImageID)
	if item.TimeLimit == 0 {
		item.TimeLimit = DefaultTimeLimit
	}
	for i := range item.Choices {
		item.Choices[i] = strings.TrimSpace(item.Choices[i])
	}
	switch item.Type {
	case TypeTrueFalse:
		item.Choices = append([]string(nil), TrueFalseChoices...)
		if item.Correct != 0 && item.Correct != 1 {
			item.Correct = 0
		}
	case TypePoll:
		item.Correct = NoCorrect
	}
	item.SkillCodes = uniqueTrimmed(item.SkillCodes)
	return item
}

func validate(in Input) error {
	fields := make([]lessonplan.FieldError, 0)
	if in.Title == "" {
		fields = append(fields, lessonplan.FieldError{Field: "title", Reason: "required"})
	} else if utf8.RuneCountInString(in.Title) > MaxTitle {
		fields = append(fields, lessonplan.FieldError{Field: "title", Reason: "max_120"})
	}
	if len(in.Questions) > MaxQuestions {
		fields = append(fields, lessonplan.FieldError{Field: "questions", Reason: "max_50"})
	}
	ids := map[string]bool{}
	for i, item := range in.Questions {
		prefix := fmt.Sprintf("questions[%d].", i)
		if item.ID == "" || ids[item.ID] {
			fields = append(fields, lessonplan.FieldError{Field: prefix + "id", Reason: "duplicate"})
		}
		ids[item.ID] = true
		fields = append(fields, validateQuestion(prefix, item)...)
	}
	if len(fields) > 0 {
		return lessonplan.Invalid("quiz inválido", fields...)
	}
	return nil
}

func validateQuestion(prefix string, item Question) []lessonplan.FieldError {
	fields := make([]lessonplan.FieldError, 0)
	if item.Type != TypeQuiz && item.Type != TypeTrueFalse && item.Type != TypePoll {
		fields = append(fields, lessonplan.FieldError{Field: prefix + "type", Reason: "invalid"})
	}
	if utf8.RuneCountInString(item.Prompt) > MaxPrompt {
		fields = append(fields, lessonplan.FieldError{Field: prefix + "prompt", Reason: "max_300"})
	}
	if len(item.Choices) < MinChoices || len(item.Choices) > MaxChoices {
		fields = append(fields, lessonplan.FieldError{Field: prefix + "choices", Reason: "between_2_and_4"})
	}
	for j, choice := range item.Choices {
		if utf8.RuneCountInString(choice) > MaxChoice {
			fields = append(fields, lessonplan.FieldError{Field: fmt.Sprintf("%schoices[%d]", prefix, j), Reason: "max_120"})
		}
	}
	if item.Correct != NoCorrect && (item.Correct < 0 || item.Correct >= len(item.Choices)) {
		fields = append(fields, lessonplan.FieldError{Field: prefix + "correct", Reason: "out_of_range"})
	}
	if !ValidTimeLimit(item.TimeLimit) {
		fields = append(fields, lessonplan.FieldError{Field: prefix + "time_limit", Reason: "invalid"})
	}
	return fields
}

func cloneQuestion(item Question) Question {
	item.Choices = append([]string(nil), item.Choices...)
	item.SkillCodes = append([]string(nil), item.SkillCodes...)
	return item
}

func uniqueTrimmed(in []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, v := range in {
		v = strings.TrimSpace(v)
		if v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

func truncate(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	r := []rune(s)
	return string(r[:max])
}
