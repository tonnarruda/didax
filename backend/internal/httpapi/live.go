package httpapi

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	applive "github.com/tonnarruda/didax/backend/internal/app/live"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/live"
)

// Rotas da partida do quiz ao vivo (SPEC-020 QZ-20 a QZ-42).
//
// Duas famílias de acesso:
//   - o professor, com a autenticação normal (Bearer), comanda e vê o telão;
//   - o jogador, com o token X-Didax-Player que recebe ao entrar. O token só
//     vale nas rotas /v1/live/sessions/{id}/… da própria partida (princípio
//     4): nenhuma rota autenticada o aceita.

// Padrões de QZ-22: por IP e código (a turma inteira atrás do mesmo NAT) e
// código errado por IP (contra varredura dos 10⁶ códigos).
const (
	liveJoinPerCode = 300
	liveJoinMisses  = 20
)

// HeaderPlayer leva o token do jogador.
const HeaderPlayer = "X-Didax-Player"

// Intervalos do stream (QZ-27). A releitura cobre aviso perdido e mais de
// uma instância; o ping mantém a conexão viva em proxies que cortam ociosas.
const (
	streamHostRefresh   = 5 * time.Second
	streamPlayerRefresh = 15 * time.Second
	streamPing          = 15 * time.Second
)

// CloseLiveStreams encerra os streams abertos (desligamento do servidor).
func (s *Server) CloseLiveStreams() {
	s.streamsOnce.Do(func() { close(s.streamsDone) })
}

func (s *Server) liveReady(w http.ResponseWriter, r *http.Request) bool {
	if s.live == nil {
		s.writeError(w, r, lessonplan.Internal("quiz indisponível", nil))
		return false
	}
	return true
}

// SetLiveJoinRateLimit troca os limites de entrada (QZ-22): perCode por IP e
// código (a turma atrás do mesmo NAT), misses de código errado por IP.
func (s *Server) SetLiveJoinRateLimit(perCode, misses int) *Server {
	s.joinLimiter = newAILimiter(perCode, time.Minute)
	s.joinMissLimiter = newAILimiter(misses, time.Minute)
	return s
}

// ------------------------------------------------------------- respostas --

func publicQuestionJSON(q *live.PublicQuestion) any {
	if q == nil {
		return nil
	}
	return map[string]any{
		"index": q.Index, "total": q.Total, "type": q.Type, "prompt": q.Prompt,
		"choices": emptyStrings(q.Choices), "time_limit": q.TimeLimit, "image_id": q.ImageID,
		"started_at": q.StartedAt.UTC().Format(time.RFC3339Nano),
		"deadline":   q.Deadline.UTC().Format(time.RFC3339Nano),
	}
}

func revealJSON(r *live.Reveal) any {
	if r == nil {
		return nil
	}
	var correct any
	if r.Correct >= 0 {
		correct = r.Correct
	}
	return map[string]any{"correct": correct, "distribution": r.Distribution}
}

func standingsJSON(in []live.Standing) []map[string]any {
	out := make([]map[string]any, 0, len(in))
	for _, st := range in {
		out = append(out, map[string]any{
			"position": st.Position, "player_id": st.PlayerID, "nickname": st.Nickname,
			"team": st.Team, "score": st.Score, "status": st.Status,
		})
	}
	return out
}

func teamsJSON(in []live.TeamStanding) []map[string]any {
	out := make([]map[string]any, 0, len(in))
	for _, t := range in {
		out = append(out, map[string]any{
			"team": t.Team, "name": t.Name, "color": t.Color, "score": int(t.Score + 0.5),
			"members": t.Members, "highlight": t.Highlight,
		})
	}
	return out
}

func hostViewJSON(v live.HostView) map[string]any {
	players := make([]map[string]any, 0, len(v.Players))
	for _, p := range v.Players {
		players = append(players, map[string]any{
			"id": p.ID, "nickname": p.Nickname, "team": p.Team, "status": p.Status,
			"has_answer": p.HasAnswer, "student": p.Student,
		})
	}
	return map[string]any{
		"session_id": v.SessionID, "quiz_id": v.QuizID, "code": v.Code, "title": v.Title, "mode": v.Mode,
		"state": v.State, "version": v.Version, "allow_anonymous": v.AllowAnonymous,
		"class_id": v.ClassID, "teams": teamsJSON(v.Teams), "players": players,
		"question": publicQuestionJSON(v.Question), "answered": v.Answered, "active": v.Active,
		"reveal": revealJSON(v.Reveal), "leaderboard": standingsJSON(v.Leaderboard),
		"server_time": v.ServerTime.UTC().Format(time.RFC3339Nano),
	}
}

func playerViewJSON(v live.PlayerView) map[string]any {
	return map[string]any{
		"session_id": v.SessionID, "title": v.Title, "mode": v.Mode, "state": v.State,
		"version": v.Version, "nickname": v.Nickname, "team": v.Team, "team_name": v.TeamName,
		"team_color": v.TeamColor, "status": v.Status, "question": publicQuestionJSON(v.Question),
		"answered": v.Answered, "my_choice": v.MyChoice, "reveal": revealJSON(v.Reveal),
		"was_correct": v.WasCorrect, "round_points": v.RoundPoints, "score": v.Score,
		"position": v.Position, "players": v.Players, "correct_count": v.CorrectSum,
		"podium": standingsJSON(v.Podium), "team_rank": teamsJSON(v.TeamRank),
		"server_time": v.ServerTime.UTC().Format(time.RFC3339Nano),
	}
}

func sessionSummaryJSON(sess *live.Session) map[string]any {
	out := map[string]any{
		"id": sess.ID, "quiz_id": sess.QuizID, "code": sess.Code, "mode": sess.Mode,
		"state": sess.State, "class_id": sess.ClassID, "question_count": len(sess.Questions),
		"created_at": sess.CreatedAt.UTC().Format(timeRFC3339),
	}
	if sess.FinishedAt != nil {
		out["finished_at"] = sess.FinishedAt.UTC().Format(timeRFC3339)
	}
	return out
}

// -------------------------------------------------------------- professor --

type openSessionRequest struct {
	Mode           live.Mode `json:"mode"`
	Teams          int       `json:"teams"`
	ClassID        string    `json:"class_id"`
	AllowAnonymous *bool     `json:"allow_anonymous"`
}

func (s *Server) openLiveSession(w http.ResponseWriter, r *http.Request) {
	if !s.liveReady(w, r) {
		return
	}
	var req openSessionRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	actor := actorFrom(r.Context())
	sess, err := s.live.Open(r.Context(), actor, r.PathValue("id"), live.Options{
		Mode: req.Mode, Teams: req.Teams, ClassID: req.ClassID, AllowAnonymous: req.AllowAnonymous,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	v, err := s.live.HostView(r.Context(), actor, sess.ID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, hostViewJSON(v))
}

func (s *Server) listLiveSessions(w http.ResponseWriter, r *http.Request) {
	if !s.liveReady(w, r) {
		return
	}
	list, err := s.live.History(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]map[string]any, 0, len(list))
	for _, sess := range list {
		items = append(items, sessionSummaryJSON(sess))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) getLiveHost(w http.ResponseWriter, r *http.Request) {
	if !s.liveReady(w, r) {
		return
	}
	v, err := s.live.HostView(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, hostViewJSON(v))
}

type liveCommandRequest struct {
	Action         applive.Action `json:"action"`
	PlayerID       string         `json:"player_id"`
	Team           int            `json:"team"`
	AllowAnonymous bool           `json:"allow_anonymous"`
}

func (s *Server) runLiveCommand(w http.ResponseWriter, r *http.Request) {
	if !s.liveReady(w, r) {
		return
	}
	var req liveCommandRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	actor := actorFrom(r.Context())
	sess, err := s.live.Run(r.Context(), actor, r.PathValue("id"), applive.Command{
		Action: req.Action, PlayerID: req.PlayerID, Team: req.Team, Allow: req.AllowAnonymous,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	v, err := s.live.HostView(r.Context(), actor, sess.ID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, hostViewJSON(v))
}

func (s *Server) getLiveReport(w http.ResponseWriter, r *http.Request) {
	if !s.liveReady(w, r) {
		return
	}
	rep, err := s.live.Report(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	questions := make([]map[string]any, 0, len(rep.Questions))
	for _, q := range rep.Questions {
		var correct, rate any
		if q.Correct >= 0 {
			correct = q.Correct
		}
		if q.CorrectRate >= 0 {
			rate = q.CorrectRate
		}
		questions = append(questions, map[string]any{
			"index": q.Index, "type": q.Type, "prompt": q.Prompt, "choices": emptyStrings(q.Choices),
			"correct": correct, "distribution": q.Distribution, "answered": q.Answered,
			"correct_rate": rate, "skill_codes": emptyStrings(q.SkillCodes),
		})
	}
	players := make([]map[string]any, 0, len(rep.Players))
	for _, p := range rep.Players {
		players = append(players, map[string]any{
			"position": p.Position, "player_id": p.PlayerID, "nickname": p.Nickname,
			"student": p.StudentID != "", "team": p.Team, "status": p.Status, "score": p.Score,
			"correct": p.Correct, "answered": p.Answered, "avg_ms": p.AvgMs,
		})
	}
	out := map[string]any{
		"session_id": rep.SessionID, "quiz_id": rep.QuizID, "title": rep.Title, "mode": rep.Mode,
		"class_id": rep.ClassID, "created_at": rep.CreatedAt.UTC().Format(timeRFC3339),
		"questions": questions, "players": players, "teams": teamsJSON(rep.Teams),
	}
	if rep.FinishedAt != nil {
		out["finished_at"] = rep.FinishedAt.UTC().Format(timeRFC3339)
	}
	writeJSON(w, http.StatusOK, out)
}

// getLiveReportCSV exporta por jogador (QZ-40): `;` e BOM, para o Excel em
// português abrir sem assistente.
func (s *Server) getLiveReportCSV(w http.ResponseWriter, r *http.Request) {
	if !s.liveReady(w, r) {
		return
	}
	rep, err := s.live.Report(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="quiz-%s.csv"`, rep.SessionID))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("\xEF\xBB\xBF"))
	cw := csv.NewWriter(w)
	cw.Comma = ';'
	header := []string{"Posição", "Jogador", "Com conta", "Pontos", "Acertos", "Respondidas", "Tempo médio (s)"}
	if rep.Mode == live.ModeTeams {
		header = append(header, "Time")
	}
	_ = cw.Write(header)
	for _, p := range rep.Players {
		row := []string{
			strconv.Itoa(p.Position), csvSafe(p.Nickname), yesNo(p.StudentID != ""), strconv.Itoa(p.Score),
			strconv.Itoa(p.Correct), strconv.Itoa(p.Answered),
			strings.Replace(strconv.FormatFloat(float64(p.AvgMs)/1000, 'f', 1, 64), ".", ",", 1),
		}
		if rep.Mode == live.ModeTeams {
			name := ""
			if p.Team >= 0 && p.Team < len(live.TeamNames) {
				name = live.TeamNames[p.Team]
			}
			row = append(row, name)
		}
		_ = cw.Write(row)
	}
	cw.Flush()
}

// csvSafe neutraliza fórmula no começo do texto: o apelido é digitado pelo
// aluno e a planilha abre no computador do professor.
func csvSafe(v string) string {
	if v != "" && strings.ContainsRune("=+-@\t\r", rune(v[0])) {
		return "'" + v
	}
	return v
}

func yesNo(b bool) string {
	if b {
		return "sim"
	}
	return "não"
}

// ---------------------------------------------------------------- jogador --

type joinRequest struct {
	Code     string `json:"code"`
	Nickname string `json:"nickname"`
}

// hasCredentials diz se a requisição tenta se autenticar como usuário.
func hasCredentials(r *http.Request) bool {
	return r.Header.Get("Authorization") != "" || r.Header.Get(HeaderUser) != ""
}

// joinLive é público (QZ-22): o aluno com conta manda o Bearer e entra ligado
// à conta; sem credencial, entra como anônimo se a sala aceita.
func (s *Server) joinLive(w http.ResponseWriter, r *http.Request) {
	if !s.liveReady(w, r) {
		return
	}
	ip := s.clientIP(r)
	missKey := "miss\x00" + ip
	if s.joinMissLimiter.Exceeded(missKey) {
		s.writeError(w, r, errRateLimited())
		return
	}
	var req joinRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	codeKey := "join\x00" + ip + "\x00" + strings.TrimSpace(req.Code)
	if s.joinLimiter.Exceeded(codeKey) {
		s.writeError(w, r, errRateLimited())
		return
	}
	s.joinLimiter.Record(codeKey)
	// Escola da sala sem Engajamento (ou suspensa): não entra (SPEC-022 MD-14).
	if tenant, err := s.live.CodeSchool(r.Context(), req.Code); err == nil {
		if err := s.liveSchoolCheck(r.Context(), tenant); err != nil {
			s.writeError(w, r, err)
			return
		}
	}
	in := applive.JoinInput{Code: req.Code, Nickname: req.Nickname}
	if hasCredentials(r) {
		actor, err := s.resolveActor(r)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		in.Actor = &actor
	}
	res, err := s.live.Join(r.Context(), in)
	if errors.Is(err, applive.ErrSessionNotFound) {
		s.joinMissLimiter.Record(missKey)
	}
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"session_id": res.Session.ID, "player_id": res.Player.ID, "nickname": res.Player.Nickname,
		"token": res.Token, "student": res.Player.StudentID != "",
	})
}

func playerToken(r *http.Request) string { return strings.TrimSpace(r.Header.Get(HeaderPlayer)) }

func (s *Server) getLiveMe(w http.ResponseWriter, r *http.Request) {
	if !s.liveReady(w, r) {
		return
	}
	v, err := s.live.PlayerView(r.Context(), r.PathValue("id"), playerToken(r))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, playerViewJSON(v))
}

type liveAnswerRequest struct {
	Question *int `json:"question"`
	Choice   *int `json:"choice"`
}

func (s *Server) answerLive(w http.ResponseWriter, r *http.Request) {
	if !s.liveReady(w, r) {
		return
	}
	var req liveAnswerRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	if req.Question == nil || req.Choice == nil {
		s.writeError(w, r, lessonplan.Invalid("informe a pergunta e a alternativa",
			lessonplan.FieldError{Field: "choice", Reason: "required"}))
		return
	}
	a, err := s.live.Answer(r.Context(), applive.AnswerInput{
		SessionID: r.PathValue("id"), Token: playerToken(r), Question: *req.Question, Choice: *req.Choice,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	// A correção não volta aqui: sai na revelação (princípio 2).
	writeJSON(w, http.StatusOK, map[string]any{"question": a.Question, "choice": a.Choice, "answered": true})
}

func (s *Server) getLiveImage(w http.ResponseWriter, r *http.Request) {
	if !s.liveReady(w, r) {
		return
	}
	img, err := s.live.PlayerImage(r.Context(), r.PathValue("id"), playerToken(r), r.PathValue("imageId"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", img.ContentType)
	w.Header().Set("Cache-Control", "private, max-age=3600")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(img.Data)
}

// --------------------------------------------------------------- stream --

// liveStream é o SSE da partida (QZ-27), do telão (Bearer do dono) ou do
// celular (X-Didax-Player). Cada evento "snapshot" traz a visão inteira, só
// quando ela muda; "ping" a cada 15 s. A partida encerrada manda a visão final
// e fecha.
func (s *Server) liveStream(w http.ResponseWriter, r *http.Request) {
	if !s.liveReady(w, r) {
		return
	}
	id := r.PathValue("id")
	ctx := r.Context()
	var (
		view    func(context.Context) (map[string]any, live.State, error)
		host    bool
		refresh = streamPlayerRefresh
	)
	if tok := playerToken(r); tok != "" {
		_, p, err := s.live.Player(ctx, id, tok)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		view = func(ctx context.Context) (map[string]any, live.State, error) {
			v, err := s.live.PlayerStreamView(ctx, id, p.ID)
			return playerViewJSON(v), v.State, err
		}
	} else {
		actor, err := s.resolveActor(r)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		if _, err := s.live.Host(ctx, actor, id); err != nil {
			s.writeError(w, r, err)
			return
		}
		host, refresh = true, streamHostRefresh
		view = func(ctx context.Context) (map[string]any, live.State, error) {
			v, err := s.live.HostStreamView(ctx, id)
			return hostViewJSON(v), v.State, err
		}
	}
	// O primeiro retrato sai antes do stream: erro aqui é JSON comum.
	first, state, err := view(ctx)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	// O WriteTimeout do servidor é para requisição comum; o stream vive
	// enquanto o cliente estiver ligado.
	_ = http.NewResponseController(w).SetWriteDeadline(time.Time{})
	ch, cancel := s.live.Broker().Subscribe(id, host)
	defer cancel()
	sse := newSSE(w)
	last := ""
	send := func(v map[string]any) {
		key := fingerprint(v)
		if key == last {
			return
		}
		last = key
		sse.event("snapshot", v)
	}
	send(first)
	if state == live.StateFinished {
		return
	}
	tick := time.NewTicker(refresh)
	defer tick.Stop()
	ping := time.NewTicker(streamPing)
	defer ping.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.streamsDone:
			return
		case <-ping.C:
			sse.event("ping", map[string]any{"server_time": time.Now().UTC().Format(time.RFC3339Nano)})
			continue
		case <-tick.C:
			// O telão confere o prazo: cobre o timer perdido num reinício.
			if host {
				_ = s.live.AutoAdvance(ctx, id)
			}
		case <-ch:
		}
		v, state, err := view(ctx)
		if err != nil {
			s.sseError(sse, r, err)
			return
		}
		send(v)
		if state == live.StateFinished {
			return
		}
	}
}

// fingerprint é a visão sem o relógio: só manda evento quando algo mudou.
func fingerprint(v map[string]any) string {
	cp := make(map[string]any, len(v))
	for k, val := range v {
		if k != "server_time" {
			cp[k] = val
		}
	}
	raw, err := json.Marshal(cp)
	if err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano()) // sempre manda
	}
	return string(raw)
}
