package scan_test

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/scan"
)

// RN-P2-03 e P2-05: como a nota inteira e a "+½" viram a nota da linha.
func TestGradeFromMarks(t *testing.T) {
	r, b, m, a, u := scan.StateRecognized, scan.StateBlank, scan.StateMultiple, scan.StateAmbiguous, scan.StateUnreadable
	cases := []struct {
		name      string
		max       float64
		intState  string
		intChoice int
		half      string
		state     string
		points    float64
		resolved  bool
	}{
		{"inteiro", 5, r, 3, b, r, 3, true},
		{"inteiro e meio", 5, r, 3, r, r, 3.5, true},
		{"zero", 5, r, 0, b, r, 0, true},
		{"máximo com meio", 2.5, r, 2, r, r, 2.5, true},
		{"acima do máximo", 2, r, 2, r, scan.StateOverMax, 0, false},
		{"em branco", 5, b, -1, b, b, 0, false},
		{"meio sozinho", 5, b, -1, r, a, 0, false},
		{"dois inteiros", 5, m, -1, b, m, 0, false},
		{"meio duvidoso", 5, r, 2, a, a, 0, false},
		{"ilegível", 5, u, -1, b, u, 0, false},
	}
	for _, c := range cases {
		got := scan.GradeFromMarks(4, c.max, c.intState, c.intChoice, c.half, nil, 0.9)
		if got.State != c.state || got.Points != c.points || got.Resolved() != c.resolved || !got.GradeRow() {
			t.Fatalf("%s: %+v", c.name, got)
		}
	}
}

// Revisão da linha de nota: exige nota, dentro da escala, uma casa decimal.
func TestReviewGradeRow(t *testing.T) {
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	p := &scan.Page{Status: scan.StatusNeedsReview, Answers: []scan.Answer{
		{ItemIndex: 0, Type: question.TypeMCQ, State: scan.StateRecognized, Choice: 1, Fills: []float64{0, 1}},
		scan.GradeFromMarks(1, 3, scan.StateBlank, -1, scan.StateBlank, nil, 1),
	}}
	if p.Pending() != 1 {
		t.Fatalf("pendentes = %d", p.Pending())
	}
	for _, bad := range []float64{-0.5, 3.5, 1.25} {
		v := bad
		if err := p.Review(map[int]scan.Decision{1: {Points: &v}}, nil, "u", now); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
			t.Fatalf("nota %v aceita: %v", bad, err)
		}
	}
	if err := p.Review(map[int]scan.Decision{1: {}}, nil, "u", now); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("sem nota: %v", err)
	}
	v := 2.7
	if err := p.Review(map[int]scan.Decision{1: {Points: &v}}, nil, "u", now); err != nil {
		t.Fatal(err)
	}
	if p.Pending() != 0 || p.OpenPoints()[1] != 2.7 {
		t.Fatalf("revisada: %+v", p.Answers[1])
	}
	if got := p.CorrectionAnswers(map[int][]string{0: {"a", "b"}}); len(got) != 1 || got[0].ItemIndex != 0 {
		t.Fatalf("respostas para o gabarito = %+v", got)
	}
}

// RN-U06: quadro ilegível fica pendente; o professor digita o texto na
// revisão, e o texto vai para a correção. Quadro em branco não gera resposta.
func TestWrittenAnswersReview(t *testing.T) {
	p := &scan.Page{Status: scan.StatusNeedsReview, Answers: []scan.Answer{
		{ItemIndex: 2, Type: question.TypeOpen, Written: true, State: scan.StateUnreadable, Choice: -1},
		{ItemIndex: 3, Type: question.TypeOpen, Written: true, State: scan.StateBlank, Choice: -1},
		{ItemIndex: 4, Type: question.TypeOpen, Written: true, State: scan.StateRecognized, Text: "a rotação", Choice: -1},
	}}
	if p.Pending() != 1 || p.Answers[0].GradeRow() {
		t.Fatalf("pendentes = %d", p.Pending())
	}
	if err := p.Review(map[int]scan.Decision{2: {}}, nil, "usr", time.Now()); err == nil {
		t.Fatal("revisão de quadro escrito sem texto tem de ser recusada")
	}
	text := "  a inclinação do eixo "
	if err := p.Review(map[int]scan.Decision{2: {Text: &text}}, nil, "usr", time.Now()); err != nil {
		t.Fatal(err)
	}
	got := p.CorrectionAnswers(nil)
	if p.Pending() != 0 || len(got) != 2 || got[0].Text != "a inclinação do eixo" || got[1].Text != "a rotação" {
		t.Fatalf("respostas = %+v", got)
	}
}
