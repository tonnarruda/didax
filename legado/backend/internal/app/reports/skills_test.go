package reports

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/corrections"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// F1-14: resultado da avaliação por habilidade, a partir das correções com
// nota por questão e da cópia das habilidades feita na correção.
func TestAssessmentSkills(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	asmSvc := assessments.New(repo, &ai.Fake{}, clock, ids, nil)
	corrSvc := corrections.New(repo, &ai.Fake{}, clock, ids, repo, nil, nil)
	svc := New(repo, repo, repo).WithCatalog(bncc.New([]bncc.Skill{
		{Code: "EF05MA03", Description: "Identificar e representar frações."},
		{Code: "EF05MA04", Description: "Identificar frações equivalentes."},
	}))
	prof := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_ana", Role: lessonplan.RoleProfessor}

	asm, err := asmSvc.Create(ctx, prof, assessments.CreateInput{Title: "Frações", Subject: "Matemática", Grade: "5º",
		Items: []assessment.AssessmentItem{
			{Prompt: "1/2 = 2/4?", Type: "mcq", Choices: []string{"Sim", "Não"}, Answer: "Sim", Points: 2, SkillCodes: []string{"EF05MA03"}},
			{Prompt: "Compare 3/4 e 2/3.", Type: "open", Answer: "3/4", Points: 2, SkillCodes: []string{"EF05MA03", "EF05MA04"}},
			{Prompt: "Toda fração é menor que 1?", Type: "true_false", Answer: "false", Points: 1},
		}})
	if err != nil {
		t.Fatal(err)
	}
	grade := func(classID, student, mcq string, open float64) {
		t.Helper()
		sub, err := corrSvc.Create(ctx, prof, correction.Input{AssessmentID: asm.ID, ClassID: classID, StudentID: student, StudentName: student,
			Answers: []correction.Answer{{ItemIndex: 0, Text: mcq}, {ItemIndex: 1, Text: "x"}, {ItemIndex: 2, Text: "Falso"}}})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := corrSvc.GradeItems(ctx, prof, sub.ID, map[int]float64{1: open}, "ok"); err != nil {
			t.Fatal(err)
		}
	}
	grade("cls_a", "stu_ana", "Sim", 1) // MA03: 2 + 1; MA04: 1
	grade("cls_b", "stu_bia", "Não", 2) // MA03: 0 + 2; MA04: 2
	if _, err := corrSvc.Create(ctx, prof, correction.Input{AssessmentID: asm.ID, ClassID: "cls_a", StudentID: "stu_caio", StudentName: "Caio"}); err != nil {
		t.Fatal(err) // pendente: não entra
	}

	all, err := svc.AssessmentSkills(ctx, prof, asm.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	if all.Counted != 2 || all.Pending != 1 || len(all.Skills) != 2 || len(all.ItemsWithoutSkill) != 1 || all.ItemsWithoutSkill[0] != 3 {
		t.Fatalf("resultado geral = %+v", all)
	}
	ma03, ma04 := all.Skills[0], all.Skills[1]
	if ma03.Code != "EF05MA03" || ma03.Percent != 62.5 || ma03.Questions != 2 || ma03.Students != 2 || ma03.Description != "Identificar e representar frações." {
		t.Fatalf("EF05MA03 = %+v, quer 62,5%% (5 de 8) em 2 questões", ma03)
	}
	if ma04.Code != "EF05MA04" || ma04.Percent != 75 || ma04.Questions != 1 {
		t.Fatalf("EF05MA04 = %+v, quer 75%% (3 de 4)", ma04)
	}

	onlyB, err := svc.AssessmentSkills(ctx, prof, asm.ID, "cls_b")
	if err != nil {
		t.Fatal(err)
	}
	if onlyB.Counted != 1 || onlyB.Pending != 0 || onlyB.Skills[0].Code != "EF05MA03" || onlyB.Skills[0].Percent != 50 {
		t.Fatalf("turma B = %+v, quer EF05MA03 com 50%% (2 de 4)", onlyB)
	}

	// Editar a habilidade da prova depois não muda o resultado (cópia de F0-08).
	items := append([]assessment.AssessmentItem(nil), asm.Items...)
	items[0].SkillCodes = []string{"EF05MA04"}
	if _, err := asmSvc.Update(ctx, prof, asm.ID, assessments.UpdateInput{Items: &items}); err != nil {
		t.Fatal(err)
	}
	again, err := svc.AssessmentSkills(ctx, prof, asm.ID, "")
	if err != nil || again.Skills[0].Percent != 62.5 {
		t.Fatalf("depois de editar a prova = %+v, %v; o histórico tem que ficar", again, err)
	}
}

func TestAssessmentSkillsAccess(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)}
	asmSvc := assessments.New(repo, &ai.Fake{}, clock, &sys.SeqIDGen{}, nil)
	svc := New(repo, repo, repo)
	owner := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_ana", Role: lessonplan.RoleProfessor}
	asm, err := asmSvc.Create(ctx, owner, assessments.CreateInput{Title: "Prova"})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name  string
		actor lessonplan.Actor
		want  lessonplan.Code
	}{
		{"dono", owner, ""},
		{"coordenação da escola", lessonplan.Actor{TenantID: "sch_a", UserID: "usr_coord", Role: lessonplan.RoleCoordinator}, ""},
		{"outro professor", lessonplan.Actor{TenantID: "sch_a", UserID: "usr_bia", Role: lessonplan.RoleProfessor}, lessonplan.CodeNotFound},
		{"aluno", lessonplan.Actor{TenantID: "sch_a", UserID: "stu_1", Role: lessonplan.RoleStudent}, lessonplan.CodeForbidden},
		{"coordenação de outra escola", lessonplan.Actor{TenantID: "sch_b", UserID: "usr_x", Role: lessonplan.RoleCoordinator}, lessonplan.CodeNotFound},
	}
	for _, tc := range cases {
		res, err := svc.AssessmentSkills(ctx, tc.actor, asm.ID, "")
		if tc.want == "" && err != nil || tc.want != "" && lessonplan.CodeOf(err) != tc.want {
			t.Fatalf("%s: err=%v, quer %q", tc.name, err, tc.want)
		}
		if tc.want == "" && (res.Skills == nil || res.ItemsWithoutSkill == nil) {
			t.Fatalf("%s: listas vazias têm que sair como [] no JSON: %+v", tc.name, res)
		}
	}
}
