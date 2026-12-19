package opengrade

import (
	"testing"
	"time"
)

func TestNormalizeGroupsEquivalentAnswers(t *testing.T) {
	t.Parallel()

	same := []string{
		"A inclinação do eixo da Terra.",
		"a inclinação do eixo da terra",
		"  A   inclinação do eixo da terra!  ",
		"A INCLINACAO DO EIXO DA TERRA...",
	}
	want := Normalize(same[0])
	if want != "a inclinacao do eixo da terra" {
		t.Fatalf("Normalize = %q", want)
	}
	for _, s := range same[1:] {
		if got := Normalize(s); got != want {
			t.Errorf("Normalize(%q) = %q, quer %q", s, got, want)
		}
	}
}

// Falsificação do PRD: resposta diferente, mesmo que por uma palavra ou por
// pontuação no meio, nunca cai no mesmo grupo nem na mesma chave.
func TestNormalizeKeepsDifferentAnswersApart(t *testing.T) {
	t.Parallel()

	q := Question{Prompt: "Por que existem estações?", Answer: "Inclinação do eixo", Points: 2}
	pairs := [][2]string{
		{"a inclinação do eixo da terra", "a inclinação do eixo da lua"},
		{"2,5", "25"},
		{"não é a distância do sol", "é a distância do sol"},
	}
	for _, p := range pairs {
		if Normalize(p[0]) == Normalize(p[1]) {
			t.Errorf("%q e %q normalizaram igual", p[0], p[1])
		}
		if CacheKey("sch_a", q, Normalize(p[0])) == CacheKey("sch_a", q, Normalize(p[1])) {
			t.Errorf("%q e %q deram a mesma chave", p[0], p[1])
		}
	}
}

func TestCacheKeyChangesWithSchoolAndQuestion(t *testing.T) {
	t.Parallel()

	q := Question{Prompt: "Por que existem estações?", Answer: "Inclinação do eixo", Points: 2}
	ans := Normalize("a inclinação do eixo")
	base := CacheKey("sch_a", q, ans)
	if CacheKey("sch_b", q, ans) == base {
		t.Fatal("escolas diferentes não podem dividir a chave")
	}
	for name, other := range map[string]Question{
		"gabarito":  {Prompt: q.Prompt, Answer: "Inclinação do eixo terrestre", Points: 2},
		"enunciado": {Prompt: "Por que existem as estações do ano?", Answer: q.Answer, Points: 2},
		"nota máx.": {Prompt: q.Prompt, Answer: q.Answer, Points: 3},
	} {
		if CacheKey("sch_a", other, ans) == base {
			t.Errorf("mudar o %s não mudou a chave", name)
		}
	}
	// Só formatação do enunciado (espaço, maiúscula) não muda a chave.
	if CacheKey("sch_a", Question{Prompt: "  por que existem   estações? ", Answer: q.Answer, Points: 2}, ans) != base {
		t.Fatal("espaço e maiúscula no enunciado mudaram a chave")
	}
}

func TestPartsAndBlocks(t *testing.T) {
	t.Parallel()

	cases := []struct {
		n      int
		parts  []int
		blocks int
	}{
		{0, nil, 0},
		{1, []int{1}, 1},
		{10, []int{10}, 1},
		{11, []int{11}, 2},
		{40, []int{40}, 4},
		{41, []int{21, 20}, 5},
		{80, []int{40, 40}, 8},
		{81, []int{27, 27, 27}, 9},
	}
	for _, c := range cases {
		got := Parts(c.n)
		if len(got) != len(c.parts) {
			t.Fatalf("Parts(%d) = %v, quer %v", c.n, got, c.parts)
		}
		for i := range got {
			if got[i] != c.parts[i] {
				t.Fatalf("Parts(%d) = %v, quer %v", c.n, got, c.parts)
			}
		}
		if b := Blocks(got); b != c.blocks {
			t.Errorf("Blocks(Parts(%d)) = %d, quer %d", c.n, b, c.blocks)
		}
	}
}

func TestEntryValidityAndPriority(t *testing.T) {
	t.Parallel()

	ai := Entry{Source: SourceAI, PromptVersion: "v1", Model: "m1", UpdatedAt: time.Now()}
	if !ai.ValidFor("v1", "m1") || ai.ValidFor("v2", "m1") || ai.ValidFor("v1", "m2") {
		t.Fatal("nota da IA só vale com o mesmo prompt e modelo")
	}
	teacher := Entry{Source: SourceTeacher, PromptVersion: "v1", Model: "m1"}
	if !teacher.ValidFor("v9", "outro") {
		t.Fatal("nota do professor vale com qualquer prompt")
	}
	if Prefer(teacher, ai) {
		t.Fatal("IA não pode sobrescrever a nota do professor")
	}
	if !Prefer(ai, teacher) || !Prefer(ai, ai) || !Prefer(teacher, teacher) {
		t.Fatal("professor substitui IA; mesma origem atualiza")
	}
}

func TestRoundPoints(t *testing.T) {
	t.Parallel()

	if p, ok := RoundPoints(1.26, 2); !ok || p != 1.3 {
		t.Fatalf("RoundPoints(1.26) = %v %v", p, ok)
	}
	if _, ok := RoundPoints(2.5, 2); ok {
		t.Fatal("acima da máxima tem de ser recusada")
	}
	if _, ok := RoundPoints(-0.1, 2); ok {
		t.Fatal("negativa tem de ser recusada")
	}
	if p, ok := RoundPoints(2, 2); !ok || p != 2 {
		t.Fatal("a máxima vale")
	}
}
