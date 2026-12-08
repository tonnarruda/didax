package question

import (
	"math/rand/v2"
	"slices"
	"testing"
)

func mcq(answer string, choices ...string) Input {
	return Input{Type: TypeMCQ, Prompt: "P", Answer: answer, Choices: choices, Difficulty: DifficultyMedium, Subject: "Mat", Grade: "6º"}
}

func answerPos(in Input) int { return slices.Index(in.Choices, in.Answer) }

// Caso de produção (2026-12-08): 50 questões, todas com a correta em A.
// Depois do balanceamento cada letra aparece 12 ou 13 vezes, o gabarito
// continua sendo o mesmo texto e nenhuma alternativa some ou duplica.
func TestBalanceAnswersSpreadsLetters(t *testing.T) {
	items := make([]Input, 50)
	for i := range items {
		items[i] = mcq("certa", "certa", "d1", "d2", "d3")
	}
	BalanceAnswers(items, rand.New(rand.NewPCG(1, 2)))

	count := map[int]int{}
	for _, it := range items {
		if it.Answer != "certa" {
			t.Fatalf("gabarito mudou: %q", it.Answer)
		}
		got := slices.Sorted(slices.Values(it.Choices))
		if !slices.Equal(got, []string{"certa", "d1", "d2", "d3"}) {
			t.Fatalf("alternativas alteradas: %v", it.Choices)
		}
		count[answerPos(it)]++
	}
	for pos := range 4 {
		if count[pos] < 12 || count[pos] > 13 {
			t.Fatalf("letras = %v, quer 12 ou 13 de cada", count)
		}
	}
	if err := ValidateInput(items[0]); err != nil {
		t.Fatalf("questão inválida depois do balanceamento: %v", err)
	}
}

// Números diferentes de alternativas são equilibrados separadamente, e a
// posição nunca passa do número de alternativas da questão.
func TestBalanceAnswersMixedChoiceCounts(t *testing.T) {
	items := []Input{}
	for range 6 {
		items = append(items, mcq("c", "c", "x", "y"))
		items = append(items, mcq("c", "c", "x", "y", "z", "w"))
	}
	BalanceAnswers(items, rand.New(rand.NewPCG(3, 4)))
	three, five := map[int]int{}, map[int]int{}
	for _, it := range items {
		p := answerPos(it)
		if p < 0 || p >= len(it.Choices) {
			t.Fatalf("posição %d fora de %v", p, it.Choices)
		}
		if len(it.Choices) == 3 {
			three[p]++
		} else {
			five[p]++
		}
	}
	if three[0] != 2 || three[1] != 2 || three[2] != 2 {
		t.Fatalf("3 alternativas: %v, quer 2 de cada", three)
	}
	if len(five) < 5 {
		t.Fatalf("5 alternativas: %v, quer as 5 letras usadas", five)
	}
}

// Falsificação: o que não pode mudar de lugar fica como veio.
func TestBalanceAnswersKeepsUnsafeItems(t *testing.T) {
	cases := map[string]Input{
		"todas as anteriores": mcq("Todas as anteriores", "a", "b", "c", "Todas as anteriores"),
		"nenhuma das opções":  mcq("a", "a", "b", "c", "Nenhuma das opções acima"),
		"letra no texto":      mcq("A) 1/2", "A) 1/2", "B) 1/3", "C) 1/4"),
		"A e B":               mcq("a e b", "x", "y", "a e b"),
		"repetida":            mcq("a", "a", "b", "b"),
		"gabarito fora":       mcq("z", "a", "b", "c"),
		"verdadeiro ou falso": {Type: TypeTrueFalse, Answer: "true"},
		"discursiva":          {Type: TypeOpen, Answer: "texto"},
	}
	for name, in := range cases {
		items := make([]Input, 8)
		for i := range items {
			items[i] = in
			items[i].Choices = slices.Clone(in.Choices)
		}
		BalanceAnswers(items, rand.New(rand.NewPCG(5, 6)))
		for _, it := range items {
			if !slices.Equal(it.Choices, in.Choices) {
				t.Fatalf("%s: alternativas mudaram de %v para %v", name, in.Choices, it.Choices)
			}
		}
	}
}
