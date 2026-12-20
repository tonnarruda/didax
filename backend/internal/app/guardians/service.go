// Package guardians executa o portal dos responsáveis e a privacidade do aluno.
package guardians

import (
	"context"
	"errors"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/app/auth"
	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/domain/guardian"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/privacy"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

var (
	// ErrForbidden é ação fora do papel.
	ErrForbidden = errors.New("sem permissão")
	// ErrNotFound é registro inexistente nesta escola.
	ErrNotFound = errors.New("não encontrado")
	// ErrValidation é entrada recusada.
	ErrValidation = errors.New("dados inválidos")
	// ErrConflict é regra de negócio impedindo a ação.
	ErrConflict = errors.New("conflito")
)

// Store persiste vínculos, alunos e contas.
type Store interface {
	InsertGuardianLink(ctx context.Context, value guardian.Link) error
	UpdateGuardianLink(ctx context.Context, value guardian.Link) error
	FindGuardianLink(ctx context.Context, tenantID, id string) (guardian.Link, error)
	ListGuardianLinks(ctx context.Context, tenantID string) ([]guardian.Link, error)
	FindStudent(ctx context.Context, tenantID, id string) (student.Student, error)
	UpdateStudent(ctx context.Context, value student.Student) error
	DeleteStudent(ctx context.Context, tenantID, id string) error
	FindUserInTenant(ctx context.Context, tenantID, id string) (identity.User, error)
	FindUserByTenantEmail(ctx context.Context, tenantID, email string) (identity.User, error)
	InsertUser(ctx context.Context, value identity.User) error
	UpdateUser(ctx context.Context, value identity.User) error
	ListUsersByRole(ctx context.Context, tenantID string, role identity.Role) ([]identity.User, error)
}

// Invite é o convite recém-emitido ao responsável.
type Invite struct {
	UserID    string `json:"user_id"`
	Token     string `json:"token"`
	Login     string `json:"login"`
	StudentID string `json:"student_id"`
}

// PortalStudent é o aluno visível no portal.
type PortalStudent struct {
	StudentID   string `json:"student_id"`
	StudentName string `json:"student_name"`
	ClassName   string `json:"class_name"`
}

// Portal é o que o responsável vê.
type Portal struct {
	Students []PortalStudent `json:"students"`
	Sections []string        `json:"sections"`
}

// Export é o pacote de dados do aluno.
type Export struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Preferences são as preferências da conta.
type Preferences struct {
	Locale       string `json:"locale"`
	NotifyEvents bool   `json:"notify_events"`
	NotifyGrades bool   `json:"notify_grades"`
	DisplayName  string `json:"display_name"`
	Avatar       string `json:"avatar,omitempty"`
}

// Service executa as regras da Fase 14.
type Service struct {
	store  Store
	campus *campus.Service
	auth   *auth.Service
	clock  sys.Clock
	prefs  map[string]Preferences
}

// New monta o serviço.
func New(store Store, campusSvc *campus.Service, clock sys.Clock) *Service {
	return &Service{store: store, campus: campusSvc, clock: clock, prefs: map[string]Preferences{}}
}

// WithAuth liga a emissão de convite.
func (s *Service) WithAuth(authSvc *auth.Service) *Service {
	s.auth = authSvc
	return s
}

func roleOf(actor campus.Actor) identity.Role {
	if actor.Support {
		return identity.RoleAdmin
	}
	return actor.Role
}

func canManageLinks(actor campus.Actor) bool {
	role := roleOf(actor)
	return role == identity.RoleAdmin || role == identity.RoleCoordinator
}

func canPrivacy(actor campus.Actor) bool {
	return roleOf(actor) == identity.RoleAdmin
}

// Link vincula o responsável ao aluno.
func (s *Service) Link(ctx context.Context, actor campus.Actor, guardianID, studentID string) (guardian.Link, error) {
	if !canManageLinks(actor) {
		return guardian.Link{}, ErrForbidden
	}
	if _, err := s.store.FindStudent(ctx, actor.TenantID, studentID); err != nil {
		return guardian.Link{}, ErrNotFound
	}
	user, err := s.store.FindUserInTenant(ctx, actor.TenantID, guardianID)
	if err != nil || user.Role != identity.RoleGuardian {
		return guardian.Link{}, ErrNotFound
	}
	existing, err := s.store.ListGuardianLinks(ctx, actor.TenantID)
	if err != nil {
		return guardian.Link{}, err
	}
	for _, link := range existing {
		if link.GuardianID == guardianID && link.StudentID == studentID && link.Active() {
			return link, nil
		}
	}
	item, err := guardian.NewLink(sys.NewID(), actor.TenantID, guardianID, studentID, s.clock.Now())
	if err != nil {
		return guardian.Link{}, ErrValidation
	}
	if err := s.store.InsertGuardianLink(ctx, *item); err != nil {
		return guardian.Link{}, err
	}
	return *item, nil
}

// Invite cria ou reaproveita a conta do responsável e emite o convite.
func (s *Service) Invite(ctx context.Context, actor campus.Actor, email, studentID string) (Invite, error) {
	if !canManageLinks(actor) {
		return Invite{}, ErrForbidden
	}
	email = identity.NormalizeEmail(email)
	if email == "" || !strings.Contains(email, "@") {
		return Invite{}, ErrValidation
	}
	if _, err := s.store.FindStudent(ctx, actor.TenantID, studentID); err != nil {
		return Invite{}, ErrNotFound
	}
	user, err := s.store.FindUserByTenantEmail(ctx, actor.TenantID, email)
	if err != nil {
		user = identity.User{
			ID: sys.NewID(), TenantID: actor.TenantID, Email: email, Name: "Responsável",
			Role: identity.RoleGuardian, Status: identity.StatusPending,
		}
		if err := s.store.InsertUser(ctx, user); err != nil {
			return Invite{}, err
		}
	}
	if _, err := s.Link(ctx, actor, user.ID, studentID); err != nil && !errors.Is(err, ErrConflict) {
		return Invite{}, err
	}
	token := sys.NewID()
	if s.auth != nil {
		issued, err := s.auth.IssueInvite(ctx, actor.TenantID, user.ID)
		if err != nil {
			return Invite{}, err
		}
		token = issued.Token
	}
	return Invite{UserID: user.ID, Token: token, Login: user.Login(), StudentID: studentID}, nil
}

// Revoke encerra o vínculo.
func (s *Service) Revoke(ctx context.Context, actor campus.Actor, linkID string) error {
	if !canManageLinks(actor) {
		return ErrForbidden
	}
	item, err := s.store.FindGuardianLink(ctx, actor.TenantID, linkID)
	if err != nil {
		return ErrNotFound
	}
	item.Revoke(s.clock.Now())
	return s.store.UpdateGuardianLink(ctx, item)
}

// ListLinks lista os vínculos da escola.
func (s *Service) ListLinks(ctx context.Context, actor campus.Actor) ([]guardian.Link, error) {
	if !canManageLinks(actor) && roleOf(actor) != identity.RoleDirector {
		return nil, ErrForbidden
	}
	return s.store.ListGuardianLinks(ctx, actor.TenantID)
}

// LinkedStudent devolve o aluno se o responsável estiver vinculado.
func (s *Service) LinkedStudent(ctx context.Context, actor campus.Actor, studentID string) (student.Student, error) {
	if roleOf(actor) != identity.RoleGuardian {
		return student.Student{}, ErrForbidden
	}
	links, err := s.store.ListGuardianLinks(ctx, actor.TenantID)
	if err != nil {
		return student.Student{}, err
	}
	for _, link := range links {
		if link.GuardianID == actor.UserID && link.StudentID == studentID && link.Active() {
			st, err := s.store.FindStudent(ctx, actor.TenantID, studentID)
			if err != nil {
				return student.Student{}, ErrNotFound
			}
			return st, nil
		}
	}
	return student.Student{}, ErrForbidden
}

// ListGuardians lista as contas de responsável da escola.
func (s *Service) ListGuardians(ctx context.Context, actor campus.Actor) ([]identity.User, error) {
	if !canManageLinks(actor) && roleOf(actor) != identity.RoleDirector {
		return nil, ErrForbidden
	}
	return s.store.ListUsersByRole(ctx, actor.TenantID, identity.RoleGuardian)
}

// Portal devolve os alunos vinculados ao responsável.
func (s *Service) Portal(ctx context.Context, actor campus.Actor) (Portal, error) {
	if roleOf(actor) != identity.RoleGuardian {
		return Portal{}, ErrForbidden
	}
	links, err := s.store.ListGuardianLinks(ctx, actor.TenantID)
	if err != nil {
		return Portal{}, err
	}
	out := Portal{Students: []PortalStudent{}, Sections: []string{"report_card", "activities", "grades"}}
	for _, link := range links {
		if link.GuardianID != actor.UserID || !link.Active() {
			continue
		}
		st, err := s.store.FindStudent(ctx, actor.TenantID, link.StudentID)
		if err != nil {
			continue
		}
		out.Students = append(out.Students, PortalStudent{StudentID: st.ID, StudentName: st.Name})
	}
	return out, nil
}

// Catalog devolve o registro de finalidade.
func (s *Service) Catalog(actor campus.Actor) ([]privacy.Category, error) {
	if !canPrivacy(actor) {
		return nil, ErrForbidden
	}
	return privacy.Catalog(), nil
}

// Export devolve os dados cadastrais do aluno.
func (s *Service) Export(ctx context.Context, actor campus.Actor, studentID string) (Export, error) {
	if !canPrivacy(actor) {
		return Export{}, ErrForbidden
	}
	st, err := s.store.FindStudent(ctx, actor.TenantID, studentID)
	if err != nil {
		return Export{}, ErrNotFound
	}
	return Export{ID: st.ID, Name: st.Name, Email: st.Email}, nil
}

// Anonymize troca o nome do aluno pelo código anônimo.
func (s *Service) Anonymize(ctx context.Context, actor campus.Actor, studentID string) error {
	if !canPrivacy(actor) {
		return ErrForbidden
	}
	st, err := s.store.FindStudent(ctx, actor.TenantID, studentID)
	if err != nil {
		return ErrNotFound
	}
	st.Name = privacy.Alias(actor.TenantID, st.ID)
	st.Email = ""
	st.UpdatedAt = s.clock.Now()
	if err := s.store.UpdateStudent(ctx, st); err != nil {
		return err
	}
	links, err := s.store.ListGuardianLinks(ctx, actor.TenantID)
	if err != nil {
		return err
	}
	now := s.clock.Now()
	for _, link := range links {
		if link.StudentID == studentID && link.Active() {
			link.Revoke(now)
			if err := s.store.UpdateGuardianLink(ctx, link); err != nil {
				return err
			}
		}
	}
	return nil
}

// DeleteStudent apaga o cadastro do aluno.
func (s *Service) DeleteStudent(ctx context.Context, actor campus.Actor, studentID string) error {
	if !canPrivacy(actor) {
		return ErrForbidden
	}
	if _, err := s.store.FindStudent(ctx, actor.TenantID, studentID); err != nil {
		return ErrNotFound
	}
	return s.store.DeleteStudent(ctx, actor.TenantID, studentID)
}

// GetPreferences devolve as preferências da conta.
func (s *Service) GetPreferences(ctx context.Context, actor campus.Actor) (Preferences, error) {
	if actor.UserID == "" {
		return Preferences{}, ErrForbidden
	}
	if pref, ok := s.prefs[actor.UserID]; ok {
		return pref, nil
	}
	user, err := s.store.FindUserInTenant(ctx, actor.TenantID, actor.UserID)
	name := actor.Name
	if err == nil {
		name = user.Name
	}
	return Preferences{Locale: "pt-BR", NotifyEvents: true, NotifyGrades: true, DisplayName: name}, nil
}

// SavePreferences grava as preferências da conta.
func (s *Service) SavePreferences(ctx context.Context, actor campus.Actor, pref Preferences) (Preferences, error) {
	if actor.UserID == "" {
		return Preferences{}, ErrForbidden
	}
	if pref.Locale == "" {
		pref.Locale = "pt-BR"
	}
	if strings.TrimSpace(pref.DisplayName) != "" {
		user, err := s.store.FindUserInTenant(ctx, actor.TenantID, actor.UserID)
		if err == nil {
			user.Name = strings.TrimSpace(pref.DisplayName)
			if err := s.store.UpdateUser(ctx, user); err != nil {
				return Preferences{}, err
			}
		}
	}
	s.prefs[actor.UserID] = pref
	return pref, nil
}
