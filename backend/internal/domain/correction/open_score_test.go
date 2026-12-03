package correction

import (
	"reflect"
	"strings"
	"testing"
	"time"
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
func TestScoreWithOpenRealBatchCases(t *testing.T) {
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
		got, summary := ScoreWithOpen(qaKeys(), tc.answers, tc.open)
		if got != tc.want {
			t.Errorf("%s: nota = %v, quer %v (a IA tinha gravado %v)", tc.name, got, tc.want, tc.aiRecorded)
		}
		// A soma questão a questão dá a mesma nota que o resumo.
		if items := ScoreItems(qaKeys(), tc.answers, tc.open, nil, nil); ScoreFromItems(items) != tc.want || len(items) != 20 {
			t.Errorf("%s: soma das questões = %v, quer %v", tc.name, ScoreFromItems(items), tc.want)
		}
		if tc.wantWrong != "" && !strings.Contains(summary, "erradas ou em branco: "+tc.wantWrong+")") {
			t.Errorf("%s: resumo sem as erradas %s: %q", tc.name, tc.wantWrong, summary)
		}
		if !strings.HasPrefix(summary, AutoPrefix) {
			t.Errorf("%s: resumo sem o prefixo da correção automática: %q", tc.name, summary)
		}
	}
}

func TestScoreWithOpenClampsAndFlagsOpenPoints(t *testing.T) {
	all := read("623", "543", "144", "13", "1/2", "4/5", "3/4", "4,25", "20", "26 cm", "49 cm²", "150", "true", "false", "false", "true", "a", "b", "c", "d")
	// IA deu mais que o peso numa aberta, negativo noutra e esqueceu duas.
	got, summary := ScoreWithOpen(qaKeys(), all, map[int]float64{16: 3, 17: -1})
	if got != 8.5 { // 8 das objetivas + 0,5 (limitado) + 0 + 0 + 0
		t.Fatalf("nota = %v, quer 8,5", got)
	}
	items := ScoreItems(qaKeys(), all, map[int]float64{16: 3, 17: -1}, nil, nil)
	if items[16].Points != 0.5 || items[17].Points != 0 || items[18].Points != 0 || ScoreFromItems(items) != 8.5 {
		t.Fatalf("questões = %+v", items[16:])
	}
	if !strings.Contains(summary, "discursivas 0,5/2 pontos sugeridos pela IA") || !strings.Contains(summary, "sem pontuação, revise: 19, 20") {
		t.Fatalf("resumo = %q", summary)
	}
	if !strings.Contains(summary, "objetivas 16/16 certas") || !strings.HasSuffix(summary, "Nota 8,5/10.") {
		t.Fatalf("resumo = %q", summary)
	}
}

func TestScoreWithOpenIgnoresOpenPointsOnObjectives(t *testing.T) {
	// Pontos que a IA mandar para uma objetiva não contam: objetiva é do gabarito.
	got, _ := ScoreWithOpen(qaKeys(), read("errado"), map[int]float64{0: 0.5, 1: 0.5})
	if got != 0 {
		t.Fatalf("nota = %v, quer 0", got)
	}
	if items := ScoreItems(qaKeys(), read("errado"), map[int]float64{0: 0.5, 1: 0.5}, nil, nil); items[0].Points != 0 || items[0].Source != SourceAnswerKey {
		t.Fatalf("objetiva pontuada de fora: %+v", items[0])
	}
	if got, _ := ScoreWithOpen(nil, nil, nil); got != 0 {
		t.Fatalf("sem questões = %v", got)
	}
}

func TestScoreItemsSourcesCommentsAndScale(t *testing.T) {
	keys := []ItemKey{
		{ItemIndex: 0, Points: 1, Answer: "true", Type: "true_false"},
		{ItemIndex: 1, Points: 1, Answer: "false", Type: "true_false"},
		{ItemIndex: 2, Points: 0, Answer: "x", Type: "open"}, // peso 0 conta como 1
		{ItemIndex: 3, Points: 2, Answer: "y", Type: "open"},
	}
	items := ScoreItems(keys, read("Verdadeiro", "Verdadeiro", "a", "b"),
		map[int]float64{2: 0.5, 3: 2}, map[int]string{2: "Faltou a causa."}, map[int]ScoreSource{3: SourceTeacher})
	want := []ItemScore{
		{ItemIndex: 0, Points: 1, Max: 1, Source: SourceAnswerKey},
		{ItemIndex: 1, Points: 0, Max: 1, Source: SourceAnswerKey},
		{ItemIndex: 2, Points: 0.5, Max: 1, Comment: "Faltou a causa.", Source: SourceAI},
		{ItemIndex: 3, Points: 2, Max: 2, Source: SourceTeacher},
	}
	for i := range want {
		if !reflect.DeepEqual(items[i], want[i]) {
			t.Fatalf("questão %d = %+v, quer %+v", i, items[i], want[i])
		}
	}
	if got := ScoreFromItems(items); got != 7 { // 3,5 de 5
		t.Fatalf("nota = %v, quer 7", got)
	}
}

func TestGradeItemsKeepsBreakdownAndManualGradeClearsIt(t *testing.T) {
	s := &Submission{Status: StatusPending}
	items := []ItemScore{
		{ItemIndex: 0, Points: 1, Max: 1, Source: SourceAnswerKey},
		{ItemIndex: 1, Points: 0.7, Max: 2, Source: SourceAI},
	}
	if err := s.GradeItems(items, "ok", false, time.Time{}); err != nil {
		t.Fatal(err)
	}
	if s.Status != StatusPending || *s.Score != 5.7 || len(s.ItemScores) != 2 {
		t.Fatalf("sugerida = %+v", s)
	}
	if hidden := s.HideUngraded(); hidden.ItemScores != nil || hidden.Score != nil {
		t.Fatalf("aluno viu a divisão pendente: %+v", hidden)
	}
	if err := s.GradeItems(items, "ok", true, time.Time{}); err != nil || s.Status != StatusGraded {
		t.Fatalf("final = %+v, %v", s, err)
	}
	if err := s.Grade(9, "ajuste", time.Time{}); err != nil || s.ItemScores != nil {
		t.Fatalf("nota total digitada manteve divisão que não soma: %+v", s.ItemScores)
	}
	if err := (&Submission{}).GradeItems(nil, "", true, time.Time{}); err == nil {
		t.Fatal("quer erro sem questões")
	}
}

func TestSummaryFromItemsMatchesSavedPoints(t *testing.T) {
	t.Parallel()

	items := []ItemScore{
		{ItemIndex: 0, Points: 1, Max: 1, Source: SourceAnswerKey},
		{ItemIndex: 1, Points: 0, Max: 1, Source: SourceAnswerKey},
		{ItemIndex: 2, Points: 0.25, Max: 0.5, Source: SourceAI, Comment: "Incompleta."},
		{ItemIndex: 3, Points: 0.4, Max: 0.5, Source: SourceTeacher},
	}
	got := SummaryFromItems(items, false)
	want := "Correção automática: objetivas 1/2 certas pelo gabarito (erradas ou em branco: 2); discursivas 0,65/1 pontos sugeridos pela IA. Nota 5,5/10.\nQuestão 3: Incompleta."
	if got != want {
		t.Fatalf("sugestão:\n got %q\nwant %q", got, want)
	}
	if final := SummaryFromItems(items, true); !strings.Contains(final, "0,65/1 pontos dados pelo professor. Nota 5,5/10.") {
		t.Fatalf("final = %q", final)
	}
	// Só objetivas: sem parte de discursivas.
	if only := SummaryFromItems(items[:2], true); only != "Correção automática: objetivas 1/2 certas pelo gabarito (erradas ou em branco: 2). Nota 5/10." {
		t.Fatalf("só objetivas = %q", only)
	}
	if SummaryFromItems(nil, true) != "" {
		t.Fatal("sem questões deveria ser vazio")
	}
}
