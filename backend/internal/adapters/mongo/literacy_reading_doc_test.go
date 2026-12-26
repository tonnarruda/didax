package mongo

import (
	"reflect"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"

	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

// Ida e volta pelo BSON, sem servidor: a análise é preservada, e a leitura
// gravada antes dela continua abrindo.
func TestReadingAttemptDocKeepsAnalysis(t *testing.T) {
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	an := &literacy.ReadingAnalysis{Model: "whisper-1", Version: "2", Transcript: "O avô.", At: now}
	conf := &literacy.ReadingConfidence{Score: 82, Level: literacy.ConfidenceMedium, Recognition: 0.8, Match: 1, Clarity: 0.9, ReviewBelow: 70, HighFrom: 90}
	rev := []literacy.AlignedWord{{Op: literacy.OpSubstitution, Ref: "avô.", Read: "avó", Start: 1, End: 2, Confidence: 0.5, LowRec: true}, {Op: literacy.OpCorrect, Ref: "é", Read: "e", Accent: true}}
	for name, analysis := range map[string]*literacy.ReadingAnalysis{"nova": an, "antiga": nil} {
		in := &literacy.ReadingAttempt{ID: "rat", CreatedAt: now, UpdatedAt: now, Parts: []literacy.ReadingPartResult{{
			Part: literacy.PartText, Metrics: &literacy.ReadingMetrics{Correct: 2, AccentDoubts: 1, Repetitions: 3, SelfCorrections: 2, Confidence: conf}, Analysis: analysis, Reviewed: rev}}}
		mark := literacy.ReadingMark{WCPM: 65, Above: true, Accuracy: 0.9, Source: "f"}
		in.Diagnosis = &literacy.ReadingDiagnosis{ID: "d", Status: literacy.DiagnosisDone, SetBy: "p", Mark: &mark, SpeedMet: true, AccuracyMet: true, Cautions: []string{"c"},
			Model: "m", PromptName: "n", PromptHash: "h", At: now, DiagnosisText: literacy.DiagnosisText{Level: literacy.LevelFluent, Summary: "s", Strengths: []string{"a"},
				Difficulties: []literacy.DiagnosisPoint{{Text: "t", Words: []string{"avó"}}}, NextSteps: []string{"b"}, StudentMessage: "msg"}}
		choice := 1
		in.Versions = []literacy.ReadingVersion{{Number: 1, At: now, By: "p", Cause: literacy.CauseReanalysis, Reason: "r", Parts: in.Parts,
			Answers: []literacy.ReadingAnswer{{QuestionID: "q1", Choice: &choice}}, Status: literacy.ReadingPublished, Profile: literacy.ReaderFluent, SubmittedAt: &now, PublishedAt: &now, Diagnosis: in.Diagnosis}}
		raw, err := bson.Marshal(toReadingAttemptDoc(in))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := bson.Raw(raw).LookupErr("parts", "0", "analysis"); (err == nil) != (analysis != nil) {
			t.Fatalf("%s: campo analysis no documento: %v", name, err)
		}
		var d readingAttemptDoc
		if err := bson.Unmarshal(raw, &d); err != nil {
			t.Fatal(err)
		}
		out := fromReadingAttemptDoc(d)
		if v := out.Versions; len(v) != 1 || !reflect.DeepEqual(v[0].Parts, out.Parts) || !reflect.DeepEqual(v[0].Answers, in.Versions[0].Answers) ||
			v[0].Status != literacy.ReadingPublished || v[0].Profile != literacy.ReaderFluent || !v[0].PublishedAt.Equal(now) || v[0].Cause != literacy.CauseReanalysis {
			t.Fatalf("%s: versões %+v", name, v)
		}
		if !reflect.DeepEqual(out.Diagnosis, in.Diagnosis) || !reflect.DeepEqual(out.Versions[0].Diagnosis, in.Diagnosis) {
			t.Fatalf("%s: diagnóstico %+v", name, out.Diagnosis)
		}
		if b := bareDiagnosis(d.Diagnosis); b.Level != "leitor_fluente" || b.Summary != "" || b.Difficulties != nil || b.StudentMessage != "" {
			t.Fatalf("anonimização guardou a análise: %+v", b)
		}
		got := out.Parts[0]
		if !reflect.DeepEqual(got.Reviewed, rev) {
			t.Fatalf("%s: revisão %+v", name, got.Reviewed)
		}
		if m := got.Metrics; m.Repetitions != 3 || m.SelfCorrections != 2 || !reflect.DeepEqual(m.Confidence, conf) {
			t.Fatalf("%s: métricas %+v", name, m)
		}
		if !reflect.DeepEqual(got.Analysis, analysis) || got.Metrics.AccentDoubts != 1 {
			t.Fatalf("%s: %+v %+v", name, got.Analysis, got.Metrics)
		}
	}
}
