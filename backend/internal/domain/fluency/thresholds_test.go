package fluency

import (
	"testing"
	"time"
)

func TestNewThresholdVersionRejectsInvalidTable(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	bad := DefaultThresholds()
	bad.FluentAccuracy = 40
	if _, err := NewThresholdVersion("thr_1", "sch_a", 1, bad, now); err == nil {
		t.Fatal("precisão fluente abaixo da faixa de pré-leitor deve falhar")
	}
	missing := DefaultThresholds()
	delete(missing.PCPMGoalByGrade, 3)
	if _, err := NewThresholdVersion("thr_1", "sch_a", 1, missing, now); err == nil {
		t.Fatal("meta de PCPM do 3º ano é obrigatória")
	}
}

func TestPublishedThresholdVersionIsImmutable(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	ver, err := NewThresholdVersion("thr_1", "sch_a", 1, DefaultThresholds(), now)
	if err != nil {
		t.Fatal(err)
	}
	if err := ver.Mutate(DefaultThresholds()); err == nil {
		t.Fatal("versão publicada de limiares não pode mudar")
	}
}

func TestDefaultThresholdsCarrySNRAndYearErrorRules(t *testing.T) {
	th := DefaultThresholds()
	if th.MinSNRDB != 15 {
		t.Fatalf("SNR padrão = %v", th.MinSNRDB)
	}
	if th.RulesFor(1).CountRepetition || th.RulesFor(3).CountSyllabification {
		t.Fatal("padrão v1 não conta repetição nem silabação")
	}
}

func TestPublishedSNRRejectsBelowConfiguredFloor(t *testing.T) {
	audio := sineWAV(16000, 16000, 0.4)
	base := AssessAudio(audio, "audio/wav")
	if !base.Valid {
		t.Fatalf("áudio limpo: %+v", base)
	}
	strict := AssessAudioMinSNR(audio, "audio/wav", base.SNRDB+1)
	if strict.Valid {
		t.Fatal("SNR abaixo do limiar publicado deve invalidar")
	}
}

func TestClassifyUsesPublishedAccuracyFloor(t *testing.T) {
	th := DefaultThresholds()
	th.PreReaderAccuracy = 90
	got := Classify(ClassifyInput{
		Grade: 3, AccuracyPct: 85, PCPM: 90, Prosody: 3,
		CompleteSentences: 4, AIConfidence: 0.9,
	}, th)
	if got.Tier != TierPreLeitor {
		t.Fatalf("limiar publicado de 90%% deve travar 85%% em pré-leitor, veio %s", got.Tier)
	}
}
