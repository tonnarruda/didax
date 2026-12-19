package ports

import (
	"context"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/live"
)

// LiveRepository persiste partidas, jogadores e respostas (SPEC-020 seção 3).
//
// Duas buscas atravessam escolas por desenho: achar a sala pelo código
// (o aluno anônimo não tem escola) e achar a partida pelo ID para o token de
// jogador. Todo o resto filtra pela escola da partida encontrada.
type LiveRepository interface {
	// InsertSession grava a sala. Código já usado por outra sala aberta
	// devolve lessonplan.CodeConflict: o serviço sorteia outro.
	InsertSession(ctx context.Context, s *live.Session) error
	// UpdateSession grava se a versão no banco ainda é prevVersion; senão
	// lessonplan.CodeVersionConflict.
	UpdateSession(ctx context.Context, s *live.Session, prevVersion int) error
	FindSession(ctx context.Context, tenantID, id string) (*live.Session, error)
	// FindSessionByID busca a partida sem saber a escola (token de jogador).
	FindSessionByID(ctx context.Context, id string) (*live.Session, error)
	// FindOpenSessionByCode busca a sala aberta com o código, de qualquer escola.
	FindOpenSessionByCode(ctx context.Context, code string) (*live.Session, error)
	// FindOpenSessionByQuiz devolve a sala aberta do quiz; NotFound se não há.
	FindOpenSessionByQuiz(ctx context.Context, tenantID, quizID string) (*live.Session, error)
	ListSessionsByQuiz(ctx context.Context, tenantID, quizID string) ([]*live.Session, error)
	// ListOpenSessions lista as partidas abertas da escola (SPEC-022 MD-14).
	ListOpenSessions(ctx context.Context, tenantID string) ([]*live.Session, error)

	// InsertPlayer grava o jogador. Apelido já usado na partida (inclusive
	// por jogador removido) devolve lessonplan.CodeConflict.
	InsertPlayer(ctx context.Context, p *live.Player) error
	UpdatePlayers(ctx context.Context, players []*live.Player) error
	ListPlayers(ctx context.Context, tenantID, sessionID string) ([]*live.Player, error)
	FindPlayerByToken(ctx context.Context, tenantID, sessionID, tokenHash string) (*live.Player, error)
	FindPlayerByStudent(ctx context.Context, tenantID, sessionID, studentID string) (*live.Player, error)

	// InsertAnswer grava a resposta se o jogador ainda não respondeu a
	// pergunta; se já respondeu, devolve a gravada e inserted false (QZ-25).
	InsertAnswer(ctx context.Context, a live.Answer) (stored live.Answer, inserted bool, err error)
	DeleteAnswer(ctx context.Context, a live.Answer) error
	UpdateAnswers(ctx context.Context, answers []live.Answer) error
	// ListAnswers lista as respostas da partida; question < 0 = todas.
	ListAnswers(ctx context.Context, tenantID, sessionID string, question int) ([]live.Answer, error)

	// PurgeAnonymous apaga apelido e respostas dos anônimos das partidas
	// encerradas antes de before, em todas as escolas (QZ-42). Devolve
	// quantos jogadores foram anonimizados.
	PurgeAnonymous(ctx context.Context, before time.Time) (int, error)
}
