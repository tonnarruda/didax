package app

import (
	"context"

	"github.com/tonnarruda/didax/backend/services/identity/internal/domain"
	"github.com/tonnarruda/didax/backend/shared/errs"
)

// PlatformAdminInput é o pedido do comando -create-platform-admin (FR-28).
type PlatformAdminInput struct {
	Email         string
	Name          string
	Password      string // vem de variável de ambiente, nunca de argumento
	ResetPassword bool   // troca a senha de um usuário que já existe
}

// EnsurePlatformAdmin cria o platform admin ou liga a flag num usuário existente
// (FR-28). Rodar duas vezes não muda nada além da flag. A senha de um usuário que já
// tem senha só muda com ResetPassword. Devolve se criou e o nome de usuário.
func (s *Service) EnsurePlatformAdmin(ctx context.Context, in PlatformAdminInput) (created bool, username string, err error) {
	var f errs.Fields
	email, err := domain.NormalizeEmail(in.Email)
	addField(&f, err)
	name, err := domain.NormalizeName(in.Name)
	addField(&f, err)
	if err := f.Err(); err != nil {
		return false, "", err
	}
	now := s.clock.Now()

	u, err := s.repo.UserByEmail(ctx, email)
	switch {
	case errs.Is(err, errs.NotFound):
		uname, err := domain.PickUsername(name, func(c string) (bool, error) { return s.repo.UsernameTaken(ctx, c) })
		if err != nil {
			return false, "", err
		}
		if err := domain.ValidatePassword("password", in.Password, email, uname); err != nil {
			return false, "", err
		}
		hash, err := s.hasher.Hash(in.Password)
		if err != nil {
			return false, "", err
		}
		u, err = s.repo.CreateUser(ctx, domain.User{
			Name: name, Email: email, Username: uname, PasswordHash: hash, IsPlatformAdmin: true, IsActive: true,
			PasswordChangedAt: now, CreatedAt: now, UpdatedAt: now,
		})
		if err != nil {
			return false, "", err
		}
		s.logger().InfoContext(ctx, "platform admin criado", "user_id", u.ID, "email", domain.MaskEmail(email))
		return true, u.Username, nil
	case err != nil:
		return false, "", err
	}

	if in.ResetPassword || !u.HasPassword() {
		if err := domain.ValidatePassword("password", in.Password, u.Email, u.Username); err != nil {
			return false, "", err
		}
		hash, err := s.hasher.Hash(in.Password)
		if err != nil {
			return false, "", err
		}
		if err := s.repo.SetPassword(ctx, u.ID, hash, now); err != nil {
			return false, "", err
		}
	}
	if err := s.repo.SetPlatformAdmin(ctx, u.ID, true, now); err != nil {
		return false, "", err
	}
	s.logger().InfoContext(ctx, "platform admin atualizado", "user_id", u.ID, "email", domain.MaskEmail(u.Email), "senha_trocada", in.ResetPassword)
	return false, u.Username, nil
}
