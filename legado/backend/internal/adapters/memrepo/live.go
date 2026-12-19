package memrepo

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/live"
	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
)

// liveMem guarda partidas, jogadores e respostas com trava própria.
type liveMem struct {
	mu       sync.Mutex
	sessions map[string]*live.Session // por ID
	players  map[string]*live.Player  // por ID
	answers  map[string]live.Answer   // por sessão|pergunta|jogador
}

func newLiveMem() *liveMem {
	return &liveMem{sessions: map[string]*live.Session{}, players: map[string]*live.Player{}, answers: map[string]live.Answer{}}
}

func cloneSession(s *live.Session) *live.Session {
	out := *s
	out.Questions = make([]quiz.Question, len(s.Questions))
	for i, q := range s.Questions {
		q.Choices = append([]string(nil), q.Choices...)
		q.SkillCodes = append([]string(nil), q.SkillCodes...)
		out.Questions[i] = q
	}
	out.TeamScores = append([]float64(nil), s.TeamScores...)
	if s.FinishedAt != nil {
		t := *s.FinishedAt
		out.FinishedAt = &t
	}
	return &out
}

func clonePlayer(p *live.Player) *live.Player { cp := *p; return &cp }

func answerKey(a live.Answer) string {
	return fmt.Sprintf("%s|%d|%s", a.SessionID, a.Question, a.PlayerID)
}

// InsertSession grava a sala; código ocupado por sala aberta é conflito.
func (r *Repo) InsertSession(_ context.Context, s *live.Session) error {
	m := r.live
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.sessions[s.ID]; ok {
		return lessonplan.Conflict("partida já existe")
	}
	for _, cur := range m.sessions {
		if cur.Open() && cur.Code == s.Code {
			return lessonplan.Conflict("código em uso")
		}
	}
	m.sessions[s.ID] = cloneSession(s)
	return nil
}

// UpdateSession grava a partida se a versão ainda é prevVersion.
func (r *Repo) UpdateSession(_ context.Context, s *live.Session, prevVersion int) error {
	m := r.live
	m.mu.Lock()
	defer m.mu.Unlock()
	cur, ok := m.sessions[s.ID]
	if !ok || cur.TenantID != s.TenantID {
		return lessonplan.NotFound("partida não encontrada")
	}
	if cur.Version != prevVersion {
		return &lessonplan.Error{Code: lessonplan.CodeVersionConflict, Message: "a partida mudou: tente de novo"}
	}
	m.sessions[s.ID] = cloneSession(s)
	return nil
}

// FindSession busca a partida da escola.
func (r *Repo) FindSession(_ context.Context, tenantID, id string) (*live.Session, error) {
	m := r.live
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[id]
	if !ok || s.TenantID != tenantID {
		return nil, lessonplan.NotFound("partida não encontrada")
	}
	return cloneSession(s), nil
}

// FindSessionByID busca a partida sem a escola.
func (r *Repo) FindSessionByID(_ context.Context, id string) (*live.Session, error) {
	m := r.live
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[id]
	if !ok {
		return nil, lessonplan.NotFound("partida não encontrada")
	}
	return cloneSession(s), nil
}

// FindOpenSessionByCode busca a sala aberta com o código.
func (r *Repo) FindOpenSessionByCode(_ context.Context, code string) (*live.Session, error) {
	m := r.live
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range m.sessions {
		if s.Open() && s.Code == code {
			return cloneSession(s), nil
		}
	}
	return nil, lessonplan.NotFound("sala não encontrada")
}

// ListOpenSessions lista as partidas abertas da escola (SPEC-022 MD-14).
func (r *Repo) ListOpenSessions(_ context.Context, tenantID string) ([]*live.Session, error) {
	m := r.live
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]*live.Session, 0)
	for _, s := range m.sessions {
		if s.TenantID == tenantID && s.Open() {
			out = append(out, cloneSession(s))
		}
	}
	return out, nil
}

// FindOpenSessionByQuiz devolve a sala aberta do quiz.
func (r *Repo) FindOpenSessionByQuiz(_ context.Context, tenantID, quizID string) (*live.Session, error) {
	m := r.live
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range m.sessions {
		if s.TenantID == tenantID && s.QuizID == quizID && s.Open() {
			return cloneSession(s), nil
		}
	}
	return nil, lessonplan.NotFound("sem sala aberta")
}

// ListSessionsByQuiz lista as partidas do quiz, a mais recente primeiro.
func (r *Repo) ListSessionsByQuiz(_ context.Context, tenantID, quizID string) ([]*live.Session, error) {
	m := r.live
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]*live.Session, 0)
	for _, s := range m.sessions {
		if s.TenantID == tenantID && s.QuizID == quizID {
			out = append(out, cloneSession(s))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

// InsertPlayer grava o jogador; apelido repetido na partida é conflito.
func (r *Repo) InsertPlayer(_ context.Context, p *live.Player) error {
	m := r.live
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, cur := range m.players {
		if cur.SessionID == p.SessionID && cur.NicknameKey == p.NicknameKey {
			return lessonplan.Conflict("apelido em uso")
		}
	}
	m.players[p.ID] = clonePlayer(p)
	return nil
}

// UpdatePlayers grava os jogadores.
func (r *Repo) UpdatePlayers(_ context.Context, players []*live.Player) error {
	m := r.live
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, p := range players {
		cur, ok := m.players[p.ID]
		if !ok || cur.TenantID != p.TenantID {
			return lessonplan.NotFound("jogador não encontrado")
		}
		m.players[p.ID] = clonePlayer(p)
	}
	return nil
}

// ListPlayers lista os jogadores na ordem de entrada.
func (r *Repo) ListPlayers(_ context.Context, tenantID, sessionID string) ([]*live.Player, error) {
	m := r.live
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]*live.Player, 0)
	for _, p := range m.players {
		if p.TenantID == tenantID && p.SessionID == sessionID {
			out = append(out, clonePlayer(p))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].JoinedAt.Equal(out[j].JoinedAt) {
			return out[i].JoinedAt.Before(out[j].JoinedAt)
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func (r *Repo) findPlayer(tenantID, sessionID string, match func(*live.Player) bool) (*live.Player, error) {
	m := r.live
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, p := range m.players {
		if p.TenantID == tenantID && p.SessionID == sessionID && match(p) {
			return clonePlayer(p), nil
		}
	}
	return nil, lessonplan.NotFound("jogador não encontrado")
}

// FindPlayerByToken busca o jogador pelo hash do token.
func (r *Repo) FindPlayerByToken(_ context.Context, tenantID, sessionID, tokenHash string) (*live.Player, error) {
	return r.findPlayer(tenantID, sessionID, func(p *live.Player) bool { return tokenHash != "" && p.TokenHash == tokenHash })
}

// FindPlayerByStudent busca o jogador ligado ao aluno.
func (r *Repo) FindPlayerByStudent(_ context.Context, tenantID, sessionID, studentID string) (*live.Player, error) {
	return r.findPlayer(tenantID, sessionID, func(p *live.Player) bool { return studentID != "" && p.StudentID == studentID })
}

// InsertAnswer grava a primeira resposta do jogador à pergunta.
func (r *Repo) InsertAnswer(_ context.Context, a live.Answer) (live.Answer, bool, error) {
	m := r.live
	m.mu.Lock()
	defer m.mu.Unlock()
	key := answerKey(a)
	if cur, ok := m.answers[key]; ok {
		return cur, false, nil
	}
	m.answers[key] = a
	return a, true, nil
}

// DeleteAnswer apaga uma resposta (a que chegou depois da revelação).
func (r *Repo) DeleteAnswer(_ context.Context, a live.Answer) error {
	m := r.live
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.answers, answerKey(a))
	return nil
}

// UpdateAnswers grava a pontuação final das respostas.
func (r *Repo) UpdateAnswers(_ context.Context, answers []live.Answer) error {
	m := r.live
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, a := range answers {
		if _, ok := m.answers[answerKey(a)]; ok {
			m.answers[answerKey(a)] = a
		}
	}
	return nil
}

// ListAnswers lista as respostas; question < 0 = todas.
func (r *Repo) ListAnswers(_ context.Context, tenantID, sessionID string, question int) ([]live.Answer, error) {
	m := r.live
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]live.Answer, 0)
	for _, a := range m.answers {
		if a.TenantID == tenantID && a.SessionID == sessionID && (question < 0 || a.Question == question) {
			out = append(out, a)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Question != out[j].Question {
			return out[i].Question < out[j].Question
		}
		return out[i].At.Before(out[j].At)
	})
	return out, nil
}

// PurgeAnonymous anonimiza os jogadores sem conta das partidas antigas.
func (r *Repo) PurgeAnonymous(_ context.Context, before time.Time) (int, error) {
	m := r.live
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, s := range m.sessions {
		if s.FinishedAt == nil || !s.FinishedAt.Before(before) {
			continue
		}
		for id, p := range m.players {
			if p.SessionID != s.ID || p.StudentID != "" || p.Nickname == "" {
				continue
			}
			for key, a := range m.answers {
				if a.PlayerID == id {
					delete(m.answers, key)
				}
			}
			// A chave continua única na partida (índice do Mongo).
			p.Nickname, p.NicknameKey, p.TokenHash = "", "~"+p.ID, ""
			n++
		}
	}
	return n, nil
}
