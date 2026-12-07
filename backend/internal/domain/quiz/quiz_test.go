package quiz_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
)

var now = time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)

func ids() quiz.IDFunc {
	n := 0
	return func() string { n++; return fmt.Sprintf("qq_%d", n) }
}

func fields(t *testing.T, err error) map[string]string {
	t.Helper()
	var e *lessonplan.Error
	if !errors.As(err, &e) || e.Code != lessonplan.CodeValidation {
		t.Fatalf("quer erro de validação, veio %v", err)
	}
	out := map[string]string{}
	for _, f := range e.Fields {
		out[f.Field] = f.Reason
	}
	return out
}

func mcq(prompt string, correct int, choices ...string) quiz.Question {
	return quiz.Question{Type: quiz.TypeQuiz, Prompt: prompt, Choices: choices, Correct: correct, TimeLimit: 20}
}

// QZ-03: criado do zero nasce com título padrão e a pergunta-modelo.
func TestNewFromScratch(t *testing.T) {
	q, err := quiz.New("quz_1", "ten", "usr", quiz.Input{}, ids(), now)
	if err != nil {
		t.Fatal(err)
	}
	if q.Title != quiz.DefaultTitle || len(q.Questions) != 1 || q.Version != 1 {
		t.Fatalf("quiz do zero: %+v", q)
	}
	first := q.Questions[0]
	if first.Type != quiz.TypeQuiz || len(first.Choices) != 4 || first.TimeLimit != 20 || first.ID == "" {
		t.Fatalf("pergunta-modelo: %+v", first)
	}
	// O modelo é rascunho: não está pronto para jogar.
	if len(q.ReadyToPlay()) == 0 {
		t.Fatal("pergunta-modelo vazia não pode estar pronta para jogar")
	}
}

// QZ-02: estrutura impossível é recusada mesmo no rascunho.
func TestValidateStructure(t *testing.T) {
	cases := map[string]struct {
		q     quiz.Question
		field string
	}{
		"5 alternativas":    {mcq("p", 0, "a", "b", "c", "d", "e"), "questions[0].choices"},
		"1 alternativa":     {mcq("p", 0, "a"), "questions[0].choices"},
		"correta fora":      {mcq("p", 3, "a", "b"), "questions[0].correct"},
		"tempo fora":        {quiz.Question{Type: quiz.TypeQuiz, Prompt: "p", Choices: []string{"a", "b"}, TimeLimit: 15}, "questions[0].time_limit"},
		"tipo desconhecido": {quiz.Question{Type: "essay", Prompt: "p", Choices: []string{"a", "b"}}, "questions[0].type"},
		"enunciado longo":   {mcq(strings.Repeat("x", 301), 0, "a", "b"), "questions[0].prompt"},
		"alternativa longa": {mcq("p", 0, strings.Repeat("x", 121), "b"), "questions[0].choices[0]"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := quiz.New("quz", "ten", "usr", quiz.Input{Questions: []quiz.Question{c.q}}, ids(), now)
			if _, ok := fields(t, err)[c.field]; !ok {
				t.Fatalf("faltou erro em %s: %v", c.field, err)
			}
		})
	}
}

// QZ-01: título até 120, quiz até 50 perguntas.
func TestValidateLimits(t *testing.T) {
	_, err := quiz.New("quz", "ten", "usr", quiz.Input{Title: strings.Repeat("t", 121)}, ids(), now)
	if fields(t, err)["title"] != "max_120" {
		t.Fatalf("título longo: %v", err)
	}
	many := make([]quiz.Question, 51)
	for i := range many {
		many[i] = mcq("p", 0, "a", "b")
	}
	_, err = quiz.New("quz", "ten", "usr", quiz.Input{Questions: many}, ids(), now)
	if fields(t, err)["questions"] != "max_50" {
		t.Fatalf("51 perguntas: %v", err)
	}
}

// QZ-02: verdadeiro ou falso tem as alternativas fixas; enquete nunca tem correta.
func TestNormalizeTypes(t *testing.T) {
	in := []quiz.Question{
		{Type: quiz.TypeTrueFalse, Prompt: "A Terra é redonda?", Choices: []string{"x", "y", "z"}, Correct: 3},
		{Type: quiz.TypePoll, Prompt: "Qual prefere?", Choices: []string{"a", "b"}, Correct: 1},
	}
	q, err := quiz.New("quz", "ten", "usr", quiz.Input{Questions: in}, ids(), now)
	if err != nil {
		t.Fatal(err)
	}
	tf, poll := q.Questions[0], q.Questions[1]
	if strings.Join(tf.Choices, "|") != "Verdadeiro|Falso" || tf.Correct != 0 {
		t.Fatalf("verdadeiro ou falso: %+v", tf)
	}
	if poll.Correct != quiz.NoCorrect {
		t.Fatalf("enquete com correta: %+v", poll)
	}
	if len(q.ReadyToPlay()) != 0 {
		t.Fatalf("enquete sem correta deve estar pronta: %+v", q.ReadyToPlay())
	}
}

// QZ-03: rascunho aceita texto vazio; ReadyToPlay aponta o que falta.
func TestReadyToPlay(t *testing.T) {
	in := []quiz.Question{
		mcq("", 0, "a", ""),
		mcq("ok", quiz.NoCorrect, "a", "b"),
		mcq("ok", 1, "a", "b"),
	}
	q, err := quiz.New("quz", "ten", "usr", quiz.Input{Questions: in}, ids(), now)
	if err != nil {
		t.Fatalf("rascunho incompleto deve salvar: %v", err)
	}
	got := map[string]bool{}
	for _, p := range q.ReadyToPlay() {
		got[fmt.Sprintf("%d.%s", p.Question, p.Field)] = true
	}
	for _, want := range []string{"0.prompt", "0.choices[1]", "1.correct"} {
		if !got[want] {
			t.Errorf("faltou problema %s em %v", want, got)
		}
	}
	if len(got) != 3 {
		t.Errorf("problemas demais: %v", got)
	}
}

// QZ-03: o editor manda a lista inteira; IDs repetidos são recusados e a versão cresce.
func TestUpdate(t *testing.T) {
	gen := ids()
	q, _ := quiz.New("quz", "ten", "usr", quiz.Input{}, gen, now)
	title := "  Sistema Solar  "
	list := []quiz.Question{mcq("Maior planeta?", 1, "Terra", "Júpiter"), {Type: quiz.TypePoll, Prompt: "Gostou?", Choices: []string{"Sim", "Não"}}}
	if err := q.Update(quiz.Patch{Title: &title, Questions: &list}, gen, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if q.Title != "Sistema Solar" || q.Version != 2 || len(q.Questions) != 2 || q.Questions[0].ID == "" {
		t.Fatalf("depois do update: %+v", q)
	}
	dup := []quiz.Question{q.Questions[0], q.Questions[0]}
	if _, ok := fields(t, q.Update(quiz.Patch{Questions: &dup}, gen, now))["questions[1].id"]; !ok {
		t.Fatal("ID repetido deveria falhar")
	}
	if q.Version != 2 {
		t.Fatal("update recusado não pode mudar a versão")
	}
}

// QZ-10: duplicar troca todos os IDs e não compartilha fatias.
func TestDuplicate(t *testing.T) {
	gen := ids()
	q, _ := quiz.New("quz", "ten", "usr", quiz.Input{Title: "Frações", Questions: []quiz.Question{mcq("1/2?", 0, "a", "b")}}, gen, now)
	d := q.Duplicate("quz_2", "usr_b", gen, now)
	if d.Title != "Cópia de Frações" || d.OwnerID != "usr_b" || d.Questions[0].ID == q.Questions[0].ID {
		t.Fatalf("cópia: %+v", d)
	}
	d.Questions[0].Choices[0] = "mudou"
	if q.Questions[0].Choices[0] != "a" {
		t.Fatal("cópia compartilha alternativas com o original")
	}
}

// QZ-10: lixeira e restauração.
func TestTrashRestore(t *testing.T) {
	q, _ := quiz.New("quz", "ten", "usr", quiz.Input{}, ids(), now)
	if err := q.Trash(now); err != nil || !q.Trashed() {
		t.Fatalf("lixeira: %v", err)
	}
	if err := q.Trash(now); err == nil {
		t.Fatal("lixeira duas vezes deveria dar conflito")
	}
	if err := q.Restore(now); err != nil || q.Trashed() {
		t.Fatalf("restaurar: %v", err)
	}
}

// QZ-05: conversão do banco de questões.
func TestFromBank(t *testing.T) {
	mc := &question.Question{Type: question.TypeMCQ, Prompt: "2+2?", Choices: []string{"3", "4"}, Answer: "4", SkillCodes: []string{"EF01MA01"}}
	got, _, ok := quiz.FromBank(mc, "qq")
	if !ok || got.Type != quiz.TypeQuiz || got.Correct != 1 || got.SkillCodes[0] != "EF01MA01" {
		t.Fatalf("mcq: %+v", got)
	}
	tf := &question.Question{Type: question.TypeTrueFalse, Prompt: "Sol é estrela?", Answer: "false"}
	got, _, ok = quiz.FromBank(tf, "qq")
	if !ok || got.Correct != 1 || got.Choices[1] != "Falso" {
		t.Fatalf("vf: %+v", got)
	}
	for name, c := range map[string]struct {
		q    *question.Question
		want quiz.SkipReason
	}{
		"aberta":         {&question.Question{Type: question.TypeOpen, Prompt: "Explique"}, quiz.SkipOpen},
		"5 alternativas": {&question.Question{Type: question.TypeMCQ, Choices: []string{"a", "b", "c", "d", "e"}, Answer: "a"}, quiz.SkipTooManyChoices},
		"sem resposta":   {&question.Question{Type: question.TypeMCQ, Choices: []string{"a", "b"}, Answer: "z"}, quiz.SkipNoAnswer},
	} {
		if _, reason, ok := quiz.FromBank(c.q, "qq"); ok || reason != c.want {
			t.Errorf("%s: ok=%v reason=%s", name, ok, reason)
		}
	}
}

// QZ-04: imagem validada pelo conteúdo e pelo tamanho.
func TestNewImage(t *testing.T) {
	png := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 10)...)
	img, err := quiz.NewImage("img", "ten", "usr", png, now)
	if err != nil || img.ContentType != "image/png" {
		t.Fatalf("png: %v %+v", err, img)
	}
	if fields(t, mustErr(quiz.NewImage("img", "ten", "usr", []byte("GIF89a..."), now)))["image"] != "invalid_type" {
		t.Fatal("gif deveria ser recusado")
	}
	big := append([]byte{0xFF, 0xD8, 0xFF}, make([]byte, quiz.MaxImageBytes)...)
	if fields(t, mustErr(quiz.NewImage("img", "ten", "usr", big, now)))["image"] != "too_large" {
		t.Fatal("imagem grande deveria ser recusada")
	}
}

func mustErr(_ *quiz.Image, err error) error { return err }
