package literacy

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func opsOf(al []AlignedWord) string {
	var out []string
	for _, a := range al {
		out = append(out, string(a.Op))
	}
	return strings.Join(out, " ")
}

// T03: repetição e autocorreção saem das adições.
func TestDisfluencies(t *testing.T) {
	cases := []struct {
		name, ref, read     string
		rep, self, ins, sub int
	}{
		{"repete uma palavra", "o menino foi ao rio", "o menino menino foi ao rio", 1, 0, 0, 0},
		{"repete um trecho", "o menino foi ao rio", "o menino o menino foi ao rio", 2, 0, 0, 0},
		{"tentativa parecida", "ele pescava no rio", "ele pecava pescava no rio", 0, 1, 0, 0},
		{"começo da palavra", "ele pescava no rio", "ele pes- pescava no rio", 0, 1, 0, 0},
		{"volta e corrige", "o menino pescava no rio", "o menino pecava o menino pescava no rio", 2, 1, 0, 0},
		{"corrige o acento", "a avó saiu", "a avô avó saiu", 0, 1, 0, 0},
		{"acréscimo de verdade", "ele foi ao rio", "ele foi depressa ao rio", 0, 0, 1, 0},
		{"artigo a mais longe do outro", "menino viu grande o gato", "o menino viu grande o gato", 0, 0, 1, 0},
		{"erra sem corrigir", "ele pescava no rio", "ele pecava no rio", 0, 0, 0, 1},
	}
	for _, c := range cases {
		ref := TokenizeReference(c.ref)
		m := Measure(ref, words(c.read, 0.9), false, 5)
		if m.Repetitions != c.rep || m.SelfCorrections != c.self || m.Insertions != c.ins || m.Substitutions != c.sub || m.TotalWords != len(ref) {
			t.Errorf("%s: %+v (%s)", c.name, m, opsOf(Align(ref, words(c.read, 0.9))))
		}
		if c.sub == 0 && m.Accuracy != 1 {
			t.Errorf("%s: precisão %v", c.name, m.Accuracy)
		}
	}
}

func TestMarkHesitations(t *testing.T) {
	read := []RecognizedWord{{Text: "Ele", End: 0.3}, {Text: "foi", Start: 1.5, End: 1.8}, {Text: "Ela", Start: 3.5, End: 3.8}}
	al := Align(TokenizeReference("Ele foi. Ela"), read)
	MarkHesitations(al)
	if al[0].Hesitation || !al[1].Hesitation || al[2].Hesitation { // depois do ponto a pausa é esperada
		t.Fatalf("hesitações = %+v", al)
	}
}

// T04: o índice fala da análise, não da leitura.
func TestConfidence(t *testing.T) {
	ref := "o menino pescava no lago com o seu avô"
	cases := []struct {
		name, read string
		conf       float64
		want       ConfidenceLevel
		reason     string
	}{
		{"leitura certa e nítida", ref, 0.95, ConfidenceHigh, ""},
		{"lê com erros, mas nítido", "o menino pecava no largo com o sel avô", 0.95, ConfidenceHigh, ""},
		{"reconhecimento mediano", ref, 0.7, ConfidenceMedium, ""},
		{"reconhecimento fraco", ref, 0.3, ConfidenceLow, "pouca certeza"},
		{"fala sem relação com o texto", "hoje tem prova amanhã depois recreio futebol lanche casa", 0.9, ConfidenceLow, "não corresponde"},
	}
	for _, c := range cases {
		m := Measure(TokenizeReference(ref), words(c.read, c.conf), false, 5)
		DefaultConfidencePolicy.apply(&m)
		reasons := strings.Join(m.ReviewReasons, "; ")
		if m.Confidence.Level != c.want || !strings.Contains(reasons, c.reason) || (c.want == ConfidenceLow) != strings.Contains(reasons, "confiança da análise") {
			t.Errorf("%s: %+v %q", c.name, *m.Confidence, reasons)
		}
		if c.want == ConfidenceLow && !m.NeedsReview {
			t.Errorf("%s: baixa sem revisão", c.name)
		}
	}
	// Um trecho grande que some pode ser falha do reconhecedor.
	short := assessConfidence(Align(TokenizeReference(ref), words("o menino no lago com o seu avô", 0.9)))
	long := assessConfidence(Align(TokenizeReference(ref), words("o menino com o seu avô", 0.9)))
	if short.Match != 1 || long.Match >= 0.7 {
		t.Fatalf("omissão curta %+v, longa %+v", short, long)
	}
	if c := assessConfidence(nil); c.Score != 0 {
		t.Fatalf("sem palavras = %+v", c)
	}
}

// Os limites são configuráveis e valem na fronteira exata.
func TestConfidencePolicy(t *testing.T) {
	for score, want := range map[int]ConfidenceLevel{69: ConfidenceLow, 70: ConfidenceMedium, 89: ConfidenceMedium, 90: ConfidenceHigh} {
		m := ReadingMetrics{Confidence: &ReadingConfidence{Score: score, Clarity: 1}}
		DefaultConfidencePolicy.apply(&m)
		if m.Confidence.Level != want {
			t.Errorf("%d = %s", score, m.Confidence.Level)
		}
	}
	for _, p := range []ConfidencePolicy{{}, {ReviewBelow: -1, HighFrom: 90}, {ReviewBelow: 80, HighFrom: 70}, {ReviewBelow: 70, HighFrom: 101}} {
		if p.Validate() == nil {
			t.Errorf("limite inválido aceito: %+v", p)
		}
	}
	if err := DefaultConfidencePolicy.Validate(); err != nil {
		t.Fatal(err)
	}
}

// Sem palavras, há um motivo só; sem reconhecedor, não há índice.
func TestConfidenceWithoutSpeech(t *testing.T) {
	now := time.Now()
	a := testActivity(t)
	for _, model := range []string{"", "m1"} {
		at := NewReadingAttempt("rat", "sch", a.ID, "al", "Ana", "c", "EF3", now)
		_, _ = at.RecordPart(a, PartText, "k", "audio/webm", 50, now)
		if err := at.ApplyRecognition(a, PartText, Recognition{Model: model}, DefaultConfidencePolicy, now); err != nil {
			t.Fatal(err)
		}
		m := at.Parts[0].Metrics
		if (m.Confidence != nil) != (model != "") || !m.NeedsReview || len(m.ReviewReasons) != 1 {
			t.Fatal(fmt.Sprintf("modelo %q: %+v", model, m))
		}
	}
}
