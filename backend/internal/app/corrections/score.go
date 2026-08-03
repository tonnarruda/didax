package corrections

import (
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

// scoreByAnswerKey aplica a fórmula do "corrigir pelo gabarito" somente nas
// questões objetivas (mcq / true_false). Discursivas (open) são excluídas.
func scoreByAnswerKey(items []assessment.AssessmentItem, answers []correction.Answer) (float64, string) {
	return correction.ScoreOutOfTen(objectiveKeysFromAssessmentItems(items), answers)
}

func objectiveKeysFromAssessmentItems(items []assessment.AssessmentItem) []correction.ItemKey {
	keys := make([]correction.ItemKey, 0, len(items))
	for i, item := range items {
		if item.Type != question.TypeMCQ && item.Type != question.TypeTrueFalse {
			continue
		}
		keys = append(keys, correction.ItemKey{
			ItemIndex: i,
			Points:    item.Points,
			Answer:    item.Answer,
			Type:      string(item.Type),
		})
	}
	return keys
}

// mergeGradeFeedback combina devolutiva existente com o resumo da fórmula.
func mergeGradeFeedback(existing, detail string) string {
	existing = strings.TrimSpace(existing)
	detail = strings.TrimSpace(detail)
	if existing == "" {
		return detail
	}
	if detail == "" {
		return existing
	}
	return existing + "\n\n" + detail
}
