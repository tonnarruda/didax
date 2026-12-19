package live

import (
	"context"
	"fmt"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	domain "github.com/tonnarruda/didax/backend/internal/domain/live"
	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
)

// Report é o relatório da partida (QZ-40).
type Report struct {
	SessionID  string
	QuizID     string
	Title      string
	Mode       domain.Mode
	ClassID    string
	CreatedAt  time.Time
	FinishedAt *time.Time
	Questions  []ReportQuestion
	Players    []ReportPlayer
	Teams      []domain.TeamStanding
}

// ReportQuestion é o resultado de uma pergunta.
type ReportQuestion struct {
	Index        int
	Type         quiz.QuestionType
	Prompt       string
	Choices      []string
	Correct      int
	Distribution []int
	Answered     int
	// CorrectRate é a fração dos que responderam que acertaram; -1 em enquete.
	CorrectRate float64
	SkillCodes  []string
}

// ReportPlayer é o resultado de um jogador.
type ReportPlayer struct {
	Position  int
	PlayerID  string
	Nickname  string
	StudentID string
	Team      int
	Status    domain.PlayerStatus
	Score     int
	Correct   int
	Answered  int
	// AvgMs é o tempo médio das respostas.
	AvgMs int64
}

// Report monta o relatório. Só depois do fim: no meio da partida o placar
// ainda muda.
func (s *Service) Report(ctx context.Context, actor lessonplan.Actor, sessionID string) (*Report, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	sess, err := s.repo.FindSession(ctx, actor.TenantID, sessionID)
	if err != nil {
		return nil, err
	}
	if !access.AllowsOn(actor, access.Quiz, access.View, sess.OwnerID) {
		return nil, lessonplan.NotFound("partida não encontrada")
	}
	if sess.Open() {
		return nil, lessonplan.Conflict("o relatório sai quando a partida termina")
	}
	players, err := s.repo.ListPlayers(ctx, sess.TenantID, sess.ID)
	if err != nil {
		return nil, err
	}
	answers, err := s.repo.ListAnswers(ctx, sess.TenantID, sess.ID, -1)
	if err != nil {
		return nil, err
	}
	out := &Report{
		SessionID: sess.ID, QuizID: sess.QuizID, Title: sess.Title, Mode: sess.Mode,
		ClassID: sess.ClassID, CreatedAt: sess.CreatedAt, FinishedAt: sess.FinishedAt,
	}
	for i, q := range sess.Questions {
		if i > sess.Current {
			break // encerrada antes desta pergunta
		}
		rq := ReportQuestion{Index: i, Type: q.Type, Prompt: q.Prompt, Choices: q.Choices,
			Correct: q.Correct, Distribution: make([]int, len(q.Choices)), CorrectRate: -1, SkillCodes: q.SkillCodes}
		hits := 0
		for _, a := range answers {
			if a.Question != i {
				continue
			}
			rq.Answered++
			if a.Choice >= 0 && a.Choice < len(rq.Distribution) {
				rq.Distribution[a.Choice]++
			}
			if a.Correct {
				hits++
			}
		}
		if q.Type != quiz.TypePoll && rq.Answered > 0 {
			rq.CorrectRate = float64(hits) / float64(rq.Answered)
		}
		out.Questions = append(out.Questions, rq)
	}
	byPlayer := map[string][]domain.Answer{}
	for _, a := range answers {
		byPlayer[a.PlayerID] = append(byPlayer[a.PlayerID], a)
	}
	anon := 0
	for i, p := range domain.Rank(sess.Mode, players) {
		nick := p.Nickname
		if nick == "" { // anonimizado pela retenção (QZ-42)
			anon++
			nick = fmt.Sprintf("Jogador %d", anon)
		}
		rp := ReportPlayer{Position: i + 1, PlayerID: p.ID, Nickname: nick, StudentID: p.StudentID,
			Team: p.Team, Status: p.Status, Score: p.Score, Correct: p.Correct}
		var total int64
		for _, a := range byPlayer[p.ID] {
			rp.Answered++
			total += a.ElapsedMs
		}
		if rp.Answered > 0 {
			rp.AvgMs = total / int64(rp.Answered)
		}
		if !sess.Scored() {
			rp.Position, rp.Score = 0, 0
		}
		out.Players = append(out.Players, rp)
	}
	if sess.Mode == domain.ModeTeams {
		out.Teams = sess.RankTeams(players)
	}
	return out, nil
}
