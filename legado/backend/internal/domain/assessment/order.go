package assessment

import (
	"hash/fnv"
	"math/rand/v2"
)

// ItemOrder é a ordem das questões que o aluno recebe (17/12/2026): uma
// permutação dos índices 0..len(Items)-1, em que order[posição] é o índice
// original da questão (Answer.ItemIndex). É a identidade quando a avaliação
// não embaralha, quando não há aluno (impressão sem folha, professor) ou com
// menos de duas questões.
//
// A ordem é determinística por (ID da avaliação, aluno): reimprimir a folha
// ou reabrir a prova digital dá a mesma ordem. A semente é o FNV-64a de
// "ID|aluno" num PCG (math/rand/v2), cujo algoritmo é fixo e documentado. O
// embaralhamento (Fisher-Yates) é feito aqui, sem rand.Shuffle, para não
// depender de detalhe de implementação da biblioteca padrão que possa mudar
// entre versões do Go: trocar a ordem de quem já recebeu a prova recusaria a
// folha impressa (layout_changed). Nunca usa o relógio.
func (a *Assessment) ItemOrder(studentID string) []int {
	if a == nil {
		return nil
	}
	n := len(a.Items)
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	if !a.ShuffleItems || studentID == "" || n < 2 {
		return order
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(a.ID + "|" + studentID))
	seed := h.Sum64()
	// As duas metades do PCG vêm da mesma semente; a constante só separa as
	// duas palavras (qualquer valor fixo serve, mas não pode mudar).
	rng := rand.NewPCG(seed, seed^0x9e3779b97f4a7c15)
	for i := n - 1; i > 0; i-- {
		// O viés do módulo é desprezível para provas (n é pequeno perto de 2^64).
		j := int(rng.Uint64() % uint64(i+1))
		order[i], order[j] = order[j], order[i]
	}
	return order
}

// Numbers devolve, para cada índice original da questão, o número que o
// aluno vê (1-based) na ordem dada por ItemOrder.
func Numbers(order []int) map[int]int {
	out := make(map[int]int, len(order))
	for pos, idx := range order {
		out[idx] = pos + 1
	}
	return out
}

// IsIdentity informa se a ordem é a original (nada embaralhado).
func IsIdentity(order []int) bool {
	for i, idx := range order {
		if i != idx {
			return false
		}
	}
	return true
}
