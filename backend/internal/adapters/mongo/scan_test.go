package mongo_test

import (
	"bytes"
	"context"
	"sync"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/answersheet"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/scan"
)

// SPEC-021 SC-02, SC-03, SC-12: folha única por aluno, busca pelo hash na
// escola, ida e volta da página e fila entre escolas com lease.
func TestScanRepositories(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	sh := &answersheet.Sheet{ID: "sht_1", TenantID: tenant, OwnerID: "usr_ana", AssessmentID: "asm_1", ClassID: "cls_1",
		StudentID: "stu_1", StudentName: "Ana", Nonce: "n1", TokenHash: "h1", Layout: answersheet.LayoutV1,
		Items:     []answersheet.Item{{ItemIndex: 0, Type: question.TypeMCQ, Choices: 4}, {ItemIndex: 2, Type: question.TypeTrueFalse, Choices: 2}},
		CreatedAt: t0, UpdatedAt: t0}
	if err := repo.InsertAnswerSheet(ctx, sh); err != nil {
		t.Fatal(err)
	}
	dup := *sh
	dup.ID, dup.TokenHash = "sht_2", "h2"
	if err := repo.InsertAnswerSheet(ctx, &dup); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("segunda folha do mesmo aluno: err = %v, quer conflito", err)
	}
	got, err := repo.FindAnswerSheetByTokenHash(ctx, tenant, "h1")
	if err != nil || got.ID != "sht_1" || len(got.Items) != 2 || got.Items[1].Type != question.TypeTrueFalse {
		t.Fatalf("busca pelo hash: %+v, %v", got, err)
	}
	if _, err := repo.FindAnswerSheetByTokenHash(ctx, "sch_outra", "h1"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("hash de outra escola deveria sumir: %v", err)
	}

	if err := repo.InsertScanBatch(ctx, &scan.Batch{ID: "scb_1", TenantID: tenant, OwnerID: "usr_ana", AssessmentID: "asm_1", CreatedAt: t0}); err != nil {
		t.Fatal(err)
	}
	p1 := &scan.Page{ID: "scp_1", TenantID: tenant, OwnerID: "usr_ana", BatchID: "scb_1", AssessmentID: "asm_1",
		FileName: "a.pdf", PageNumber: 1, Status: scan.StatusQueued, ImageKey: "k1", CreatedAt: t0, UpdatedAt: t0}
	p2 := &scan.Page{ID: "scp_2", TenantID: "sch_outra", OwnerID: "usr_bia", BatchID: "scb_9", AssessmentID: "asm_9",
		FileName: "b.jpg", PageNumber: 1, Status: scan.StatusQueued, CreatedAt: t0, UpdatedAt: t0}
	if err := repo.InsertScanPages(ctx, []*scan.Page{p1}); err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertScanPages(ctx, []*scan.Page{p2}); err != nil {
		t.Fatal(err)
	}
	now := t0.Add(time.Minute)
	c1, err := repo.ClaimScanPage(ctx, now, 5*time.Minute)
	if err != nil || c1 == nil || c1.ID != "scp_1" || c1.Status != scan.StatusProcessing || c1.Attempts != 1 {
		t.Fatalf("primeira da fila: %+v, %v", c1, err)
	}
	c2, err := repo.ClaimScanPage(ctx, now, 5*time.Minute)
	if err != nil || c2 == nil || c2.ID != "scp_2" {
		t.Fatalf("a fila atravessa escolas: %+v, %v", c2, err)
	}
	if c3, err := repo.ClaimScanPage(ctx, now, 5*time.Minute); err != nil || c3 != nil {
		t.Fatalf("fila vazia: %+v, %v", c3, err)
	}
	// Lease vencido: a página volta (API reiniciada no meio da leitura).
	c4, err := repo.ClaimScanPage(ctx, now.Add(6*time.Minute), 5*time.Minute)
	if err != nil || c4 == nil || c4.ID != "scp_1" || c4.Attempts != 2 {
		t.Fatalf("lease vencido: %+v, %v", c4, err)
	}

	c4.Status, c4.Reason, c4.LeaseUntil, c4.StudentID = scan.StatusNeedsReview, scan.ReasonPendingItems, nil, "stu_1"
	c4.Answers = []scan.Answer{{ItemIndex: 0, Type: question.TypeMCQ, State: scan.StateAmbiguous, Choice: -1, Fills: []float64{0.1, 0.35, 0.05, 0.02}, Confidence: 0.2}}
	if err := repo.UpdateScanPage(ctx, c4); err != nil {
		t.Fatal(err)
	}
	pages, err := repo.ListScanPages(ctx, tenant, "scb_1")
	if err != nil || len(pages) != 1 {
		t.Fatalf("lista: %v, %v", pages, err)
	}
	pg := pages[0]
	if pg.LeaseUntil != nil || pg.Status != scan.StatusNeedsReview || len(pg.Answers) != 1 || pg.Answers[0].Fills[1] != 0.35 || pg.StudentID != "stu_1" {
		t.Fatalf("ida e volta da página: %+v", pg)
	}
	if _, err := repo.FindScanPage(ctx, "sch_outra", "scp_1"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("página de outra escola: %v", err)
	}
}

// SPEC-021 + F4-03: anonimizar ou excluir o aluno apaga a folha (nome) e as
// páginas lidas (imagem da prova), e devolve as imagens para apagar.
func TestPrivacyErasesStudentSheets(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	for i, st := range []string{"stu_a", "stu_b"} {
		if err := repo.InsertAnswerSheet(ctx, &answersheet.Sheet{ID: "sht_" + st, TenantID: tenant, AssessmentID: "asm_1", StudentID: st,
			StudentName: "Nome " + st, TokenHash: "h" + st, Layout: answersheet.LayoutV1, CreatedAt: t0, UpdatedAt: t0}); err != nil {
			t.Fatal(err)
		}
		if err := repo.InsertScanPages(ctx, []*scan.Page{{ID: "scp_" + st, TenantID: tenant, BatchID: "scb_1", AssessmentID: "asm_1",
			Status: scan.StatusNeedsReview, StudentID: st, StudentName: "Nome " + st, ImageKey: "k/" + st + ".jpg", PageNumber: i + 1, CreatedAt: t0, UpdatedAt: t0}}); err != nil {
			t.Fatal(err)
		}
	}
	rep, err := repo.AnonymizeStudent(ctx, tenant, "stu_a", "Nome stu_a", "Aluno removido 0001")
	if err != nil {
		t.Fatal(err)
	}
	if rep.SheetPages != 2 || len(rep.ScanFiles) != 1 || rep.ScanFiles[0] != "k/stu_a.jpg" {
		t.Fatalf("anonimizar: %+v", rep)
	}
	if _, err := repo.FindScanPage(ctx, tenant, "scp_stu_a"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("página ficou: %v", err)
	}
	if _, err := repo.FindAnswerSheetByTokenHash(ctx, tenant, "hstu_a"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("folha ficou: %v", err)
	}
	rep, err = repo.DeleteStudent(ctx, tenant, "stu_b")
	if err != nil || rep.SheetPages != 2 || len(rep.ScanFiles) != 1 {
		t.Fatalf("excluir: %+v %v", rep, err)
	}
}

// SPEC-021 SC-03: a chave das folhas é gerada uma vez; instâncias subindo
// juntas recebem a mesma, e a próxima subida reaproveita a gravada.
func TestSheetKeyIsCreatedOnce(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	keys := make([][]byte, 8)
	var wg sync.WaitGroup
	for i := range keys {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			k, err := repo.LoadOrCreateSheetKey(ctx, bytes.Repeat([]byte{byte(i + 1)}, 32))
			if err != nil {
				t.Error(err)
			}
			keys[i] = k
		}(i)
	}
	wg.Wait()
	for _, k := range keys {
		if !bytes.Equal(k, keys[0]) || len(k) != 32 {
			t.Fatalf("chaves diferentes entre instâncias: %x x %x", k, keys[0])
		}
	}
	again, err := repo.LoadOrCreateSheetKey(ctx, bytes.Repeat([]byte{0xee}, 32))
	if err != nil || !bytes.Equal(again, keys[0]) {
		t.Fatalf("nova subida trocou a chave: %x %v", again, err)
	}
}
