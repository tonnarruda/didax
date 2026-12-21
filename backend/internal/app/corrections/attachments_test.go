package corrections_test

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/localstore"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/classes"
	"github.com/tonnarruda/didax/backend/internal/app/classes/classestest"
	"github.com/tonnarruda/didax/backend/internal/app/corrections"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func newAttachmentSvc(t *testing.T) (*corrections.Service, *memrepo.Repo, *localstore.LocalStorage, lessonplan.Actor) {
	t.Helper()
	t.Setenv("BLOB_ENCRYPTION_KEY", "")
	repo := memrepo.New()
	store, err := localstore.NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	svc := corrections.New(repo, &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, repo, repo, store)
	return svc, repo, store, lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor, Name: "Ana"}
}

func seedAssessmentClass(t *testing.T, repo *memrepo.Repo, actor lessonplan.Actor) (asmID, classID, mariaID, joaoID string) {
	t.Helper()
	ctx := context.Background()
	clsSvc := classes.New(repo, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil)
	class, err := clsSvc.Create(ctx, classestest.Admin(actor), classes.CreateInput{TeacherID: actor.UserID, Name: "9º A", Grade: "9º ano", Subject: "Matemática"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = clsSvc.AddStudent(ctx, classestest.Admin(actor), class.ID, classes.AddStudentInput{Name: "Maria Silva"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = clsSvc.AddStudent(ctx, classestest.Admin(actor), class.ID, classes.AddStudentInput{Name: "João Souza"})
	if err != nil {
		t.Fatal(err)
	}
	if len(class.Students) < 2 {
		t.Fatalf("students = %+v", class.Students)
	}
	mariaID, joaoID = class.Students[0].ID, class.Students[1].ID
	asmSvc := assessments.New(repo, &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, repo)
	asm, err := asmSvc.Create(ctx, actor, assessments.CreateInput{
		Title: "Prova", Subject: "Matemática", Grade: "9º ano", ClassIDs: []string{class.ID},
		Items: []assessment.AssessmentItem{{
			Prompt: "2+2?", Type: question.TypeMCQ, Choices: []string{"3", "4"}, Answer: "4", Points: 10,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return asm.ID, class.ID, mariaID, joaoID
}

// seedSheetSubmission grava a foto da folha no armazenamento e lança a
// correção pela folha lida, como o worker do caderno faz.
func seedSheetSubmission(t *testing.T, svc *corrections.Service, store *localstore.LocalStorage, actor lessonplan.Actor, asmID, classID, studentID string, data []byte) *correction.Submission {
	t.Helper()
	ctx := context.Background()
	key := actor.TenantID + "/" + asmID + "/" + studentID + "-scan"
	if err := store.Put(ctx, key, data, "image/jpeg"); err != nil {
		t.Fatal(err)
	}
	sub, err := svc.CreateFromSheet(ctx, actor, corrections.SheetInput{
		AssessmentID: asmID, ClassID: classID, StudentID: studentID, StudentName: "Maria",
		Answers:    []correction.Answer{{ItemIndex: 0, Text: "4"}},
		Attachment: correction.Attachment{Name: "m.jpg", ContentType: "image/jpeg", StorageKey: key},
	})
	if err != nil {
		t.Fatalf("CreateFromSheet = %v", err)
	}
	return sub
}

func TestGetAttachment(t *testing.T) {
	svc, repo, store, actor := newAttachmentSvc(t)
	ctx := context.Background()
	asmID, classID, mariaID, _ := seedAssessmentClass(t, repo, actor)
	jpeg := []byte{0xff, 0xd8, 0xff, 0xe0, 'j', 'p', 'e', 'g'}
	sub := seedSheetSubmission(t, svc, store, actor, asmID, classID, mariaID, jpeg)
	data, ct, err := svc.GetAttachment(ctx, actor, sub.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, jpeg) || ct != "image/jpeg" {
		t.Fatalf("attachment = %q %q", data, ct)
	}
	if _, _, err := svc.GetAttachment(ctx, actor, sub.ID, 9); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("bad idx = %v", err)
	}
}

func TestClearAttachmentsByKeysRemovesPurgedScan(t *testing.T) {
	svc, repo, store, actor := newAttachmentSvc(t)
	ctx := context.Background()
	asmID, classID, mariaID, _ := seedAssessmentClass(t, repo, actor)
	sub := seedSheetSubmission(t, svc, store, actor, asmID, classID, mariaID, []byte{0xff, 0xd8, 0xff, 0xd9})
	key := sub.Attachments[0].StorageKey
	n, err := svc.ClearAttachmentsByKeys(ctx, []string{key})
	if err != nil || n != 1 {
		t.Fatalf("ClearAttachmentsByKeys = %d %v", n, err)
	}
	got, err := svc.Get(ctx, actor, sub.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Attachments) != 0 {
		t.Fatalf("attachments = %+v, quer vazio após purga", got.Attachments)
	}
}
