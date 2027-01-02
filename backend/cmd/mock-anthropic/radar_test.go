package main

import (
	"encoding/json"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

// O app recusa questão repetida: o simulador precisa variar os enunciados,
// inclusive diante do que já existe no banco.
func TestQuestionsAreDistinct(t *testing.T) {
	avoid := []string{}
	for range 4 {
		in, _ := json.Marshal(map[string]any{"Count": 3, "SkillCodes": []string{"EF06MA03"}, "Difficulty": "easy", "Avoid": avoid})
		items := []question.Input{}
		for _, it := range questions("<dados_do_professor>" + string(in) + "</dados_do_professor>")["items"].([]map[string]any) {
			items = append(items, question.Input{Prompt: it["prompt"].(string)})
		}
		if d := question.DuplicateIndexes(items, avoid); len(items) != 3 || len(d) != 0 {
			t.Fatalf("repetidas = %v em %v (evitando %v)", d, items, avoid)
		}
		for _, it := range items {
			avoid = append(avoid, it.Prompt)
		}
	}
}
