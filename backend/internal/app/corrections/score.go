package corrections

import (
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

// autoResult é o resultado da correção pelo gabarito.
type autoResult struct {
	score  float64
	detail string
	// complete indica prova só com objetivas: a nota é final. Com discursiva,
	// a nota é parcial e a submissão continua pendente (decisão D2).
	complete bool
}

// gradeByAnswerKey aplica o "corrigir pelo gabarito".
//
//   - Sem questão objetiva: recusa. Antes gravava nota 0 como final.
//   - Só objetivas: nota final na escala 0–10 pelos pesos.
//   - Mista: as objetivas somam sobre o total de pontos da prova inteira e a
//     submissão fica pendente. Antes as objetivas eram esticadas até 10 e a
//     nota saía como final, liberando o gabarito ao aluno (bug C3).
func gradeByAnswerKey(items []assessment.AssessmentItem, answers []correction.Answer) (autoResult, error) {
	keys := objectiveKeysFromAssessmentItems(items)
	if len(keys) == 0 {
		return autoResult{}, lessonplan.Invalid(
			"a prova não tem questões objetivas: corrija manualmente",
			lessonplan.FieldError{Field: "items", Reason: "no_objective"},
		)
	}
	if len(keys) == len(items) {
		score, detail := correction.ScoreOutOfTen(keys, answers)
		return autoResult{score: score, detail: detail, complete: true}, nil
	}
	var allPoints float64
	for _, item := range items {
		if item.Points > 0 {
			allPoints += item.Points
		} else {
			allPoints++
		}
	}
	score, detail := correction.ScorePartial(keys, answers, allPoints, len(items)-len(keys))
	return autoResult{score: score, detail: detail}, nil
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

// mergeGradeFeedback combina a devolutiva do professor com o resumo da
// correção automática. O resumo anterior é substituído, não acumulado: antes,
// cada clique em "Corrigir pelo gabarito" anexava o mesmo texto de novo (B5).
func mergeGradeFeedback(existing, detail string) string {
	kept := make([]string, 0, 2)
	for _, para := range strings.Split(existing, "\n\n") {
		para = strings.TrimSpace(para)
		if para == "" || strings.HasPrefix(para, correction.AutoPrefix) {
			continue
		}
		kept = append(kept, para)
	}
	if detail = strings.TrimSpace(detail); detail != "" {
		kept = append(kept, detail)
	}
	return strings.Join(kept, "\n\n")
}
