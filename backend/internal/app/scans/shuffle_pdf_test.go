package scans

import (
	"fmt"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/answersheet"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

// Embaralhar (17/12/2026): no PDF, a linha da folha mostra o número da
// questão no caderno do aluno (a posição na ordem dele), não ItemIndex+1; o
// rodapé e o quadro da discursiva usam o mesmo número.
func TestSheetInfoNumbersFollowStudentOrder(t *testing.T) {
	asm := &assessment.Assessment{ID: "asm_pdf", Title: "Prova", ShuffleItems: true}
	for i := 0; i < 6; i++ {
		asm.Items = append(asm.Items, assessment.AssessmentItem{Prompt: fmt.Sprint(i), Type: question.TypeMCQ, Choices: []string{"a", "b"}, Answer: "a", Points: 1})
	}
	asm.Items = append(asm.Items, assessment.AssessmentItem{Prompt: "abre", Type: question.TypeOpen, Points: 1})
	const stu = "stu_x"
	items, err := answersheet.ItemsForStudent(asm, stu)
	if err != nil {
		t.Fatal(err)
	}
	sh := &answersheet.Sheet{StudentID: stu, Items: items, DiscItems: answersheet.DiscItemsFor(asm, stu)}
	info := newSheetInfo("", asm, &classroom.Class{}, sh)
	order := asm.ItemOrder(stu)
	if assessment.IsIdentity(order) {
		t.Fatalf("ordem não embaralhou: %v", order)
	}
	pos := map[int]int{}
	for p, idx := range order {
		pos[idx] = p + 1
	}
	shifted := false
	for _, it := range sh.Items {
		if got := info.number(it.ItemIndex); got != pos[it.ItemIndex] {
			t.Fatalf("linha da questão %d mostra %d, quer %d", it.ItemIndex, got, pos[it.ItemIndex])
		}
		shifted = shifted || info.number(it.ItemIndex) != it.ItemIndex+1
	}
	if !shifted {
		t.Fatal("nenhuma linha mudou de número: o teste não prova nada")
	}
	if len(info.open) != 1 || info.open[0] != pos[6] || info.number(6) != pos[6] {
		t.Fatalf("rodapé %v / quadro %d, quer %d", info.open, info.number(6), pos[6])
	}
	// O PDF sai (folha e página de discursivas) com a ordem do aluno.
	svc := &Service{tokenKey: []byte("k")}
	sh.ID, sh.Nonce, sh.Layout = "sht_1", "n1", answersheet.LayoutV2
	if _, err := svc.renderSheets(asm, &classroom.Class{}, []*answersheet.Sheet{sh}, ""); err != nil {
		t.Fatal(err)
	}
	// Sem embaralhar, número = índice + 1.
	asm.ShuffleItems = false
	plain := newSheetInfo("", asm, &classroom.Class{}, sh)
	for i := range asm.Items {
		if plain.number(i) != i+1 {
			t.Fatalf("sem embaralhar: questão %d mostra %d", i, plain.number(i))
		}
	}
}
