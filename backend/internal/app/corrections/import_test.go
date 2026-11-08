package corrections_test

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/fluencykit"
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
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func newImportSvc(t *testing.T) (*corrections.Service, *memrepo.Repo, lessonplan.Actor) {
	t.Helper()
	t.Setenv("BLOB_ENCRYPTION_KEY", "")
	repo := memrepo.New()
	store, err := fluencykit.NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	svc := corrections.New(repo, &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, repo, repo, store)
	return svc, repo, lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor, Name: "Ana"}
}

func seedAssessmentClass(t *testing.T, repo *memrepo.Repo, actor lessonplan.Actor) (asmID, classID, mariaID, joaoID string) {
	t.Helper()
	ctx := context.Background()
	class, err := classestest.Create(ctx, repo, actor, classes.CreateInput{Name: "9º A", Grade: "9º ano", Subject: "Matemática"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = classestest.AddStudent(ctx, repo, actor, class.ID, classes.AddStudentInput{Name: "Maria Silva"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = classestest.AddStudent(ctx, repo, actor, class.ID, classes.AddStudentInput{Name: "João Souza"})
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

func TestImportScansSuccessPartialAndConflict(t *testing.T) {
	svc, repo, actor := newImportSvc(t)
	ctx := context.Background()
	asmID, classID, mariaID, joaoID := seedAssessmentClass(t, repo, actor)

	jpeg := []byte{0xff, 0xd8, 0xff, 0xd9}
	png := []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}
	result, err := svc.ImportScans(ctx, actor, corrections.ImportInput{
		AssessmentID: asmID,
		ClassID:      classID,
		Files: []corrections.ScanFile{
			{StudentID: mariaID, StudentName: "Maria Silva", Filename: "maria.jpg", ContentType: "image/jpeg", Bytes: jpeg},
			{StudentID: joaoID, StudentName: "João Souza", Filename: "joao.png", ContentType: "image/png", Bytes: png},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Items) != 2 || len(result.Errors) != 0 {
		t.Fatalf("result = %+v", result)
	}
	for _, item := range result.Items {
		if item.Origin != correction.OriginImport || item.Status != correction.StatusGraded {
			t.Fatalf("item = %+v", item)
		}
		if item.Score == nil || *item.Score != 10 {
			t.Fatalf("score = %+v", item.Score)
		}
		if len(item.Attachments) != 1 || item.Attachments[0].StorageKey == "" {
			t.Fatalf("attachments = %+v", item.Attachments)
		}
	}

	// conflict for duplicate student + unknown student
	dup, err := svc.ImportScans(ctx, actor, corrections.ImportInput{
		AssessmentID: asmID,
		ClassID:      classID,
		Files: []corrections.ScanFile{
			{StudentID: mariaID, StudentName: "Maria Silva", Filename: "maria2.jpg", ContentType: "image/jpeg", Bytes: jpeg},
			{StudentID: "stu_ghost", StudentName: "Ghost", Filename: "x.jpg", ContentType: "image/jpeg", Bytes: jpeg},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(dup.Items) != 0 || len(dup.Errors) != 2 {
		t.Fatalf("dup = %+v", dup)
	}
}

func TestImportScansRejectsBadTypeAndEmpty(t *testing.T) {
	svc, repo, actor := newImportSvc(t)
	asmID, classID, mariaID, joaoID := seedAssessmentClass(t, repo, actor)
	result, err := svc.ImportScans(context.Background(), actor, corrections.ImportInput{
		AssessmentID: asmID,
		ClassID:      classID,
		Files: []corrections.ScanFile{
			{StudentID: mariaID, StudentName: "Maria", Filename: "a.txt", ContentType: "text/plain", Bytes: []byte("x")},
			{StudentID: joaoID, StudentName: "João", Filename: "empty.jpg", ContentType: "image/jpeg", Bytes: nil},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Items) != 0 || len(result.Errors) != 2 {
		t.Fatalf("result = %+v", result)
	}
}

func TestImportScansRejectsMIMEMismatch(t *testing.T) {
	svc, repo, actor := newImportSvc(t)
	asmID, classID, mariaID, _ := seedAssessmentClass(t, repo, actor)
	jpeg := []byte{0xff, 0xd8, 0xff, 0xd9}
	result, err := svc.ImportScans(context.Background(), actor, corrections.ImportInput{
		AssessmentID: asmID,
		ClassID:      classID,
		Files: []corrections.ScanFile{{
			StudentID: mariaID, StudentName: "Maria", Filename: "prova.jpg", ContentType: "image/png", Bytes: jpeg,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Items) != 0 || len(result.Errors) != 1 {
		t.Fatalf("result = %+v", result)
	}
}

func TestGetAttachment(t *testing.T) {
	svc, repo, actor := newImportSvc(t)
	ctx := context.Background()
	asmID, classID, mariaID, _ := seedAssessmentClass(t, repo, actor)
	jpeg := []byte{0xff, 0xd8, 0xff, 0xe0, 'j', 'p', 'e', 'g'}
	result, err := svc.ImportScans(ctx, actor, corrections.ImportInput{
		AssessmentID: asmID, ClassID: classID,
		Files: []corrections.ScanFile{{
			StudentID: mariaID, StudentName: "Maria", Filename: "m.jpg", ContentType: "image/jpeg", Bytes: jpeg,
		}},
	})
	if err != nil || len(result.Items) != 1 {
		t.Fatalf("import = %+v %v", result, err)
	}
	data, ct, err := svc.GetAttachment(ctx, actor, result.Items[0].ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, jpeg) || ct != "image/jpeg" {
		t.Fatalf("attachment = %q %q", data, ct)
	}
	if _, _, err := svc.GetAttachment(ctx, actor, result.Items[0].ID, 9); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("bad idx = %v", err)
	}
}

type scanGradeStub struct {
	inner    *ai.Fake
	answers  []correction.Answer
	score    float64
	feedback string
	lastName string
}

func (s *scanGradeStub) SuggestFeedback(ctx context.Context, in ports.FeedbackInput) (string, error) {
	return s.inner.SuggestFeedback(ctx, in)
}

func (s *scanGradeStub) GradeFromScan(ctx context.Context, in ports.ScanGradeInput) (ports.ScanGradeResult, error) {
	s.lastName = in.StudentName
	return ports.ScanGradeResult{Answers: s.answers, Score: s.score, Feedback: s.feedback}, nil
}

func TestImportScansUsesAIScoreFromPrompt(t *testing.T) {
	t.Setenv("BLOB_ENCRYPTION_KEY", "")
	repo := memrepo.New()
	store, err := fluencykit.NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	stub := &scanGradeStub{
		inner:    &ai.Fake{},
		answers:  []correction.Answer{{ItemIndex: 0, Text: "3"}},
		score:    7.5,
		feedback: "feedback da ia conforme o prompt",
	}
	svc := corrections.New(repo, stub, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, repo, repo, store)
	actor := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor, Name: "Ana"}
	asmID, classID, mariaID, _ := seedAssessmentClass(t, repo, actor)

	result, err := svc.ImportScans(context.Background(), actor, corrections.ImportInput{
		AssessmentID: asmID, ClassID: classID,
		Files: []corrections.ScanFile{{
			StudentID: mariaID, StudentName: "Maria Silva", Filename: "m.jpg", ContentType: "image/jpeg", Bytes: []byte{0xff, 0xd8, 0xff},
		}},
	})
	if err != nil || len(result.Items) != 1 {
		t.Fatalf("import = %+v %v", result, err)
	}
	item := result.Items[0]
	if item.Score == nil || *item.Score != 7.5 {
		t.Fatalf("score = %+v, quer 7.5 da IA (prompt)", item.Score)
	}
	if item.Feedback != "feedback da ia conforme o prompt" {
		t.Fatalf("feedback = %q", item.Feedback)
	}
	if stub.lastName != "Aluno" {
		t.Fatalf("prompt recebeu nome %q, quer redação", stub.lastName)
	}
}

func TestClearAttachmentsByKeysRemovesPurgedScan(t *testing.T) {
	svc, repo, actor := newImportSvc(t)
	ctx := context.Background()
	asmID, classID, mariaID, _ := seedAssessmentClass(t, repo, actor)
	jpeg := []byte{0xff, 0xd8, 0xff, 0xd9}
	result, err := svc.ImportScans(ctx, actor, corrections.ImportInput{
		AssessmentID: asmID, ClassID: classID,
		Files: []corrections.ScanFile{{
			StudentID: mariaID, StudentName: "Maria", Filename: "m.jpg", ContentType: "image/jpeg", Bytes: jpeg,
		}},
	})
	if err != nil || len(result.Items) != 1 {
		t.Fatalf("import = %+v %v", result, err)
	}
	key := result.Items[0].Attachments[0].StorageKey
	n, err := svc.ClearAttachmentsByKeys(ctx, []string{key})
	if err != nil || n != 1 {
		t.Fatalf("ClearAttachmentsByKeys = %d %v", n, err)
	}
	got, err := svc.Get(ctx, actor, result.Items[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Attachments) != 0 {
		t.Fatalf("attachments = %+v, quer vazio após purga", got.Attachments)
	}
}
