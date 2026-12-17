package mongo_test

import (
	"context"
	"slices"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/answersheet"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/scan"
)

// Embaralhar (17/12/2026): shuffle_items da avaliação, a lista de
// discursivas da folha (ausente ≠ vazia) e o número visto pelo aluno em cada
// resposta da página fazem ida e volta no banco.
func TestShufflePersistence(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	asm := &assessment.Assessment{ID: "asm_sh", TenantID: tenant, OwnerID: "usr_ana", Title: "P", Status: assessment.StatusDraft,
		Origin: assessment.OriginManual, ShuffleItems: true, CreatedAt: t0, UpdatedAt: t0,
		Items: []assessment.AssessmentItem{{Prompt: "a", Type: question.TypeOpen, Points: 1}}}
	if err := repo.InsertAssessment(ctx, asm); err != nil {
		t.Fatal(err)
	}
	got, err := repo.FindAssessmentByID(ctx, tenant, "asm_sh")
	if err != nil || !got.ShuffleItems {
		t.Fatalf("shuffle_items não voltou: %+v %v", got, err)
	}
	got.ShuffleItems = false
	if err := repo.UpdateAssessment(ctx, got); err != nil {
		t.Fatal(err)
	}
	if got, _ = repo.FindAssessmentByID(ctx, tenant, "asm_sh"); got.ShuffleItems {
		t.Fatal("desligar não persistiu")
	}

	base := answersheet.Sheet{TenantID: tenant, OwnerID: "usr_ana", AssessmentID: "asm_sh", ClassID: "cls_1",
		Layout: answersheet.LayoutV2, Items: []answersheet.Item{}, CreatedAt: t0, UpdatedAt: t0}
	cases := map[string][]int{"stu_old": nil, "stu_empty": {}, "stu_list": {3, 1, 2}}
	for stu, disc := range cases {
		sh := base
		sh.ID, sh.StudentID, sh.Nonce, sh.TokenHash, sh.DiscItems = "sht_"+stu, stu, "n", "h_"+stu, disc
		if err := repo.InsertAnswerSheet(ctx, &sh); err != nil {
			t.Fatal(err)
		}
		back, err := repo.FindAnswerSheetByTokenHash(ctx, tenant, "h_"+stu)
		if err != nil {
			t.Fatal(err)
		}
		if (back.DiscItems == nil) != (disc == nil) || !slices.Equal(back.DiscItems, disc) {
			t.Fatalf("%s: disc_items = %#v, quer %#v", stu, back.DiscItems, disc)
		}
	}

	if err := repo.InsertScanBatch(ctx, &scan.Batch{ID: "scb_sh", TenantID: tenant, OwnerID: "usr_ana", AssessmentID: "asm_sh", CreatedAt: t0}); err != nil {
		t.Fatal(err)
	}
	p := &scan.Page{ID: "scp_sh", TenantID: tenant, OwnerID: "usr_ana", BatchID: "scb_sh", AssessmentID: "asm_sh",
		FileName: "a.jpg", PageNumber: 1, Status: scan.StatusNeedsReview, CreatedAt: t0, UpdatedAt: t0,
		Answers: []scan.Answer{{ItemIndex: 4, Type: question.TypeMCQ, Choice: 1, Number: 2}, {ItemIndex: 0, Type: question.TypeMCQ, Choice: -1}}}
	if err := repo.InsertScanPages(ctx, []*scan.Page{p}); err != nil {
		t.Fatal(err)
	}
	pages, err := repo.ListScanPages(ctx, tenant, "scb_sh")
	if err != nil || len(pages) != 1 {
		t.Fatalf("%v %v", pages, err)
	}
	if a := pages[0].Answers; a[0].Number != 2 || a[0].ShownNumber() != 2 || a[1].Number != 0 || a[1].ShownNumber() != 1 {
		t.Fatalf("números = %+v", a)
	}
}
