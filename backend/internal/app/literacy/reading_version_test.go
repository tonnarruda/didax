package literacy

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/stt"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// measuredReading grava, envia e mede uma leitura simples.
func measuredReading(t *testing.T, f *flow, heard string) *lit.ReadingAttempt {
	t.Helper()
	ctx := context.Background()
	texts, _ := f.s.ListReadingTexts(ctx, prof, ports.ReadingTextFilter{Grade: "EF2"})
	a, err := f.s.CreateReadingActivity(ctx, prof, lit.ReadingActivityInput{TextID: texts[0].ID, ClassIDs: []string{"cls_2a"}}, true)
	if err != nil {
		t.Fatal(err)
	}
	at, err := f.s.OpenReadingAttempt(ctx, student("al6"), a.ID)
	if err != nil {
		t.Fatal(err)
	}
	record(t, f, at.ID, "primeira")
	f.s.speech.(*stt.Fake).Text = heard
	f.drain(t)
	return current(t, f, at.ID)
}

func record(t *testing.T, f *flow, id, audio string) {
	t.Helper()
	ctx := context.Background()
	if _, err := f.s.RecordReadingPart(ctx, student("al6"), id, lit.PartText, []byte(audio), "audio/webm", 40); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.SubmitReading(ctx, student("al6"), id); err != nil {
		t.Fatal(err)
	}
}

func current(t *testing.T, f *flow, id string) *lit.ReadingAttempt {
	t.Helper()
	at, _, err := f.s.GetReadingAttempt(context.Background(), prof, id)
	if err != nil {
		t.Fatal(err)
	}
	return at
}

func TestReanalyzeReading(t *testing.T) {
	ctx := context.Background()
	f := newFlow(t)
	speech := f.s.speech.(*stt.Fake)
	at := measuredReading(t, f, "antes")
	if _, err := f.s.ReanalyzeReading(ctx, prof2, at.ID, "x"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("outro professor = %v", err)
	}
	// Duas vezes: a mesma gravação não pode ser tomada por tarefa repetida.
	for i, heard := range []string{"segunda", "terceira"} {
		speech.Text = heard
		if _, err := f.s.ReanalyzeReading(ctx, prof, at.ID, "modelo novo"); err != nil {
			t.Fatal(err)
		}
		f.drain(t)
		got := current(t, f, at.ID)
		if got.Status != lit.ReadingCompleted || got.Parts[0].Analysis.Transcript != heard || len(got.Versions) != i+1 {
			t.Fatalf("análise %d = %s %+v", i+2, got.Status, got.Parts[0].Analysis)
		}
	}
	v, err := f.s.ReadingAtVersion(ctx, prof, at.ID, 1)
	if err != nil || v.Parts[0].Analysis.Transcript != "antes" {
		t.Fatalf("versão 1 = %+v %v", v, err)
	}
	if _, err := f.s.ReadingAtVersion(ctx, student("al6"), at.ID, 1); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("aluno abre versão = %v", err)
	}
}

// O reconhecedor cai de vez: o professor continua com o resultado que tinha.
func TestReanalyzeFailureKeepsResult(t *testing.T) {
	ctx := context.Background()
	f := newFlow(t)
	at := measuredReading(t, f, "antes")
	if _, err := f.s.PublishReading(ctx, prof, at.ID); err != nil {
		t.Fatal(err)
	}
	f.s.speech.(*stt.Fake).Err = errors.New("fora do ar")
	if _, err := f.s.ReanalyzeReading(ctx, prof, at.ID, "x"); err != nil {
		t.Fatal(err)
	}
	for range lit.JobMaxAttempts {
		f.drain(t)
		f.clock.T = f.clock.T.Add(time.Hour)
	}
	got := current(t, f, at.ID)
	if got.Status != lit.ReadingPublished || got.Parts[0].Analysis.Transcript != "antes" || len(got.Versions) != 0 {
		t.Fatalf("depois da falha = %s %+v", got.Status, got)
	}
	// E dá para tentar de novo quando ele volta.
	f.s.speech.(*stt.Fake).Err = nil
	f.s.speech.(*stt.Fake).Text = "depois"
	if _, err := f.s.ReanalyzeReading(ctx, prof, at.ID, "x"); err != nil {
		t.Fatal(err)
	}
	f.drain(t)
	if got := current(t, f, at.ID); got.Status != lit.ReadingCompleted || got.Parts[0].Analysis.Transcript != "depois" {
		t.Fatalf("nova tentativa = %s", got.Status)
	}
}

func TestReanalyzeWithoutAudioOrSpeechChangesNothing(t *testing.T) {
	ctx := context.Background()
	f := newFlow(t)
	at := measuredReading(t, f, "antes")
	speech := f.s.speech
	f.s.speech = nil
	if _, err := f.s.ReanalyzeReading(ctx, prof, at.ID, "x"); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("sem reconhecedor = %v", err)
	}
	f.s.speech = speech
	_ = f.s.raudio.Delete(ctx, at.Parts[0].AudioKey) // retenção de 90 dias
	if _, err := f.s.ReanalyzeReading(ctx, prof, at.ID, "x"); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("sem áudio = %v", err)
	}
	if got := current(t, f, at.ID); got.Status != lit.ReadingCompleted || len(got.Versions) != 0 || got.Revision() != at.Revision() {
		t.Fatalf("mudou a leitura = %+v", got)
	}
}

func TestNewRecordingAfterRejection(t *testing.T) {
	ctx := context.Background()
	f := newFlow(t)
	at := measuredReading(t, f, "antes")
	if _, err := f.s.RejectReading(ctx, prof, at.ID, "ruído"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.RequestReadingRecording(ctx, student("al6"), at.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("aluno libera a própria regravação = %v", err)
	}
	if _, err := f.s.RequestReadingRecording(ctx, prof, at.ID); err != nil {
		t.Fatal(err)
	}
	f.s.speech.(*stt.Fake).Text = "depois"
	record(t, f, at.ID, "segunda")
	f.drain(t)
	if got := current(t, f, at.ID); got.Status != lit.ReadingCompleted || got.Parts[0].Analysis.Transcript != "depois" {
		t.Fatalf("nova gravação = %+v", got)
	}
	for version, want := range map[int]string{0: "segunda", 1: "primeira"} {
		if data, _, err := f.s.ReadingAudio(ctx, prof, at.ID, lit.PartText, version); err != nil || string(data) != want {
			t.Errorf("áudio da versão %d = %q %v", version, data, err)
		}
	}
	if _, _, err := f.s.ReadingAudio(ctx, student("al6"), at.ID, lit.PartText, 1); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("aluno ouve versão antiga = %v", err)
	}
}
