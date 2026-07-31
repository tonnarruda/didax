package fluency_test

import (
	"context"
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
