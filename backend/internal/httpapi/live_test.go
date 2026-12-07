package httpapi_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/httpapi"
)

// readyQuizID cria pela API um quiz pronto para jogar.
func readyQuizID(t *testing.T, a *api) string {
	t.Helper()
	rec := a.do(http.MethodPost, "/v1/quizzes", map[string]any{
		"title": "Planetas",
		"questions": []map[string]any{
			{"type": "quiz", "prompt": "Maior planeta?", "choices": []string{"Terra", "Júpiter"}, "correct": 1, "time_limit": 20},
			{"type": "poll", "prompt": "Visitaria Marte?", "choices": []string{"Sim", "Não"}, "time_limit": 10},
		},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("quiz: %d %s", rec.Code, rec.Body.String())
	}
	return decode(t, rec)["id"].(string)
}

func (a *api) asPlayer(method, path, token string, body any) *httptest.ResponseRecorder {
	return a.doAs(method, path, body, map[string]string{httpapi.HeaderPlayer: token})
}

// SPEC-020 QZ-20 a QZ-27 e QZ-40 pela API: abrir, entrar sem conta, jogar,
// relatório e CSV.
func TestLiveGameHTTP(t *testing.T) {
	a := newAPI(t)
	quizID := readyQuizID(t, a)

	rec := a.do(http.MethodPost, "/v1/quizzes/"+quizID+"/sessions", map[string]any{"mode": "classic"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("abrir: %d %s", rec.Code, rec.Body.String())
	}
	host := decode(t, rec)
	sessionID, code := host["session_id"].(string), host["code"].(string)
	if len(code) != 6 || host["state"] != "lobby" || host["quiz_id"] != quizID {
		t.Fatalf("sala: %v", host)
	}

	// Entrada sem nenhuma credencial (rota pública).
	rec = a.doAs(http.MethodPost, "/v1/live/join", map[string]any{"code": code, "nickname": "Lia"}, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("entrar: %d %s", rec.Code, rec.Body.String())
	}
	joined := decode(t, rec)
	token := joined["token"].(string)

	// O token não abre nenhuma rota autenticada (princípio 4).
	if rec := a.asPlayer(http.MethodGet, "/v1/quizzes/"+quizID, token, nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("token de jogador numa rota autenticada: %d", rec.Code)
	}
	// Nem o telão de outra partida nem os comandos.
	if rec := a.asPlayer(http.MethodPost, "/v1/live/sessions/"+sessionID+"/commands", token, map[string]any{"action": "start"}); rec.Code != http.StatusUnauthorized {
		t.Fatalf("jogador comandando: %d", rec.Code)
	}

	rec = a.do(http.MethodPost, "/v1/live/sessions/"+sessionID+"/commands", map[string]any{"action": "start"})
	if rec.Code != http.StatusOK || decode(t, rec)["state"] != "question" {
		t.Fatalf("start: %d %s", rec.Code, rec.Body.String())
	}

	// O celular não recebe a correta antes da revelação.
	rec = a.asPlayer(http.MethodGet, "/v1/live/sessions/"+sessionID+"/me", token, nil)
	me := decode(t, rec)
	if me["reveal"] != nil || strings.Contains(rec.Body.String(), `"correct"`) {
		t.Fatalf("visão do jogador vaza a correta: %s", rec.Body.String())
	}

	rec = a.asPlayer(http.MethodPost, "/v1/live/sessions/"+sessionID+"/answers", token, map[string]any{"question": 0, "choice": 1})
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "correct") {
		t.Fatalf("responder: %d %s", rec.Code, rec.Body.String())
	}
	// Único jogador respondeu: revelou sozinho.
	me = decode(t, a.asPlayer(http.MethodGet, "/v1/live/sessions/"+sessionID+"/me", token, nil))
	if me["state"] != "reveal" || me["was_correct"] != true || me["score"].(float64) != 1000 {
		t.Fatalf("revelação no celular: %v", me)
	}
	if rec := a.asPlayer(http.MethodGet, "/v1/live/sessions/"+sessionID+"/me", "token-falso", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("token falso: %d", rec.Code)
	}

	// Relatório só depois do fim.
	if rec := a.do(http.MethodGet, "/v1/live/sessions/"+sessionID+"/report", nil); rec.Code != http.StatusConflict {
		t.Fatalf("relatório no meio da partida: %d", rec.Code)
	}
	rec = a.do(http.MethodPost, "/v1/live/sessions/"+sessionID+"/commands", map[string]any{"action": "end"})
	if rec.Code != http.StatusOK || decode(t, rec)["state"] != "podium" {
		t.Fatalf("end: %d %s", rec.Code, rec.Body.String())
	}
	rep := decode(t, a.do(http.MethodGet, "/v1/live/sessions/"+sessionID+"/report", nil))
	players := rep["players"].([]any)
	if len(players) != 1 || players[0].(map[string]any)["nickname"] != "Lia" || len(rep["questions"].([]any)) != 1 {
		t.Fatalf("relatório: %v", rep)
	}
	rec = a.do(http.MethodGet, "/v1/live/sessions/"+sessionID+"/report.csv", nil)
	body := rec.Body.String()
	if !strings.HasPrefix(body, "\xEF\xBB\xBF") || !strings.Contains(body, "1;Lia;não;1000;1;1;") {
		t.Fatalf("csv: %q", body)
	}
	hist := decode(t, a.do(http.MethodGet, "/v1/quizzes/"+quizID+"/sessions", nil))
	if len(hist["items"].([]any)) != 1 {
		t.Fatalf("histórico: %v", hist)
	}
}

// QZ-22: código errado conta por IP e bloqueia a varredura.
func TestLiveJoinRateLimit(t *testing.T) {
	a := newAPI(t)
	a.srv.SetLiveJoinRateLimit(60, 3)
	a.handler = a.srv.Handler()
	for i := 0; i < 3; i++ {
		rec := a.doAs(http.MethodPost, "/v1/live/join", map[string]any{"code": "000001", "nickname": "Bot"}, nil)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("tentativa %d: %d", i, rec.Code)
		}
	}
	rec := a.doAs(http.MethodPost, "/v1/live/join", map[string]any{"code": "000002", "nickname": "Bot"}, nil)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("varredura não foi barrada: %d", rec.Code)
	}
}

// QZ-27: o stream manda o retrato ao conectar e de novo quando a etapa muda.
func TestLiveStreamHTTP(t *testing.T) {
	a := newAPI(t)
	quizID := readyQuizID(t, a)
	host := decode(t, a.do(http.MethodPost, "/v1/quizzes/"+quizID+"/sessions", map[string]any{"mode": "classic"}))
	sessionID, code := host["session_id"].(string), host["code"].(string)
	token := decode(t, a.doAs(http.MethodPost, "/v1/live/join", map[string]any{"code": code, "nickname": "Lia"}, nil))["token"].(string)

	srv := httptest.NewServer(a.handler)
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/v1/live/sessions/"+sessionID+"/stream", nil)
	req.Header.Set(httpapi.HeaderPlayer, token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Fatalf("content-type: %q", ct)
	}
	events := make(chan map[string]any, 4)
	go func() {
		sc := bufio.NewScanner(resp.Body)
		var name string
		for sc.Scan() {
			line := sc.Text()
			switch {
			case strings.HasPrefix(line, "event: "):
				name = strings.TrimPrefix(line, "event: ")
			case strings.HasPrefix(line, "data: ") && name == "snapshot":
				var v map[string]any
				_ = json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &v)
				events <- v
			}
		}
	}()
	first := <-events
	if first["state"] != "lobby" || first["nickname"] != "Lia" {
		t.Fatalf("primeiro retrato: %v", first)
	}
	// O professor começa: o celular recebe a pergunta, sem a correta.
	start, _ := json.Marshal(map[string]any{"action": "start"})
	cmd, _ := http.NewRequest(http.MethodPost, srv.URL+"/v1/live/sessions/"+sessionID+"/commands", bytes.NewReader(start))
	for k, v := range map[string]string{
		httpapi.HeaderUser: "usr_ana", httpapi.HeaderName: "Prof. Ana",
		httpapi.HeaderRole: "professor", httpapi.HeaderTenant: "sch_a",
	} {
		cmd.Header.Set(k, v)
	}
	if r, err := http.DefaultClient.Do(cmd); err != nil || r.StatusCode != http.StatusOK {
		t.Fatalf("start pelo servidor: %v %v", err, r)
	}
	select {
	case next := <-events:
		q, _ := next["question"].(map[string]any)
		if next["state"] != "question" || q == nil || q["prompt"] != "Maior planeta?" {
			t.Fatalf("retrato depois do start: %v", next)
		}
		if _, leaked := q["correct"]; leaked {
			t.Fatal("a pergunta no stream trouxe a correta")
		}
	case <-ctx.Done():
		t.Fatal("o stream não mandou a mudança de etapa")
	}
}
