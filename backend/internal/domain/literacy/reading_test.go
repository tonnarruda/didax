package literacy

import (
	"strings"
	"testing"
	"time"
)

// words gera palavras reconhecidas a cada 0,4 s (0,3 s de fala + 0,1 de intervalo).
func words(text string, conf float64) []RecognizedWord {
	var out []RecognizedWord
	t := 0.0
	for _, w := range strings.Fields(text) {
		out = append(out, RecognizedWord{Text: w, Start: t, End: t + 0.3, Confidence: conf})
		t += 0.4
	}
	return out
}

func TestAlign(t *testing.T) {
	ref := TokenizeReference("O menino, feliz, pescava no rio.")
	al := Align(ref, words("o MENINO feliz pecava no no rio", 0.9))
	var ops []AlignOp
	for _, a := range al {
		ops = append(ops, a.Op)
	}
	want := []AlignOp{OpCorrect, OpCorrect, OpCorrect, OpSubstitution, OpCorrect, OpRepetition, OpCorrect}
	if len(ops) != len(want) {
		t.Fatalf("ops = %v", ops)
	}
	for i := range want {
		if ops[i] != want[i] {
			t.Fatalf("ops = %v, quer %v", ops, want)
		}
	}
	al = Align(TokenizeReference("Ele foi à praia"), words("ele foi praia", 0.9))
	if al[2].Op != OpOmission || al[2].Ref != "à" {
		t.Fatalf("omissão = %+v", al)
	}
	if got := TokenizeReference("Era — uma vez..."); len(got) != 3 {
		t.Fatalf("tokens = %v", got)
	}
}

// PRD §5.4: (lidas − incorretas) / minutos; omissões do fim não contam.
func TestMeasure(t *testing.T) {
	ref := TokenizeReference(strings.Repeat("palavra ", 50))
	read := words(strings.Repeat("palavra ", 30), 0.9) // 30 palavras em 11,9 s, parou no meio
	m := Measure(ref, read, false, 15)
	if m.TotalWords != 30 || m.Correct != 30 || m.Omissions != 0 {
		t.Fatalf("contagem = %+v", m)
	}
	if m.Accuracy != 1 || m.WCPM < 150 || m.WCPM > 152 {
		t.Fatalf("wcpm %v precisão %v", m.WCPM, m.Accuracy)
	}
	// Uma troca e uma omissão no meio.
	read = words("o menino fui rio", 0.9)
	m = Measure(TokenizeReference("o menino foi ao rio"), read, false, 5)
	if m.Substitutions != 1 || m.Omissions != 1 || m.Correct != 3 || m.Accuracy != 0.6 {
		t.Fatalf("erros = %+v", m)
	}
	// Teste de fluência: só os primeiros 60 s.
	long := words(strings.Repeat("casa ", 200), 0.9) // 80 s de leitura
	m = Measure(TokenizeReference(strings.Repeat("casa ", 200)), long, true, 85)
	if m.DurationSeconds != TestPartSeconds || m.Correct != 151 {
		t.Fatalf("parte cronometrada = duração %v corretas %d", m.DurationSeconds, m.Correct)
	}
	// Incerteza: nada reconhecido ou reconhecimento ruim.
	if m := Measure(ref, nil, false, 10); !m.NeedsReview {
		t.Fatal("sem palavras deveria pedir revisão")
	}
	if m := Measure(ref[:10], words(strings.Repeat("palavra ", 10), 0.3), false, 5); !m.NeedsReview || m.Unrecognized != 10 {
		t.Fatalf("reconhecimento ruim = %+v", m)
	}
}

func TestProsody(t *testing.T) {
	ref := TokenizeReference("Era uma vez. Um menino feliz. Ele pescava.")
	good := []RecognizedWord{}
	tm := 0.0
	for _, w := range ref {
		good = append(good, RecognizedWord{Text: w, Start: tm, End: tm + 0.3, Confidence: 1})
		tm += 0.35
		if strings.ContainsAny(w, ".") {
			tm += 0.4 // pausa na pontuação
		}
	}
	if p := Measure(ref, good, false, 6).Prosody; p.Label != "boa" || p.PunctuationPauses != 1 {
		t.Fatalf("leitura com pausas certas = %+v", p)
	}
	choppy := []RecognizedWord{}
	tm = 0
	for _, w := range ref {
		choppy = append(choppy, RecognizedWord{Text: w, Start: tm, End: tm + 0.3, Confidence: 1})
		tm += 1.5 // pausa longa entre todas as palavras
	}
	if p := Measure(ref, choppy, false, 15).Prosody; p.Label == "boa" || p.LongMidPauses == 0 {
		t.Fatalf("leitura silabada = %+v", p)
	}
}

// D-04: cortes do 2º ano.
func TestSuggestProfile(t *testing.T) {
	s := CAEdScale2023
	cases := []struct {
		name          string
		words, pseudo int
		wcpm, acc     float64
		want          ReaderProfile
		confirm       bool
	}{
		{"fluente", 40, 30, 70, 0.95, ReaderFluent, false},
		{"rápido mas impreciso não é fluente", 40, 30, 80, 0.85, ReaderBeginner, false},
		{"iniciante", 11, 6, 40, 0.9, ReaderBeginner, false},
		{"pseudopalavras de menos", 20, 5, 30, 0.8, PreReader4, true},
		{"lê algumas palavras", 4, 1, 5, 0.5, PreReader4, true},
		{"não leu", 0, 0, 0, 0, PreReader1, true},
	}
	for _, c := range cases {
		p, confirm := SuggestProfile(s, ReadingMetrics{Correct: c.words}, ReadingMetrics{Correct: c.pseudo}, ReadingMetrics{WCPM: c.wcpm, Accuracy: c.acc})
		if p != c.want || confirm != c.confirm {
			t.Errorf("%s: %s %v, quer %s %v", c.name, p, confirm, c.want, c.confirm)
		}
	}
	if !ProfileAppliesTo("EF2") || ProfileAppliesTo("EF3") {
		t.Fatal("perfil só no 2º ano (D-05)")
	}
}

func TestNewReadingActivity(t *testing.T) {
	now := time.Now()
	text, err := NewReadingText("rt", "sch", "u", ReadingTextInput{Title: "O rio", Content: "O menino foi ao rio pescar com o avô.", Grade: "EF2"}, now)
	if err != nil || text.WordCount != 9 {
		t.Fatalf("texto = %+v %v", text, err)
	}
	if _, err := NewReadingActivity("ra", "sch", "u", text, ReadingActivityInput{Kind: ReadingTest, ClassIDs: []string{"c"}, Words: []string{"a"}}, now); err == nil {
		t.Fatal("teste sem as listas aceito")
	}
	a, err := NewReadingActivity("ra", "sch", "u", text, ReadingActivityInput{Kind: ReadingTest, ClassIDs: []string{"c"},
		Words: strings.Fields("casa bola sapo mala dado gato pato rato vaca fada"), Pseudowords: strings.Fields("bapo cuta delo fime gosa hupa"),
		Questions: []ReadingQuestion{{ID: "q1", Kind: "mcq", Prompt: "Quem pescava?", Choices: []string{"O menino", "A mãe"}, Answer: 0}}}, now)
	if err != nil || len(a.Parts()) != 3 || a.Reference(PartWords) == "" {
		t.Fatalf("teste = %+v %v", a, err)
	}
	bad := ReadingActivityInput{ClassIDs: []string{"c"}, Questions: []ReadingQuestion{{Kind: "mcq", Prompt: "x", Choices: []string{"a"}, Answer: 3}}}
	if _, err := NewReadingActivity("rb", "sch", "u", text, bad, now); err == nil {
		t.Fatal("questão inválida aceita")
	}
}

// T01: diferença só de acento ou cedilha vira dúvida; caixa, pontuação e
// grafias de mesmo som, não.
func TestAccentDoubt(t *testing.T) {
	cases := []struct {
		ref, read string
		op        AlignOp
		doubt     bool
	}{
		{"avó", "avô", OpCorrect, true},
		{"caça", "caca", OpCorrect, true},
		{"sabia", "sabiá", OpCorrect, true},
		{"Avó,", "avó", OpCorrect, false},
		{"avó", "avo\u0301", OpCorrect, false}, // acento decomposto
		{"à", "a", OpCorrect, false},
		{"Àquela", "aquela", OpCorrect, false},
		{"têm", "tem", OpCorrect, false},
		{"contêm", "contém", OpCorrect, false},
		{"avó", "ave", OpSubstitution, false},
	}
	for _, c := range cases {
		al := Align([]string{c.ref}, words(c.read, 0.9))
		if len(al) != 1 || al[0].Op != c.op || al[0].Accent != c.doubt {
			t.Errorf("%s lido %s = %+v", c.ref, c.read, al)
		}
	}
	// Entre duas leituras, a de acento certo é a que casa com o texto.
	al := Align([]string{"avó"}, words("avô avó", 0.9))
	if len(al) != 2 || al[0].Op != OpSelfCorrection || al[1].Op != OpCorrect || al[1].Accent {
		t.Fatalf("desempate = %+v", al)
	}
	m := Measure(TokenizeReference("A avó saiu cedo"), words("a avô saiu cedo", 0.9), false, 5)
	if m.AccentDoubts != 1 || m.Correct != 4 || !m.NeedsReview || len(m.ReviewReasons) != 1 {
		t.Fatalf("medida = %+v", m)
	}
	if m := Measure(TokenizeReference("A avó saiu cedo"), words("a avó saiu cedo", 0.9), false, 5); m.NeedsReview {
		t.Fatalf("leitura certa pediu revisão: %+v", m)
	}
}
