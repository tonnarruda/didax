package httpapi

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

// A semana vira na segunda-feira, 0h de Brasília (03h UTC).
func TestAIWeekTurnsOnMondayBrasilia(t *testing.T) {
	sunday := time.Date(2026, 12, 28, 2, 59, 0, 0, time.UTC) // dom 27/12 23:59 BRT
	monday := time.Date(2026, 12, 28, 3, 0, 0, 0, time.UTC)  // seg 28/12 00:00 BRT
	if aiWeek(sunday) == aiWeek(monday) || aiWeek(monday) != "2026-W53" {
		t.Fatalf("domingo %s, segunda %s", aiWeek(sunday), aiWeek(monday))
	}
}

func TestWeeklyExemptsCorrection(t *testing.T) {
	for _, f := range []usage.Feature{usage.FeatureOpenGrade, usage.FeatureOpenGradeBatch, usage.FeatureTranscription, usage.FeatureFeedback} {
		if !weeklyExempt[f] {
			t.Errorf("%s deveria ficar fora do limite semanal", f)
		}
	}
	if weeklyExempt[usage.FeaturePlanGenerate] || weeklyExempt[usage.FeatureChat] || weeklyExempt[usage.FeatureAssessment] {
		t.Error("planejamento, chat e prova contam no limite")
	}
}
