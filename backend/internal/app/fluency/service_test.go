package fluency_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/fluencykit"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/classes"
	"github.com/tonnarruda/didax/backend/internal/app/classes/classestest"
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

	prof := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor, Name: "Ana"}
	class, err := classestest.Create(ctx, repo, prof, classes.CreateInput{Name: "9º A"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = classestest.AddStudent(ctx, repo, prof, class.ID, classes.AddStudentInput{Name: "Maria"})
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
	prof := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor, Name: "Ana"}
	class, err := classestest.Create(ctx, repo, prof, classes.CreateInput{Name: "9º A"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = classestest.AddStudent(ctx, repo, prof, class.ID, classes.AddStudentInput{Name: "Maria"})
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

// BACKLOG P0-2: tarefa de duas turmas; aluno só na segunda envia sem turma.
func TestStudentSubmitsMultiClassTaskWithoutClassID(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 8, 1, 12, 0, 0, 0, time.UTC)}
	store, err := fluencykit.NewLocalStorage(filepath.Join(t.TempDir(), "audio"))
	if err != nil {
		t.Fatal(err)
	}
	svc := appfluency.New(repo, repo, store, fluencykit.FakeSTT{}, fluencykit.FakeAI{}, clock, &sys.SeqIDGen{})
	prof := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor, Name: "Ana"}
	classA, _ := classestest.Create(ctx, repo, prof, classes.CreateInput{Name: "9º A"})
	classB, _ := classestest.Create(ctx, repo, prof, classes.CreateInput{Name: "9º B"})
	classB, _ = classestest.AddStudent(ctx, repo, prof, classB.ID, classes.AddStudentInput{Name: "Maria"})
	stu := lessonplan.Actor{UserID: classB.Students[0].ID, TenantID: "sch_a", Role: lessonplan.RoleStudent, Name: "Maria"}
	task, _ := svc.Create(ctx, prof, appfluency.CreateInput{
		Title: "Ditado", Modality: fluency.ModalityDictation,
		Words: []string{"casa", "bola", "sol", "mar", "lua"}, ClassIDs: []string{classA.ID, classB.ID},
	})
	if _, err := svc.Publish(ctx, prof, task.ID); err != nil {
		t.Fatal(err)
	}
	attempt, err := svc.Submit(ctx, stu, appfluency.SubmitInput{TaskID: task.ID, Audio: []byte("casa bola sol mar lua"), ContentType: "text/plain"})
	if err != nil {
		t.Fatalf("envio sem turma = %v", err)
	}
	if attempt.ClassID != classB.ID {
		t.Fatalf("tentativa na turma %q, quer %q", attempt.ClassID, classB.ID)
	}
}
