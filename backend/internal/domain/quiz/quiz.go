// Package quiz é o quiz ao vivo da escola.
package quiz

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// TypeQuiz é múltipla escolha.
	TypeQuiz = "quiz"
	// SessionLobby é a sala esperando a turma.
	SessionLobby = "lobby"
	// SessionLive é a pergunta no telão.
	SessionLive = "live"
	// SessionDone é a partida encerrada.
	SessionDone = "done"
)

// Question é uma pergunta do quiz.
type Question struct {
	ID        string   `json:"id"`
	Type      string   `json:"type"`
	Prompt    string   `json:"prompt"`
	Choices   []string `json:"choices"`
	Correct   int      `json:"correct"`
	TimeLimit int      `json:"time_limit"`
	ImageID   string   `json:"image_id,omitempty"`
}

// Quiz é o documento editável.
type Quiz struct {
	ID        string     `json:"id"`
	TenantID  string     `json:"tenant_id"`
	OwnerID   string     `json:"owner_id"`
	Title     string     `json:"title"`
	Subject   string     `json:"subject"`
	Grade     string     `json:"grade"`
	Questions []Question `json:"questions"`
	Version   int        `json:"version"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// Player é quem entrou na sala.
type Player struct {
	ID     string `json:"id"`
	UserID string `json:"user_id,omitempty"`
	Name   string `json:"name"`
	Score  int    `json:"score"`
}

// Answer é a resposta de um jogador.
type Answer struct {
	PlayerID string `json:"player_id"`
	Choice   int    `json:"choice"`
}

// Session é a partida ao vivo.
type Session struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	QuizID    string    `json:"quiz_id"`
	HostID    string    `json:"host_id"`
	Code      string    `json:"code"`
	Status    string    `json:"status"`
	Index     int       `json:"index"`
	Questions []Question `json:"questions"`
	Players   []Player  `json:"players"`
	Answers   []Answer  `json:"answers"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// New cria o quiz em rascunho.
func New(id, tenantID, ownerID, title string, now time.Time) (*Quiz, error) {
	title = strings.TrimSpace(title)
	if title == "" || utf8.RuneCountInString(title) > 120 {
		return nil, errors.New("título do quiz inválido")
	}
	return &Quiz{ID: id, TenantID: tenantID, OwnerID: ownerID, Title: title, Questions: []Question{}, Version: 1, CreatedAt: now, UpdatedAt: now}, nil
}

// Ready diz se a sala pode abrir.
func (q Quiz) Ready() bool {
	if len(q.Questions) == 0 {
		return false
	}
	for _, item := range q.Questions {
		if strings.TrimSpace(item.Prompt) == "" || len(item.Choices) < 2 || item.Correct < 0 || item.Correct >= len(item.Choices) {
			return false
		}
	}
	return q.DeletedAt == nil
}

// Trash manda o quiz para a lixeira.
func (q *Quiz) Trash(now time.Time) {
	q.DeletedAt = &now
	q.UpdatedAt = now
}

// Restore tira o quiz da lixeira.
func (q *Quiz) Restore(now time.Time) {
	q.DeletedAt = nil
	q.UpdatedAt = now
}

// OpenSession abre a sala com o código.
func OpenSession(id string, item Quiz, code string, now time.Time) (*Session, error) {
	if !item.Ready() {
		return nil, errors.New("quiz ainda não está pronto")
	}
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "" {
		return nil, errors.New("código da sala é obrigatório")
	}
	return &Session{
		ID: id, TenantID: item.TenantID, QuizID: item.ID, HostID: item.OwnerID, Code: code,
		Status: SessionLobby, Questions: item.Questions, Players: []Player{}, Answers: []Answer{},
		CreatedAt: now, UpdatedAt: now,
	}, nil
}

// Join coloca o jogador na sala.
func (s *Session) Join(playerID, name string, now time.Time) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("nome do jogador é obrigatório")
	}
	if s.Status == SessionDone {
		return errors.New("partida encerrada")
	}
	for _, player := range s.Players {
		if player.ID == playerID {
			return nil
		}
	}
	s.Players = append(s.Players, Player{ID: playerID, Name: name})
	s.UpdatedAt = now
	return nil
}

// Start abre a primeira pergunta.
func (s *Session) Start(now time.Time) error {
	if s.Status != SessionLobby {
		return errors.New("a sala já começou")
	}
	s.Status = SessionLive
	s.Index = 0
	s.UpdatedAt = now
	return nil
}

// Answer grava a escolha e soma ponto se acertar.
func (s *Session) Answer(playerID string, choice int, now time.Time) error {
	if s.Status != SessionLive {
		return errors.New("a pergunta ainda não abriu")
	}
	if s.Index < 0 || s.Index >= len(s.Questions) {
		return errors.New("pergunta inválida")
	}
	for _, item := range s.Answers {
		if item.PlayerID == playerID {
			return errors.New("jogador já respondeu")
		}
	}
	s.Answers = append(s.Answers, Answer{PlayerID: playerID, Choice: choice})
	if choice == s.Questions[s.Index].Correct {
		for i := range s.Players {
			if s.Players[i].ID == playerID {
				s.Players[i].Score++
			}
		}
	}
	s.UpdatedAt = now
	return nil
}

// Next avança a pergunta ou encerra.
func (s *Session) Next(now time.Time) {
	if s.Index+1 >= len(s.Questions) {
		s.Status = SessionDone
	} else {
		s.Index++
		s.Answers = []Answer{}
	}
	s.UpdatedAt = now
}

// End encerra a partida.
func (s *Session) End(now time.Time) {
	s.Status = SessionDone
	s.UpdatedAt = now
}

// Score devolve o placar do jogador.
func (s Session) Score(playerID string) int {
	for _, player := range s.Players {
		if player.ID == playerID {
			return player.Score
		}
	}
	return 0
}
