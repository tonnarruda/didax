package gradebook

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/attendance"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/term"
)

func pts(p ...float64) []assessment.AssessmentItem {
	out := []assessment.AssessmentItem{}
	for _, v := range p {
		out = append(out, assessment.AssessmentItem{Prompt: "q", Type: "open", Points: v})
	}
	return out
}

func graded(asm, stu string, v float64) *correction.Submission {
	return &correction.Submission{AssessmentID: asm, StudentID: stu, Score: &v, Status: correction.StatusGraded}
}

func row(t *testing.T, r Result, id string) StudentRow {
	t.Helper()
	for _, s := range r.Students {
		if s.ID == id {
			return s
		}
	}
	t.Fatalf("aluno %s não está no boletim", id)
	return StudentRow{}
}

func TestComputeMediaEFrequencia(t *testing.T) {
	tm := term.Default("t", 2026)
	p, _ := tm.Period("2026-1")
	t0 := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	in := Input{
		Class: &classroom.Class{ID: "c1", Name: "6º A", Teachers: []classroom.Assignment{{TeacherID: "prof", Subject: "Matemática"}}, Students: []classroom.Student{
			{ID: "ana", Name: "Ana"}, {ID: "bia", Name: "Bia"}, {ID: "caio", Name: "Caio"}, {ID: "duda", Name: "Duda"},
		}},
		Term: tm, Period: p,
		Assessments: []*assessment.Assessment{
			{ID: "prova", Title: "Prova", Kind: assessment.KindExam, Items: pts(6, 4), CreatedAt: t0},             // peso 10
			{ID: "trab", Title: "Trabalho", Kind: assessment.KindAssignment, Items: pts(5), CreatedAt: t0.Add(1)}, // peso 5
			{ID: "simu", Title: "Simulado", Kind: assessment.KindMock, Items: pts(10), CreatedAt: t0.Add(2)},      // fora
		},
		Submissions: []*correction.Submission{
			// Ana: (8*10 + 5*5)/15 = 7,0. O 1 no simulado não pesa.
			graded("prova", "ana", 8), graded("trab", "ana", 5), graded("simu", "ana", 1),
			// Bia: só a prova (não entregou o trabalho) → 4,0, abaixo da média.
			graded("prova", "bia", 4),
			// Caio: prova corrigida, trabalho pendente → 9,0 e 1 pendência.
			graded("prova", "caio", 9),
			{AssessmentID: "trab", StudentID: "caio", Status: correction.StatusPending},
			// Duda: só o simulado → sem média.
			graded("simu", "duda", 10),
		},
		Sessions: []*attendance.AttendanceSession{
			{Date: "2026-03-02", Marks: []attendance.Mark{{StudentID: "ana", Present: true}, {StudentID: "bia", Present: false}, {StudentID: "caio", Present: true}}},
			{Date: "2026-03-03", Marks: []attendance.Mark{{StudentID: "ana", Present: true}, {StudentID: "bia", Present: false}, {StudentID: "caio", Present: true}}},
			{Date: "2026-03-04", Marks: []attendance.Mark{{StudentID: "ana", Present: false}, {StudentID: "bia", Present: true}, {StudentID: "caio", Present: true}}},
			// Caio entrou depois: não tem marca nas 3 primeiras… e Duda nunca teve chamada.
			// Fora do período: não conta.
			{Date: "2026-05-02", Marks: []attendance.Mark{{StudentID: "ana", Present: false}}},
		},
	}
	r := Compute(in)

	ana := row(t, r, "ana")
	if ana.Average == nil || *ana.Average != 7 || ana.Graded != 2 || ana.BelowGrade {
		t.Fatalf("Ana = %+v (média %v)", ana, ana.Average)
	}
	if ana.Attendance == nil || *ana.Attendance != 66.7 || !ana.LowAttendance {
		t.Fatalf("frequência da Ana = %v, quer 66,7 (2 de 3, fora do período não conta)", ana.Attendance)
	}
	bia := row(t, r, "bia")
	if bia.Average == nil || *bia.Average != 4 || !bia.BelowGrade {
		t.Fatalf("Bia = %v: avaliação sem envio fica fora da média", bia.Average)
	}
	caio := row(t, r, "caio")
	if caio.Average == nil || *caio.Average != 9 || caio.Attendance == nil || *caio.Attendance != 100 {
		t.Fatalf("Caio = %v / %v", caio.Average, caio.Attendance)
	}
	duda := row(t, r, "duda")
	if duda.Average != nil || duda.Attendance != nil || duda.BelowGrade || duda.LowAttendance {
		t.Fatalf("Duda sem nota que conta e sem chamada: %+v", duda)
	}
	if r.Pending != 1 || r.SessionsTotal != 3 {
		t.Fatalf("pendentes = %d (quer 1), aulas = %d (quer 3)", r.Pending, r.SessionsTotal)
	}
	if len(r.Assessments) != 3 || r.Assessments[2].Counts || r.Assessments[0].Weight != 10 {
		t.Fatalf("avaliações = %+v", r.Assessments)
	}
	// Contadores por avaliação: prova 3 corrigidas; trabalho 1 corrigida e 1
	// pendente; simulado 2 corrigidas.
	byID := map[string]AssessmentInfo{}
	for _, a := range r.Assessments {
		byID[a.ID] = a
	}
	if byID["prova"].Graded != 3 || byID["trab"].Graded != 1 || byID["trab"].Pending != 1 || byID["simu"].Graded != 2 {
		t.Fatalf("contadores = %+v", r.Assessments)
	}
}
