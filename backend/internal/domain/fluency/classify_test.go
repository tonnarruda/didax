package fluency

import "testing"

func TestPreReaderIsEvaluatedFirst(t *testing.T) {
	got := Classify(ClassifyInput{
		Grade: 3, AccuracyPct: 99, PCPM: 120, Prosody: 4,
		CompleteSentences: 1, TextSentences: 4, OmissionRate: 0.1, AIConfidence: 0.9,
	}, DefaultThresholds())
	if got.Tier != TierPreLeitor {
		t.Fatalf("texto com 4 frases e só 1 completa trava em pré-leitor, veio %s", got.Tier)
	}
}

func TestOneSentenceTextDoesNotForcePreReader(t *testing.T) {
	got := Classify(ClassifyInput{
		Grade: 1, AccuracyPct: 100, PCPM: 66.3, Prosody: 2,
		CompleteSentences: 1, TextSentences: 1, AIConfidence: 0.9,
	}, DefaultThresholds())
	if got.Tier == TierPreLeitor {
		t.Fatalf("uma frase completa no texto de uma frase não é pré-leitor, veio %s", got.Tier)
	}
	if got.Tier != TierLeitorEmDesenvolvimento {
		t.Fatalf("prosódia 2 com precisão alta fica em desenvolvimento, veio %s", got.Tier)
	}
}

func TestFifthGradeShortTextIsNotPreReader(t *testing.T) {
	got := Classify(ClassifyInput{
		Grade: 5, AccuracyPct: 100, PCPM: 110, Prosody: 3,
		CompleteSentences: 1, TextSentences: 1, AIConfidence: 0.9,
	}, DefaultThresholds())
	if got.Tier == TierPreLeitor {
		t.Fatalf("5º ano com uma frase completa e precisão 100%% não é pré-leitor, veio %s", got.Tier)
	}
}

func TestFifthGradePreReaderOnlyByDecoding(t *testing.T) {
	low := Classify(ClassifyInput{
		Grade: 5, AccuracyPct: 69.9, PCPM: 80, Prosody: 3,
		CompleteSentences: 1, TextSentences: 1, AIConfidence: 0.9,
	}, DefaultThresholds())
	if low.Tier != TierPreLeitor {
		t.Fatalf("5º ano com precisão < 70%% = pré-leitor, veio %s", low.Tier)
	}
	ok := Classify(ClassifyInput{
		Grade: 5, AccuracyPct: 100, PCPM: 40, Prosody: 2,
		CompleteSentences: 0, TextSentences: 1, AIConfidence: 0.9,
	}, DefaultThresholds())
	if ok.Tier == TierPreLeitor {
		t.Fatalf("5º ano sem cobertura de frase, mas com precisão alta, não é pré-leitor, veio %s", ok.Tier)
	}
}

func TestPreReaderByLowAccuracy(t *testing.T) {
	got := Classify(ClassifyInput{
		Grade: 4, AccuracyPct: 69.9, PCPM: 80, Prosody: 3,
		CompleteSentences: 5, AIConfidence: 0.9,
	}, DefaultThresholds())
	if got.Tier != TierPreLeitor {
		t.Fatalf("precisão < 70%% = pré-leitor, veio %s", got.Tier)
	}
}

func TestBeginnerByAccuracyBand(t *testing.T) {
	got := Classify(ClassifyInput{
		Grade: 3, AccuracyPct: 80, PCPM: 90, Prosody: 2,
		CompleteSentences: 4, AIConfidence: 0.9,
	}, DefaultThresholds())
	if got.Tier != TierLeitorIniciante {
		t.Fatalf("70–89%% = iniciante, veio %s", got.Tier)
	}
}

func TestSyllabificationDominatesInEarlyYears(t *testing.T) {
	got := Classify(ClassifyInput{
		Grade: 1, AccuracyPct: 92, PCPM: 40, Prosody: 2,
		CompleteSentences: 3, SyllabificationRate: 0.4, AIConfidence: 0.9,
	}, DefaultThresholds())
	if got.Tier != TierLeitorIniciante {
		t.Fatalf("silabação alta no 1º ano precede desenvolvimento, veio %s", got.Tier)
	}
}

func TestDevelopingWhenPCPMBelowYearGoal(t *testing.T) {
	got := Classify(ClassifyInput{
		Grade: 3, AccuracyPct: 96, PCPM: 40, Prosody: 3,
		CompleteSentences: 4, AIConfidence: 0.9,
	}, DefaultThresholds())
	if got.Tier != TierLeitorEmDesenvolvimento {
		t.Fatalf("PCPM abaixo da meta = desenvolvimento, veio %s", got.Tier)
	}
}

func TestFluentRequiresAccuracyPCPMProsodyAndNoReviewBlock(t *testing.T) {
	in := ClassifyInput{
		Grade: 3, AccuracyPct: 96, PCPM: 90, Prosody: 3,
		CompleteSentences: 5, AIConfidence: 0.95,
	}
	got := Classify(in, DefaultThresholds())
	if got.Tier != TierLeitorFluente {
		t.Fatalf("fluente, veio %s", got.Tier)
	}
	in.NeedsPriorityReview = true
	blocked := Classify(in, DefaultThresholds())
	if blocked.Tier == TierLeitorFluente {
		t.Fatal("fluente exige ausência de veto/revisão")
	}
}

func TestLowConfidenceGoesToDevelopingUntilTeacherReview(t *testing.T) {
	got := Classify(ClassifyInput{
		Grade: 5, AccuracyPct: 97, PCPM: 110, Prosody: 4,
		CompleteSentences: 6, AIConfidence: 0.4,
	}, DefaultThresholds())
	if got.Tier != TierLeitorEmDesenvolvimento || !got.NeedsPriorityReview {
		t.Fatalf("confiança baixa fica em desenvolvimento até revisão: %+v", got)
	}
}

func TestWordListIgnoresSentencesAndPCPM(t *testing.T) {
	got := Classify(ClassifyInput{
		Grade: 1, AccuracyPct: 96, PCPM: 0, Prosody: 1,
		CompleteSentences: 0, WordList: true, AIConfidence: 0.9,
	}, DefaultThresholds())
	if got.Tier != TierLeitorFluente {
		t.Fatalf("lista com precisão alta = fluente, veio %s", got.Tier)
	}
}

func TestWordListUsesAccuracyBands(t *testing.T) {
	low := Classify(ClassifyInput{
		Grade: 1, AccuracyPct: 69, WordList: true, AIConfidence: 0.9,
	}, DefaultThresholds())
	if low.Tier != TierPreLeitor {
		t.Fatalf("lista com precisão < 70%% = pré-leitor, veio %s", low.Tier)
	}
	mid := Classify(ClassifyInput{
		Grade: 3, AccuracyPct: 80, WordList: true, AIConfidence: 0.9,
	}, DefaultThresholds())
	if mid.Tier != TierLeitorIniciante {
		t.Fatalf("lista com precisão 70–89%% = iniciante, veio %s", mid.Tier)
	}
	dev := Classify(ClassifyInput{
		Grade: 3, AccuracyPct: 92, WordList: true, AIConfidence: 0.9,
	}, DefaultThresholds())
	if dev.Tier != TierLeitorEmDesenvolvimento {
		t.Fatalf("lista com precisão 90–94%% = desenvolvimento, veio %s", dev.Tier)
	}
}

func TestWordListSyllabificationDominatesInEarlyYears(t *testing.T) {
	got := Classify(ClassifyInput{
		Grade: 1, AccuracyPct: 96, WordList: true, SyllabificationRate: 0.4, AIConfidence: 0.9,
	}, DefaultThresholds())
	if got.Tier != TierLeitorIniciante {
		t.Fatalf("silabação alta na lista do 1º ano = iniciante, veio %s", got.Tier)
	}
}
