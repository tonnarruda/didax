package live

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// SessionSchool devolve a escola da partida, para a API conferir o módulo
// Engajamento nas rotas do jogador, que não têm sessão da escola (SPEC-022
// MD-14).
func (s *Service) SessionSchool(ctx context.Context, sessionID string) (string, error) {
	sess, err := s.repo.FindSessionByID(ctx, sessionID)
	if err != nil {
		return "", err
	}
	return sess.TenantID, nil
}

// CodeSchool devolve a escola da sala aberta com o código. ErrSessionNotFound
// quando não há sala: quem chama deixa o Join responder.
func (s *Service) CodeSchool(ctx context.Context, code string) (string, error) {
	code = digitsOnly(code)
	if len(code) != 6 {
		return "", ErrSessionNotFound
	}
	sess, err := s.repo.FindOpenSessionByCode(ctx, code)
	if isNotFound(err) {
		return "", ErrSessionNotFound
	}
	if err != nil {
		return "", err
	}
	return sess.TenantID, nil
}

// EndSchoolSessions encerra todas as partidas abertas da escola: o módulo
// Engajamento foi desligado (MD-14). Quem joga recebe o estado encerrado pelo
// stream. Devolve quantas encerrou.
func (s *Service) EndSchoolSessions(ctx context.Context, tenantID string) (int, error) {
	open, err := s.repo.ListOpenSessions(ctx, tenantID)
	if err != nil {
		return 0, err
	}
	ended := 0
	for _, sess := range open {
		for range maxRetries {
			if !sess.Open() {
				break
			}
			prev := sess.Version
			sess.Expire(s.clock.Now())
			err = s.repo.UpdateSession(ctx, sess, prev)
			if isCode(err, lessonplan.CodeVersionConflict) {
				if sess, err = s.repo.FindSession(ctx, tenantID, sess.ID); err != nil {
					return ended, err
				}
				continue
			}
			if err != nil {
				return ended, err
			}
			ended++
			s.invalidate(sess.ID)
			s.broker.Publish(sess.ID)
			break
		}
	}
	return ended, nil
}
