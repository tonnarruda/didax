// Package live orquestra a partida do quiz ao vivo (SPEC-020 QZ-20 a QZ-42):
// abrir sala, entrar, responder, comandos do professor, fechamento por prazo,
// visões do stream, relatório e retenção.
package live

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/big"
	"slices"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	domain "github.com/tonnarruda/didax/backend/internal/domain/live"
	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Scheduler agenda uma função para depois. Em produção, time.AfterFunc; nos
// testes, nil (o teste chama AutoAdvance quando quer).
type Scheduler func(d time.Duration, f func())

// Service gerencia partidas.
type Service struct {
	repo     ports.LiveRepository
	quizzes  ports.QuizRepository
	classes  ports.ClassRepository
	clock    sys.Clock
	ids      sys.IDGen
	broker   *Broker
	random   io.Reader
	schedule Scheduler
	log      *slog.Logger
	snaps    *snapshotCache
}

// New monta o serviço. O broker é compartilhado com o stream do httpapi.
func New(repo ports.LiveRepository, quizzes ports.QuizRepository, classes ports.ClassRepository,
	clock sys.Clock, ids sys.IDGen, broker *Broker) *Service {
	return &Service{repo: repo, quizzes: quizzes, classes: classes, clock: clock, ids: ids,
		broker: broker, random: rand.Reader, log: slog.Default(), snaps: newSnapshotCache()}
}

// WithScheduler liga o fechamento automático das perguntas no prazo.
func (s *Service) WithScheduler(f Scheduler) *Service { s.schedule = f; return s }

// WithLogger troca o logger.
func (s *Service) WithLogger(l *slog.Logger) *Service {
	if l != nil {
		s.log = l
	}
	return s
}

// WithRandom troca a fonte de aleatoriedade (testes determinísticos).
func (s *Service) WithRandom(r io.Reader) *Service { s.random = r; return s }

// Broker devolve o broker dos streams.
func (s *Service) Broker() *Broker { return s.broker }

const maxRetries = 5

// ------------------------------------------------------------ abrir a sala --

// Open abre a sala do quiz (QZ-20). Se o quiz já tem sala aberta, devolve a
// existente.
func (s *Service) Open(ctx context.Context, actor lessonplan.Actor, quizID string, opt domain.Options) (*domain.Session, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.Quiz, access.Manage) {
		return nil, lessonplan.Forbidden("apenas professores abrem sala de quiz")
	}
	q, err := s.quizzes.FindQuizByID(ctx, actor.TenantID, strings.TrimSpace(quizID))
	if err != nil {
		return nil, err
	}
	if !access.AllowsOn(actor, access.Quiz, access.Manage, q.OwnerID) {
		return nil, lessonplan.NotFound("quiz não encontrado")
	}
	if q.Trashed() {
		return nil, lessonplan.Conflict("o quiz está na lixeira")
	}
	now := s.clock.Now()
	if cur, err := s.repo.FindOpenSessionByQuiz(ctx, actor.TenantID, q.ID); err == nil {
		if !cur.Expired(now) {
			return cur, nil
		}
		s.expire(ctx, cur)
	} else if !isNotFound(err) {
		return nil, err
	}
	opt.ClassID = strings.TrimSpace(opt.ClassID)
	if opt.ClassID != "" {
		c, err := s.classes.FindClassByID(ctx, actor.TenantID, opt.ClassID)
		if err != nil || !c.IsActive() || !(c.HasTeacher(actor.UserID) || c.CanManage(actor)) {
			return nil, lessonplan.Invalid("escolha uma turma sua", lessonplan.FieldError{Field: "class_id", Reason: "not_found"})
		}
	}
	for range maxRetries {
		code, err := s.newCode()
		if err != nil {
			return nil, lessonplan.Internal("falha ao sortear o código", err)
		}
		sess, err := domain.NewSession(s.ids.NewID("lvs"), code, q, opt, now)
		if err != nil {
			return nil, err
		}
		err = s.repo.InsertSession(ctx, sess)
		if err == nil {
			return sess, nil
		}
		if !isCode(err, lessonplan.CodeConflict) {
			return nil, err
		}
		// Código já usado por outra sala aberta: sorteia outro.
	}
	return nil, lessonplan.Internal("não foi possível sortear um código livre", nil)
}

func (s *Service) newCode() (string, error) {
	n, err := rand.Int(s.random, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// ---------------------------------------------------------------- entrar --

// JoinInput é o pedido de entrada (QZ-22). Actor é o usuário logado, se a
// requisição veio com credencial; nil = sem conta.
type JoinInput struct {
	Code     string
	Nickname string
	Actor    *lessonplan.Actor
}

// JoinResult é o jogador e o token que abre só esta partida.
type JoinResult struct {
	Session *domain.Session
	Player  *domain.Player
	Token   string
}

// ErrSessionNotFound é a sala inexistente ou fechada; o httpapi conta essas
// tentativas por IP, contra varredura de códigos (QZ-22).
var ErrSessionNotFound = lessonplan.NotFound("não achamos uma sala aberta com esse código")

// Join põe o jogador na sala. Aluno com conta que já está na partida volta
// como o mesmo jogador, com token novo.
func (s *Service) Join(ctx context.Context, in JoinInput) (*JoinResult, error) {
	code := digitsOnly(in.Code)
	if len(code) != 6 {
		return nil, ErrSessionNotFound
	}
	sess, err := s.repo.FindOpenSessionByCode(ctx, code)
	if isNotFound(err) {
		return nil, ErrSessionNotFound
	}
	if err != nil {
		return nil, err
	}
	now := s.clock.Now()
	if sess.Expired(now) {
		s.expire(ctx, sess)
		return nil, ErrSessionNotFound
	}
	student := in.Actor != nil && lessonplan.IsStudent(*in.Actor) && in.Actor.TenantID == sess.TenantID
	if sess.ClassID != "" && student && !slices.Contains(in.Actor.ClassIDs, sess.ClassID) {
		return nil, lessonplan.Forbidden("esta partida é de outra turma")
	}
	if !student && !sess.AllowAnonymous {
		return nil, lessonplan.Forbidden("entre com a sua conta de aluno para jogar")
	}
	token, hash, err := s.newToken()
	if err != nil {
		return nil, lessonplan.Internal("falha ao gerar o acesso do jogador", err)
	}
	if student {
		if p, err := s.repo.FindPlayerByStudent(ctx, sess.TenantID, sess.ID, in.Actor.UserID); err == nil {
			if p.Status == domain.PlayerKicked {
				return nil, lessonplan.Forbidden("você foi removido desta partida")
			}
			p.TokenHash = hash
			if err := s.repo.UpdatePlayers(ctx, []*domain.Player{p}); err != nil {
				return nil, err
			}
			return &JoinResult{Session: sess, Player: p, Token: token}, nil
		} else if !isNotFound(err) {
			return nil, err
		}
	}
	if sess.State != domain.StateLobby {
		return nil, lessonplan.Conflict("a partida já começou: peça ao professor para esperar a próxima")
	}
	players, err := s.repo.ListPlayers(ctx, sess.TenantID, sess.ID)
	if err != nil {
		return nil, err
	}
	if len(players) >= domain.MaxPlayers {
		return nil, lessonplan.Conflict("a sala está cheia")
	}
	raw := in.Nickname
	if student && strings.TrimSpace(raw) == "" {
		raw = domain.FirstName(in.Actor.Name)
	}
	nick, key, err := domain.NormalizeNickname(raw)
	if err != nil {
		return nil, err
	}
	p := &domain.Player{
		ID: s.ids.NewID("lvp"), SessionID: sess.ID, TenantID: sess.TenantID,
		TokenHash: hash, Team: -1, Status: domain.PlayerActive, EliminatedAt: -1, JoinedAt: now,
	}
	if student {
		p.StudentID = in.Actor.UserID
	}
	if sess.Mode == domain.ModeTeams {
		p.Team = domain.AssignTeam(teamCounts(sess.Teams, players))
	}
	// Aluno com conta não escolhe apelido: se o primeiro nome já está na
	// partida, ganha um número. Anônimo escolhe outro (409).
	for i := 1; ; i++ {
		p.Nickname, p.NicknameKey = nick, key
		if i > 1 {
			suffix := fmt.Sprintf(" %d", i)
			p.Nickname = truncateRunes(nick, domain.MaxNickname-len(suffix)) + suffix
			_, p.NicknameKey, _ = domain.NormalizeNickname(p.Nickname)
		}
		err = s.repo.InsertPlayer(ctx, p)
		if err == nil {
			break
		}
		if !isCode(err, lessonplan.CodeConflict) {
			return nil, err
		}
		if !student || i >= 20 {
			return nil, lessonplan.Conflict("esse apelido já está na sala: escolha outro")
		}
	}
	s.invalidate(sess.ID)
	s.broker.PublishHost(sess.ID)
	return &JoinResult{Session: sess, Player: p, Token: token}, nil
}

func (s *Service) newToken() (token, hash string, err error) {
	b := make([]byte, 16) // 128 bits (QZ-22)
	if _, err := io.ReadFull(s.random, b); err != nil {
		return "", "", err
	}
	token = base64.RawURLEncoding.EncodeToString(b)
	return token, HashToken(token), nil
}

// HashToken é como o token de jogador fica guardado: só o SHA-256.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func teamCounts(teams int, players []*domain.Player) []int {
	counts := make([]int, teams)
	for _, p := range players {
		if p.Status != domain.PlayerKicked && p.Team >= 0 && p.Team < teams {
			counts[p.Team]++
		}
	}
	return counts
}

// --------------------------------------------------------------- jogador --

// Player autentica o jogador pelo token (X-Didax-Player) e devolve a partida
// e o jogador. Token errado, de outra partida ou de jogador removido: 404 ou
// 403, sem dizer qual.
func (s *Service) Player(ctx context.Context, sessionID, token string) (*domain.Session, *domain.Player, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, nil, lessonplan.NotFound("partida não encontrada")
	}
	sess, err := s.repo.FindSessionByID(ctx, strings.TrimSpace(sessionID))
	if err != nil {
		return nil, nil, err
	}
	p, err := s.repo.FindPlayerByToken(ctx, sess.TenantID, sess.ID, HashToken(token))
	if isNotFound(err) {
		return nil, nil, lessonplan.NotFound("partida não encontrada")
	}
	if err != nil {
		return nil, nil, err
	}
	if p.Status == domain.PlayerKicked {
		return nil, nil, lessonplan.Forbidden("você foi removido desta partida")
	}
	return sess, p, nil
}

// AnswerInput é a resposta do celular (QZ-25).
type AnswerInput struct {
	SessionID string
	Token     string
	Question  int
	Choice    int
}

// Answer grava a resposta do jogador. Repetir devolve a primeira. Se todos os
// ativos responderam, fecha a pergunta (QZ-24).
func (s *Service) Answer(ctx context.Context, in AnswerInput) (*domain.Answer, error) {
	sess, p, err := s.Player(ctx, in.SessionID, in.Token)
	if err != nil {
		return nil, err
	}
	now := s.clock.Now()
	if err := sess.AcceptsAnswer(in.Question, now); err != nil {
		return nil, err
	}
	if p.Status != domain.PlayerActive {
		return nil, lessonplan.Conflict("você saiu da partida e agora só assiste")
	}
	q, _ := sess.Question()
	if in.Choice < 0 || in.Choice >= len(q.Choices) {
		return nil, lessonplan.Invalid("alternativa inválida", lessonplan.FieldError{Field: "choice", Reason: "out_of_range"})
	}
	elapsed := max(now.Sub(sess.QuestionStartedAt), 0)
	a := domain.Answer{
		SessionID: sess.ID, TenantID: sess.TenantID, PlayerID: p.ID, Question: in.Question,
		Choice: in.Choice, ElapsedMs: elapsed.Milliseconds(), At: now,
	}
	a.Correct = q.Type != quiz.TypePoll && in.Choice == q.Correct
	if a.Correct {
		a.Points = domain.BasePoints(elapsed, q.TimeLimit)
	}
	stored, inserted, err := s.repo.InsertAnswer(ctx, a)
	if err != nil {
		return nil, err
	}
	if !inserted {
		return &stored, nil
	}
	// A pergunta pode ter fechado entre a leitura e a gravação: a resposta
	// que chegou depois da revelação não conta (ficaria sem pontuar).
	cur, err := s.repo.FindSession(ctx, sess.TenantID, sess.ID)
	if err != nil {
		return nil, err
	}
	if cur.State != domain.StateQuestion || cur.Current != in.Question {
		_ = s.repo.DeleteAnswer(ctx, a)
		return nil, cur.AcceptsAnswer(in.Question, now)
	}
	s.invalidate(sess.ID)
	s.broker.PublishHost(sess.ID)
	if err := s.revealIfDue(ctx, cur); err != nil {
		s.log.Warn("quiz ao vivo: falha ao fechar a pergunta depois da resposta", "session", sess.ID, "err", err)
	}
	return &stored, nil
}

// ------------------------------------------------------------ professor --

// Action é um comando do professor (QZ-23, QZ-24, QZ-31).
type Action string

const (
	ActionStart  Action = "start"
	ActionReveal Action = "reveal"
	ActionNext   Action = "next"
	ActionEnd    Action = "end"
	ActionClose  Action = "close"
	ActionKick   Action = "kick"
	ActionMove   Action = "move"
	// ActionAnonymous liga ou desliga a entrada sem conta no lobby.
	ActionAnonymous Action = "anonymous"
)

// Command é o comando com seus parâmetros.
type Command struct {
	Action   Action
	PlayerID string
	Team     int
	// Allow é o valor de ActionAnonymous.
	Allow bool
}

// Host carrega a partida que o ator comanda (só o dono).
func (s *Service) Host(ctx context.Context, actor lessonplan.Actor, sessionID string) (*domain.Session, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	sess, err := s.repo.FindSession(ctx, actor.TenantID, strings.TrimSpace(sessionID))
	if err != nil {
		return nil, err
	}
	if !access.AllowsOn(actor, access.Quiz, access.Manage, sess.OwnerID) {
		return nil, lessonplan.NotFound("partida não encontrada")
	}
	return sess, nil
}

// Run executa um comando do professor. Conflito de versão (dois cliques, o
// timer fechando a pergunta ao mesmo tempo) é tentado de novo com o estado
// novo.
func (s *Service) Run(ctx context.Context, actor lessonplan.Actor, sessionID string, cmd Command) (*domain.Session, error) {
	for range maxRetries {
		sess, err := s.Host(ctx, actor, sessionID)
		if err != nil {
			return nil, err
		}
		err = s.apply(ctx, sess, cmd)
		if isCode(err, lessonplan.CodeVersionConflict) {
			continue
		}
		if err != nil {
			return nil, err
		}
		s.invalidate(sess.ID)
		s.broker.Publish(sess.ID)
		return sess, nil
	}
	return nil, &lessonplan.Error{Code: lessonplan.CodeVersionConflict, Message: "a partida mudou: tente de novo"}
}

func (s *Service) apply(ctx context.Context, sess *domain.Session, cmd Command) error {
	now := s.clock.Now()
	prev := sess.Version
	switch cmd.Action {
	case ActionStart:
		players, err := s.repo.ListPlayers(ctx, sess.TenantID, sess.ID)
		if err != nil {
			return err
		}
		if err := sess.Start(now, countStatus(players, domain.PlayerActive)); err != nil {
			return err
		}
		if err := s.repo.UpdateSession(ctx, sess, prev); err != nil {
			return err
		}
		s.armTimer(sess)
		return nil
	case ActionReveal:
		if sess.State != domain.StateQuestion {
			return lessonplan.Conflict("não há pergunta aberta")
		}
		return s.reveal(ctx, sess)
	case ActionNext:
		players, err := s.repo.ListPlayers(ctx, sess.TenantID, sess.ID)
		if err != nil {
			return err
		}
		if err := sess.Next(now, countStatus(players, domain.PlayerActive)); err != nil {
			return err
		}
		if err := s.repo.UpdateSession(ctx, sess, prev); err != nil {
			return err
		}
		if sess.State == domain.StateQuestion {
			s.armTimer(sess)
		}
		return nil
	case ActionEnd:
		if err := sess.End(now); err != nil {
			return err
		}
		return s.repo.UpdateSession(ctx, sess, prev)
	case ActionClose:
		if err := sess.Close(now); err != nil {
			return err
		}
		return s.repo.UpdateSession(ctx, sess, prev)
	case ActionKick, ActionMove:
		return s.changePlayer(ctx, sess, cmd, now)
	case ActionAnonymous:
		if err := sess.SetAnonymous(cmd.Allow, now); err != nil {
			return err
		}
		return s.repo.UpdateSession(ctx, sess, prev)
	default:
		return lessonplan.Invalid("comando inválido", lessonplan.FieldError{Field: "action", Reason: "invalid"})
	}
}

func (s *Service) changePlayer(ctx context.Context, sess *domain.Session, cmd Command, now time.Time) error {
	if !sess.Open() {
		return lessonplan.Conflict("a partida já terminou")
	}
	players, err := s.repo.ListPlayers(ctx, sess.TenantID, sess.ID)
	if err != nil {
		return err
	}
	idx := slices.IndexFunc(players, func(p *domain.Player) bool { return p.ID == cmd.PlayerID })
	if idx < 0 {
		return lessonplan.NotFound("jogador não encontrado")
	}
	p := players[idx]
	switch cmd.Action {
	case ActionKick:
		// O token deixa de valer e o apelido continua ocupado (QZ-23).
		p.Status = domain.PlayerKicked
	case ActionMove:
		if sess.Mode != domain.ModeTeams || sess.State != domain.StateLobby {
			return lessonplan.Conflict("só se troca de time no lobby, no modo Times")
		}
		if cmd.Team < 0 || cmd.Team >= sess.Teams {
			return lessonplan.Invalid("time inválido", lessonplan.FieldError{Field: "team", Reason: "out_of_range"})
		}
		p.Team = cmd.Team
	}
	prev := sess.Version
	sess.Touch(now)
	if err := s.repo.UpdateSession(ctx, sess, prev); err != nil {
		return err
	}
	if err := s.repo.UpdatePlayers(ctx, []*domain.Player{p}); err != nil {
		return err
	}
	// Removido durante a pergunta: talvez agora todos os que sobraram já
	// tenham respondido.
	if cmd.Action == ActionKick {
		return s.revealIfDue(ctx, sess)
	}
	return nil
}

// reveal fecha a pergunta e pontua. A troca de etapa é gravada primeiro, com
// a versão conferida: só quem ganha a corrida grava os pontos, então duas
// revelações simultâneas (o professor e o timer) nunca pontuam em dobro.
func (s *Service) reveal(ctx context.Context, sess *domain.Session) error {
	players, err := s.repo.ListPlayers(ctx, sess.TenantID, sess.ID)
	if err != nil {
		return err
	}
	answers, err := s.repo.ListAnswers(ctx, sess.TenantID, sess.ID, sess.Current)
	if err != nil {
		return err
	}
	prev := sess.Version
	round, err := sess.Reveal(s.clock.Now(), players, answers)
	if err != nil {
		return err
	}
	if err := s.repo.UpdateSession(ctx, sess, prev); err != nil {
		return err
	}
	if err := s.repo.UpdatePlayers(ctx, round.Players); err != nil {
		return err
	}
	return s.repo.UpdateAnswers(ctx, round.Answers)
}

// revealIfDue fecha a pergunta se o prazo venceu ou todos responderam.
func (s *Service) revealIfDue(ctx context.Context, sess *domain.Session) error {
	if sess.State != domain.StateQuestion {
		return nil
	}
	players, err := s.repo.ListPlayers(ctx, sess.TenantID, sess.ID)
	if err != nil {
		return err
	}
	answers, err := s.repo.ListAnswers(ctx, sess.TenantID, sess.ID, sess.Current)
	if err != nil {
		return err
	}
	if !sess.RevealDue(s.clock.Now(), countStatus(players, domain.PlayerActive), countActiveAnswers(players, answers)) {
		return nil
	}
	err = s.reveal(ctx, sess)
	if isCode(err, lessonplan.CodeVersionConflict) || isCode(err, lessonplan.CodeConflict) {
		return nil // outro já fechou
	}
	if err == nil {
		s.invalidate(sess.ID)
		s.broker.Publish(sess.ID)
	}
	return err
}

// AutoAdvance é chamado pelo timer e pelo stream: encerra a partida parada há
// 2 h (QZ-28) e fecha a pergunta vencida. Idempotente.
func (s *Service) AutoAdvance(ctx context.Context, sessionID string) error {
	sess, err := s.repo.FindSessionByID(ctx, sessionID)
	if err != nil {
		return err
	}
	if sess.Expired(s.clock.Now()) {
		s.expire(ctx, sess)
		return nil
	}
	return s.revealIfDue(ctx, sess)
}

func (s *Service) armTimer(sess *domain.Session) {
	if s.schedule == nil {
		return
	}
	id, wait := sess.ID, sess.Deadline.Add(domain.Grace).Sub(s.clock.Now())
	s.schedule(wait, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := s.AutoAdvance(ctx, id); err != nil {
			s.log.Warn("quiz ao vivo: falha ao fechar a pergunta no prazo", "session", id, "err", err)
		}
	})
}

func (s *Service) expire(ctx context.Context, sess *domain.Session) {
	prev := sess.Version
	sess.Expire(s.clock.Now())
	if err := s.repo.UpdateSession(ctx, sess, prev); err != nil && !isCode(err, lessonplan.CodeVersionConflict) {
		s.log.Warn("quiz ao vivo: falha ao encerrar partida parada", "session", sess.ID, "err", err)
		return
	}
	s.invalidate(sess.ID)
	s.broker.Publish(sess.ID)
}

// --------------------------------------------------------------- visões --

// HostView monta a visão do telão (QZ-27).
func (s *Service) HostView(ctx context.Context, actor lessonplan.Actor, sessionID string) (domain.HostView, error) {
	sess, err := s.Host(ctx, actor, sessionID)
	if err != nil {
		return domain.HostView{}, err
	}
	return s.hostView(ctx, sess)
}

func (s *Service) hostView(ctx context.Context, sess *domain.Session) (domain.HostView, error) {
	players, answers, err := s.state(ctx, sess)
	if err != nil {
		return domain.HostView{}, err
	}
	return sess.Host(players, answers, s.clock.Now()), nil
}

// PlayerView monta a visão do celular (QZ-27).
func (s *Service) PlayerView(ctx context.Context, sessionID, token string) (domain.PlayerView, error) {
	sess, p, err := s.Player(ctx, sessionID, token)
	if err != nil {
		return domain.PlayerView{}, err
	}
	players, answers, err := s.state(ctx, sess)
	if err != nil {
		return domain.PlayerView{}, err
	}
	for _, cur := range players {
		if cur.ID == p.ID {
			p = cur
		}
	}
	return sess.ForPlayer(p, players, answers, s.clock.Now()), nil
}

func (s *Service) state(ctx context.Context, sess *domain.Session) ([]*domain.Player, []domain.Answer, error) {
	players, err := s.repo.ListPlayers(ctx, sess.TenantID, sess.ID)
	if err != nil {
		return nil, nil, err
	}
	answers := []domain.Answer{}
	if sess.Current >= 0 {
		answers, err = s.repo.ListAnswers(ctx, sess.TenantID, sess.ID, sess.Current)
		if err != nil {
			return nil, nil, err
		}
	}
	return players, answers, nil
}

// PlayerImage devolve a imagem de uma pergunta da partida ao jogador (QZ-04):
// só as imagens que a partida usa, e só da pergunta já aberta.
func (s *Service) PlayerImage(ctx context.Context, sessionID, token, imageID string) (*quiz.Image, error) {
	sess, _, err := s.Player(ctx, sessionID, token)
	if err != nil {
		return nil, err
	}
	for i, q := range sess.Questions {
		if q.ImageID == imageID && i <= sess.Current {
			return s.quizzes.FindQuizImage(ctx, sess.TenantID, imageID)
		}
	}
	return nil, lessonplan.NotFound("imagem não encontrada")
}

// ----------------------------------------------------------- relatório --

// History lista as partidas de um quiz (QZ-40).
func (s *Service) History(ctx context.Context, actor lessonplan.Actor, quizID string) ([]*domain.Session, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	q, err := s.quizzes.FindQuizByID(ctx, actor.TenantID, strings.TrimSpace(quizID))
	if err != nil {
		return nil, err
	}
	if !access.AllowsOn(actor, access.Quiz, access.View, q.OwnerID) {
		return nil, lessonplan.NotFound("quiz não encontrado")
	}
	return s.repo.ListSessionsByQuiz(ctx, actor.TenantID, q.ID)
}

// PurgeAnonymous aplica a retenção dos anônimos (QZ-42).
func (s *Service) PurgeAnonymous(ctx context.Context) (int, error) {
	return s.repo.PurgeAnonymous(ctx, s.clock.Now().Add(-domain.AnonymousRetention))
}

// ------------------------------------------------------------ auxiliares --

func countStatus(players []*domain.Player, st domain.PlayerStatus) int {
	n := 0
	for _, p := range players {
		if p.Status == st {
			n++
		}
	}
	return n
}

func countActiveAnswers(players []*domain.Player, answers []domain.Answer) int {
	active := map[string]bool{}
	for _, p := range players {
		if p.Status == domain.PlayerActive {
			active[p.ID] = true
		}
	}
	n := 0
	for _, a := range answers {
		if active[a.PlayerID] {
			n++
		}
	}
	return n
}

func digitsOnly(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func truncateRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return strings.TrimSpace(string(r[:n]))
}

func isNotFound(err error) bool { return isCode(err, lessonplan.CodeNotFound) }

func isCode(err error, code lessonplan.Code) bool {
	var e *lessonplan.Error
	return errors.As(err, &e) && e.Code == code
}
