package corrections_test

import (
	"context"
	"strings"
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
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// textGradeStub: a leitura da foto dá 0,5 na discursiva; a correção por texto
// dá 1. Vale a da correção por texto.
type textGradeStub struct{ scanGradeStub }

func (s *textGradeStub) GradeOpenAnswers(_ context.Context, in ports.OpenGradeInput) (ports.OpenGradeResult, error) {
	out := ports.OpenGradeResult{OpenPoints: map[int]float64{}}
	for _, it := range in.Items {
		out.OpenPoints[it.ItemIndex] = it.Points
	}
	return out, nil
}

// QA IA-PROFESSOR A-29/A-30: objetiva lida com a letra ("B) 4") casa com o
// gabarito; verdadeiro ou falso fica gravado em português; a discursiva é
// pontuada pela correção por texto, não pela leitura da foto.
func TestImportScansUsesTextGradingAndLetterAnswers(t *testing.T) {
	t.Setenv("BLOB_ENCRYPTION_KEY", "")
	ctx := context.Background()
	repo := memrepo.New()
	store, err := localstore.NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	actor := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor, Name: "Ana"}
	clsSvc := classes.New(repo, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil)
	class, err := clsSvc.Create(ctx, classestest.Admin(actor), classes.CreateInput{TeacherID: actor.UserID, Name: "7º B", Grade: "7º ano", Subject: "Matemática"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = clsSvc.AddStudent(ctx, classestest.Admin(actor), class.ID, classes.AddStudentInput{Name: "Maria Silva"})
	if err != nil {
		t.Fatal(err)
	}
	asm, err := assessments.New(repo, &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, repo).Create(ctx, actor, assessments.CreateInput{
		Title: "Prova", Subject: "Matemática", Grade: "7º ano", ClassIDs: []string{class.ID},
		Items: []assessment.AssessmentItem{
			{Prompt: "2+2?", Type: question.TypeMCQ, Choices: []string{"3", "4"}, Answer: "4", Points: 1},
			{Prompt: "Explique.", Type: question.TypeOpen, Answer: "Resposta esperada", Points: 1},
			{Prompt: "0 divide todos?", Type: question.TypeTrueFalse, Answer: "false", Points: 1},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	stub := &textGradeStub{scanGradeStub{inner: &ai.Fake{},
		answers: []correction.Answer{{ItemIndex: 0, Text: "B) 4"}, {ItemIndex: 1, Text: "Explicação do aluno"}, {ItemIndex: 2, Text: "false"}},
		open:    map[int]float64{1: 0.5}, feedback: "Questão 2: pontuação parcial. Nenhum item ilegível ou ambíguo."}}
	svc := corrections.New(repo, stub, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, repo, repo, store)
	result, err := svc.ImportScans(ctx, actor, corrections.ImportInput{AssessmentID: asm.ID, ClassID: class.ID,
		Files: []corrections.ScanFile{{StudentID: class.Students[0].ID, StudentName: "Maria Silva", Filename: "m.jpg", ContentType: "image/jpeg", Bytes: []byte{0xff, 0xd8, 0xff}}}})
	if err != nil || len(result.Items) != 1 {
		t.Fatalf("import = %+v %v", result, err)
	}
	item := result.Items[0]
	// Prova com discursiva: a nota da IA é sugestão até o professor salvar.
	if item.Status != correction.StatusPending {
		t.Fatalf("status = %s, quer pendente (A-32)", item.Status)
	}
	if !strings.Contains(item.Feedback, "pontos sugeridos pela IA") {
		t.Fatalf("feedback = %q, quer resumo de nota sugerida", item.Feedback)
	}
	if item.Score == nil || *item.Score != 10 {
		t.Fatalf("nota = %v, quer 10 (letra casa, texto dá 1 na discursiva, V/F certo)", item.Score)
	}
	if item.Answers[2].Text != "Falso" {
		t.Errorf("V/F gravado como %q, quer Falso", item.Answers[2].Text)
	}
}
