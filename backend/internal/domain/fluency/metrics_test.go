package fluency

import "testing"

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
