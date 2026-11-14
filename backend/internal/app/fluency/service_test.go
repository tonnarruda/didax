package fluency_test

import (
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/fluencykit"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/classes"
	appfluency "github.com/tonnarruda/didax/backend/internal/app/fluency"
	"github.com/tonnarruda/didax/backend/internal/domain/fluency"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func TestFluencyCreatePublishSubmit(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 31, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	store, err := fluencykit.NewLocalStorage(filepath.Join(t.TempDir(), "audio"))
	if err != nil {
		t.Fatal(err)
	}
	svc := appfluency.New(repo, repo, store, fluencykit.FakeSTT{}, fluencykit.FakeAI{}, clock, ids)
	cls := classes.New(repo, clock, ids, nil)

	prof := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor, Name: "Ana"}
	class, err := cls.Create(ctx, prof, classes.CreateInput{Name: "9º A"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = cls.AddStudent(ctx, prof, class.ID, classes.AddStudentInput{Name: "Maria"})
	if err != nil {
		t.Fatal(err)
	}
	stu := lessonplan.Actor{UserID: class.Students[0].ID, TenantID: "sch_a", Role: lessonplan.RoleStudent, Name: "Maria"}

	task, err := svc.Create(ctx, prof, appfluency.CreateInput{
		Title: "Ditado casa", Modality: fluency.ModalityDictation,
		Words: []string{"casa", "bola", "sol", "mar", "lua"}, ClassIDs: []string{class.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Publish(ctx, prof, task.ID); err != nil {
		t.Fatal(err)
	}

	listed, err := svc.List(ctx, stu, ports.FluencyTaskFilter{})
	if err != nil || len(listed) != 1 {
		t.Fatalf("List(aluno) = %+v, %v", listed, err)
	}

	attempt, err := svc.Submit(ctx, stu, appfluency.SubmitInput{
		TaskID: task.ID, ClassID: class.ID,
		Audio: []byte("casa bola sol mar lua"), ContentType: "text/plain",
	})
	if err != nil {
		t.Fatal(err)
	}
	if attempt.Status != fluency.AttemptScored || attempt.Score == nil || *attempt.Score < 8 {
		t.Fatalf("attempt = %+v", attempt)
	}
	if attempt.Level != fluency.LevelFluent {
		t.Fatalf("level = %d", attempt.Level)
	}

	if _, err := svc.Submit(ctx, stu, appfluency.SubmitInput{
		TaskID: task.ID, Audio: []byte("casa"),
	}); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("segundo envio = %v", err)
	}
}

func setupScoredAttempt(t *testing.T) (context.Context, *appfluency.Service, *fluencykit.LocalStorage, lessonplan.Actor, *fluency.Attempt) {
	t.Helper()
	t.Setenv("BLOB_ENCRYPTION_KEY", "")
	ctx := context.Background()
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 31, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	store, err := fluencykit.NewLocalStorage(filepath.Join(t.TempDir(), "audio"))
	if err != nil {
		t.Fatal(err)
	}
	svc := appfluency.New(repo, repo, store, fluencykit.FakeSTT{}, fluencykit.FakeAI{}, clock, ids)
	cls := classes.New(repo, clock, ids, nil)
	prof := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor, Name: "Ana"}
	class, err := cls.Create(ctx, prof, classes.CreateInput{Name: "9º A"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = cls.AddStudent(ctx, prof, class.ID, classes.AddStudentInput{Name: "Maria"})
	if err != nil {
		t.Fatal(err)
	}
	stu := lessonplan.Actor{UserID: class.Students[0].ID, TenantID: "sch_a", Role: lessonplan.RoleStudent, Name: "Maria"}
	task, err := svc.Create(ctx, prof, appfluency.CreateInput{
		Title: "Ditado casa", Modality: fluency.ModalityDictation,
		Words: []string{"casa", "bola", "sol", "mar", "lua"}, ClassIDs: []string{class.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Publish(ctx, prof, task.ID); err != nil {
		t.Fatal(err)
	}
	attempt, err := svc.Submit(ctx, stu, appfluency.SubmitInput{
		TaskID: task.ID, ClassID: class.ID,
		Audio: []byte("casa bola sol mar lua"), ContentType: "text/plain",
	})
	if err != nil {
		t.Fatal(err)
	}
	return ctx, svc, store, prof, attempt
}

func TestGetAudioMissingBlobIsNotFound(t *testing.T) {
	ctx, svc, store, prof, attempt := setupScoredAttempt(t)
	if err := store.Delete(ctx, attempt.AudioKey); err != nil {
		t.Fatal(err)
	}
	_, _, err := svc.GetAudio(ctx, prof, attempt.ID)
	if lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("GetAudio blob ausente = %v, quer not_found", err)
	}
}

func TestClearAudioKeysHidesExpiredAudio(t *testing.T) {
	ctx, svc, store, prof, attempt := setupScoredAttempt(t)
	if attempt.AudioKey == "" {
		t.Fatal("AudioKey vazio")
	}
	if err := store.Delete(ctx, attempt.AudioKey); err != nil {
		t.Fatal(err)
	}
	n, err := svc.ClearAudioKeys(ctx, []string{attempt.AudioKey})
	if err != nil || n != 1 {
		t.Fatalf("ClearAudioKeys = %d %v", n, err)
	}
	got, err := svc.GetAttempt(ctx, prof, attempt.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.AudioKey != "" {
		t.Fatalf("AudioKey = %q, quer vazio após purga", got.AudioKey)
	}
}

func TestFluencyStudentInSecondClassCanSubmit(t *testing.T) {
	// A2: o front mandava class_ids[0] da tarefa; aluno da segunda turma
	// recebia "tarefa não encontrada" e perdia a gravação.
	ctx := context.Background()
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 31, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	store, err := fluencykit.NewLocalStorage(filepath.Join(t.TempDir(), "audio"))
	if err != nil {
		t.Fatal(err)
	}
	svc := appfluency.New(repo, repo, store, fluencykit.FakeSTT{}, fluencykit.FakeAI{}, clock, ids)
	cls := classes.New(repo, clock, ids, nil)

	prof := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor, Name: "Ana"}
	first, err := cls.Create(ctx, prof, classes.CreateInput{Name: "9º A"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := cls.Create(ctx, prof, classes.CreateInput{Name: "9º B"})
	if err != nil {
		t.Fatal(err)
	}
	second, err = cls.AddStudent(ctx, prof, second.ID, classes.AddStudentInput{Name: "Bia"})
	if err != nil {
		t.Fatal(err)
	}
	task, err := svc.Create(ctx, prof, appfluency.CreateInput{
		Title: "Ditado", Modality: fluency.ModalityDictation,
		Words: []string{"casa", "bola", "sol"}, ClassIDs: []string{first.ID, second.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Publish(ctx, prof, task.ID); err != nil {
		t.Fatal(err)
	}
	bia := lessonplan.Actor{UserID: second.Students[0].ID, TenantID: "sch_a", Role: lessonplan.RoleStudent, Name: "Bia"}
	attempt, err := svc.Submit(ctx, bia, appfluency.SubmitInput{
		TaskID: task.ID, ClassID: first.ID, // cliente antigo: 1ª turma da tarefa
		Audio: []byte("casa bola sol"), ContentType: "text/plain",
	})
	if err != nil {
		t.Fatalf("aluna da 2ª turma não conseguiu enviar: %v", err)
	}
	if attempt.ClassID != second.ID {
		t.Errorf("tentativa gravada na turma %s, quer %s", attempt.ClassID, second.ID)
	}
}

type failingSTT struct{}

func (failingSTT) Transcribe(context.Context, []byte, string) (string, error) {
	return "", errors.New("transcrição fora do ar")
}

func TestFluencyDeletesAudioWhenTranscriptionFails(t *testing.T) {
	// M11: o áudio do aluno era gravado antes da transcrição e ficava órfão
	// por 90 dias quando ela falhava.
	ctx := context.Background()
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 31, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	dir := filepath.Join(t.TempDir(), "audio")
	store, err := fluencykit.NewLocalStorage(dir)
	if err != nil {
		t.Fatal(err)
	}
	svc := appfluency.New(repo, repo, store, failingSTT{}, fluencykit.FakeAI{}, clock, ids)
	cls := classes.New(repo, clock, ids, nil)
	prof := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor, Name: "Ana"}
	class, err := cls.Create(ctx, prof, classes.CreateInput{Name: "9º A"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = cls.AddStudent(ctx, prof, class.ID, classes.AddStudentInput{Name: "Maria"})
	if err != nil {
		t.Fatal(err)
	}
	task, err := svc.Create(ctx, prof, appfluency.CreateInput{
		Title: "Ditado", Modality: fluency.ModalityDictation, Words: []string{"casa", "bola", "sol"}, ClassIDs: []string{class.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Publish(ctx, prof, task.ID); err != nil {
		t.Fatal(err)
	}
	stu := lessonplan.Actor{UserID: class.Students[0].ID, TenantID: "sch_a", Role: lessonplan.RoleStudent, Name: "Maria"}
	if _, err := svc.Submit(ctx, stu, appfluency.SubmitInput{
		TaskID: task.ID, Audio: []byte("casa bola sol"), ContentType: "text/plain",
	}); err == nil {
		t.Fatal("esperava falha da transcrição")
	}
	var left []string
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && d.Name() != ".key" {
			left = append(left, p)
		}
		return nil
	})
	if len(left) != 0 {
		t.Fatalf("áudio órfão no disco: %v", left)
	}
}
