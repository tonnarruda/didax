// Package live contém as regras da partida do quiz ao vivo (SPEC-020 QZ-20 a
// QZ-33): sala, jogadores, ciclo da partida, pontuação e modos. Sem I/O: o
// app/live carrega, aplica e grava.
//
// Princípios que este pacote garante:
//   - o servidor é o relógio: os instantes chegam como parâmetro, vindos do
//     relógio do servidor, nunca do jogador;
//   - o gabarito não sai antes da hora: PublicQuestion não tem a correta, e
//     só a visão de revelação a mostra.
package live

import (
	"math"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
)

// Mode é o modo da partida (QZ-30 a QZ-33).
type Mode string

const (
	ModeClassic  Mode = "classic"
	ModeTeams    Mode = "teams"
	ModeNoPoints Mode = "no_points"
	ModeSurvival Mode = "survival"
)

// State é a etapa da partida (QZ-24).
type State string

const (
	StateLobby       State = "lobby"
	StateQuestion    State = "question"
	StateReveal      State = "reveal"
	StateLeaderboard State = "leaderboard"
	StatePodium      State = "podium"
	StateFinished    State = "finished"
)

// Limites e prazos.
const (
	MaxPlayers  = 200
	MinNickname = 2
	MaxNickname = 20
	MinTeams    = 2
	MaxTeams    = 6
	// Grace é a tolerância de rede para a resposta depois do prazo (QZ-25).
	Grace = time.Second
	// IdleTimeout encerra a partida sem comando do professor (QZ-28).
	IdleTimeout = 2 * time.Hour
	// AnonymousRetention é quanto tempo o apelido e as respostas dos
	// anônimos ficam depois do fim (QZ-42).
	AnonymousRetention = 30 * 24 * time.Hour
	// TopLeaderboard é quantos aparecem no placar entre perguntas (QZ-24).
	TopLeaderboard = 5
)

// TeamNames e TeamColors são os times do Didax, nesta ordem (QZ-31).
var (
	TeamNames  = []string{"Coruja", "Raposa", "Tucano", "Onça", "Lobo", "Arara"}
	TeamColors = []string{"#2563EB", "#EA580C", "#16A34A", "#CA8A04", "#7C3AED", "#DB2777"}
)

// Session é a partida.
type Session struct {
	ID             string
	TenantID       string
	QuizID         string
	OwnerID        string
	Title          string
	Code           string
	Mode           Mode
	Teams          int
	ClassID        string
	AllowAnonymous bool
	// Questions é a cópia congelada do quiz ao abrir a sala (QZ-20).
	Questions []quiz.Question
	State     State
	// Current é a pergunta em curso (0 em diante); -1 no lobby.
	Current           int
	QuestionStartedAt time.Time
	Deadline          time.Time
	// TeamScores acumula os pontos de cada time (modo Times).
	TeamScores []float64
	// Version cresce a cada mudança de estado: é o token do lock otimista e
	// o que o stream compara para saber se há novidade.
	Version       int
	LastCommandAt time.Time
	CreatedAt     time.Time
	FinishedAt    *time.Time
}

// PlayerStatus é a situação do jogador.
type PlayerStatus string

const (
	PlayerActive     PlayerStatus = "active"
	PlayerEliminated PlayerStatus = "eliminated"
	PlayerKicked     PlayerStatus = "kicked"
)

// Player é um jogador da partida.
type Player struct {
	ID          string
	SessionID   string
	TenantID    string
	Nickname    string
	NicknameKey string
	// StudentID é o aluno com conta; vazio = anônimo.
	StudentID string
	TokenHash string
	Team      int
	Status    PlayerStatus
	// EliminatedAt é a pergunta em que saiu (Sobrevivência); -1 = não saiu.
	EliminatedAt int
	Score        int
	Streak       int
	Correct      int
	// CorrectMs soma o tempo dos acertos: primeiro critério de desempate.
	CorrectMs int64
	JoinedAt  time.Time
}

// Answer é a resposta de um jogador a uma pergunta.
type Answer struct {
	SessionID string
	TenantID  string
	PlayerID  string
	Question  int
	Choice    int
	Correct   bool
	ElapsedMs int64
	// Points é a pontuação final da resposta, sequência incluída; definida
	// na revelação.
	Points int
	At     time.Time
}

// Options são as escolhas do professor ao abrir a sala (QZ-20).
type Options struct {
	Mode           Mode
	Teams          int
	ClassID        string
	AllowAnonymous *bool
}

// NewSession abre a sala. O quiz precisa estar pronto para jogar.
func NewSession(id, code string, q *quiz.Quiz, opt Options, now time.Time) (*Session, error) {
	if problems := q.ReadyToPlay(); len(problems) > 0 {
		return nil, lessonplan.Invalid("o quiz ainda não está pronto para jogar",
			lessonplan.FieldError{Field: "quiz", Reason: "not_ready"})
	}
	switch opt.Mode {
	case ModeClassic, ModeNoPoints, ModeSurvival:
		opt.Teams = 0
	case ModeTeams:
		if opt.Teams == 0 {
			opt.Teams = 2
		}
		if opt.Teams < MinTeams || opt.Teams > MaxTeams {
			return nil, lessonplan.Invalid("escolha de 2 a 6 times",
				lessonplan.FieldError{Field: "teams", Reason: "between_2_and_6"})
		}
	default:
		return nil, lessonplan.Invalid("modo de partida inválido",
			lessonplan.FieldError{Field: "mode", Reason: "invalid"})
	}
	// Anônimos: padrão ligado sem turma e desligado com turma (QZ-20).
	anon := opt.ClassID == ""
	if opt.AllowAnonymous != nil {
		anon = *opt.AllowAnonymous
	}
	questions := make([]quiz.Question, len(q.Questions))
	for i, item := range q.Questions {
		item.Choices = append([]string(nil), item.Choices...)
		item.SkillCodes = append([]string(nil), item.SkillCodes...)
		questions[i] = item
	}
	return &Session{
		ID: id, TenantID: q.TenantID, QuizID: q.ID, OwnerID: q.OwnerID, Title: q.Title,
		Code: code, Mode: opt.Mode, Teams: opt.Teams, ClassID: opt.ClassID,
		AllowAnonymous: anon, Questions: questions, State: StateLobby, Current: -1,
		TeamScores: make([]float64, opt.Teams), Version: 1,
		LastCommandAt: now, CreatedAt: now,
	}, nil
}

// Open diz se a partida ainda ocupa o código (QZ-20, QZ-28).
func (s *Session) Open() bool { return s.State != StatePodium && s.State != StateFinished }

// Scored diz se o modo tem pontos e placar.
func (s *Session) Scored() bool { return s.Mode != ModeNoPoints }

// Question devolve a pergunta em curso; ok false fora de uma pergunta.
func (s *Session) Question() (quiz.Question, bool) {
	if s.Current < 0 || s.Current >= len(s.Questions) {
		return quiz.Question{}, false
	}
	return s.Questions[s.Current], true
}

// Expired diz se a partida passou de IdleTimeout sem comando (QZ-28).
func (s *Session) Expired(now time.Time) bool {
	return s.Open() && now.Sub(s.LastCommandAt) >= IdleTimeout
}

// Expire encerra a partida parada há mais de IdleTimeout.
func (s *Session) Expire(now time.Time) {
	s.State = StateFinished
	s.FinishedAt = &now
	s.Version++
}

// Start abre a primeira pergunta.
func (s *Session) Start(now time.Time, players int) error {
	if s.State != StateLobby {
		return lessonplan.Conflict("a partida já começou")
	}
	if players == 0 {
		return lessonplan.Conflict("espere ao menos um jogador entrar")
	}
	s.openQuestion(0, now)
	return nil
}

func (s *Session) openQuestion(i int, now time.Time) {
	s.Current = i
	s.State = StateQuestion
	s.QuestionStartedAt = now
	s.Deadline = now.Add(time.Duration(s.Questions[i].TimeLimit) * time.Second)
	s.LastCommandAt = now
	s.Version++
}

// AcceptsAnswer diz se uma resposta à pergunta i, chegando em at, vale
// (QZ-25): pergunta aberta, dentro do prazo mais a tolerância.
func (s *Session) AcceptsAnswer(i int, at time.Time) error {
	if s.State != StateQuestion || s.Current != i {
		return questionClosed()
	}
	if at.After(s.Deadline.Add(Grace)) {
		return questionClosed()
	}
	return nil
}

func questionClosed() error {
	return &lessonplan.Error{Code: lessonplan.CodeConflict, Message: "o tempo desta pergunta acabou"}
}

// RevealDue diz se a pergunta em curso já deve fechar: prazo vencido ou
// todos os jogadores ativos responderam (QZ-24).
func (s *Session) RevealDue(now time.Time, active, answered int) bool {
	if s.State != StateQuestion {
		return false
	}
	return !now.Before(s.Deadline.Add(Grace)) || (active > 0 && answered >= active)
}

// Next avança depois da revelação ou do placar (QZ-24). survivors é quantos
// seguem ativos (Sobrevivência).
func (s *Session) Next(now time.Time, survivors int) error {
	switch s.State {
	// Desde 07/12/2026 a revelação já mostra o placar (top 5): um clique só
	// leva à próxima pergunta. StateLeaderboard segue aceito para partidas
	// abertas antes da mudança.
	case StateReveal, StateLeaderboard:
		return s.advance(now, survivors)
	case StateQuestion:
		return lessonplan.Conflict("revele a resposta antes de avançar")
	case StateLobby:
		return lessonplan.Conflict("a partida ainda não começou")
	default:
		return lessonplan.Conflict("a partida já terminou")
	}
}

func (s *Session) advance(now time.Time, survivors int) error {
	last := s.Current >= len(s.Questions)-1
	if last || (s.Mode == ModeSurvival && survivors <= 1) {
		s.toPodium(now)
		return nil
	}
	s.openQuestion(s.Current+1, now)
	return nil
}

// End leva ao pódio de qualquer etapa aberta (QZ-24).
func (s *Session) End(now time.Time) error {
	if !s.Open() {
		return lessonplan.Conflict("a partida já terminou")
	}
	s.toPodium(now)
	return nil
}

func (s *Session) toPodium(now time.Time) {
	s.State = StatePodium
	s.FinishedAt = &now
	s.LastCommandAt = now
	s.Version++
}

// SetAnonymous liga ou desliga a entrada sem conta, só no lobby: o professor
// decide no telão, antes de começar (QZ-20, 07/12/2026).
func (s *Session) SetAnonymous(on bool, now time.Time) error {
	if s.State != StateLobby {
		return lessonplan.Conflict("só dá para mudar quem entra antes de começar")
	}
	s.AllowAnonymous = on
	s.Touch(now)
	return nil
}

// Close fecha o pódio (QZ-24).
func (s *Session) Close(now time.Time) error {
	if s.State != StatePodium {
		return lessonplan.Conflict("só se fecha a partida no pódio")
	}
	s.State = StateFinished
	s.LastCommandAt = now
	s.Version++
	return nil
}

// Touch registra um comando do professor sem mudar a etapa (mover jogador,
// remover jogador): adia a expiração e avisa o stream.
func (s *Session) Touch(now time.Time) {
	s.LastCommandAt = now
	s.Version++
}

// NormalizeNickname apara o apelido e devolve a chave de comparação: sem
// caixa, sem acento e sem espaços repetidos (QZ-22).
func NormalizeNickname(raw string) (nick, key string, err error) {
	nick = strings.Join(strings.Fields(raw), " ")
	n := utf8.RuneCountInString(nick)
	if n < MinNickname || n > MaxNickname {
		return "", "", lessonplan.Invalid("o apelido precisa ter de 2 a 20 caracteres",
			lessonplan.FieldError{Field: "nickname", Reason: "between_2_and_20"})
	}
	for _, r := range nick {
		if unicode.IsControl(r) {
			return "", "", lessonplan.Invalid("apelido inválido",
				lessonplan.FieldError{Field: "nickname", Reason: "invalid"})
		}
	}
	var b strings.Builder
	for _, r := range norm.NFD.String(strings.ToLower(nick)) {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		b.WriteRune(r)
	}
	return nick, b.String(), nil
}

// FirstName é o apelido padrão do aluno com conta (QZ-22).
func FirstName(name string) string {
	f := strings.Fields(name)
	if len(f) == 0 {
		return ""
	}
	r := []rune(f[0])
	if len(r) > MaxNickname {
		r = r[:MaxNickname]
	}
	return string(r)
}

// AssignTeam escolhe o time com menos jogadores ativos; no empate, o primeiro
// (QZ-31). counts tem um item por time.
func AssignTeam(counts []int) int {
	best := 0
	for i, c := range counts {
		if c < counts[best] {
			best = i
		}
	}
	return best
}

// BasePoints é a pontuação de um acerto (QZ-26): 1000 × (1 − 0,5 × t/T), no
// mínimo 500 (quem acerta dentro da tolerância não fica abaixo disso).
func BasePoints(elapsed time.Duration, limitSeconds int) int {
	limit := time.Duration(limitSeconds) * time.Second
	if limit <= 0 {
		return 500
	}
	ratio := float64(elapsed) / float64(limit)
	if ratio < 0 {
		ratio = 0
	}
	pts := int(math.Round(1000 * (1 - 0.5*ratio)))
	if pts < 500 {
		pts = 500
	}
	return pts
}

// StreakBonus é o bônus da sequência (QZ-26): o 3º acerto seguido vale +100,
// o 4º +200, e assim por diante até +500.
func StreakBonus(streak int) int {
	if streak < 3 {
		return 0
	}
	return min(100*(streak-2), 500)
}

// Round é o resultado da revelação de uma pergunta.
type Round struct {
	// Answers com Points final; uma por jogador que respondeu.
	Answers []Answer
	// Players com placar, sequência e eliminação atualizados.
	Players []*Player
	// Distribution conta as respostas por alternativa.
	Distribution []int
	// TeamPoints são os pontos de cada time nesta pergunta (modo Times).
	TeamPoints []float64
}

// Reveal fecha a pergunta em curso e pontua (QZ-24, QZ-26, QZ-31, QZ-33).
// players são todos os jogadores da partida; answers, as respostas a esta
// pergunta. Não muda players nem answers: devolve cópias.
func (s *Session) Reveal(now time.Time, players []*Player, answers []Answer) (*Round, error) {
	q, ok := s.Question()
	if !ok || s.State != StateQuestion {
		return nil, lessonplan.Conflict("não há pergunta aberta")
	}
	byPlayer := map[string]Answer{}
	for _, a := range answers {
		if a.Question == s.Current {
			byPlayer[a.PlayerID] = a
		}
	}
	round := &Round{Distribution: make([]int, len(q.Choices)), TeamPoints: make([]float64, s.Teams)}
	poll := q.Type == quiz.TypePoll
	teamSum := make([]float64, s.Teams)
	teamN := make([]int, s.Teams)

	// Sobrevivência: quem errou ou não respondeu sai, a não ser que todos os
	// que estavam vivos saiam juntos (QZ-33).
	wouldSurvive := 0
	for _, p := range players {
		if p.Status != PlayerActive {
			continue
		}
		if a, ok := byPlayer[p.ID]; ok && (poll || a.Correct) {
			wouldSurvive++
		}
	}
	eliminate := s.Mode == ModeSurvival && !poll && wouldSurvive > 0

	for _, orig := range players {
		p := *orig
		a, answered := byPlayer[p.ID]
		if answered && a.Choice >= 0 && a.Choice < len(round.Distribution) {
			round.Distribution[a.Choice]++
		}
		if p.Status == PlayerActive {
			points := 0
			switch {
			case poll:
				// Enquete não pontua nem quebra sequência.
			case answered && a.Correct:
				p.Streak++
				p.Correct++
				p.CorrectMs += a.ElapsedMs
				if s.Scored() {
					points = a.Points + StreakBonus(p.Streak)
				}
			default:
				p.Streak = 0
				if eliminate {
					p.Status = PlayerEliminated
					p.EliminatedAt = s.Current
				}
			}
			p.Score += points
			if answered {
				a.Points = points
				round.Answers = append(round.Answers, a)
			}
			if s.Mode == ModeTeams && p.Team >= 0 && p.Team < s.Teams {
				teamSum[p.Team] += float64(points)
				teamN[p.Team]++
			}
		}
		round.Players = append(round.Players, &p)
	}
	for i := range teamSum {
		if teamN[i] > 0 {
			round.TeamPoints[i] = teamSum[i] / float64(teamN[i])
			s.TeamScores[i] += round.TeamPoints[i]
		}
	}
	s.State = StateReveal
	s.Version++
	return round, nil
}

// Rank ordena os jogadores para placar e pódio (QZ-26, QZ-33): fora os
// removidos; na Sobrevivência, quem saiu depois fica na frente; depois mais
// pontos, menor soma de tempo dos acertos e ordem de entrada.
func Rank(mode Mode, players []*Player) []*Player {
	out := make([]*Player, 0, len(players))
	for _, p := range players {
		if p.Status != PlayerKicked {
			out = append(out, p)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if mode == ModeSurvival {
			ra, rb := survivalRank(a), survivalRank(b)
			if ra != rb {
				return ra > rb
			}
		}
		if a.Score != b.Score {
			return a.Score > b.Score
		}
		if a.CorrectMs != b.CorrectMs {
			return a.CorrectMs < b.CorrectMs
		}
		return a.JoinedAt.Before(b.JoinedAt)
	})
	return out
}

func survivalRank(p *Player) int {
	if p.Status == PlayerActive {
		return math.MaxInt32
	}
	return p.EliminatedAt
}

// TeamStanding é a linha do placar de times.
type TeamStanding struct {
	Team    int
	Name    string
	Color   string
	Score   float64
	Members int
	// Highlight é o jogador com mais pontos do time.
	Highlight string
}

// RankTeams ordena os times pelo acumulado (QZ-31).
func (s *Session) RankTeams(players []*Player) []TeamStanding {
	out := make([]TeamStanding, s.Teams)
	best := make([]*Player, s.Teams)
	for i := range out {
		out[i] = TeamStanding{Team: i, Name: TeamNames[i], Color: TeamColors[i], Score: s.TeamScores[i]}
	}
	for _, p := range players {
		if p.Status == PlayerKicked || p.Team < 0 || p.Team >= s.Teams {
			continue
		}
		out[p.Team].Members++
		if best[p.Team] == nil || p.Score > best[p.Team].Score {
			best[p.Team] = p
		}
	}
	for i, p := range best {
		if p != nil {
			out[i].Highlight = p.Nickname
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	return out
}
