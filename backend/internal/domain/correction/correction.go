// Package correction é a entrega do aluno e a correção da avaliação.
package correction

import (
	"errors"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

// Status é a situação da correção.
type Status string

const (
	// StatusPending ainda falta nota do professor.
	StatusPending Status = "pending"
	// StatusGraded a correção foi concluída.
	StatusGraded Status = "graded"
)

// ItemStatus é a situação de uma questão.
type ItemStatus string

const (
	// ItemPending a questão ainda não tem nota.
	ItemPending ItemStatus = "pending"
	// ItemGraded a questão já tem nota.
	ItemGraded ItemStatus = "graded"
)

// Item é a questão copiada na entrega, com resposta e nota.
type Item struct {
	Prompt        string
	Type          question.Type
	Answer        string
	Points        float64
	StudentAnswer string
	Score         float64
	Feedback      string
	Status        ItemStatus
}

// Answer é a resposta enviada pelo aluno.
type Answer struct {
	ItemIndex int
	Text      string
}

// ItemGrade é a nota que o professor dá a uma questão.
type ItemGrade struct {
	Index    int
	Score    float64
	Feedback string
}

// Correction é a entrega de um aluno em uma avaliação.
type Correction struct {
	ID                 string
	TenantID           string
	AssessmentID       string
	StudentID          string
	ClassID            string
	StudentName        string
	Items              []Item
	Status             Status
	Score              float64
	Feedback           string
	SuggestedFeedback  string
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// New cria a entrega pendente.
func New(id, tenantID, assessmentID, studentID, classID string, items []Item, answers []Answer, now time.Time) (*Correction, error) {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(tenantID) == "" || strings.TrimSpace(assessmentID) == "" || strings.TrimSpace(studentID) == "" {
		return nil, errors.New("entrega incompleta")
	}
	copied := make([]Item, len(items))
	for i, item := range items {
		if item.Points == 0 {
			item.Points = 1
		}
		item.Status = ItemPending
		copied[i] = item
	}
	byIndex := map[int]string{}
	for _, answer := range answers {
		if answer.ItemIndex < 0 || answer.ItemIndex >= len(copied) {
			return nil, errors.New("resposta fora da avaliação")
		}
		byIndex[answer.ItemIndex] = strings.TrimSpace(answer.Text)
	}
	for i := range copied {
		copied[i].StudentAnswer = byIndex[i]
	}
	return &Correction{
		ID: id, TenantID: tenantID, AssessmentID: assessmentID, StudentID: studentID, ClassID: classID,
		Items: copied, Status: StatusPending, CreatedAt: now, UpdatedAt: now,
	}, nil
}

// AutoGrade corrige as objetivas e deixa a discursiva pendente.
func (c *Correction) AutoGrade(now time.Time) {
	var score float64
	pending := false
	for i := range c.Items {
		item := &c.Items[i]
		if item.Type == question.TypeOpen {
			if item.Status != ItemGraded {
				pending = true
			} else {
				score += item.Score
			}
			continue
		}
		if strings.EqualFold(strings.TrimSpace(item.StudentAnswer), strings.TrimSpace(item.Answer)) {
			item.Score = item.Points
		} else {
			item.Score = 0
		}
		item.Status = ItemGraded
		score += item.Score
	}
	c.Score = score
	c.UpdatedAt = now
	if pending {
		c.Status = StatusPending
		return
	}
	c.Status = StatusPending
}

// GradeItem registra a nota de uma questão.
func (c *Correction) GradeItem(index int, score float64, feedback string, now time.Time) error {
	if index < 0 || index >= len(c.Items) {
		return errors.New("questão inexistente")
	}
	if score < 0 || score > c.Items[index].Points {
		return errors.New("nota fora do máximo da questão")
	}
	c.Items[index].Score = score
	c.Items[index].Feedback = strings.TrimSpace(feedback)
	c.Items[index].Status = ItemGraded
	c.UpdatedAt = now
	c.recalc()
	return nil
}

// Conclude fecha a correção com o feedback do professor.
func (c *Correction) Conclude(feedback string, now time.Time) error {
	for _, item := range c.Items {
		if item.Status != ItemGraded {
			return errors.New("ainda há questão sem nota")
		}
	}
	c.recalc()
	c.Feedback = strings.TrimSpace(feedback)
	c.Status = StatusGraded
	c.UpdatedAt = now
	return nil
}

// Suggest guarda a sugestão da IA sem alterar a nota final.
func (c *Correction) Suggest(text string, now time.Time) {
	c.SuggestedFeedback = strings.TrimSpace(text)
	c.UpdatedAt = now
}

func (c *Correction) recalc() {
	var score float64
	for _, item := range c.Items {
		if item.Status == ItemGraded {
			score += item.Score
		}
	}
	c.Score = score
}
