package reports

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/adapters/saeb"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/corrections"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// SPEC-022 SA-03: resultado da avaliação por descritor do Saeb, a partir da
// cópia dos descritores feita na correção. Independente da BNCC.
func TestAssessmentSaeb(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	cat := saeb.New([]saeb.Descriptor{
		{Code: "5N1.9", Grade: 5, Component: "MT", Description: "Identificar frações equivalentes."},
		{Code: "5N1.3", Grade: 5, Component: "MT", Description: "Comparar OU Ordenar números racionais."},
	})
	asmSvc := assessments.New(repo, &ai.Fake{}, clock, ids, nil).SetSaebCatalog(cat)
	corrSvc := corrections.New(repo, &ai.Fake{}, clock, ids, repo, nil, nil)
	svc := New(repo, repo, repo).WithSaebCatalog(cat)
	prof := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_ana", Role: lessonplan.RoleProfessor}

	asm, err := asmSvc.Create(ctx, prof, assessments.CreateInput{Title: "Frações", Subject: "Matemática", Grade: "5º ano",
		Items: []assessment.AssessmentItem{
			{Prompt: "1/2 = 2/4?", Type: "mcq", Choices: []string{"Sim", "Não"}, Answer: "Sim", Points: 2,
				SkillCodes: []string{"EF05MA04"}, SaebCodes: []string{"5n1.9"}},
			{Prompt: "Compare 3/4 e 2/3.", Type: "open", Answer: "3/4", Points: 2,
				SaebCodes: []string{"5N1.3", "5N1.9"}},
			{Prompt: "Toda fração é menor que 1?", Type: "true_false", Answer: "false", Points: 1,
				SkillCodes: []string{"EF05MA03"}},
		}})
	if err != nil {
		t.Fatal(err)
	}
	if asm.Items[0].SaebCodes[0] != "5N1.9" {
		t.Fatalf("descritor tem que ficar na grafia oficial: %v", asm.Items[0].SaebCodes)
	}
	grade := func(student, mcq string, open float64) {
		t.Helper()
		sub, err := corrSvc.Create(ctx, prof, correction.Input{AssessmentID: asm.ID, ClassID: "cls_a", StudentID: student, StudentName: student,
			Answers: []correction.Answer{{ItemIndex: 0, Text: mcq}, {ItemIndex: 1, Text: "x"}, {ItemIndex: 2, Text: "Falso"}}})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := corrSvc.GradeItems(ctx, prof, sub.ID, map[int]float64{1: open}, "ok"); err != nil {
			t.Fatal(err)
		}
	}
	grade("stu_ana", "Sim", 1) // N1.9: 2 + 1; N1.3: 1
	grade("stu_bia", "Não", 2) // N1.9: 0 + 2; N1.3: 2

	got, err := svc.AssessmentSaeb(ctx, prof, asm.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	if got.Counted != 2 || len(got.Skills) != 2 || len(got.ItemsWithoutSkill) != 1 || got.ItemsWithoutSkill[0] != 3 {
		t.Fatalf("resultado = %+v, quer 2 descritores e a questão 3 sem descritor", got)
	}
	n19, n13 := got.Skills[0], got.Skills[1]
	if n19.Code != "5N1.9" || n19.Percent != 62.5 || n19.Questions != 2 || n19.Description != "Identificar frações equivalentes." {
		t.Fatalf("5N1.9 = %+v, quer 62,5%% (5 de 8) em 2 questões", n19)
	}
	if n13.Code != "5N1.3" || n13.Percent != 75 || n13.Questions != 1 {
		t.Fatalf("5N1.3 = %+v, quer 75%% (3 de 4)", n13)
	}

	// O resultado por BNCC da mesma prova não enxerga o Saeb.
	bnccRes, err := svc.AssessmentSkills(ctx, prof, asm.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range bnccRes.Skills {
		if s.Code == "5N1.9" || s.Code == "5N1.3" {
			t.Fatalf("descritor Saeb vazou no resultado BNCC: %+v", bnccRes.Skills)
		}
	}

	// Trocar o descritor da prova depois não muda o histórico.
	items := append([]assessment.AssessmentItem(nil), asm.Items...)
	items[0].SaebCodes = []string{"5N1.3"}
	if _, err := asmSvc.Update(ctx, prof, asm.ID, assessments.UpdateInput{Items: &items}); err != nil {
		t.Fatal(err)
	}
	again, err := svc.AssessmentSaeb(ctx, prof, asm.ID, "")
	if err != nil || again.Skills[0].Code != "5N1.9" || again.Skills[0].Percent != 62.5 {
		t.Fatalf("edição da prova mudou o histórico: %+v, %v", again, err)
	}

	// Aluno não vê o resultado da turma.
	student := lessonplan.Actor{TenantID: "sch_a", UserID: "stu_ana", Role: lessonplan.RoleStudent}
	if _, err := svc.AssessmentSaeb(ctx, student, asm.ID, ""); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("aluno: err=%v, quer forbidden", err)
	}
}
