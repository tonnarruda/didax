package fluency

import (
	"testing"
	"time"
)

func TestMetricsFollowPRDFormulas(t *testing.T) {
	tokens := []Token{
		{Index: 0, Expected: "A", Status: TokenCorrect},
		{Index: 1, Expected: "menina", Status: TokenCorrect},
		{Index: 2, Expected: "gosta", Status: TokenSubstitution},
		{Index: 3, Expected: "de", Status: TokenOmission},
		{Index: 4, Expected: "brincar", Status: TokenCorrect},
		{Index: 5, Expected: "", Status: TokenInsertion},
		{Index: 6, Expected: "muito", Status: TokenSelfCorrection},
		{Index: 7, Expected: "hoje", Status: TokenRepetition},
	}
	m := ComputeMetrics(tokens, 60, DefaultErrorRules())
	if m.ElapsedS != 60 {
		t.Fatalf("elapsed_s = %v", m.ElapsedS)
	}
	// total_tokens_read: tokens com emissão (não omissão).
	if m.TotalTokensRead != 7 {
		t.Fatalf("total_tokens_read = %d", m.TotalTokensRead)
	}
	if m.CorrectTokens != 3 {
		t.Fatalf("correct_tokens = %d", m.CorrectTokens)
	}
	// substitution + omission + insertion
	if m.UncorrectedErrors != 3 {
		t.Fatalf("uncorrected_errors = %d", m.UncorrectedErrors)
	}
	if m.PPM != 7 {
		t.Fatalf("ppm = %v", m.PPM)
	}
	if m.PCPM != 4 {
		t.Fatalf("pcpm = %v", m.PCPM)
	}
	wantAcc := 3.0 / 7.0 * 100
	if m.AccuracyPct != wantAcc {
		t.Fatalf("accuracy_pct = %v, want %v", m.AccuracyPct, wantAcc)
	}
}

func TestSelfCorrectionIsNotUncorrectedError(t *testing.T) {
	tokens := []Token{
		{Index: 0, Expected: "casa", Status: TokenSelfCorrection},
		{Index: 1, Expected: "azul", Status: TokenCorrect},
	}
	m := ComputeMetrics(tokens, 60, DefaultErrorRules())
	if m.UncorrectedErrors != 0 {
		t.Fatalf("autocorreção não entra como erro bruto: %d", m.UncorrectedErrors)
	}
	if m.SelfCorrectionCount != 1 {
		t.Fatalf("self_correction_count = %d", m.SelfCorrectionCount)
	}
}

func TestRepetitionAndSyllabificationFollowYearRules(t *testing.T) {
	tokens := []Token{
		{Index: 0, Expected: "bola", Status: TokenRepetition},
		{Index: 1, Expected: "caiu", Status: TokenSyllabification},
	}
	strict := ErrorRules{CountRepetition: true, CountSyllabification: true}
	m := ComputeMetrics(tokens, 60, strict)
	if m.UncorrectedErrors != 2 {
		t.Fatalf("regras do ano devem contar repetição e silabação: %d", m.UncorrectedErrors)
	}
	loose := ComputeMetrics(tokens, 60, DefaultErrorRules())
	if loose.UncorrectedErrors != 0 {
		t.Fatalf("padrão v1 não conta repetição nem silabação: %d", loose.UncorrectedErrors)
	}
}

func TestRatesOfSyllabificationAndRepetition(t *testing.T) {
	tokens := []Token{
		{Expected: "a", Status: TokenCorrect},
		{Expected: "b", Status: TokenSyllabification},
		{Expected: "c", Status: TokenRepetition},
		{Expected: "d", Status: TokenCorrect},
	}
	m := ComputeMetrics(tokens, 60, DefaultErrorRules())
	if m.SyllabificationRate != 0.25 || m.RepetitionRate != 0.25 {
		t.Fatalf("rates = %v %v", m.SyllabificationRate, m.RepetitionRate)
	}
}

func TestSelfCorrectionRateIsReported(t *testing.T) {
	tokens := []Token{
		{Expected: "a", Status: TokenCorrect},
		{Expected: "b", Status: TokenSelfCorrection},
		{Expected: "c", Status: TokenCorrect},
		{Expected: "d", Status: TokenCorrect},
	}
	m := ComputeMetrics(tokens, 60, DefaultErrorRules())
	if m.SelfCorrectionCount != 1 {
		t.Fatalf("self_correction_count = %d", m.SelfCorrectionCount)
	}
	if m.SelfCorrectionRate != 0.25 {
		t.Fatalf("self_correction_rate = %v", m.SelfCorrectionRate)
	}
}

func TestHesitationRateIsReported(t *testing.T) {
	tokens := []Token{
		{Expected: "a", Status: TokenCorrect},
		{Expected: "b", Status: TokenHesitation},
		{Expected: "c", Status: TokenCorrect},
		{Expected: "d", Status: TokenCorrect},
	}
	m := ComputeMetrics(tokens, 60, DefaultErrorRules())
	if m.HesitationRate != 0.25 {
		t.Fatalf("hesitation_rate = %v", m.HesitationRate)
	}
}

func TestZeroElapsedDoesNotDivide(t *testing.T) {
	m := ComputeMetrics([]Token{{Status: TokenCorrect}}, 0, DefaultErrorRules())
	if m.PPM != 0 || m.PCPM != 0 {
		t.Fatalf("sem tempo não há velocidade: %+v", m)
	}
}

func TestElapsedSFromFirstEmissionToWindowEnd(t *testing.T) {
	tokens := []Token{
		{Expected: "a", Status: TokenOmission, StartMS: 0, EndMS: 0},
		{Expected: "b", Status: TokenCorrect, StartMS: 2000, EndMS: 2400},
		{Expected: "c", Status: TokenCorrect, StartMS: 50000, EndMS: 51000},
	}
	got := ElapsedSeconds(tokens, 60)
	if got != 58 {
		t.Fatalf("elapsed_s = %v, quer 58 (primeira emissão aos 2s até o fim da janela de 60s)", got)
	}
	short := ElapsedSeconds(tokens, 13)
	if short != 11 {
		t.Fatalf("janela curta: elapsed_s = %v, quer 11", short)
	}
	capped := ElapsedSeconds([]Token{{Status: TokenCorrect, StartMS: 2000, EndMS: 2500}}, 90)
	if capped != 60 {
		t.Fatalf("janela normalizada em 60s: elapsed_s = %v", capped)
	}
}

// evenTokens espalha n palavras certas, uma a cada stepMS, a partir de startMS.
func evenTokens(n, startMS, stepMS int) []Token {
	out := make([]Token, n)
	for i := range out {
		at := startMS + i*stepMS
		out[i] = Token{Index: i, Expected: "gato", Status: TokenCorrect, StartMS: at, EndMS: at + 300}
	}
	return out
}

func TestTextSpeedCountsOnlyWordsInsideTheWindow(t *testing.T) {
	// 92 palavras em 120s: cerca de 46 por minuto, nunca 92.
	tokens := evenTokens(92, 1000, 1300)
	elapsed := ReadingElapsed(MaterialText, tokens, 120.6)
	m := ComputeMetrics(ReadingTokens(MaterialText, tokens), elapsed, DefaultErrorRules())
	if elapsed != 60 || m.TotalTokensRead != 47 || m.PCPM != 47 {
		t.Fatalf("elapsed=%v lidas=%d pcpm=%v", elapsed, m.TotalTokensRead, m.PCPM)
	}
}

func TestWindowDropsOmissionsNextToTheCut(t *testing.T) {
	tokens := []Token{
		{Status: TokenCorrect, StartMS: 0, EndMS: 300},
		{Status: TokenOmission},
		{Status: TokenCorrect, StartMS: 59900, EndMS: 60200},
		{Status: TokenOmission},
		{Status: TokenCorrect, StartMS: 60000, EndMS: 60400},
		{Status: TokenOmission},
	}
	if got := ReadingTokens(MaterialText, tokens); len(got) != 3 {
		t.Fatalf("palavras na janela = %d, quer 3", len(got))
	}
}

func TestShortReadingKeepsAllWords(t *testing.T) {
	tokens := append(evenTokens(10, 0, 500), Token{Status: TokenOmission})
	if got := ReadingTokens(MaterialText, tokens); len(got) != 11 {
		t.Fatalf("leitura curta mantém a omissão final: %d", len(got))
	}
	untimed := []Token{{Status: TokenCorrect}, {Status: TokenCorrect}}
	if got := ReadingTokens(MaterialText, untimed); len(got) != 2 {
		t.Fatalf("sem tempos não há corte: %d", len(got))
	}
}

func TestWordListCountsWholeReading(t *testing.T) {
	tokens := evenTokens(15, 1000, 4700)
	if got := ReadingTokens(MaterialWords, tokens); len(got) != 15 {
		t.Fatalf("a lista não corta palavra: %d", len(got))
	}
	if got := ReadingElapsed(MaterialWords, tokens, 71); got != 70 {
		t.Fatalf("elapsed_s = %v, quer 70", got)
	}
}

func TestTeacherReviewKeepsTheWindow(t *testing.T) {
	tokens := evenTokens(92, 0, 1300)
	a := Analysis{Tokens: tokens, Metrics: Metrics{ElapsedS: 60}, Prosody: Prosody{SuggestedLevel: 3}}
	s := &Session{Grade: 1, AssessmentType: MaterialText, State: StatePendingTeacherReview, AIDraft: &a, Current: &a}
	if err := s.ApplyTeacherReview(TeacherReview{Prosody: 2, ProsodyOnly: true}, "gato.", time.Now()); err != nil {
		t.Fatal(err)
	}
	if s.Current.Metrics.PCPM != 47 || len(s.Current.Tokens) != 92 {
		t.Fatalf("pcpm=%v tokens=%d", s.Current.Metrics.PCPM, len(s.Current.Tokens))
	}
}
