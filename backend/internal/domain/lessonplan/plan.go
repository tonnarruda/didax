// Package lessonplan é o plano de aula da escola.
package lessonplan

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

// Status é a situação do plano.
type Status string

const (
	StatusDraft     Status = "draft"
	StatusPublished Status = "published"
	StatusArchived  Status = "archived"
	StatusTrashed   Status = "trashed"
)

// Origin diz como o plano nasceu.
type Origin string

const (
	OriginManual    Origin = "manual"
	OriginAI        Origin = "ai"
	OriginDuplicate Origin = "duplicate"
)

// Role é o papel usado nas permissões do plano.
type Role string

const (
	RoleProfessor   Role = "professor"
	RoleCoordinator Role = "coordenador"
	RoleDirector    Role = "diretor"
	RoleAdmin       Role = "administrador"
	RoleStudent     Role = "aluno"
)

// Capability é uma ação sobre o plano.
type Capability string

const (
	CapView    Capability = "view"
	CapEdit    Capability = "edit"
	CapApprove Capability = "approve"
	CapExport  Capability = "export"
)

const maxTitleLen = 300

// Actor é quem age sobre o plano.
type Actor struct {
	TenantID string
	UserID   string
	Role     Role
}

// Info são os dados gerais do plano.
type Info struct {
	Title           string   `json:"title"`
	Subject         string   `json:"subject"`
	Grade           string   `json:"grade"`
	ClassIDs        []string `json:"class_ids"`
	DurationMinutes int      `json:"duration_minutes"`
}

// Skill é uma habilidade BNCC no plano.
type Skill struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

// Stage é uma etapa da aula.
type Stage struct {
	Name            string `json:"name"`
	DurationMinutes int    `json:"duration_minutes"`
	Description     string `json:"description"`
}

// Activity é uma atividade do plano.
type Activity struct {
	Title           string `json:"title"`
	Description     string `json:"description"`
	DurationMinutes int    `json:"duration_minutes"`
}

// Content é o corpo pedagógico.
type Content struct {
	Objectives  []string   `json:"objectives"`
	Skills      []Skill    `json:"skills"`
	Syllabus    string     `json:"syllabus"`
	Methodology string     `json:"methodology"`
	Stages      []Stage    `json:"stages"`
	Resources   []string   `json:"resources"`
	Assessment  []string   `json:"assessment"`
	Activities  []Activity `json:"activities"`
	Homework    string     `json:"homework"`
	Notes       string     `json:"notes"`
}

// Plan é o plano de aula.
type Plan struct {
	ID               string
	TenantID         string
	OwnerID          string
	Status           Status
	Origin           Origin
	Version          int
	Favorite         bool
	Shared           bool
	AwaitingReview   bool
	ReviewComment    string
	PreTrashStatus   Status
	PreArchiveStatus Status
	Info             Info
	Content          Content
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// Version é um retrato do plano.
type Version struct {
	PlanID    string
	Number    int
	Info      Info
	Content   Content
	CreatedAt time.Time
}

// Lesson é a aula agendada a partir do plano.
type Lesson struct {
	ID        string
	TenantID  string
	PlanID    string
	ClassID   string
	Date      string
	Record    string
	Done      bool
	CreatedAt time.Time
}

// New cria o plano em rascunho.
func New(id, tenantID, ownerID string, origin Origin, info Info, content Content, now time.Time) (*Plan, error) {
	info.Title = strings.Join(strings.Fields(info.Title), " ")
	if info.Title == "" {
		return nil, errors.New("título do plano é obrigatório")
	}
	if utf8.RuneCountInString(info.Title) > maxTitleLen {
		return nil, errors.New("título do plano muito longo")
	}
	if origin == "" {
		origin = OriginManual
	}
	if info.ClassIDs == nil {
		info.ClassIDs = []string{}
	}
	content = content.normalized()
	return &Plan{
		ID: id, TenantID: tenantID, OwnerID: ownerID, Status: StatusDraft, Origin: origin,
		Version: 1, Info: info, Content: content, CreatedAt: now, UpdatedAt: now,
	}, nil
}

// Apply atualiza informações e conteúdo e avança a versão.
func (p *Plan) Apply(info Info, content Content, now time.Time) error {
	info.Title = strings.Join(strings.Fields(info.Title), " ")
	if info.Title == "" {
		return errors.New("título do plano é obrigatório")
	}
	if info.ClassIDs == nil {
		info.ClassIDs = []string{}
	}
	p.Info = info
	p.Content = content.normalized()
	p.Version++
	p.UpdatedAt = now
	return nil
}

// Submit envia o rascunho para aprovação.
func (p *Plan) Submit(now time.Time) error {
	if p.Status != StatusDraft {
		return errors.New("só rascunho vai para aprovação")
	}
	p.AwaitingReview = true
	p.UpdatedAt = now
	return nil
}

// Approve publica o plano.
func (p *Plan) Approve(reviewer, comment string, now time.Time) error {
	if !p.AwaitingReview {
		return errors.New("plano não está em aprovação")
	}
	p.Status = StatusPublished
	p.AwaitingReview = false
	p.ReviewComment = strings.TrimSpace(comment)
	p.UpdatedAt = now
	_ = reviewer
	return nil
}

// Return devolve o plano ao professor.
func (p *Plan) Return(reviewer, comment string, now time.Time) error {
	if !p.AwaitingReview {
		return errors.New("plano não está em aprovação")
	}
	p.AwaitingReview = false
	p.ReviewComment = strings.TrimSpace(comment)
	p.UpdatedAt = now
	_ = reviewer
	return nil
}

// Archive arquiva o plano.
func (p *Plan) Archive(now time.Time) error {
	if p.Status == StatusTrashed {
		return errors.New("plano na lixeira")
	}
	p.PreArchiveStatus = p.Status
	p.Status = StatusArchived
	p.AwaitingReview = false
	p.UpdatedAt = now
	return nil
}

// Unarchive devolve o plano ao estado anterior.
func (p *Plan) Unarchive(now time.Time) error {
	if p.Status != StatusArchived {
		return errors.New("plano não está arquivado")
	}
	if p.PreArchiveStatus == "" {
		p.Status = StatusDraft
	} else {
		p.Status = p.PreArchiveStatus
	}
	p.UpdatedAt = now
	return nil
}

// Trash manda o plano para a lixeira.
func (p *Plan) Trash(now time.Time) error {
	if p.Status == StatusTrashed {
		return errors.New("plano já está na lixeira")
	}
	p.PreTrashStatus = p.Status
	p.Status = StatusTrashed
	p.AwaitingReview = false
	p.UpdatedAt = now
	return nil
}

// Restore tira o plano da lixeira.
func (p *Plan) Restore(now time.Time) error {
	if p.Status != StatusTrashed {
		return errors.New("plano não está na lixeira")
	}
	if p.PreTrashStatus == "" {
		p.Status = StatusDraft
	} else {
		p.Status = p.PreTrashStatus
	}
	p.UpdatedAt = now
	return nil
}

// HiddenFromSchoolView diz se coordenação e direção ainda não devem ver o rascunho.
func (p Plan) HiddenFromSchoolView() bool {
	return p.Status == StatusDraft && !p.AwaitingReview
}

// Can diz se o ator executa a ação.
func (p Plan) Can(actor Actor, cap Capability) bool {
	if actor.TenantID == "" || actor.TenantID != p.TenantID {
		return false
	}
	if actor.Role == RoleAdmin {
		return true
	}
	if actor.Role == RoleStudent {
		return false
	}
	if actor.Role == RoleDirector {
		if p.HiddenFromSchoolView() || p.Status == StatusTrashed {
			return false
		}
		return cap == CapView || cap == CapExport
	}
	if actor.Role == RoleCoordinator {
		if p.HiddenFromSchoolView() && p.OwnerID != actor.UserID {
			return false
		}
		return true
	}
	if actor.Role != RoleProfessor {
		return false
	}
	if p.OwnerID == actor.UserID || p.Shared {
		if cap == CapApprove {
			return false
		}
		return true
	}
	return false
}

func (c Content) normalized() Content {
	if c.Objectives == nil {
		c.Objectives = []string{}
	}
	if c.Skills == nil {
		c.Skills = []Skill{}
	}
	if c.Stages == nil {
		c.Stages = []Stage{}
	}
	if c.Resources == nil {
		c.Resources = []string{}
	}
	if c.Assessment == nil {
		c.Assessment = []string{}
	}
	if c.Activities == nil {
		c.Activities = []Activity{}
	}
	return c
}
