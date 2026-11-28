package correction

import (
	"strings"
	"testing"
)

// Prova do QA HAIKU-PROMPTS R4: 16 objetivas + 4 abertas, 0,5 cada.
func qaKeys() []ItemKey {
	answers := []string{"623", "543", "144", "13", "1/2", "4/5", "3/4", "4,25", "20", "26 cm", "49 cm²", "150", "Verdadeiro", "Falso", "Falso", "Verdadeiro"}
	keys := make([]ItemKey, 0, 20)
	for i, a := range answers {
		kind := "mcq"
		if i >= 12 {
			kind = "true_false"
		}
		keys = append(keys, ItemKey{ItemIndex: i, Points: 0.5, Answer: a, Type: kind})
	}
	for i := 16; i < 20; i++ {
		keys = append(keys, ItemKey{ItemIndex: i, Points: 0.5, Answer: "resposta modelo", Type: "open"})
	}
	return keys
}

func read(texts ...string) []Answer {
	out := make([]Answer, 0, len(texts))
	for i, t := range texts {
		out = append(out, Answer{ItemIndex: i, Text: t})
	}
	return out
}

// Respostas lidas pela IA no lote real (R4). A IA gravou 6,0 / 8,5 / 7,0;
// pelo gabarito, as três notas são 8,0.
func TestScoreScanRealBatchCases(t *testing.T) {
	cases := []struct {
		name       string
		answers    []Answer
		open       map[int]float64
		want       float64
		wantWrong  string
		aiRecorded float64
	}{
		{
			name:    "Lote 02: 16 objetivas certas, abertas em branco",
			answers: read("623", "543", "144", "13", "1/2", "4/5", "3/4", "4,25", "20", "26 cm", "49 cm²", "150", "true", "false", "false", "true", "", "", "", ""),
			open:    map[int]float64{16: 0, 17: 0, 18: 0, 19: 0},
			want:    8, aiRecorded: 6,
		},
		{
			name:    `Lote 03: Q2 "643", Q7 "75/10", Q9 "25", Q14 "V" errados`,
			answers: read("623", "643", "144", "13", "1/2", "4/5", "75/10", "4,25", "25", "26 cm", "49 cm²", "150", "true", "true", "false", "true", "troco 12,50", "metade", "12 e 20", "6 x 4"),
			open:    map[int]float64{16: 0.5, 17: 0.5, 18: 0.5, 19: 0.5},
			want:    8, wantWrong: "2, 7, 9, 14", aiRecorded: 8.5,
		},
		{
			name:    `Lote 09: Q3 "134" e Q11 "28 cm²" errados, duas abertas em branco`,
			answers: read("623", "543", "134", "13", "1/2", "4/5", "3/4", "4,25", "20", "26 cm", "28 cm²", "150", "true", "false", "false", "true", "troco 12,50", "metade", "", ""),
			open:    map[int]float64{16: 0.5, 17: 0.5, 18: 0, 19: 0},
			want:    8, wantWrong: "3, 11", aiRecorded: 7,
		},
	}
	for _, tc := range cases {
		got, summary := ScoreScan(qaKeys(), tc.answers, tc.open)
		if got != tc.want {
			t.Errorf("%s: nota = %v, quer %v (a IA tinha gravado %v)", tc.name, got, tc.want, tc.aiRecorded)
		}
		if tc.wantWrong != "" && !strings.Contains(summary, "erradas ou em branco: "+tc.wantWrong+")") {
			t.Errorf("%s: resumo sem as erradas %s: %q", tc.name, tc.wantWrong, summary)
		}
		if !strings.HasPrefix(summary, AutoPrefix) {
			t.Errorf("%s: resumo sem o prefixo da correção automática: %q", tc.name, summary)
		}
	}
}

func TestScoreScanClampsAndFlagsOpenPoints(t *testing.T) {
	all := read("623", "543", "144", "13", "1/2", "4/5", "3/4", "4,25", "20", "26 cm", "49 cm²", "150", "true", "false", "false", "true", "a", "b", "c", "d")
	// IA deu mais que o peso numa aberta, negativo noutra e esqueceu duas.
	got, summary := ScoreScan(qaKeys(), all, map[int]float64{16: 3, 17: -1})
	if got != 8.5 { // 8 das objetivas + 0,5 (limitado) + 0 + 0 + 0
		t.Fatalf("nota = %v, quer 8,5", got)
	}
	if !strings.Contains(summary, "discursivas 0,5/2 pontos pela IA") || !strings.Contains(summary, "sem pontuação da IA, revise: 19, 20") {
		t.Fatalf("resumo = %q", summary)
	}
	if !strings.Contains(summary, "objetivas 16/16 certas") || !strings.HasSuffix(summary, "Nota 8,5/10.") {
		t.Fatalf("resumo = %q", summary)
	}
}

func TestScoreScanIgnoresOpenPointsOnObjectives(t *testing.T) {
	// Pontos que a IA mandar para uma objetiva não contam: objetiva é do gabarito.
	got, _ := ScoreScan(qaKeys(), read("errado"), map[int]float64{0: 0.5, 1: 0.5})
	if got != 0 {
		t.Fatalf("nota = %v, quer 0", got)
	}
	if got, _ := ScoreScan(nil, nil, nil); got != 0 {
		t.Fatalf("sem questões = %v", got)
	}
}
