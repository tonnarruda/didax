package app

import (
	"context"
	"time"

	billingapi "github.com/tonnarruda/didax/backend/services/billing/api"
	"github.com/tonnarruda/didax/backend/services/identity/internal/domain"
	"github.com/tonnarruda/didax/backend/services/identity/internal/store"
	"github.com/tonnarruda/didax/backend/services/identity/internal/token"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

// Mensagens fixas dos convites (FR-23, FR-24).
const (
	msgInvite      = "Este convite é inválido, expirou ou já foi usado. Peça um novo link à escola."
	msgInviteLogin = "Entre com a sua conta para aceitar este convite."
)

// maxCreateRetries cobre a corrida de dois convites criando o mesmo usuário.
const maxCreateRetries = 3

// --- convidar (FR-21, FR-22, FR-29, FR-31, D-16) -----------------------------------------

// InviteInput é o pedido de convite.
type InviteInput struct {
	Actor    domain.Actor
	SchoolID string
	Email    string
	Name     string
	Role     reqctx.Role
}

// InviteResult é o convite emitido. Token só aparece aqui, dentro do link.
type InviteResult struct {
	InviteID   string
	Link       string
	ExpiresAt  time.Time
	Membership domain.Membership
	User       domain.User
}

// Invite convida alguém para a escola, criando o usuário se o e-mail for novo.
func (s *Service) Invite(ctx context.Context, in InviteInput) (InviteResult, error) {
	if err := checkID("schoolId", in.SchoolID); err != nil {
		return InviteResult{}, err
	}
	if err := domain.CanInvite(in.Actor, in.Role); err != nil {
		return InviteResult{}, err
	}
	if err := s.checkSchool(ctx, in.Actor, in.SchoolID); err != nil {
		return InviteResult{}, err
	}
	var f errs.Fields
	email, err := domain.NormalizeEmail(in.Email)
	addField(&f, err)
	name, err := domain.NormalizeName(in.Name)
	addField(&f, err)
	if err := f.Err(); err != nil {
		return InviteResult{}, err
	}

	u, err := s.userForInvite(ctx, email, name)
	if err != nil {
		return InviteResult{}, err
	}
	if !u.IsActive {
		return InviteResult{}, errs.NewConflict("esta conta está desativada")
	}

	now := s.clock.Now()
	m, err := s.membershipForInvite(ctx, u.ID, in, now)
	if err != nil {
		return InviteResult{}, err
	}

	raw, hash, err := token.NewOpaque()
	if err != nil {
		return InviteResult{}, err
	}
	inv, err := s.repo.InsertInvite(ctx, domain.Invite{
		SchoolID: in.SchoolID, UserID: u.ID, MembershipID: m.ID, Role: in.Role, TokenHash: hash,
		CreatedBy: in.Actor.UserID, CreatedAt: now, ExpiresAt: now.Add(s.cfg.InviteTTL),
	})
	if err != nil {
		return InviteResult{}, err
	}
	s.logger().InfoContext(ctx, "convite emitido", "invite_id", inv.ID, "school_id", in.SchoolID, "user_id", u.ID,
		"email", domain.MaskEmail(u.Email), "role", in.Role, "por", in.Actor.UserID, "backoffice", in.Actor.IsPlatformAdmin)
	u.PasswordHash = ""
	return InviteResult{InviteID: inv.ID, Link: s.cfg.AppBaseURL + "/convite/" + raw, ExpiresAt: inv.ExpiresAt, Membership: m, User: u}, nil
}

// userForInvite devolve o usuário do e-mail ou cria um novo, sem senha, com o nome de
// usuário gerado do nome (FR-29). Repete se outro convite criar o mesmo usuário junto.
func (s *Service) userForInvite(ctx context.Context, email, name string) (domain.User, error) {
	for attempt := 0; ; attempt++ {
		u, err := s.repo.UserByEmail(ctx, email)
		if err == nil || !errs.Is(err, errs.NotFound) {
			return u, err
		}
		username, err := domain.PickUsername(name, func(c string) (bool, error) { return s.repo.UsernameTaken(ctx, c) })
		if err != nil {
			return domain.User{}, err
		}
		now := s.clock.Now()
		u, err = s.repo.CreateUser(ctx, domain.User{Name: name, Email: email, Username: username, IsActive: true, CreatedAt: now, UpdatedAt: now})
		if errs.Is(err, errs.Conflict) && attempt < maxCreateRetries {
			continue // e-mail ou usuário pegos no meio do caminho: busca de novo
		}
		return u, err
	}
}

// membershipForInvite cria o vínculo INVITED ou reaproveita o existente (FR-22).
func (s *Service) membershipForInvite(ctx context.Context, userID string, in InviteInput, now time.Time) (domain.Membership, error) {
	existing, err := s.repo.Membership(ctx, userID, in.SchoolID)
	var current *domain.Membership
	switch {
	case err == nil:
		current = &existing
	case !errs.Is(err, errs.NotFound):
		return domain.Membership{}, err
	}
	plan, err := domain.PlanInvite(current)
	if err != nil {
		return domain.Membership{}, err
	}
	// Vagas e assinatura (FR-52, FR-54) antes de qualquer escrita no vínculo.
	after := domain.Membership{Role: in.Role, Status: domain.StatusInvited}
	if err := s.checkSeats(ctx, in.SchoolID, billingapi.SeatEntryInvite, current, after); err != nil {
		return domain.Membership{}, err
	}
	if plan == domain.InviteNewMembership {
		return s.repo.InsertMembership(ctx, domain.Membership{
			UserID: userID, SchoolID: in.SchoolID, Role: in.Role, Status: domain.StatusInvited,
			InvitedAt: now, InvitedBy: in.Actor.UserID, UpdatedAt: now,
		})
	}
	// Convidado de novo: o convite anterior deixa de valer; o papel pode mudar.
	if _, err := s.repo.RevokePendingInvitesOf(ctx, existing.ID, now); err != nil {
		return domain.Membership{}, err
	}
	existing.Role, existing.InvitedAt, existing.InvitedBy, existing.UpdatedAt = in.Role, now, in.Actor.UserID, now
	if err := s.repo.SaveMembership(ctx, existing, domain.StatusInvited); err != nil {
		return domain.Membership{}, err
	}
	return existing, nil
}

// --- ver e aceitar (FR-23, FR-24) ------------------------------------------------------

// InvitePreview é o que a tela do convite mostra (FR-23, FR-30).
type InvitePreview struct {
	SchoolID      string
	Role          reqctx.Role
	Email         string
	Username      string
	Name          string
	NeedsPassword bool
	ExpiresAt     time.Time
}

// usableInvite acha o convite pelo token e confere se ainda vale. Qualquer falha é o
// mesmo NotFound (FR-23): inexistente, expirado, usado e revogado são indistinguíveis.
func (s *Service) usableInvite(ctx context.Context, raw string) (domain.Invite, error) {
	if !token.ValidOpaque(raw) {
		return domain.Invite{}, errs.NewNotFound(msgInvite)
	}
	inv, err := s.repo.InviteByHash(ctx, token.HashOpaque(raw))
	if errs.Is(err, errs.NotFound) || (err == nil && !inv.Usable(s.clock.Now())) {
		return domain.Invite{}, errs.NewNotFound(msgInvite)
	}
	return inv, err
}

// PreviewInvite devolve os dados do convite para a tela pública.
func (s *Service) PreviewInvite(ctx context.Context, raw string) (InvitePreview, error) {
	inv, err := s.usableInvite(ctx, raw)
	if err != nil {
		return InvitePreview{}, err
	}
	u, err := s.repo.UserByID(ctx, inv.UserID)
	if err != nil {
		return InvitePreview{}, err
	}
	return InvitePreview{
		SchoolID: inv.SchoolID, Role: inv.Role, Email: u.Email, Username: u.Username, Name: u.Name,
		NeedsPassword: !u.HasPassword(), ExpiresAt: inv.ExpiresAt,
	}, nil
}

// AcceptInput é o aceite do convite.
type AcceptInput struct {
	Token       string
	Password    string // obrigatória quando a pessoa ainda não tem senha
	Name        string // opcional: corrige o nome digitado por quem convidou
	ActorUserID string // usuário do Bearer, quando houver
	UserAgent   string
}

// AcceptResult é o resultado do aceite. Auth só vem quando a senha foi definida
// agora (a pessoa entra direto); quem já tinha senha continua na sessão atual.
type AcceptResult struct {
	Membership domain.Membership
	Auth       *Auth
}

// AcceptInvite ativa o vínculo do convite (FR-24). A ordem evita estado pela metade:
// valida e calcula o hash da senha, reivindica o convite (uso único, atômico) e só
// então grava a senha, ativa o vínculo e abre a sessão.
func (s *Service) AcceptInvite(ctx context.Context, in AcceptInput) (AcceptResult, error) {
	inv, err := s.usableInvite(ctx, in.Token)
	if err != nil {
		return AcceptResult{}, err
	}
	u, err := s.repo.UserByID(ctx, inv.UserID)
	if err != nil {
		return AcceptResult{}, err
	}
	if !u.IsActive {
		return AcceptResult{}, errs.NewForbidden(msgDisabled)
	}

	var hash, name string
	setPassword := !u.HasPassword()
	if setPassword {
		if err := domain.ValidatePassword("password", in.Password, u.Email, u.Username); err != nil {
			return AcceptResult{}, err // o convite continua valendo
		}
		if in.Name != "" {
			if name, err = domain.NormalizeName(in.Name); err != nil {
				return AcceptResult{}, err
			}
		}
		if hash, err = s.hasher.Hash(in.Password); err != nil {
			return AcceptResult{}, err
		}
	} else if in.ActorUserID != u.ID {
		// Quem já tem senha aceita logado na própria conta (AC-29). Mas, se outro
		// aceite concorrente acabou de usar o convite (e por isso a senha agora
		// existe), a resposta é a do convite usado, igual para todo perdedor.
		if _, err := s.usableInvite(ctx, in.Token); err != nil {
			return AcceptResult{}, err
		}
		return AcceptResult{}, errs.NewForbidden(msgInviteLogin)
	}

	now := s.clock.Now()
	if err := s.repo.MarkInviteUsed(ctx, inv.ID, now); err != nil {
		if errs.Is(err, errs.NotFound) {
			return AcceptResult{}, errs.NewNotFound(msgInvite)
		}
		return AcceptResult{}, err
	}
	if setPassword {
		if err := s.repo.SetPasswordIfEmpty(ctx, u.ID, hash, name, now); err != nil {
			return AcceptResult{}, err
		}
	}
	m, err := s.repo.MembershipByID(ctx, inv.MembershipID)
	if err != nil {
		return AcceptResult{}, err
	}
	if err := m.Activate(now); err != nil {
		return AcceptResult{}, err
	}
	if err := s.repo.SaveMembership(ctx, m, domain.StatusInvited); err != nil {
		return AcceptResult{}, err
	}
	s.logger().InfoContext(ctx, "convite aceito", "invite_id", inv.ID, "school_id", inv.SchoolID, "user_id", u.ID, "role", m.Role)

	res := AcceptResult{Membership: m}
	if setPassword {
		u, err = s.repo.UserByID(ctx, u.ID)
		if err != nil {
			return AcceptResult{}, err
		}
		auth, err := s.openSession(ctx, u, in.UserAgent)
		if err != nil {
			return AcceptResult{}, err
		}
		res.Auth = &auth
	}
	return res, nil
}

// --- membros e convites da escola (FR-25..FR-27, FR-32) -----------------------------------

// MemberView é um vínculo com os dados do usuário.
type MemberView struct {
	domain.Membership
	Name     string
	Email    string
	Username string
}

// ListMembers lista os vínculos da escola (FR-25, FR-32).
func (s *Service) ListMembers(ctx context.Context, actor domain.Actor, schoolID string, f store.MemberFilter) ([]MemberView, error) {
	if err := checkID("schoolId", schoolID); err != nil {
		return nil, err
	}
	if !domain.CanListMembers(actor) {
		return nil, errs.NewForbidden("sem permissão para ver os membros")
	}
	if err := s.checkSchool(ctx, actor, schoolID); err != nil {
		return nil, err
	}
	if f.Role != "" && !domain.IsSchoolRole(f.Role) {
		return nil, errs.NewInvalid("role", errs.ReasonNotAllowed)
	}
	if f.Status != "" && !f.Status.Valid() {
		return nil, errs.NewInvalid("status", errs.ReasonNotAllowed)
	}
	ms, err := s.repo.MembershipsOfSchool(ctx, schoolID, f)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(ms))
	for i, m := range ms {
		ids[i] = m.UserID
	}
	users, err := s.usersByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]MemberView, len(ms))
	for i, m := range ms {
		u := users[m.UserID]
		out[i] = MemberView{Membership: m, Name: u.Name, Email: u.Email, Username: u.Username}
	}
	return out, nil
}

// InviteView é um convite pendente com os dados de quem foi convidado.
type InviteView struct {
	domain.Invite
	Name     string
	Email    string
	Username string
}

// ListInvites lista os convites pendentes que o ator pode ver (FR-25).
func (s *Service) ListInvites(ctx context.Context, actor domain.Actor, schoolID string) ([]InviteView, error) {
	if err := checkID("schoolId", schoolID); err != nil {
		return nil, err
	}
	if !domain.CanListMembers(actor) {
		return nil, errs.NewForbidden("sem permissão para ver os convites")
	}
	if err := s.checkSchool(ctx, actor, schoolID); err != nil {
		return nil, err
	}
	invs, err := s.repo.PendingInvitesOfSchool(ctx, schoolID, s.clock.Now())
	if err != nil {
		return nil, err
	}
	visible := invs[:0]
	ids := []string{}
	for _, i := range invs {
		if domain.InviteVisibleTo(actor, i.Role) {
			visible = append(visible, i)
			ids = append(ids, i.UserID)
		}
	}
	users, err := s.usersByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]InviteView, len(visible))
	for k, i := range visible {
		u := users[i.UserID]
		out[k] = InviteView{Invite: i, Name: u.Name, Email: u.Email, Username: u.Username}
	}
	return out, nil
}

// RevokeInvite revoga um convite pendente. Convite de outra escola ou fora do recorte do
// ator → NotFound (FR-25, FR-27).
func (s *Service) RevokeInvite(ctx context.Context, actor domain.Actor, schoolID, inviteID string) error {
	if err := checkID("schoolId", schoolID); err != nil {
		return err
	}
	if !domain.CanListMembers(actor) {
		return errs.NewForbidden("sem permissão para revogar convites")
	}
	if err := s.checkSchool(ctx, actor, schoolID); err != nil {
		return err
	}
	if err := checkID("inviteId", inviteID); err != nil {
		return err
	}
	inv, err := s.repo.InviteByID(ctx, inviteID)
	if errs.Is(err, errs.NotFound) || (err == nil && (inv.SchoolID != schoolID || !domain.InviteVisibleTo(actor, inv.Role))) {
		return errs.NewNotFound("convite não encontrado")
	}
	if err != nil {
		return err
	}
	if err := s.repo.RevokeInvite(ctx, inv.ID, s.clock.Now()); err != nil {
		return err
	}
	s.logger().InfoContext(ctx, "convite revogado", "invite_id", inv.ID, "school_id", schoolID, "por", actor.UserID)
	return nil
}

// ChangeMember troca papel ou status de um vínculo da escola (FR-26, FR-32). Membro de
// outra escola → NotFound (FR-27).
func (s *Service) ChangeMember(ctx context.Context, actor domain.Actor, schoolID, userID string, ch domain.MemberChange) (domain.Membership, error) {
	if err := checkID("schoolId", schoolID); err != nil {
		return domain.Membership{}, err
	}
	if err := checkID("userId", userID); err != nil {
		return domain.Membership{}, err
	}
	m, err := s.repo.Membership(ctx, userID, schoolID)
	if errs.Is(err, errs.NotFound) {
		return domain.Membership{}, errs.NewNotFound("membro não encontrado")
	}
	if err != nil {
		return domain.Membership{}, err
	}
	if err := domain.CanChangeMember(actor, m, ch); err != nil {
		return domain.Membership{}, err
	}
	if err := s.checkSchool(ctx, actor, schoolID); err != nil {
		return domain.Membership{}, err
	}
	original := m
	before := m.Status
	now := s.clock.Now()
	if ch.Status != nil {
		if err := m.SetStatus(*ch.Status, now); err != nil {
			return domain.Membership{}, err
		}
	}
	if ch.Role != nil {
		m.Role, m.UpdatedAt = *ch.Role, now
	}
	// Reativar ou trocar de papel pode ocupar vaga (FR-52); reativar também é
	// barrado com a assinatura suspensa (FR-54). Suspender não passa por aqui.
	switch {
	case original.Status == domain.StatusSuspended && m.Status == domain.StatusActive:
		err = s.checkSeats(ctx, schoolID, billingapi.SeatEntryReactivate, &original, m)
	case m.Role != original.Role:
		err = s.checkSeats(ctx, schoolID, billingapi.SeatEntryRoleChange, &original, m)
	}
	if err != nil {
		return domain.Membership{}, err
	}
	if err := s.repo.SaveMembership(ctx, m, before); err != nil {
		return domain.Membership{}, err
	}
	s.logger().InfoContext(ctx, "vínculo alterado", "school_id", schoolID, "user_id", userID,
		"role", m.Role, "status", m.Status, "por", actor.UserID, "backoffice", actor.IsPlatformAdmin)
	return m, nil
}

// usersByIDs busca usuários em lotes de store.MaxBatchIDs.
func (s *Service) usersByIDs(ctx context.Context, ids []string) (map[string]domain.User, error) {
	out := map[string]domain.User{}
	for start := 0; start < len(ids); start += store.MaxBatchIDs {
		end := min(start+store.MaxBatchIDs, len(ids))
		part, err := s.repo.UsersByIDs(ctx, ids[start:end])
		if err != nil {
			return nil, err
		}
		for k, v := range part {
			out[k] = v
		}
	}
	return out, nil
}

// addField acumula um erro de campo de validação em f.
func addField(f *errs.Fields, err error) {
	if e, ok := errs.As(err); ok && e.Kind == errs.Invalid {
		for _, d := range e.Details {
			f.Add(d.Field, d.Reason)
		}
	}
}
