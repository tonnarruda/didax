package fluency_test

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/fluency"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestNewDictationAndPassage(t *testing.T) {
	now := time.Date(2026, 7, 31, 12, 0, 0, 0, time.UTC)
	dict, err := fluency.New("flu_1", "sch_a", "usr_ana", fluency.Input{
		Title: "Ditado 1", Modality: fluency.ModalityDictation,
		Words: []string{"casa", "bola", "sol", "mar"}, ClassIDs: []string{"cls_1"},
	}, now)
	if err != nil || dict.Status != fluency.StatusDraft {
		t.Fatalf("dictation = %+v, %v", dict, err)
	}
	if dict.ReferenceText() != "casa bola sol mar" {
		t.Fatalf("reference = %q", dict.ReferenceText())
	}

	pass, err := fluency.New("flu_2", "sch_a", "usr_ana", fluency.Input{
		Title: "Texto 1", Modality: fluency.ModalityPassage,
		Passage: "A menina correu pelo parque e viu um cachorro brincando com a bola vermelha.",
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := pass.Publish(now); err != nil {
		t.Fatal(err)
	}
	if pass.Status != fluency.StatusPublished {
		t.Fatal("deveria publicar")
	}
}

func TestNewRejectsInvalid(t *testing.T) {
	now := time.Now()
	if _, err := fluency.New("x", "t", "u", fluency.Input{Title: "A", Modality: fluency.ModalityDictation, Words: []string{"a"}}, now); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("poucas palavras = %v", err)
	}
	if _, err := fluency.New("x", "t", "u", fluency.Input{Title: "A", Modality: fluency.ModalityPassage, Passage: "curto"}, now); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("texto curto = %v", err)
	}
}

func TestScoreFromAccuracyLevels(t *testing.T) {
	cases := []struct {
		acc   float64
		level fluency.Level
	}{
		{0.2, fluency.LevelNonFluent},
		{0.5, fluency.LevelLittleFluent},
		{0.7, fluency.LevelDeveloping},
		{0.95, fluency.LevelFluent},
	}
	for _, tc := range cases {
		got := fluency.ScoreFromAccuracy(tc.acc, fluency.ModalityPassage)
		if got.Level != tc.level {
			t.Fatalf("acc=%.2f level=%d, quer %d", tc.acc, got.Level, tc.level)
		}
		if got.Score < 0 || got.Score > 10 {
			t.Fatalf("score fora de 0-10: %v", got.Score)
		}
		if fluency.LevelLabel(got.Level) == "Indefinido" {
			t.Fatal("rótulo")
		}
	}
}

func TestLexicalAccuracy(t *testing.T) {
	acc, missing := fluency.LexicalAccuracy("casa bola sol mar", "casa sol mar")
	if acc < 0.7 || acc > 0.8 {
		t.Fatalf("acc=%v missing=%v", acc, missing)
	}
	if len(missing) != 1 || missing[0] != "bola" {
		t.Fatalf("missing=%v", missing)
	}
}

func TestAttemptApplyScore(t *testing.T) {
	a := &fluency.Attempt{ID: "att_1", Status: fluency.AttemptPending}
	now := time.Now()
	r := fluency.ScoreFromAccuracy(0.85, fluency.ModalityDictation)
	if err := a.ApplyScore(r, now); err != nil {
		t.Fatal(err)
	}
	if a.Status != fluency.AttemptScored || a.Level != fluency.LevelFluent || a.Score == nil {
		t.Fatalf("attempt = %+v", a)
	}
}
