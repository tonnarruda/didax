// Package investigation é a investigação adaptativa do Radar (R3): poucas
// questões de múltipla escolha, em que cada resposta decide a próxima, para
// saber se a dificuldade existe e se vem de um pré-requisito.
//
// O professor prepara e revisa um estoque de questões por habilidade (Kit) e
// só ele inicia a investigação de um aluno (RD-5). Nenhuma questão é gerada
// durante a investigação.
package investigation

import (
	"slices"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

// Question é a cópia de uma questão do banco. A cópia não muda se o professor
// editar ou apagar a original.
type Question struct {
	ID         string
	SkillCode  string
	Difficulty question.Difficulty
	Prompt     string
	Choices    []string
	// Answer é o índice da alternativa certa.
	Answer int
}

// Answer é uma resposta do aluno.
type Answer struct {
	QuestionID string
	Choice     int
	Correct    bool
	At         time.Time
}

// KitStatus é a situação do estoque.
type KitStatus string

const (
	KitDraft    KitStatus = "draft"
	KitReleased KitStatus = "released"
)

// KitQuestion é uma questão do estoque e se o professor já a revisou.
type KitQuestion struct {
	Question
	Reviewed bool
}

// Kit é o estoque de uma habilidade. Serve a todas as turmas e a todos os
// professores da disciplina; só quem criou edita.
type Kit struct {
	ID        string
	TenantID  string
	OwnerID   string
	OwnerName string
	SkillCode string
	Subject   string
	Grade     string
	// Prerequisites são as habilidades anteriores aprovadas (até duas).
	Prerequisites []string
	Questions     []KitQuestion
	Status        KitStatus
	ReleasedAt    *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// Slot é uma parte do estoque: habilidade e dificuldade. No pré-requisito, a
// dificuldade é livre.
type Slot struct {
	SkillCode  string              `json:"skill_code"`
	Difficulty question.Difficulty `json:"difficulty,omitempty"`
	Need       int                 `json:"need"`
	Have       int                 `json:"have"`
}

// Missing é quanto falta.
func (s Slot) Missing() int { return max(0, s.Need-s.Have) }

// Slots compara o estoque com o mínimo da regra.
func (k *Kit) Slots() []Slot {
	out := []Slot{}
	for _, d := range levels {
		out = append(out, Slot{SkillCode: k.SkillCode, Difficulty: d, Need: PerDifficulty})
	}
	for _, p := range k.Prerequisites {
		out = append(out, Slot{SkillCode: p, Need: PerPrerequisite})
	}
	for _, q := range k.Questions {
		for i := range out {
			if out[i].SkillCode == q.SkillCode && (out[i].Difficulty == "" || out[i].Difficulty == q.Difficulty) {
				out[i].Have++
			}
		}
	}
	return out
}

// Add põe uma questão no estoque. A já liberada não muda: investigação em
// andamento e as próximas usam o mesmo conjunto.
func (k *Kit) Add(q Question, now time.Time) error {
	if err := k.editable(); err != nil {
		return err
	}
	if q.SkillCode != k.SkillCode && !contains(k.Prerequisites, q.SkillCode) {
		return lessonplan.Invalid("a questão não é da habilidade nem de um pré-requisito dela", lessonplan.FieldError{Field: "question_id", Reason: "other_skill"})
	}
	if len(q.Choices) < 3 || q.Answer < 0 || q.Answer >= len(q.Choices) {
		return lessonplan.Invalid("só entra múltipla escolha com gabarito e pelo menos 3 alternativas", lessonplan.FieldError{Field: "question_id", Reason: "type"})
	}
	for _, x := range k.Questions {
		if x.ID == q.ID {
			return nil
		}
	}
	k.Questions = append(k.Questions, KitQuestion{Question: q})
	k.UpdatedAt = now
	return nil
}

// Remove tira uma questão do estoque (ela continua no banco).
func (k *Kit) Remove(id string, now time.Time) error {
	if err := k.editable(); err != nil {
		return err
	}
	for i, q := range k.Questions {
		if q.ID == id {
			k.Questions = append(k.Questions[:i:i], k.Questions[i+1:]...)
			k.UpdatedAt = now
			return nil
		}
	}
	return lessonplan.NotFound("questão não encontrada no conjunto")
}

// Edit troca o texto da cópia de uma questão. Quem editou acabou de ler: a
// questão volta a pedir a marca de revisada, para a pessoa confirmar o texto
// que vai valer.
func (k *Kit) Edit(q Question, now time.Time) error {
	if err := k.editable(); err != nil {
		return err
	}
	for i := range k.Questions {
		cur := &k.Questions[i]
		if cur.ID != q.ID {
			continue
		}
		q.SkillCode, q.Prompt = cur.SkillCode, strings.TrimSpace(q.Prompt)
		for j := range q.Choices {
			q.Choices[j] = strings.TrimSpace(q.Choices[j])
		}
		if err := checkQuestion(q); err != nil {
			return err
		}
		cur.Question, cur.Reviewed, k.UpdatedAt = q, false, now
		return nil
	}
	return lessonplan.NotFound("questão não encontrada no conjunto")
}

// checkQuestion: enunciado, dificuldade e pelo menos três alternativas
// diferentes, com uma certa.
func checkQuestion(q Question) error {
	if q.Prompt == "" {
		return lessonplan.Invalid("escreva o enunciado", lessonplan.FieldError{Field: "prompt", Reason: "required"})
	}
	if !slices.Contains(levels, q.Difficulty) {
		return lessonplan.Invalid("dificuldade inválida", lessonplan.FieldError{Field: "difficulty", Reason: "enum"})
	}
	if len(q.Choices) < 3 || len(q.Choices) > 6 || q.Answer < 0 || q.Answer >= len(q.Choices) {
		return lessonplan.Invalid("use de 3 a 6 alternativas e marque a certa", lessonplan.FieldError{Field: "choices", Reason: "invalid"})
	}
	seen := map[string]bool{}
	for _, c := range q.Choices {
		key := strings.ToLower(strings.Join(strings.Fields(c), " "))
		if key == "" || seen[key] {
			return lessonplan.Invalid("as alternativas não podem ficar vazias nem se repetir", lessonplan.FieldError{Field: "choices", Reason: "invalid"})
		}
		seen[key] = true
	}
	return nil
}

// SetReviewed marca ou desmarca a revisão de uma questão.
func (k *Kit) SetReviewed(id string, v bool, now time.Time) error {
	if err := k.editable(); err != nil {
		return err
	}
	for i := range k.Questions {
		if k.Questions[i].ID == id {
			k.Questions[i].Reviewed, k.UpdatedAt = v, now
			return nil
		}
	}
	return lessonplan.NotFound("questão não encontrada no conjunto")
}

// Release libera o estoque: completo e com toda questão revisada.
func (k *Kit) Release(now time.Time) error {
	if err := k.editable(); err != nil {
		return err
	}
	for _, s := range k.Slots() {
		if s.Missing() > 0 {
			return lessonplan.Invalid("faltam questões para liberar", lessonplan.FieldError{Field: "questions", Reason: "missing"})
		}
	}
	for _, q := range k.Questions {
		if !q.Reviewed {
			return lessonplan.Invalid("revise todas as questões antes de liberar", lessonplan.FieldError{Field: "questions", Reason: "not_reviewed"})
		}
	}
	at := now
	k.Status, k.ReleasedAt, k.UpdatedAt = KitReleased, &at, now
	return nil
}

// Reopen volta o estoque a rascunho para edição. O que já foi iniciado tem
// cópia própria e não muda.
func (k *Kit) Reopen(now time.Time) {
	k.Status, k.ReleasedAt, k.UpdatedAt = KitDraft, nil, now
}

func (k *Kit) editable() error {
	if k.Status == KitReleased {
		return lessonplan.Invalid("reabra o conjunto para mudar as questões", lessonplan.FieldError{Field: "status", Reason: "released"})
	}
	return nil
}

// Status é a situação da investigação.
type Status string

const (
	StatusOpen Status = "open"
	StatusDone Status = "done"
)

// Investigation é a investigação de um aluno numa habilidade.
type Investigation struct {
	ID        string
	TenantID  string
	ClassID   string
	StudentID string
	Subject   string
	SkillCode string
	KitID     string
	// InterventionID: feita como reavaliação de uma intervenção (3.6).
	InterventionID string
	Prerequisites  []string
	// Questions é a cópia do estoque no início.
	Questions []Question
	Answers   []Answer
	Status    Status
	EndReason EndReason
	// Conclusion e PrerequisiteCode ficam gravados: mudar a regra depois não
	// muda o que já foi concluído.
	Conclusion       diagnosis.Conclusion
	PrerequisiteCode string
	RuleVersion      string
	StartedBy        string
	StartedByName    string
	// Version é a trava otimista: duas respostas ao mesmo tempo não se perdem.
	Version    int
	CreatedAt  time.Time
	UpdatedAt  time.Time
	FinishedAt *time.Time
}

// New inicia a investigação com a cópia do estoque liberado. seen são as
// questões que o aluno já respondeu em avaliações: vão para o fim da fila.
func New(id string, k *Kit, classID, studentID, interventionID, startedBy, startedByName string, seen map[string]bool, now time.Time) (*Investigation, error) {
	if k == nil || k.Status != KitReleased {
		return nil, lessonplan.Invalid("revise e libere as questões antes de iniciar", lessonplan.FieldError{Field: "kit_id", Reason: "not_released"})
	}
	if strings.TrimSpace(classID) == "" || strings.TrimSpace(studentID) == "" {
		return nil, lessonplan.Invalid("escolha a turma e o aluno", lessonplan.FieldError{Field: "student_ids", Reason: "required"})
	}
	x := &Investigation{ID: id, TenantID: k.TenantID, ClassID: classID, StudentID: studentID, Subject: k.Subject, SkillCode: k.SkillCode,
		KitID: k.ID, InterventionID: interventionID, Prerequisites: append([]string{}, k.Prerequisites...), Answers: []Answer{},
		Status: StatusOpen, RuleVersion: RuleVersion, StartedBy: startedBy, StartedByName: startedByName, Version: 1, CreatedAt: now, UpdatedAt: now}
	var later []Question
	for _, q := range k.Questions {
		if seen[q.ID] {
			later = append(later, q.Question)
			continue
		}
		x.Questions = append(x.Questions, q.Question)
	}
	x.Questions = append(x.Questions, later...)
	return x, nil
}

// Next é a questão da vez; nil quando acabou.
func (x *Investigation) Next() *Question {
	if x.Status != StatusOpen {
		return nil
	}
	return Decide(x.SkillCode, x.Prerequisites, x.Questions, x.Answers).Next
}

// Respond grava a resposta da questão da vez. Repetir uma questão já
// respondida (a conexão caiu e o app mandou de novo) não muda nada e não é
// erro: vale a primeira. changed diz se há o que gravar.
func (x *Investigation) Respond(questionID string, choice int, now time.Time) (changed bool, err error) {
	for _, a := range x.Answers {
		if a.QuestionID == questionID {
			return false, nil
		}
	}
	if x.Status != StatusOpen {
		return false, lessonplan.Conflict("esta atividade já foi encerrada")
	}
	q := x.Next()
	if q == nil || q.ID != questionID {
		return false, lessonplan.Conflict("esta não é a questão da vez")
	}
	if choice < 0 || choice >= len(q.Choices) {
		return false, lessonplan.Invalid("escolha uma alternativa", lessonplan.FieldError{Field: "choice", Reason: "range"})
	}
	x.Answers = append(x.Answers, Answer{QuestionID: q.ID, Choice: choice, Correct: choice == q.Answer, At: now})
	x.UpdatedAt = now
	if d := Decide(x.SkillCode, x.Prerequisites, x.Questions, x.Answers); d.Next == nil {
		x.finish(d.End, d.Conclusion, d.PrerequisiteCode, now)
	}
	return true, nil
}

// Close encerra pelo professor, com o que já foi respondido.
func (x *Investigation) Close(now time.Time) error {
	if x.Status != StatusOpen {
		return lessonplan.Conflict("a investigação já foi encerrada")
	}
	c, p := Conclude(x.SkillCode, x.Prerequisites, x.Questions, x.Answers)
	x.finish(EndTeacher, c, p, now)
	return nil
}

func (x *Investigation) finish(why EndReason, c diagnosis.Conclusion, prereq string, now time.Time) {
	at := now
	x.Status, x.EndReason, x.Conclusion, x.PrerequisiteCode, x.FinishedAt, x.UpdatedAt = StatusDone, why, c, prereq, &at, now
}

// Finding é a conclusão na forma que o diagnóstico usa; nil em andamento.
func (x *Investigation) Finding() *diagnosis.Finding {
	if x.Status != StatusDone || x.FinishedAt == nil {
		return nil
	}
	f := &diagnosis.Finding{InvestigationID: x.ID, Conclusion: x.Conclusion, PrerequisiteCode: x.PrerequisiteCode, At: *x.FinishedAt}
	skill := map[string]string{}
	for _, q := range x.Questions {
		skill[q.ID] = q.SkillCode
	}
	for _, a := range x.Answers {
		if skill[a.QuestionID] != x.SkillCode {
			continue
		}
		f.Questions++
		if a.Correct {
			f.Correct++
		}
	}
	return f
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}
