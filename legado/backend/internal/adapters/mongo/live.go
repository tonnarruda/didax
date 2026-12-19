package mongo

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/live"
	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
)

// Coleções da partida (SPEC-020, seção 3).
const (
	CollLiveSessions = "live_sessions"
	CollLivePlayers  = "live_players"
	CollLiveAnswers  = "live_answers"
)

type liveSessionDoc struct {
	ID             string            `bson:"_id"`
	TenantID       string            `bson:"tenant_id"`
	QuizID         string            `bson:"quiz_id"`
	OwnerID        string            `bson:"owner_id"`
	Title          string            `bson:"title"`
	Code           string            `bson:"code"`
	Mode           string            `bson:"mode"`
	Teams          int               `bson:"teams"`
	ClassID        string            `bson:"class_id"`
	AllowAnonymous bool              `bson:"allow_anonymous"`
	Questions      []quizQuestionDoc `bson:"questions"`
	State          string            `bson:"state"`
	// Active espelha Session.Open(): é o filtro do índice único parcial do
	// código (QZ-20), que só aceita igualdade simples.
	Active            bool       `bson:"active"`
	Current           int        `bson:"current"`
	QuestionStartedAt time.Time  `bson:"question_started_at"`
	Deadline          time.Time  `bson:"deadline"`
	TeamScores        []float64  `bson:"team_scores"`
	Version           int        `bson:"version"`
	LastCommandAt     time.Time  `bson:"last_command_at"`
	CreatedAt         time.Time  `bson:"created_at"`
	FinishedAt        *time.Time `bson:"finished_at,omitempty"`
}

type livePlayerDoc struct {
	ID           string    `bson:"_id"`
	SessionID    string    `bson:"session_id"`
	TenantID     string    `bson:"tenant_id"`
	Nickname     string    `bson:"nickname"`
	NicknameKey  string    `bson:"nickname_key"`
	StudentID    string    `bson:"student_id"`
	TokenHash    string    `bson:"token_hash"`
	Team         int       `bson:"team"`
	Status       string    `bson:"status"`
	EliminatedAt int       `bson:"eliminated_at"`
	Score        int       `bson:"score"`
	Streak       int       `bson:"streak"`
	Correct      int       `bson:"correct"`
	CorrectMs    int64     `bson:"correct_ms"`
	JoinedAt     time.Time `bson:"joined_at"`
}

type liveAnswerDoc struct {
	ID        string    `bson:"_id"`
	SessionID string    `bson:"session_id"`
	TenantID  string    `bson:"tenant_id"`
	PlayerID  string    `bson:"player_id"`
	Question  int       `bson:"question"`
	Choice    int       `bson:"choice"`
	Correct   bool      `bson:"correct"`
	ElapsedMs int64     `bson:"elapsed_ms"`
	Points    int       `bson:"points"`
	At        time.Time `bson:"at"`
}

func toLiveSessionDoc(s *live.Session) liveSessionDoc {
	questions := make([]quizQuestionDoc, len(s.Questions))
	for i, item := range s.Questions {
		questions[i] = quizQuestionDoc{
			ID: item.ID, Type: string(item.Type), Prompt: item.Prompt,
			Choices: emptyIfNil(item.Choices), Correct: item.Correct, TimeLimit: item.TimeLimit,
			ImageID: item.ImageID, SkillCodes: emptyIfNil(item.SkillCodes),
		}
	}
	scores := s.TeamScores
	if scores == nil {
		scores = []float64{}
	}
	return liveSessionDoc{
		ID: s.ID, TenantID: s.TenantID, QuizID: s.QuizID, OwnerID: s.OwnerID, Title: s.Title,
		Code: s.Code, Mode: string(s.Mode), Teams: s.Teams, ClassID: s.ClassID,
		AllowAnonymous: s.AllowAnonymous, Questions: questions, State: string(s.State),
		Active: s.Open(), Current: s.Current, QuestionStartedAt: s.QuestionStartedAt,
		Deadline: s.Deadline, TeamScores: scores, Version: s.Version,
		LastCommandAt: s.LastCommandAt, CreatedAt: s.CreatedAt, FinishedAt: s.FinishedAt,
	}
}

func fromLiveSessionDoc(d liveSessionDoc) *live.Session {
	questions := make([]quiz.Question, len(d.Questions))
	for i, item := range d.Questions {
		questions[i] = quiz.Question{
			ID: item.ID, Type: quiz.QuestionType(item.Type), Prompt: item.Prompt,
			Choices: item.Choices, Correct: item.Correct, TimeLimit: item.TimeLimit,
			ImageID: item.ImageID, SkillCodes: item.SkillCodes,
		}
	}
	return &live.Session{
		ID: d.ID, TenantID: d.TenantID, QuizID: d.QuizID, OwnerID: d.OwnerID, Title: d.Title,
		Code: d.Code, Mode: live.Mode(d.Mode), Teams: d.Teams, ClassID: d.ClassID,
		AllowAnonymous: d.AllowAnonymous, Questions: questions, State: live.State(d.State),
		Current: d.Current, QuestionStartedAt: d.QuestionStartedAt.UTC(), Deadline: d.Deadline.UTC(),
		TeamScores: d.TeamScores, Version: d.Version, LastCommandAt: d.LastCommandAt.UTC(),
		CreatedAt: d.CreatedAt.UTC(), FinishedAt: d.FinishedAt,
	}
}

func toLivePlayerDoc(p *live.Player) livePlayerDoc {
	return livePlayerDoc{
		ID: p.ID, SessionID: p.SessionID, TenantID: p.TenantID, Nickname: p.Nickname,
		NicknameKey: p.NicknameKey, StudentID: p.StudentID, TokenHash: p.TokenHash,
		Team: p.Team, Status: string(p.Status), EliminatedAt: p.EliminatedAt, Score: p.Score,
		Streak: p.Streak, Correct: p.Correct, CorrectMs: p.CorrectMs, JoinedAt: p.JoinedAt,
	}
}

func fromLivePlayerDoc(d livePlayerDoc) *live.Player {
	return &live.Player{
		ID: d.ID, SessionID: d.SessionID, TenantID: d.TenantID, Nickname: d.Nickname,
		NicknameKey: d.NicknameKey, StudentID: d.StudentID, TokenHash: d.TokenHash,
		Team: d.Team, Status: live.PlayerStatus(d.Status), EliminatedAt: d.EliminatedAt, Score: d.Score,
		Streak: d.Streak, Correct: d.Correct, CorrectMs: d.CorrectMs, JoinedAt: d.JoinedAt.UTC(),
	}
}

func liveAnswerID(a live.Answer) string {
	return fmt.Sprintf("%s|%d|%s", a.SessionID, a.Question, a.PlayerID)
}

func toLiveAnswerDoc(a live.Answer) liveAnswerDoc {
	return liveAnswerDoc{
		ID: liveAnswerID(a), SessionID: a.SessionID, TenantID: a.TenantID, PlayerID: a.PlayerID,
		Question: a.Question, Choice: a.Choice, Correct: a.Correct, ElapsedMs: a.ElapsedMs,
		Points: a.Points, At: a.At,
	}
}

func fromLiveAnswerDoc(d liveAnswerDoc) live.Answer {
	return live.Answer{
		SessionID: d.SessionID, TenantID: d.TenantID, PlayerID: d.PlayerID, Question: d.Question,
		Choice: d.Choice, Correct: d.Correct, ElapsedMs: d.ElapsedMs, Points: d.Points, At: d.At.UTC(),
	}
}

func (r *Repo) ensureLiveIndexes(ctx context.Context) error {
	if _, err := r.liveSessions.Indexes().CreateMany(ctx, []mongo.IndexModel{
		// Código único entre as salas abertas (QZ-20); a fechada o libera.
		{Keys: bson.D{{Key: "code", Value: 1}}, Options: options.Index().SetUnique(true).
			SetPartialFilterExpression(bson.M{"active": true}).SetName("code_active_unique")},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "quiz_id", Value: 1}, {Key: "created_at", Value: -1}}},
		{Keys: bson.D{{Key: "finished_at", Value: 1}}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollLiveSessions, err)
	}
	if _, err := r.livePlayers.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "session_id", Value: 1}, {Key: "nickname_key", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "session_id", Value: 1}, {Key: "joined_at", Value: 1}}},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "session_id", Value: 1}, {Key: "token_hash", Value: 1}}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollLivePlayers, err)
	}
	if _, err := r.liveAnswers.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "session_id", Value: 1}, {Key: "question", Value: 1}}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollLiveAnswers, err)
	}
	return nil
}

// InsertSession grava a sala; código ocupado por sala aberta é conflito.
func (r *Repo) InsertSession(ctx context.Context, s *live.Session) error {
	_, err := r.liveSessions.InsertOne(ctx, toLiveSessionDoc(s))
	if mongo.IsDuplicateKeyError(err) {
		return lessonplan.Conflict("código em uso")
	}
	if err != nil {
		return lessonplan.Internal("falha ao abrir sala", err)
	}
	return nil
}

// UpdateSession grava a partida se a versão ainda é prevVersion.
func (r *Repo) UpdateSession(ctx context.Context, s *live.Session, prevVersion int) error {
	res, err := r.liveSessions.ReplaceOne(ctx,
		bson.M{"_id": s.ID, "tenant_id": s.TenantID, "version": prevVersion}, toLiveSessionDoc(s))
	if err != nil {
		return lessonplan.Internal("falha ao atualizar partida", err)
	}
	if res.MatchedCount == 0 {
		return &lessonplan.Error{Code: lessonplan.CodeVersionConflict, Message: "a partida mudou: tente de novo"}
	}
	return nil
}

func (r *Repo) findSession(ctx context.Context, filter bson.M, notFound string) (*live.Session, error) {
	var d liveSessionDoc
	err := r.liveSessions.FindOne(ctx, filter).Decode(&d)
	if err == mongo.ErrNoDocuments {
		return nil, lessonplan.NotFound(notFound)
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar partida", err)
	}
	return fromLiveSessionDoc(d), nil
}

// FindSession busca a partida da escola.
func (r *Repo) FindSession(ctx context.Context, tenantID, id string) (*live.Session, error) {
	return r.findSession(ctx, bson.M{"_id": id, "tenant_id": tenantID}, "partida não encontrada")
}

// FindSessionByID busca a partida sem a escola: o jogador anônimo só tem o
// ID da partida e o token. Quem chama confere o token na escola achada.
func (r *Repo) FindSessionByID(ctx context.Context, id string) (*live.Session, error) {
	ctx = CrossTenant(ctx, "quiz ao vivo: jogador anônimo acha a partida pelo ID (SPEC-020 QZ-22)")
	return r.findSession(ctx, bson.M{"_id": id}, "partida não encontrada")
}

// FindOpenSessionByCode busca a sala aberta com o código, de qualquer escola.
func (r *Repo) FindOpenSessionByCode(ctx context.Context, code string) (*live.Session, error) {
	ctx = CrossTenant(ctx, "quiz ao vivo: entrada pelo código, antes de saber a escola (SPEC-020 QZ-22)")
	return r.findSession(ctx, bson.M{"code": code, "active": true}, "sala não encontrada")
}

// FindOpenSessionByQuiz devolve a sala aberta do quiz.
func (r *Repo) FindOpenSessionByQuiz(ctx context.Context, tenantID, quizID string) (*live.Session, error) {
	return r.findSession(ctx, bson.M{"tenant_id": tenantID, "quiz_id": quizID, "active": true}, "sem sala aberta")
}

// ListOpenSessions lista as partidas abertas da escola (SPEC-022 MD-14).
func (r *Repo) ListOpenSessions(ctx context.Context, tenantID string) ([]*live.Session, error) {
	cur, err := r.liveSessions.Find(ctx, bson.M{"tenant_id": tenantID, "active": true})
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar partidas abertas", err)
	}
	defer cur.Close(ctx)
	out := make([]*live.Session, 0)
	for cur.Next(ctx) {
		var d liveSessionDoc
		if err := cur.Decode(&d); err != nil {
			return nil, lessonplan.Internal("falha ao ler partida", err)
		}
		out = append(out, fromLiveSessionDoc(d))
	}
	return out, cur.Err()
}

// ListSessionsByQuiz lista as partidas do quiz, a mais recente primeiro.
func (r *Repo) ListSessionsByQuiz(ctx context.Context, tenantID, quizID string) ([]*live.Session, error) {
	cur, err := r.liveSessions.Find(ctx, bson.M{"tenant_id": tenantID, "quiz_id": quizID},
		options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}}).SetLimit(200))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar partidas", err)
	}
	defer cur.Close(ctx)
	out := make([]*live.Session, 0)
	for cur.Next(ctx) {
		var d liveSessionDoc
		if err := cur.Decode(&d); err != nil {
			return nil, lessonplan.Internal("falha ao decodificar partida", err)
		}
		out = append(out, fromLiveSessionDoc(d))
	}
	return out, cur.Err()
}

// InsertPlayer grava o jogador; apelido repetido na partida é conflito.
func (r *Repo) InsertPlayer(ctx context.Context, p *live.Player) error {
	_, err := r.livePlayers.InsertOne(ctx, toLivePlayerDoc(p))
	if mongo.IsDuplicateKeyError(err) {
		return lessonplan.Conflict("apelido em uso")
	}
	if err != nil {
		return lessonplan.Internal("falha ao gravar jogador", err)
	}
	return nil
}

// UpdatePlayers grava os jogadores numa ida só.
func (r *Repo) UpdatePlayers(ctx context.Context, players []*live.Player) error {
	if len(players) == 0 {
		return nil
	}
	models := make([]mongo.WriteModel, 0, len(players))
	for _, p := range players {
		models = append(models, mongo.NewReplaceOneModel().
			SetFilter(bson.M{"_id": p.ID, "tenant_id": p.TenantID}).SetReplacement(toLivePlayerDoc(p)))
	}
	if _, err := r.livePlayers.BulkWrite(ctx, models, options.BulkWrite().SetOrdered(false)); err != nil {
		return lessonplan.Internal("falha ao atualizar jogadores", err)
	}
	return nil
}

// ListPlayers lista os jogadores na ordem de entrada.
func (r *Repo) ListPlayers(ctx context.Context, tenantID, sessionID string) ([]*live.Player, error) {
	cur, err := r.livePlayers.Find(ctx, bson.M{"tenant_id": tenantID, "session_id": sessionID},
		options.Find().SetSort(bson.D{{Key: "joined_at", Value: 1}, {Key: "_id", Value: 1}}))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar jogadores", err)
	}
	defer cur.Close(ctx)
	out := make([]*live.Player, 0)
	for cur.Next(ctx) {
		var d livePlayerDoc
		if err := cur.Decode(&d); err != nil {
			return nil, lessonplan.Internal("falha ao decodificar jogador", err)
		}
		out = append(out, fromLivePlayerDoc(d))
	}
	return out, cur.Err()
}

func (r *Repo) findPlayer(ctx context.Context, filter bson.M) (*live.Player, error) {
	var d livePlayerDoc
	err := r.livePlayers.FindOne(ctx, filter).Decode(&d)
	if err == mongo.ErrNoDocuments {
		return nil, lessonplan.NotFound("jogador não encontrado")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar jogador", err)
	}
	return fromLivePlayerDoc(d), nil
}

// FindPlayerByToken busca o jogador pelo hash do token.
func (r *Repo) FindPlayerByToken(ctx context.Context, tenantID, sessionID, tokenHash string) (*live.Player, error) {
	if tokenHash == "" {
		return nil, lessonplan.NotFound("jogador não encontrado")
	}
	return r.findPlayer(ctx, bson.M{"tenant_id": tenantID, "session_id": sessionID, "token_hash": tokenHash})
}

// FindPlayerByStudent busca o jogador ligado ao aluno.
func (r *Repo) FindPlayerByStudent(ctx context.Context, tenantID, sessionID, studentID string) (*live.Player, error) {
	if studentID == "" {
		return nil, lessonplan.NotFound("jogador não encontrado")
	}
	return r.findPlayer(ctx, bson.M{"tenant_id": tenantID, "session_id": sessionID, "student_id": studentID})
}

// InsertAnswer grava a primeira resposta; a chave sessão|pergunta|jogador
// torna a repetição idempotente (QZ-25).
func (r *Repo) InsertAnswer(ctx context.Context, a live.Answer) (live.Answer, bool, error) {
	_, err := r.liveAnswers.InsertOne(ctx, toLiveAnswerDoc(a))
	if err == nil {
		return a, true, nil
	}
	if !mongo.IsDuplicateKeyError(err) {
		return live.Answer{}, false, lessonplan.Internal("falha ao gravar resposta", err)
	}
	var d liveAnswerDoc
	if err := r.liveAnswers.FindOne(ctx, bson.M{"_id": liveAnswerID(a), "tenant_id": a.TenantID}).Decode(&d); err != nil {
		return live.Answer{}, false, lessonplan.Internal("falha ao ler resposta", err)
	}
	return fromLiveAnswerDoc(d), false, nil
}

// DeleteAnswer apaga a resposta que chegou depois da revelação.
func (r *Repo) DeleteAnswer(ctx context.Context, a live.Answer) error {
	if _, err := r.liveAnswers.DeleteOne(ctx, bson.M{"_id": liveAnswerID(a), "tenant_id": a.TenantID}); err != nil {
		return lessonplan.Internal("falha ao apagar resposta", err)
	}
	return nil
}

// UpdateAnswers grava a pontuação final das respostas.
func (r *Repo) UpdateAnswers(ctx context.Context, answers []live.Answer) error {
	if len(answers) == 0 {
		return nil
	}
	models := make([]mongo.WriteModel, 0, len(answers))
	for _, a := range answers {
		models = append(models, mongo.NewUpdateOneModel().
			SetFilter(bson.M{"_id": liveAnswerID(a), "tenant_id": a.TenantID}).
			SetUpdate(bson.M{"$set": bson.M{"points": a.Points}}))
	}
	if _, err := r.liveAnswers.BulkWrite(ctx, models, options.BulkWrite().SetOrdered(false)); err != nil {
		return lessonplan.Internal("falha ao atualizar respostas", err)
	}
	return nil
}

// ListAnswers lista as respostas; question < 0 = todas.
func (r *Repo) ListAnswers(ctx context.Context, tenantID, sessionID string, question int) ([]live.Answer, error) {
	filter := bson.M{"tenant_id": tenantID, "session_id": sessionID}
	if question >= 0 {
		filter["question"] = question
	}
	cur, err := r.liveAnswers.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "question", Value: 1}, {Key: "at", Value: 1}}))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar respostas", err)
	}
	defer cur.Close(ctx)
	out := make([]live.Answer, 0)
	for cur.Next(ctx) {
		var d liveAnswerDoc
		if err := cur.Decode(&d); err != nil {
			return nil, lessonplan.Internal("falha ao decodificar resposta", err)
		}
		out = append(out, fromLiveAnswerDoc(d))
	}
	return out, cur.Err()
}

// PurgeAnonymous anonimiza os jogadores sem conta das partidas encerradas
// antes de before, em todas as escolas (QZ-42).
func (r *Repo) PurgeAnonymous(ctx context.Context, before time.Time) (int, error) {
	ctx = CrossTenant(ctx, "quiz ao vivo: retenção dos jogadores anônimos, todas as escolas (SPEC-020 QZ-42)")
	cur, err := r.liveSessions.Find(ctx, bson.M{"finished_at": bson.M{"$lt": before}},
		options.Find().SetProjection(bson.M{"_id": 1, "tenant_id": 1}))
	if err != nil {
		return 0, lessonplan.Internal("falha ao buscar partidas antigas", err)
	}
	type ref struct {
		ID       string `bson:"_id"`
		TenantID string `bson:"tenant_id"`
	}
	var sessions []ref
	if err := cur.All(ctx, &sessions); err != nil {
		return 0, lessonplan.Internal("falha ao ler partidas antigas", err)
	}
	total := 0
	for _, s := range sessions {
		pc, err := r.livePlayers.Find(ctx, bson.M{"tenant_id": s.TenantID, "session_id": s.ID, "student_id": "", "nickname": bson.M{"$ne": ""}},
			options.Find().SetProjection(bson.M{"_id": 1}))
		if err != nil {
			return total, lessonplan.Internal("falha ao buscar jogadores anônimos", err)
		}
		var ids []ref
		if err := pc.All(ctx, &ids); err != nil {
			return total, lessonplan.Internal("falha ao ler jogadores anônimos", err)
		}
		for _, p := range ids {
			if _, err := r.liveAnswers.DeleteMany(ctx, bson.M{"tenant_id": s.TenantID, "session_id": s.ID, "player_id": p.ID}); err != nil {
				return total, lessonplan.Internal("falha ao apagar respostas anônimas", err)
			}
			if _, err := r.livePlayers.UpdateOne(ctx, bson.M{"_id": p.ID, "tenant_id": s.TenantID},
				bson.M{"$set": bson.M{"nickname": "", "nickname_key": "~" + p.ID, "token_hash": ""}}); err != nil {
				return total, lessonplan.Internal("falha ao anonimizar jogador", err)
			}
			total++
		}
	}
	return total, nil
}
