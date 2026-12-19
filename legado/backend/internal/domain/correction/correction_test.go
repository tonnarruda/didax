package correction_test

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestNewDefaultsOriginOnline(t *testing.T) {
	value, err := correction.New("sub_1", "sch_a", "usr_ana", correction.Input{
		AssessmentID: "asm_1", ClassID: "cls_1", StudentID: "stu_1", StudentName: "Ana",
	}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if value.Origin != correction.OriginOnline {
		t.Fatalf("Origin = %q, want online", value.Origin)
	}
	if value.Attachments == nil {
		t.Fatal("Attachments should be empty slice, not nil")
	}
}

func TestNewImportWithAttachment(t *testing.T) {
	value, err := correction.New("sub_2", "sch_a", "usr_ana", correction.Input{
		AssessmentID: "asm_1", ClassID: "cls_1", StudentID: "stu_1", StudentName: "Ana",
		Origin: correction.OriginImport,
		Attachments: []correction.Attachment{{
			Name: "prova.pdf", ContentType: "application/pdf", StorageKey: "scans/prova.pdf",
		}},
	}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if value.Origin != correction.OriginImport {
		t.Fatalf("Origin = %q", value.Origin)
	}
	if len(value.Attachments) != 1 || value.Attachments[0].StorageKey != "scans/prova.pdf" {
		t.Fatalf("Attachments = %+v", value.Attachments)
	}
}

func TestNewRejectsImportWithoutAttachment(t *testing.T) {
	_, err := correction.New("sub_3", "sch_a", "usr_ana", correction.Input{
		AssessmentID: "asm_1", ClassID: "cls_1", StudentID: "stu_1", StudentName: "Ana",
		Origin: correction.OriginImport,
	}, time.Now())
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("New() = %v, quer validation", err)
	}
}

func TestNewRejectsNegativeItemIndex(t *testing.T) {
	_, err := correction.New("sub_1", "sch_a", "usr_ana", correction.Input{
		AssessmentID: "asm_1", ClassID: "cls_1", StudentID: "stu_1", StudentName: "Ana",
		Answers: []correction.Answer{{ItemIndex: -1, Text: "x"}},
	}, time.Now())
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("New() = %v, quer validation", err)
	}
}

func TestNewEGrade(t *testing.T) {
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	value, err := correction.New("sub_1", "sch_a", "usr_ana", correction.Input{
		AssessmentID: "asm_1", ClassID: "cls_1", StudentID: "stu_1", StudentName: "Ana",
		Answers: []correction.Answer{{ItemIndex: 0, Text: "Resposta"}},
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if value.Status != correction.StatusPending || value.Score != nil {
		t.Fatalf("submissão = %+v", value)
	}
	if err := value.Grade(8.5, " Bom trabalho. ", now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if value.Status != correction.StatusGraded || *value.Score != 8.5 || value.Feedback != "Bom trabalho." {
		t.Fatalf("submissão corrigida = %+v", value)
	}
}

func TestNewEGradeRejeitamDadosInvalidos(t *testing.T) {
	if _, err := correction.New("sub_1", "sch_a", "usr_ana", correction.Input{}, time.Now()); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("New() = %v", err)
	}
	value, _ := correction.New("sub_1", "sch_a", "usr_ana", correction.Input{
		AssessmentID: "asm_1", ClassID: "cls_1", StudentID: "stu_1", StudentName: "Ana",
	}, time.Now())
	for _, score := range []float64{-1, 10.1} {
		if err := value.Grade(score, "", time.Now()); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
			t.Fatalf("Grade(%v) = %v", score, err)
		}
	}
}

func TestScoreOutOfTenByKey(t *testing.T) {
	keys := []correction.ItemKey{
		{ItemIndex: 0, Points: 2, Answer: "1822", Type: "mcq"},
		{ItemIndex: 1, Points: 2, Answer: "Verdadeiro", Type: "true_false"},
		{ItemIndex: 2, Points: 6, Answer: "autonomia", Type: "open"},
	}
	// 1 certa + 1 certa TF + 1 errada = 4/10 → 4.0
	got, detail := correction.ScoreOutOfTen(keys, []correction.Answer{
		{ItemIndex: 0, Text: "1822"},
		{ItemIndex: 1, Text: "verdadeiro"},
		{ItemIndex: 2, Text: "outra coisa"},
	})
	if got != 4 {
		t.Fatalf("score = %v, quer 4; detail=%q", got, detail)
	}
	if detail == "" {
		t.Fatal("detail deveria resumir acertos")
	}

	// tudo certo → 10
	full, _ := correction.ScoreOutOfTen(keys, []correction.Answer{
		{ItemIndex: 0, Text: "1822"},
		{ItemIndex: 1, Text: "true"},
		{ItemIndex: 2, Text: "  Autonomia  "},
	})
	if full != 10 {
		t.Fatalf("full = %v, quer 10", full)
	}

	// sem pesos → 0
	zero, _ := correction.ScoreOutOfTen(nil, nil)
	if zero != 0 {
		t.Fatalf("zero = %v", zero)
	}
}

func TestScoreOutOfTenIgnoresCorrectionComment(t *testing.T) {
	keys := []correction.ItemKey{
		{ItemIndex: 0, Points: 1, Answer: "20 304", Type: "mcq"},
		{ItemIndex: 1, Points: 1, Answer: "Verdadeiro", Type: "true_false"},
		{ItemIndex: 2, Points: 1, Answer: "76 365", Type: "mcq"},
	}
	// A IA anota a conferência junto da resposta extraída do scan.
	got, detail := correction.ScoreOutOfTen(keys, []correction.Answer{
		{ItemIndex: 0, Text: "20 304 (correto)"},
		{ItemIndex: 1, Text: "verdadeiro (correto, gabarito: Verdadeiro)"},
		{ItemIndex: 2, Text: "76 356 (errado, gabarito: 76 365)"},
	})
	if got != 6.7 {
		t.Fatalf("score = %v, quer 6.7; detail=%q", got, detail)
	}
}

func TestScoreOutOfTenUsesItemIndexNotSlicePosition(t *testing.T) {
	// Questão 0 (open) omitida; só a objetiva no índice 1 entra na chave.
	keys := []correction.ItemKey{
		{ItemIndex: 1, Points: 10, Answer: "1822", Type: "mcq"},
	}
	got, _ := correction.ScoreOutOfTen(keys, []correction.Answer{
		{ItemIndex: 0, Text: "qualquer"},
		{ItemIndex: 1, Text: "1822"},
	})
	if got != 10 {
		t.Fatalf("score = %v, quer 10", got)
	}
}
