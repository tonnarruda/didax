package answersheet_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/answersheet"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

// mixedAsm tem objetivas (MCQ com 2 a 5 alternativas, V/F) e discursivas
// intercaladas, para dar para ver se cada linha aponta para a questão certa.
func mixedAsm(shuffle bool) *assessment.Assessment {
	a := &assessment.Assessment{ID: "asm_mix", ShuffleItems: shuffle}
	for i := 0; i < 12; i++ {
		var it assessment.AssessmentItem
		switch i % 4 {
		case 0, 1:
			n := 2 + i%4 + i%3 // alternativas variadas, até 5
			choices := make([]string, min(n, 5))
			for c := range choices {
				choices[c] = fmt.Sprintf("q%d-alt%d", i, c)
			}
			it = assessment.AssessmentItem{Type: question.TypeMCQ, Choices: choices, Answer: choices[0], Points: 1}
		case 2:
			it = assessment.AssessmentItem{Type: question.TypeTrueFalse, Answer: "Verdadeiro", Points: 1}
		default:
			it = assessment.AssessmentItem{Type: question.TypeOpen, Points: 2}
		}
		it.Prompt = fmt.Sprintf("Questão original %d", i+1)
		a.Items = append(a.Items, it)
	}
	return a
}

// Embaralhar (17/12/2026): a folha grava as bolhas na ordem do aluno; cada
// linha guarda o índice original da questão, com o tipo e as alternativas
// dela. O número mostrado na linha é a posição na ordem do aluno.
func TestItemsForStudentFollowsStudentOrder(t *testing.T) {
	asm := mixedAsm(true)
	const stu = "stu_lia"
	order := answersheet.StudentOrder(asm, stu)
	if answersheet.StudentOrder(asm, "") == nil || assessment.IsIdentity(order) {
		t.Fatalf("ordem do aluno deveria estar embaralhada: %v", order)
	}
	items, err := answersheet.ItemsForStudent(asm, stu)
	if err != nil {
		t.Fatal(err)
	}
	var wantIdx []int
	for _, idx := range order {
		if asm.Items[idx].Type != question.TypeOpen {
			wantIdx = append(wantIdx, idx)
		}
	}
	var gotIdx []int
	for _, it := range items {
		gotIdx = append(gotIdx, it.ItemIndex)
		src := asm.Items[it.ItemIndex]
		if it.Type != src.Type {
			t.Fatalf("linha da questão %d: tipo %s, quer %s", it.ItemIndex, it.Type, src.Type)
		}
		want := len(src.Choices)
		if src.Type == question.TypeTrueFalse {
			want = 2
		}
		if it.Choices != want {
			t.Fatalf("linha da questão %d: %d bolhas, quer %d", it.ItemIndex, it.Choices, want)
		}
	}
	if !slices.Equal(gotIdx, wantIdx) {
		t.Fatalf("linhas = %v, quer a ordem do aluno %v", gotIdx, wantIdx)
	}
	// Números das linhas: a posição da questão no caderno do aluno, em ordem
	// crescente de cima para baixo.
	numbers := assessment.Numbers(order)
	prev := 0
	for _, it := range items {
		n := numbers[it.ItemIndex]
		if n <= prev || order[n-1] != it.ItemIndex {
			t.Fatalf("número %d da questão %d fora de ordem (anterior %d)", n, it.ItemIndex, prev)
		}
		prev = n
	}
	// SC-05: a folha esperada para o aluno é a dele; a de outro aluno, ou a
	// da ordem original, não confere.
	exp, _ := answersheet.ExpectedItems(asm, answersheet.LayoutV2, stu)
	if !answersheet.SameItems(exp, items) {
		t.Fatal("ExpectedItems do aluno deveria ser a folha dele")
	}
	other, _ := answersheet.ExpectedItems(asm, answersheet.LayoutV2, "stu_bia")
	plain, _ := answersheet.ItemsFor(asm)
	if answersheet.SameItems(other, items) || answersheet.SameItems(plain, items) {
		t.Fatal("folha embaralhada não pode conferir com outra ordem")
	}
	// Desligar o embaralhamento: a ordem do aluno volta à original.
	off, _ := answersheet.ItemsForStudent(mixedAsm(false), stu)
	if !answersheet.SameItems(off, plain) {
		t.Fatal("sem embaralhar, a folha do aluno é a ordem da prova")
	}
}

// Página D1 de discursivas segue a ordem do aluno; o rodapé lista os números
// que ele vê.
func TestDiscursivePagesFollowStudentOrder(t *testing.T) {
	asm := mixedAsm(true)
	const stu = "stu_lia"
	order := answersheet.StudentOrder(asm, stu)
	var wantDisc []int
	for _, idx := range order {
		if asm.Items[idx].Type == question.TypeOpen {
			wantDisc = append(wantDisc, idx)
		}
	}
	pages := answersheet.DiscursivePagesForStudent(asm, stu)
	if len(pages) != 1 || !slices.Equal(pages[0], wantDisc) {
		t.Fatalf("D1 = %v, quer %v", pages, wantDisc)
	}
	if plain := answersheet.DiscursivePages(asm); slices.Equal(plain[0], pages[0]) {
		t.Fatalf("D1 do aluno igual à ordem original %v: escolha outro aluno no teste", plain)
	}
	numbers := assessment.Numbers(order)
	var wantOpen []int
	for _, idx := range wantDisc {
		wantOpen = append(wantOpen, numbers[idx])
	}
	if got := answersheet.OpenItemsForStudent(asm, stu); !slices.Equal(got, wantOpen) {
		t.Fatalf("rodapé = %v, quer %v", got, wantOpen)
	}
	// A folha guarda as discursivas impressas; outra ordem não confere.
	sh := &answersheet.Sheet{StudentID: stu, DiscItems: wantDisc}
	if !answersheet.SameDiscItems(sh, asm) {
		t.Fatal("folha do aluno deveria conferir")
	}
	if answersheet.SameDiscItems(sh, mixedAsm(false)) {
		t.Fatal("desligar o embaralhamento deveria invalidar as discursivas impressas")
	}
	// Folha anterior ao embaralhamento (sem a lista): vale a ordem original.
	legacy := &answersheet.Sheet{StudentID: stu}
	if !answersheet.SameDiscItems(legacy, mixedAsm(false)) || answersheet.SameDiscItems(legacy, asm) {
		t.Fatal("folha antiga: confere com a ordem original e só com ela")
	}
}
