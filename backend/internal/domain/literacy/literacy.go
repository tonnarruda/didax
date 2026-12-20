// Package literacy é o Letramento da escola: escrita, leitura e ENEM.
package literacy

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

// Status da proposta, da atividade e da produção.
const (
	PromptDraft     = "draft"
	PromptApproved  = "approved"
	PromptArchived  = "archived"
	ActivityDraft   = "draft"
	ActivityOpen    = "published"
	ActivityClosed  = "closed"
	SubmissionDraft = "draft"
	SubmissionSubmitted = "submitted"
	SubmissionCorrected = "corrected"
	SubmissionPublished = "published"
)

// Rubric é a rubrica versionada.
type Rubric struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	Name      string    `json:"name"`
	Version   int       `json:"version"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Prompt é a proposta de redação.
type Prompt struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	OwnerID   string    `json:"owner_id"`
	Title     string    `json:"title"`
	Genre     string    `json:"genre"`
	Theme     string    `json:"theme"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Activity é a atividade publicada para a turma.
type Activity struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	PromptID  string    `json:"prompt_id"`
	ClassID   string    `json:"class_id"`
	Kind      string    `json:"kind"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Submission é a produção do aluno.
type Submission struct {
	ID            string    `json:"id"`
	TenantID      string    `json:"tenant_id"`
	ActivityID    string    `json:"activity_id"`
	StudentID     string    `json:"student_id"`
	Text          string    `json:"text"`
	Paper         bool      `json:"paper"`
	PhotoNote     string    `json:"photo_note"`
	Transcription string    `json:"transcription"`
	Feedback      string    `json:"feedback"`
	Score         float64   `json:"score"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// ReadingText é o texto de leitura.
type ReadingText struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

// ReadingActivity é a atividade de leitura da turma.
type ReadingActivity struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	TextID    string    `json:"text_id"`
	ClassID   string    `json:"class_id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ReadingAttempt é a tentativa do aluno.
type ReadingAttempt struct {
	ID         string    `json:"id"`
	TenantID   string    `json:"tenant_id"`
	ActivityID string    `json:"activity_id"`
	StudentID  string    `json:"student_id"`
	AudioNote  string    `json:"audio_note"`
	Seconds    int       `json:"seconds"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// EnemTopic é o tema da redação ENEM.
type EnemTopic struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
}

// Intervention é a intervenção de letramento.
type Intervention struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	ClassID   string    `json:"class_id"`
	StudentID string    `json:"student_id"`
	Skill     string    `json:"skill"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// NewRubric cria a primeira versão.
func NewRubric(id, tenantID, name string, now time.Time) (*Rubric, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 120 {
		return nil, errors.New("nome da rubrica inválido")
	}
	return &Rubric{ID: id, TenantID: tenantID, Name: name, Version: 1, Status: "active", CreatedAt: now, UpdatedAt: now}, nil
}

// NextVersion abre a versão seguinte.
func (r Rubric) NextVersion(now time.Time) Rubric {
	r.Version++
	r.UpdatedAt = now
	return r
}

// NewPrompt cria a proposta em rascunho.
func NewPrompt(id, tenantID, ownerID, title, genre string, now time.Time) (*Prompt, error) {
	title = strings.TrimSpace(title)
	genre = strings.TrimSpace(genre)
	if title == "" {
		return nil, errors.New("título da proposta é obrigatório")
	}
	if genre == "" {
		genre = "narrativa"
	}
	return &Prompt{ID: id, TenantID: tenantID, OwnerID: ownerID, Title: title, Genre: genre, Status: PromptDraft, CreatedAt: now, UpdatedAt: now}, nil
}

// Approve libera a proposta.
func (p *Prompt) Approve(now time.Time) error {
	if p.Status == PromptArchived {
		return errors.New("proposta arquivada")
	}
	p.Status = PromptApproved
	p.UpdatedAt = now
	return nil
}

// Archive arquiva a proposta.
func (p *Prompt) Archive(now time.Time) {
	p.Status = PromptArchived
	p.UpdatedAt = now
}

// NewActivity cria a atividade em rascunho.
func NewActivity(id, tenantID, promptID, classID string, now time.Time) (*Activity, error) {
	if strings.TrimSpace(promptID) == "" || strings.TrimSpace(classID) == "" {
		return nil, errors.New("proposta e turma são obrigatórias")
	}
	return &Activity{ID: id, TenantID: tenantID, PromptID: promptID, ClassID: classID, Kind: "writing", Status: ActivityDraft, CreatedAt: now, UpdatedAt: now}, nil
}

// Publish abre a atividade.
func (a *Activity) Publish(now time.Time) error {
	if a.Status == ActivityClosed {
		return errors.New("atividade encerrada")
	}
	a.Status = ActivityOpen
	a.UpdatedAt = now
	return nil
}

// Close encerra a atividade.
func (a *Activity) Close(now time.Time) {
	a.Status = ActivityClosed
	a.UpdatedAt = now
}

// NewSubmission abre a produção em rascunho.
func NewSubmission(id, tenantID, activityID, studentID string, now time.Time) (*Submission, error) {
	if activityID == "" || studentID == "" {
		return nil, errors.New("atividade e aluno são obrigatórios")
	}
	return &Submission{ID: id, TenantID: tenantID, ActivityID: activityID, StudentID: studentID, Status: SubmissionDraft, CreatedAt: now, UpdatedAt: now}, nil
}

// SaveDraft grava o texto.
func (s *Submission) SaveDraft(text string, now time.Time) error {
	if s.Status != SubmissionDraft && s.Status != SubmissionPublished {
		return errors.New("produção não está em rascunho")
	}
	s.Text = strings.TrimSpace(text)
	s.Status = SubmissionDraft
	s.UpdatedAt = now
	return nil
}

// Submit entrega a produção.
func (s *Submission) Submit(now time.Time) error {
	if strings.TrimSpace(s.Text) == "" && strings.TrimSpace(s.Transcription) == "" {
		return errors.New("escreva o texto antes de entregar")
	}
	if s.Text == "" {
		s.Text = s.Transcription
	}
	s.Status = SubmissionSubmitted
	s.UpdatedAt = now
	return nil
}
