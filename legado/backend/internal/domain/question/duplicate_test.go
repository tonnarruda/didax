package question

import (
	"reflect"
	"testing"
)

// Pares reais da rodada de QA (IA-PROFESSOR A-20).
func TestNearDuplicate(t *testing.T) {
	same := [][2]string{
		{"Marina dividiu uma barra de chocolate em 4 partes iguais e comeu 2 delas. Depois, seu irmão dividiu uma barra igual em 8 partes iguais e comeu 4. Qual afirmação está correta?",
			"Marina dividiu uma barra de chocolate em 12 partes iguais e comeu 6 delas. Em seguida, seu irmão Pedro dividiu outra barra igual em 4 partes iguais e comeu 2. Qual afirmação é correta sobre as frações de chocolate que cada um comeu?"},
		{"Qual das frações abaixo é equivalente a 1/2?", "Qual das frações abaixo é equivalente a 6/9?"},
	}
	for _, p := range same {
		if !NearDuplicate(p[0], p[1]) {
			t.Errorf("deveria ser repetida:\n %s\n %s", p[0], p[1])
		}
	}
	different := [][2]string{
		{"Afirmação: as frações 4/6 e 5/8 são equivalentes, porque o numerador e o denominador de ambas são números pares.",
			"Considere a fração 3/5. Multiplicando o numerador e o denominador por 4, obtém-se 12/20, que é equivalente a 3/5."},
		{"Em uma turma, 12 de 18 alunos levaram o lanche de casa. Qual fração simplificada representa essa parte da turma?",
			"Para fazer um bolo, uma receita pede 3/4 de xícara de açúcar. Qual fração com denominador 8 é equivalente a 3/4?"},
	}
	for _, p := range different {
		if NearDuplicate(p[0], p[1]) {
			t.Errorf("não deveria ser repetida:\n %s\n %s", p[0], p[1])
		}
	}
}

func TestDuplicateIndexes(t *testing.T) {
	items := []Input{
		{Prompt: "Qual das frações abaixo é equivalente a 1/2?"},
		{Prompt: "Em uma turma, 12 de 18 alunos levaram o lanche de casa. Qual fração simplificada representa essa parte?"},
		{Prompt: "Qual das frações abaixo é equivalente a 6/9?"},                                     // repete a 0
		{Prompt: "O ciclo da água é o movimento contínuo da água entre a superfície e a atmosfera."}, // repete o banco
	}
	bank := []string{"O ciclo da água é o movimento contínuo da água entre a superfície terrestre e a atmosfera."}
	if got := DuplicateIndexes(items, bank); !reflect.DeepEqual(got, []int{2, 3}) {
		t.Fatalf("repetidas = %v, quer [2 3]", got)
	}
}
