package assessment_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

func shuffled(id string, n int, on bool) *assessment.Assessment {
	items := make([]assessment.AssessmentItem, n)
	for i := range items {
		items[i] = assessment.AssessmentItem{Prompt: fmt.Sprintf("Q%d", i+1), Type: question.TypeOpen, Points: 1}
	}
	return &assessment.Assessment{ID: id, Items: items, ShuffleItems: on}
}

func isPermutation(order []int, n int) bool {
	if len(order) != n {
		return false
	}
	seen := make([]bool, n)
	for _, v := range order {
		if v < 0 || v >= n || seen[v] {
			return false
		}
		seen[v] = true
	}
	return true
}

// Embaralhar (17/12/2026): a ordem do aluno é uma permutação estável, a
// mesma a cada chamada, sem depender do relógio.
func TestItemOrderIsStablePermutation(t *testing.T) {
	a := shuffled("asm_1", 10, true)
	first := a.ItemOrder("stu_1")
	if !isPermutation(first, 10) {
		t.Fatalf("não é permutação: %v", first)
	}
	for i := 0; i < 20; i++ {
		if got := a.ItemOrder("stu_1"); !slices.Equal(got, first) {
			t.Fatalf("ordem mudou: %v → %v", first, got)
		}
	}
	// Outra cópia da mesma avaliação (reaberta do banco) dá a mesma ordem.
	if got := shuffled("asm_1", 10, true).ItemOrder("stu_1"); !slices.Equal(got, first) {
		t.Fatalf("reabrir mudou a ordem: %v → %v", first, got)
	}
	// Ordem fixada: mudar o gerador ou a semente invalidaria as folhas já
	// impressas (layout_changed). Se este teste falhar, a troca foi de
	// propósito? Então é uma versão nova da ordem, não um ajuste.
	want := []int{8, 2, 3, 7, 6, 0, 1, 9, 4, 5}
	if !slices.Equal(first, want) {
		t.Fatalf("ordem de (asm_1, stu_1) = %v, fixada em %v", first, want)
	}
}

func TestItemOrderIdentity(t *testing.T) {
	id := []int{0, 1, 2, 3, 4}
	cases := map[string][]int{
		"sem embaralhar": shuffled("asm_1", 5, false).ItemOrder("stu_1"),
		"sem aluno":      shuffled("asm_1", 5, true).ItemOrder(""),
	}
	for name, got := range cases {
		if !slices.Equal(got, id) {
			t.Errorf("%s: %v, quer identidade", name, got)
		}
	}
	if got := shuffled("asm_1", 1, true).ItemOrder("stu_1"); !slices.Equal(got, []int{0}) {
		t.Errorf("uma questão: %v", got)
	}
	if got := shuffled("asm_1", 0, true).ItemOrder("stu_1"); len(got) != 0 {
		t.Errorf("sem questão: %v", got)
	}
	if !assessment.IsIdentity(id) || assessment.IsIdentity([]int{1, 0}) {
		t.Error("IsIdentity")
	}
}

func TestItemOrderDiffersByStudentAndAssessment(t *testing.T) {
	a := shuffled("asm_1", 10, true)
	s1, s2 := a.ItemOrder("stu_1"), a.ItemOrder("stu_2")
	if slices.Equal(s1, s2) {
		t.Fatalf("dois alunos com a mesma ordem: %v", s1)
	}
	if other := shuffled("asm_2", 10, true).ItemOrder("stu_1"); slices.Equal(other, s1) {
		t.Fatalf("outra avaliação, mesma ordem para o aluno: %v", s1)
	}
}

// Estatística simples: em 200 alunos com 6 questões, cada posição recebe
// cada questão pelo menos uma vez (esperado ~33 por casa).
func TestItemOrderSpreadsItems(t *testing.T) {
	a := shuffled("asm_stat", 6, true)
	var count [6][6]int
	identity := 0
	for s := 0; s < 200; s++ {
		order := a.ItemOrder(fmt.Sprintf("stu_%03d", s))
		if !isPermutation(order, 6) {
			t.Fatalf("aluno %d: %v", s, order)
		}
		if assessment.IsIdentity(order) {
			identity++
		}
		for pos, idx := range order {
			count[pos][idx]++
		}
	}
	for pos := range count {
		for idx, n := range count[pos] {
			if n == 0 {
				t.Errorf("posição %d nunca recebeu a questão %d: %v", pos+1, idx+1, count)
			}
		}
	}
	if identity > 10 {
		t.Errorf("%d de 200 alunos ficaram na ordem original (esperado ~0,3)", identity)
	}
}

func TestNumbers(t *testing.T) {
	got := assessment.Numbers([]int{2, 0, 1})
	if got[2] != 1 || got[0] != 2 || got[1] != 3 {
		t.Fatalf("Numbers = %v", got)
	}
}

// O campo entra na criação, muda no Patch em qualquer status e o Patch sem
// o campo não mexe.
func TestShuffleItemsCreateAndPatch(t *testing.T) {
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	item := assessment.AssessmentItem{Prompt: "Explique", Type: question.TypeOpen, Points: 1}
	a, err := assessment.New("a_1", "sch_a", "usr_ana", assessment.Input{Title: "P", Items: []assessment.AssessmentItem{item, item}, ShuffleItems: true}, assessment.OriginManual, now)
	if err != nil || !a.ShuffleItems {
		t.Fatalf("criação: %v %v", a, err)
	}
	if err := a.Publish(now); err != nil {
		t.Fatal(err)
	}
	title := "Q"
	if err := a.Update(assessment.Patch{Title: &title}, now); err != nil || !a.ShuffleItems {
		t.Fatalf("patch sem o campo mexeu: %v %v", a.ShuffleItems, err)
	}
	off := false
	if err := a.Update(assessment.Patch{ShuffleItems: &off}, now); err != nil || a.ShuffleItems {
		t.Fatalf("publicada: desligar falhou: %v %v", a.ShuffleItems, err)
	}
}
