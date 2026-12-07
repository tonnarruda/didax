package live_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/live"
	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
)

var t0 = time.Date(2026, 12, 7, 13, 0, 0, 0, time.UTC)

func readyQuiz(t *testing.T, questions ...quiz.Question) *quiz.Quiz {
	t.Helper()
	if len(questions) == 0 {
		questions = []quiz.Question{
			{Type: quiz.TypeQuiz, Prompt: "Maior planeta?", Choices: []string{"Terra", "Júpiter", "Marte", "Vênus"}, Correct: 1, TimeLimit: 20},
			{Type: quiz.TypeTrueFalse, Prompt: "Sol é estrela?", Correct: 0, TimeLimit: 10},
			{Type: quiz.TypePoll, Prompt: "Visitaria Marte?", Choices: []string{"Sim", "Não"}, TimeLimit: 10},
		}
	}
	n := 0
	q, err := quiz.New("quz_1", "sch_a", "usr_ana", quiz.Input{Title: "Planetas", Questions: questions},
		func() string { n++; return "qq_" + string(rune('a'+n)) }, t0)
	if err != nil {
		t.Fatal(err)
	}
	return q
}

func session(t *testing.T, mode live.Mode, teams int) *live.Session {
	t.Helper()
	s, err := live.NewSession("lvs_1", "123456", readyQuiz(t), live.Options{Mode: mode, Teams: teams}, t0)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func players(names ...string) []*live.Player {
	out := make([]*live.Player, len(names))
	for i, n := range names {
		out[i] = &live.Player{ID: "p_" + n, Nickname: n, Status: live.PlayerActive, EliminatedAt: -1, JoinedAt: t0.Add(time.Duration(i) * time.Second)}
	}
	return out
}

func answer(s *live.Session, p *live.Player, choice int, after time.Duration) live.Answer {
	q, _ := s.Question()
	a := live.Answer{PlayerID: p.ID, Question: s.Current, Choice: choice, ElapsedMs: after.Milliseconds()}
	a.Correct = q.Type != quiz.TypePoll && choice == q.Correct
	if a.Correct {
		a.Points = live.BasePoints(after, q.TimeLimit)
	}
	return a
}

// applyRound devolve os jogadores atualizados pela revelação.
func applyRound(r *live.Round) []*live.Player { return r.Players }

// QZ-20: só abre sala com quiz pronto; modo e times validados; anônimos por padrão.
func TestNewSession(t *testing.T) {
	draft, _ := quiz.New("quz", "sch_a", "usr", quiz.Input{}, func() string { return "qq" }, t0)
	if _, err := live.NewSession("s", "1", draft, live.Options{Mode: live.ModeClassic}, t0); err == nil {
		t.Fatal("quiz em rascunho abriu sala")
	}
	if _, err := live.NewSession("s", "1", readyQuiz(t), live.Options{Mode: "kahoot"}, t0); err == nil {
		t.Fatal("modo inválido aceito")
	}
	if _, err := live.NewSession("s", "1", readyQuiz(t), live.Options{Mode: live.ModeTeams, Teams: 7}, t0); err == nil {
		t.Fatal("7 times aceitos")
	}
	s := session(t, live.ModeClassic, 0)
	if s.State != live.StateLobby || s.Current != -1 || !s.AllowAnonymous || !s.Open() {
		t.Fatalf("sala nova: %+v", s)
	}
	withClass, _ := live.NewSession("s", "1", readyQuiz(t), live.Options{Mode: live.ModeClassic, ClassID: "cls"}, t0)
	if withClass.AllowAnonymous {
		t.Fatal("com turma, anônimos deveriam vir desligados")
	}
}

// QZ-26: pontuação por rapidez e bônus de sequência.
func TestScoring(t *testing.T) {
	cases := []struct {
		elapsed time.Duration
		limit   int
		want    int
	}{
		{0, 20, 1000}, {10 * time.Second, 20, 750}, {20 * time.Second, 20, 500}, {21 * time.Second, 20, 500},
	}
	for _, c := range cases {
		if got := live.BasePoints(c.elapsed, c.limit); got != c.want {
			t.Errorf("BasePoints(%v, %d) = %d, quer %d", c.elapsed, c.limit, got, c.want)
		}
	}
	for streak, want := range map[int]int{1: 0, 2: 0, 3: 100, 4: 200, 7: 500, 12: 500} {
		if got := live.StreakBonus(streak); got != want {
			t.Errorf("StreakBonus(%d) = %d, quer %d", streak, got, want)
		}
	}
}

// QZ-24, QZ-25: ciclo clássico, prazo com tolerância, fechamento por todos.
func TestClassicCycle(t *testing.T) {
	s := session(t, live.ModeClassic, 0)
	ps := players("ana", "bia")
	if err := s.Start(t0, 0); err == nil {
		t.Fatal("começou sem jogador")
	}
	if err := s.Start(t0, 2); err != nil || s.State != live.StateQuestion || s.Current != 0 {
		t.Fatalf("Start: %v %+v", err, s)
	}
	if err := s.AcceptsAnswer(0, t0.Add(21*time.Second)); err != nil {
		t.Fatal("resposta dentro da tolerância recusada")
	}
	if err := s.AcceptsAnswer(0, t0.Add(21*time.Second+time.Millisecond)); err == nil {
		t.Fatal("resposta depois da tolerância aceita")
	}
	if err := s.AcceptsAnswer(1, t0); err == nil {
		t.Fatal("resposta a outra pergunta aceita")
	}
	if s.RevealDue(t0.Add(5*time.Second), 2, 1) {
		t.Fatal("fechou com resposta faltando e prazo aberto")
	}
	if !s.RevealDue(t0.Add(5*time.Second), 2, 2) || !s.RevealDue(t0.Add(21*time.Second), 2, 0) {
		t.Fatal("não fechou com todos respondendo ou prazo vencido")
	}
	if err := s.Next(t0, 2); err == nil {
		t.Fatal("avançou sem revelar")
	}
	r, err := s.Reveal(t0.Add(5*time.Second), ps, []live.Answer{answer(s, ps[0], 1, 4*time.Second), answer(s, ps[1], 0, 2*time.Second)})
	if err != nil {
		t.Fatal(err)
	}
	ps = applyRound(r)
	if ps[0].Score != 900 || ps[1].Score != 0 || r.Distribution[1] != 1 || r.Distribution[0] != 1 {
		t.Fatalf("rodada 1: ana %d bia %d dist %v", ps[0].Score, ps[1].Score, r.Distribution)
	}
	// Um clique só: a revelação já mostra o placar e "Próxima" abre a pergunta 2.
	if v := s.Host(ps, r.Answers, t0); len(v.Leaderboard) != 2 {
		t.Fatalf("a revelação deveria trazer o placar: %+v", v.Leaderboard)
	}
	if err := s.Next(t0, 2); err != nil || s.State != live.StateQuestion || s.Current != 1 {
		t.Fatalf("revelação → pergunta 2: %v %s %d", err, s.State, s.Current)
	}
	// Últimas perguntas e pódio.
	_, _ = s.Reveal(t0, ps, nil)
	_ = s.Next(t0, 2)
	_, _ = s.Reveal(t0, ps, nil)
	_ = s.Next(t0, 2)
	if s.State != live.StatePodium || s.Open() || s.FinishedAt == nil {
		t.Fatalf("depois da última: %s", s.State)
	}
	if err := s.Close(t0); err != nil || s.State != live.StateFinished {
		t.Fatalf("fechar: %v", err)
	}
}

// QZ-26: sequência soma bônus; enquete não pontua nem quebra sequência; desempate por tempo.
func TestStreakAndTiebreak(t *testing.T) {
	q := readyQuiz(t,
		quiz.Question{Type: quiz.TypeQuiz, Prompt: "a", Choices: []string{"x", "y"}, Correct: 0, TimeLimit: 10},
		quiz.Question{Type: quiz.TypeQuiz, Prompt: "b", Choices: []string{"x", "y"}, Correct: 0, TimeLimit: 10},
		quiz.Question{Type: quiz.TypePoll, Prompt: "c", Choices: []string{"x", "y"}, TimeLimit: 10},
		quiz.Question{Type: quiz.TypeQuiz, Prompt: "d", Choices: []string{"x", "y"}, Correct: 0, TimeLimit: 10},
	)
	s, _ := live.NewSession("s", "1", q, live.Options{Mode: live.ModeClassic}, t0)
	ps := players("ana")
	_ = s.Start(t0, 1)
	for i := 0; i < 4; i++ {
		r, err := s.Reveal(t0, ps, []live.Answer{answer(s, ps[0], 0, 0)})
		if err != nil {
			t.Fatal(err)
		}
		ps = applyRound(r)
		if i == 2 && r.Answers[0].Points != 0 {
			t.Fatalf("enquete pontuou: %d", r.Answers[0].Points)
		}
		if i == 3 && r.Answers[0].Points != 1100 {
			t.Fatalf("3º acerto seguido (enquete no meio) = %d, quer 1100", r.Answers[0].Points)
		}
		_ = s.Next(t0, 1)
	}
	if ps[0].Score != 3100 || ps[0].Streak != 3 {
		t.Fatalf("placar final %d, sequência %d", ps[0].Score, ps[0].Streak)
	}

	tie := players("lenta", "rapida")
	tie[0].Score, tie[1].Score = 1000, 1000
	tie[0].CorrectMs, tie[1].CorrectMs = 5000, 3000
	if r := live.Rank(live.ModeClassic, tie); r[0].Nickname != "rapida" {
		t.Fatalf("desempate por tempo: %s", r[0].Nickname)
	}
}

// QZ-33: Sobrevivência elimina quem erra; se todos errariam, ninguém sai;
// a partida acaba quando sobra um.
func TestSurvival(t *testing.T) {
	s := session(t, live.ModeSurvival, 0)
	ps := players("ana", "bia", "caio")
	_ = s.Start(t0, 3)
	// Todos erram: ninguém sai.
	r, _ := s.Reveal(t0, ps, []live.Answer{answer(s, ps[0], 0, 0), answer(s, ps[1], 0, 0)})
	ps = applyRound(r)
	for _, p := range ps {
		if p.Status != live.PlayerActive {
			t.Fatalf("todos erraram e %s saiu", p.Nickname)
		}
	}
	_ = s.Next(t0, 3)
	_ = s.Next(t0, 3)
	// Pergunta 2: só a Ana acerta; Bia erra, Caio não responde.
	r, _ = s.Reveal(t0, ps, []live.Answer{answer(s, ps[0], 0, time.Second), answer(s, ps[1], 1, time.Second)})
	ps = applyRound(r)
	if ps[0].Status != live.PlayerActive || ps[1].Status != live.PlayerEliminated || ps[2].EliminatedAt != 1 {
		t.Fatalf("eliminação: %+v %+v %+v", ps[0], ps[1], ps[2])
	}
	if err := s.Next(t0, 1); err != nil || s.State != live.StatePodium {
		t.Fatalf("sobrou 1, deveria ir ao pódio: %v %s", err, s.State)
	}
	if rank := live.Rank(live.ModeSurvival, ps); rank[0].Nickname != "ana" {
		t.Fatalf("pódio da sobrevivência: %s", rank[0].Nickname)
	}
}

// QZ-31: times recebem a média, quem não respondeu conta zero.
func TestTeams(t *testing.T) {
	if got := live.AssignTeam([]int{2, 1, 1}); got != 1 {
		t.Fatalf("AssignTeam = %d", got)
	}
	s := session(t, live.ModeTeams, 2)
	ps := players("a1", "a2", "b1")
	ps[0].Team, ps[1].Team, ps[2].Team = 0, 0, 1
	_ = s.Start(t0, 3)
	r, _ := s.Reveal(t0, ps, []live.Answer{answer(s, ps[0], 1, 0), answer(s, ps[2], 1, 10*time.Second)})
	ps = applyRound(r)
	if r.TeamPoints[0] != 500 || r.TeamPoints[1] != 750 {
		t.Fatalf("pontos por time: %v", r.TeamPoints)
	}
	rank := s.RankTeams(ps)
	if rank[0].Team != 1 || rank[1].Highlight != "a1" || rank[0].Name != live.TeamNames[1] {
		t.Fatalf("placar de times: %+v", rank)
	}
}

// QZ-32: sem pontos, ninguém pontua e não há placar.
func TestNoPoints(t *testing.T) {
	s := session(t, live.ModeNoPoints, 0)
	ps := players("ana")
	_ = s.Start(t0, 1)
	r, _ := s.Reveal(t0, ps, []live.Answer{answer(s, ps[0], 1, 0)})
	ps = applyRound(r)
	if ps[0].Score != 0 || ps[0].Correct != 1 {
		t.Fatalf("sem pontos: %+v", ps[0])
	}
	if err := s.Next(t0, 1); err != nil || s.State != live.StateQuestion {
		t.Fatalf("sem pontos pula o placar: %s", s.State)
	}
	if v := s.Host(ps, nil, t0); len(v.Leaderboard) != 0 {
		t.Fatal("placar no modo sem pontos")
	}
}

// Princípio 2: a correta não sai antes da revelação, em nenhuma visão.
func TestNoAnswerKeyBeforeReveal(t *testing.T) {
	s := session(t, live.ModeClassic, 0)
	ps := players("ana")
	_ = s.Start(t0, 1)
	a := []live.Answer{answer(s, ps[0], 1, time.Second)}
	for name, v := range map[string]any{"telão": s.Host(ps, a, t0), "celular": s.ForPlayer(ps[0], ps, a, t0)} {
		raw, _ := json.Marshal(v)
		if strings.Contains(string(raw), `"Correct":`) || strings.Contains(string(raw), "WasCorrect\":true") {
			t.Errorf("%s antes da revelação vaza a correta: %s", name, raw)
		}
	}
	r, _ := s.Reveal(t0, ps, a)
	ps = applyRound(r)
	pv := s.ForPlayer(ps[0], ps, r.Answers, t0)
	if pv.Reveal == nil || pv.Reveal.Correct != 1 || pv.WasCorrect == nil || !*pv.WasCorrect || pv.RoundPoints != 975 || pv.Position != 1 {
		t.Fatalf("visão do celular na revelação: %+v", pv)
	}
}

// QZ-22: apelido aparado; chave ignora caixa e acento.
func TestNickname(t *testing.T) {
	nick, key, err := live.NormalizeNickname("  João   Pé  ")
	if err != nil || nick != "João Pé" || key != "joao pe" {
		t.Fatalf("NormalizeNickname = %q %q %v", nick, key, err)
	}
	for _, bad := range []string{"a", strings.Repeat("x", 21), "ok\x00"} {
		if _, _, err := live.NormalizeNickname(bad); err == nil {
			t.Errorf("apelido %q aceito", bad)
		}
	}
	if live.FirstName("Maria Clara Souza") != "Maria" {
		t.Fatal("FirstName")
	}
}

// QZ-28: expira 2 h depois do último comando.
func TestExpiry(t *testing.T) {
	s := session(t, live.ModeClassic, 0)
	if s.Expired(t0.Add(time.Hour)) || !s.Expired(t0.Add(2*time.Hour)) {
		t.Fatal("expiração")
	}
	s.Expire(t0)
	if s.Open() || s.State != live.StateFinished {
		t.Fatal("Expire não fechou")
	}
}
