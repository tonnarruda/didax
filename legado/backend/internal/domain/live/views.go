package live

import (
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
)

// Visões da partida (QZ-27). Cada uma é tudo o que quem escuta precisa para
// desenhar a tela: o stream manda a visão inteira a cada mudança, então
// reconectar nunca perde nada (princípio 3).

// PublicQuestion é a pergunta como o celular do aluno recebe: sem a correta
// (princípio 2).
type PublicQuestion struct {
	Index     int
	Total     int
	Type      quiz.QuestionType
	Prompt    string
	Choices   []string
	TimeLimit int
	ImageID   string
	StartedAt time.Time
	Deadline  time.Time
}

// Reveal é o que se mostra depois que a pergunta fecha.
type Reveal struct {
	// Correct é a posição da correta; -1 em enquete.
	Correct      int
	Distribution []int
}

// Standing é uma linha de placar.
type Standing struct {
	Position int
	PlayerID string
	Nickname string
	Team     int
	Score    int
	Status   PlayerStatus
}

// PlayerRow é o jogador como o telão o lista.
type PlayerRow struct {
	ID        string
	Nickname  string
	Team      int
	Status    PlayerStatus
	HasAnswer bool
	Student   bool
}

// HostView é a visão do telão do professor.
type HostView struct {
	SessionID      string
	QuizID         string
	Code           string
	Title          string
	Mode           Mode
	State          State
	Version        int
	AllowAnonymous bool
	ClassID        string
	Teams          []TeamStanding
	Players        []PlayerRow
	Question       *PublicQuestion
	// Answered conta as respostas da pergunta em curso.
	Answered int
	Active   int
	Reveal   *Reveal
	// Leaderboard: top 5 no placar, completo no pódio; vazio sem pontos.
	Leaderboard []Standing
	ServerTime  time.Time
}

// PlayerView é a visão do celular de um jogador.
type PlayerView struct {
	SessionID string
	Title     string
	Mode      Mode
	State     State
	Version   int
	Nickname  string
	Team      int
	TeamName  string
	TeamColor string
	Status    PlayerStatus
	Question  *PublicQuestion
	// Answered: o jogador já respondeu a pergunta em curso; MyChoice é a dele.
	Answered bool
	MyChoice int
	// Depois da revelação: acertou, pontos da rodada, placar e posição.
	Reveal      *Reveal
	WasCorrect  *bool
	RoundPoints int
	Score       int
	Position    int
	Players     int
	CorrectSum  int
	// Podium são os 3 primeiros, só no fim (QZ-30).
	Podium     []Standing
	TeamRank   []TeamStanding
	ServerTime time.Time
}

func (s *Session) publicQuestion() *PublicQuestion {
	q, ok := s.Question()
	if !ok || (s.State != StateQuestion && s.State != StateReveal && s.State != StateLeaderboard) {
		return nil
	}
	return &PublicQuestion{
		Index: s.Current, Total: len(s.Questions), Type: q.Type, Prompt: q.Prompt,
		Choices: append([]string(nil), q.Choices...), TimeLimit: q.TimeLimit, ImageID: q.ImageID,
		StartedAt: s.QuestionStartedAt, Deadline: s.Deadline,
	}
}

// revealed diz se a correta da pergunta em curso já pode aparecer.
func (s *Session) revealed() bool {
	return s.State == StateReveal || s.State == StateLeaderboard
}

func (s *Session) reveal(answers []Answer) *Reveal {
	if !s.revealed() {
		return nil
	}
	q, _ := s.Question()
	dist := make([]int, len(q.Choices))
	for _, a := range answers {
		if a.Question == s.Current && a.Choice >= 0 && a.Choice < len(dist) {
			dist[a.Choice]++
		}
	}
	return &Reveal{Correct: q.Correct, Distribution: dist}
}

func standings(ranked []*Player, limit int) []Standing {
	out := make([]Standing, 0, len(ranked))
	for i, p := range ranked {
		if limit > 0 && i >= limit {
			break
		}
		out = append(out, Standing{Position: i + 1, PlayerID: p.ID, Nickname: p.Nickname, Team: p.Team, Score: p.Score, Status: p.Status})
	}
	return out
}

// Host monta a visão do telão. answers são as respostas da pergunta em curso.
func (s *Session) Host(players []*Player, answers []Answer, now time.Time) HostView {
	v := HostView{
		SessionID: s.ID, QuizID: s.QuizID, Code: s.Code, Title: s.Title, Mode: s.Mode, State: s.State,
		Version: s.Version, AllowAnonymous: s.AllowAnonymous, ClassID: s.ClassID,
		Question: s.publicQuestion(), Reveal: s.reveal(answers), ServerTime: now,
		Players: make([]PlayerRow, 0, len(players)), Leaderboard: []Standing{},
	}
	answered := map[string]bool{}
	for _, a := range answers {
		if a.Question == s.Current {
			answered[a.PlayerID] = true
		}
	}
	for _, p := range players {
		if p.Status == PlayerKicked {
			continue
		}
		if p.Status == PlayerActive {
			v.Active++
		}
		v.Players = append(v.Players, PlayerRow{ID: p.ID, Nickname: p.Nickname, Team: p.Team,
			Status: p.Status, HasAnswer: answered[p.ID], Student: p.StudentID != ""})
	}
	v.Answered = len(answered)
	if s.Mode == ModeTeams {
		v.Teams = s.RankTeams(players)
	}
	if s.Scored() {
		switch s.State {
		case StateReveal, StateLeaderboard:
			v.Leaderboard = standings(Rank(s.Mode, players), TopLeaderboard)
		case StatePodium, StateFinished:
			v.Leaderboard = standings(Rank(s.Mode, players), 0)
		}
	}
	return v
}

// ForPlayer monta a visão do celular de me. answers são as respostas da
// pergunta em curso (de todos, para a distribuição na revelação).
func (s *Session) ForPlayer(me *Player, players []*Player, answers []Answer, now time.Time) PlayerView {
	v := PlayerView{
		SessionID: s.ID, Title: s.Title, Mode: s.Mode, State: s.State, Version: s.Version,
		Nickname: me.Nickname, Team: me.Team, Status: me.Status, MyChoice: -1,
		Question: s.publicQuestion(), Reveal: s.reveal(answers), Score: me.Score,
		CorrectSum: me.Correct, ServerTime: now,
	}
	if s.Mode == ModeTeams && me.Team >= 0 && me.Team < len(TeamNames) {
		v.TeamName, v.TeamColor = TeamNames[me.Team], TeamColors[me.Team]
	}
	for _, a := range answers {
		if a.Question == s.Current && a.PlayerID == me.ID {
			v.Answered, v.MyChoice = true, a.Choice
			if v.Reveal != nil {
				ok := a.Correct
				v.WasCorrect = &ok
				v.RoundPoints = a.Points
			}
		}
	}
	if v.Reveal != nil && !v.Answered {
		q, _ := s.Question()
		if q.Type != quiz.TypePoll {
			no := false
			v.WasCorrect = &no
		}
	}
	if s.Scored() {
		ranked := Rank(s.Mode, players)
		v.Players = len(ranked)
		for i, p := range ranked {
			if p.ID == me.ID {
				v.Position = i + 1
			}
		}
		if s.State == StatePodium || s.State == StateFinished {
			v.Podium = standings(ranked, 3)
		}
		if s.Mode == ModeTeams {
			v.TeamRank = s.RankTeams(players)
		}
	}
	return v
}
