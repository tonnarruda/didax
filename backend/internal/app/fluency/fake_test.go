package fluency

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/fluency"
)

func TestFakeAnalyzerMarksOneSubstitution(t *testing.T) {
	a := NewFakeAnalyzer()
	got, q, err := a.Analyze(context.Background(), []byte("x"), "O gato subiu na árvore.", 3)
	if err != nil || !q.Valid {
		t.Fatalf("análise: %v %+v", err, q)
	}
	if len(got.Tokens) != 5 || got.Tokens[2].Status != "substitution" {
		t.Fatalf("tokens = %+v", got.Tokens)
	}
	for _, tok := range got.Tokens {
		if tok.SectionType != "body" {
			t.Fatalf("token do corpo deve ter section_type body: %+v", tok)
		}
	}
}

func TestFakeAnalyzerIsolatesTitleTokens(t *testing.T) {
	a := NewFakeAnalyzer()
	got, _, err := a.Analyze(context.Background(), []byte("x"), "O gato\nO gato subiu na árvore.", 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Tokens) < 2 || got.Tokens[0].SectionType != "title" || got.Tokens[0].Expected != "O" {
		t.Fatalf("título isolado: %+v", got.Tokens)
	}
	body := 0
	for _, tok := range got.Tokens {
		if tok.SectionType == "body" {
			body++
		}
	}
	if body != 5 {
		t.Fatalf("corpo com 5 palavras, veio %d", body)
	}
}

func TestFakeAnalyzerWordListDoesNotRequireSentences(t *testing.T) {
	a := NewFakeAnalyzer()
	got, _, err := a.Analyze(context.Background(), []byte("x"), "casa\nbola\npato\nlua\nsol", 1, fluency.MaterialWords)
	if err != nil {
		t.Fatal(err)
	}
	if got.Classification.Tier == "" {
		t.Fatal("lista precisa de faixa sugerida")
	}
	if len(got.Tokens) != 5 {
		t.Fatalf("tokens = %d", len(got.Tokens))
	}
}
