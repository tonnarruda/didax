package literacy

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestReanalyzeKeepsPreviousVersion(t *testing.T) {
	now := time.Now()
	at, a := reviewed(t)
	at.Parts[0].AudioKey = "k1"
	al := at.Parts[0].Alignment(a)
	if err := at.ReviewWords(a, PartText, []WordEdit{{Index: find(t, al, "canoa"), Op: OpCorrect}}, 0, "prof", "ouvi", now); err != nil {
		t.Fatal(err)
	}
	if err := at.Reanalyze("prof", " ", now); lessonplan.CodeOf(err) != lessonplan.CodeValidation || len(at.Versions) != 0 {
		t.Fatalf("sem motivo = %v", err)
	}
	if err := at.Publish("prof", now); err != nil {
		t.Fatal(err)
	}
	edits := len(at.Adjustments)
	if err := at.Reanalyze("prof", "modelo novo", now); err != nil {
		t.Fatal(err)
	}
	p := at.Parts[0]
	if at.Status != ReadingSubmitted || at.PublishedAt != nil || p.AudioKey != "k1" || p.Metrics != nil || len(p.Reviewed) != 0 || len(at.Adjustments) != edits+1 {
		t.Fatalf("em análise = %+v", at)
	}
	if err := at.Reanalyze("prof", "de novo", now); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("duas análises ao mesmo tempo = %v", err)
	}
	rec := Recognition{Model: "m2", Transcript: "com o seu avô", Words: words("com o seu avô", 0.9)}
	if err := at.ApplyRecognition(a, PartText, rec, DefaultConfidencePolicy, now); err != nil || at.Status != ReadingCompleted || at.Reanalyzing() {
		t.Fatalf("nova análise = %v %s", err, at.Status)
	}
	old, ok := at.AtVersion(1)
	if !ok || old.Status != ReadingPublished || old.Parts[0].Analysis.Model != "m" || old.Parts[0].Metrics.Omissions != 0 || len(old.Parts[0].Reviewed) == 0 {
		t.Fatalf("versão 1 = %+v", old)
	}
	if at.Parts[0].Analysis.Model != "m2" || at.Parts[0].Metrics.Correct != 4 {
		t.Fatalf("versão atual = %+v", at.Parts[0].Metrics)
	}
	if _, ok := at.AtVersion(2); ok {
		t.Fatal("versão que não existe")
	}
}

func TestCancelReanalysisRestores(t *testing.T) {
	now := time.Now()
	at, _ := reviewed(t)
	if at.CancelReanalysis(now) {
		t.Fatal("cancelou sem nova análise")
	}
	_ = at.Publish("prof", now)
	published := at.PublishedAt
	_ = at.Reanalyze("prof", "x", now)
	if !at.CancelReanalysis(now) || at.Status != ReadingPublished || at.PublishedAt != published || at.Parts[0].Metrics == nil || len(at.Versions) != 0 {
		t.Fatalf("depois da falha = %+v", at)
	}
}

func TestRequestRecording(t *testing.T) {
	now := time.Now()
	at, a := reviewed(t)
	at.Parts[0].AudioKey = "k1"
	if err := at.RequestRecording("prof", now); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("sem rejeitar = %v", err)
	}
	_ = at.Reject("prof", "ruído", now)
	if err := at.RequestRecording("prof", now); err != nil || at.Status != ReadingInProgress || len(at.Parts) != 0 || at.SubmittedAt != nil || !at.Rerecording() {
		t.Fatalf("nova gravação = %v %+v", err, at)
	}
	// O áudio antigo é da versão guardada: gravar de novo não o devolve para apagar.
	if old, err := at.RecordPart(a, PartText, "k2", "audio/webm", 20, now); err != nil || old != "" {
		t.Fatalf("gravar = %q %v", old, err)
	}
	if err := at.Submit(a, now); err != nil || at.Reanalyzing() || at.Rerecording() {
		t.Fatalf("enviar = %v", err)
	}
	if v, _ := at.AtVersion(1); v.Status != ReadingRejected || v.Parts[0].AudioKey != "k1" || at.Versions[0].Reason != "ruído" {
		t.Fatalf("versão guardada = %+v", v)
	}
}

func TestVersionLimit(t *testing.T) {
	now := time.Now()
	at, _ := reviewed(t)
	at.Versions = make([]ReadingVersion, MaxReadingVersions)
	if err := at.Reanalyze("prof", "x", now); lessonplan.CodeOf(err) != lessonplan.CodeConflict || at.Status != ReadingCompleted || at.Parts[0].Metrics == nil {
		t.Fatalf("acima do limite = %v %+v", err, at)
	}
}
