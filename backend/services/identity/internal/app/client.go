package app

import (
	"context"

	"github.com/tonnarruda/didax/backend/services/identity/api"
	"github.com/tonnarruda/didax/backend/services/identity/internal/domain"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

// Client implementa api.IdentityClient sobre o Service. O domínio nunca sai do serviço.
type Client struct {
	svc *Service
}

var _ api.IdentityClient = (*Client)(nil)

// NewClient cria o client em processo.
func NewClient(svc *Service) *Client { return &Client{svc: svc} }

// VerifyMembership implementa api.IdentityClient.
func (c *Client) VerifyMembership(ctx context.Context, userID, schoolID string) (api.Membership, error) {
	if err := checkID("userId", userID); err != nil {
		return api.Membership{}, err
	}
	if err := checkID("schoolId", schoolID); err != nil {
		return api.Membership{}, err
	}
	m, err := c.svc.repo.Membership(ctx, userID, schoolID)
	if err != nil {
		return api.Membership{}, err
	}
	return api.Membership{UserID: m.UserID, SchoolID: m.SchoolID, Role: string(m.Role), Status: string(m.Status)}, nil
}

// GetUsersByIDs implementa api.IdentityClient.
func (c *Client) GetUsersByIDs(ctx context.Context, ids []string) (map[string]api.User, error) {
	users, err := c.svc.repo.UsersByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[string]api.User, len(users))
	for id, u := range users {
		out[id] = api.User{ID: u.ID, Name: u.Name, Email: u.Email, Username: u.Username, IsActive: u.IsActive}
	}
	return out, nil
}

// InviteMember implementa api.IdentityClient com as permissões do backoffice (FR-31).
func (c *Client) InviteMember(ctx context.Context, req api.InviteRequest) (api.Invite, error) {
	if err := checkID("invitedBy", req.InvitedBy); err != nil {
		return api.Invite{}, err
	}
	r, err := c.svc.Invite(ctx, InviteInput{
		Actor:    domain.Actor{UserID: req.InvitedBy, IsPlatformAdmin: true},
		SchoolID: req.SchoolID, Email: req.Email, Name: req.Name, Role: reqctx.Role(req.Role),
	})
	if err != nil {
		return api.Invite{}, err
	}
	return api.Invite{InviteID: r.InviteID, Link: r.Link, ExpiresAt: r.ExpiresAt, UserID: r.User.ID, Username: r.User.Username}, nil
}

// UsedTeacherSeats implementa api.IdentityClient (SPEC-003 FR-51): TEACHER
// ACTIVE ou INVITED com convite pendente.
func (c *Client) UsedTeacherSeats(ctx context.Context, schoolIDs []string) (map[string]int, error) {
	counts, err := c.svc.repo.CountTeacherSeats(ctx, schoolIDs, c.svc.clock.Now())
	if err != nil {
		return nil, err
	}
	out := make(map[string]int, len(schoolIDs))
	for _, id := range schoolIDs {
		out[id] = counts[id]
	}
	return out, nil
}
