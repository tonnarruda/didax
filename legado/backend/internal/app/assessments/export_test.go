package assessments_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestExportHTMLComOpcoes(t *testing.T) {
	t.Parallel()
	svc := assessments.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil)
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	created, err := svc.Create(context.Background(), actor, assessments.CreateInput{
		Title: "Prova de Frações", Subject: "Matemática", Grade: "5º ano",
		Items: []assessment.AssessmentItem{{
			Prompt: "Quanto é 1/2 + 1/4?", Type: question.TypeMCQ,
			Choices: []string{"1/4", "3/4", "1"}, Answer: "3/4", Points: 2,
			Difficulty: question.DifficultyMedium, SkillCodes: []string{"EF05MA03"},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	out, err := svc.Export(context.Background(), actor, created.ID, assessments.ExportOptions{
		Format:           assessments.ExportHTML,
		IncludeHeader:    true,
		Layout:           assessments.LayoutOneColumn,
		IncludePoints:    true,
		IncludeSource:    true,
		IncludeAnswerKey: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.ContentType == "" || !strings.Contains(out.ContentType, "text/html") {
		t.Fatalf("ContentType = %q", out.ContentType)
	}
	if !strings.HasSuffix(out.Filename, ".html") {
		t.Fatalf("Filename = %q", out.Filename)
	}
	body := string(out.Body)
	for _, want := range []string{
		"Prova de Frações",
		"Aluno(a):",
		"Quanto é 1/2 + 1/4?",
		"3/4",
		"layout-one-column",
		"(2",
		"EF05MA03",
		`font-family: "Manrope"`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("HTML sem %q\n%s", want, body)
		}
	}
	if strings.Contains(body, "Gabarito") {
		t.Fatal("download da prova não deve incluir gabarito")
	}
}

func TestExportSemCabecalhoSemGabarito(t *testing.T) {
	t.Parallel()
	svc := assessments.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil)
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	created, err := svc.Create(context.Background(), actor, assessments.CreateInput{
		Title: "Quiz", Subject: "História", Grade: "8º ano",
		Items: []assessment.AssessmentItem{{
			Prompt: "Quem descobriu o Brasil?", Type: question.TypeOpen, Answer: "Cabral", Points: 1,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	out, err := svc.Export(context.Background(), actor, created.ID, assessments.ExportOptions{
		Format:           assessments.ExportHTML,
		IncludeHeader:    false,
		Layout:           assessments.LayoutTwoColumn,
		IncludePoints:    false,
		IncludeSource:    false,
		IncludeAnswerKey: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	body := string(out.Body)
	if strings.Contains(body, "Aluno(a):") {
		t.Fatal("não deveria incluir cabeçalho")
	}
	if strings.Contains(body, "Gabarito") {
		t.Fatal("não deveria incluir gabarito")
	}
	if !strings.Contains(body, "layout-two-column") {
		t.Fatal("layout two-column ausente")
	}
}

func TestExportDOCXEFormatoInvalido(t *testing.T) {
	t.Parallel()
	svc := assessments.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil)
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	created, err := svc.Create(context.Background(), actor, assessments.CreateInput{
		Title: "Quiz", Subject: "Arte", Grade: "6º ano",
		Items: []assessment.AssessmentItem{{Prompt: "Desenhe", Type: question.TypeOpen, Answer: "livre", Points: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}

	doc, err := svc.Export(context.Background(), actor, created.ID, assessments.ExportOptions{
		Format: assessments.ExportDOCX, IncludeHeader: true, Layout: assessments.LayoutTwoColumn,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(doc.Filename, ".docx") || !strings.Contains(doc.ContentType, "wordprocessingml") {
		t.Fatalf("Filename = %q, ContentType = %q", doc.Filename, doc.ContentType)
	}
	// .docx de verdade é um zip (PK), não HTML renomeado.
	if !strings.HasPrefix(string(doc.Body), "PK") {
		t.Fatalf("DOCX não é zip: %.10q", doc.Body)
	}

	if _, err := svc.Export(context.Background(), actor, created.ID, assessments.ExportOptions{
		Format: "odt",
	}); lessonplan.CodeOf(err) != lessonplan.CodeUnsupportedExportFormat {
		t.Fatalf("odt = %v", err)
	}
}
