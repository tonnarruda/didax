package corrections

import (
	"fmt"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// autoGradeBlock é a única fonte da regra de quando "Corrigir pelo gabarito"
// se aplica. O AutoGrade recusa com este erro, e as respostas da API mandam a
// mensagem dele ao frontend (auto_grade_block) para desabilitar o botão.
//
//   - Prova sem questão: recusa.
//   - Com discursiva e já corrigida (REG-02): recusa. A nota sugerida voltaria
//     a submissão para pendente e trocaria a nota fechada pelo professor.
//
// Prova só discursiva não é mais recusada: a IA sugere os pontos (antes
// gravava nota 0 como final, C3).
func autoGradeBlock(items []assessment.AssessmentItem, status correction.Status) error {
	if len(items) == 0 {
		return lessonplan.Invalid(
			"a prova não tem questões: corrija manualmente",
			lessonplan.FieldError{Field: "items", Reason: "empty"},
		)
	}
	objective := len(objectiveKeysFromAssessmentItems(items))
	if objective < len(items) && status == correction.StatusGraded {
		return lessonplan.Conflict("Esta prova já foi corrigida. Para mudar a nota, ajuste os pontos das questões discursivas abaixo e salve a correção.")
	}
	return nil
}

// sheetGradeBlock recusa "Corrigir pelo gabarito" quando as discursivas têm a
// nota que o professor pintou na folha de respostas (PRD
// correcao-impressa-sem-ia): o texto delas está no caderno de papel, então a
// correção automática as trataria como em branco e zeraria a nota da folha.
func sheetGradeBlock(sub *correction.Submission) error {
	for _, it := range sub.ItemScores {
		if it.Source == correction.SourceSheet {
			return lessonplan.Conflict("As notas das discursivas vieram da folha de respostas. Confira os pontos de cada discursiva e salve a correção.")
		}
	}
	return nil
}

// isObjectiveOnly diz se a nota sai só do gabarito, sem IA.
func isObjectiveOnly(items []assessment.AssessmentItem) bool {
	return len(objectiveKeysFromAssessmentItems(items)) == len(items)
}

// openItemsToGrade lista as discursivas respondidas, que vão para a IA. As em
// branco ficam de fora: valem 0 sem chamada (e sem cobrança).
func openItemsToGrade(items []assessment.AssessmentItem, answers []correction.Answer) []ports.OpenGradeItem {
	byIndex := make(map[int]string, len(answers))
	for _, a := range answers {
		byIndex[a.ItemIndex] = a.Text
	}
	var out []ports.OpenGradeItem
	for i, item := range items {
		if item.Type != question.TypeOpen {
			continue
		}
		text := strings.TrimSpace(byIndex[i])
		if text == "" {
			continue
		}
		points := item.Points
		if points <= 0 {
			points = 1
		}
		out = append(out, ports.OpenGradeItem{
			ItemIndex: i, Prompt: item.Prompt, Answer: item.Answer, Points: points, StudentAnswer: text,
		})
	}
	return out
}

// openPointsFor junta os pontos da IA às discursivas em branco (0). Índice que
// a IA devolveu sem ter recebido é descartado; discursiva respondida sem
// pontuação fica fora do mapa e aparece no resumo para revisão.
func openPointsFor(items []assessment.AssessmentItem, sent []ports.OpenGradeItem, fromAI map[int]float64) map[int]float64 {
	wasSent := make(map[int]bool, len(sent))
	for _, it := range sent {
		wasSent[it.ItemIndex] = true
	}
	out := make(map[int]float64)
	for i, item := range items {
		if item.Type != question.TypeOpen {
			continue
		}
		if !wasSent[i] {
			out[i] = 0
			continue
		}
		if p, ok := fromAI[i]; ok {
			out[i] = p
		}
	}
	return out
}

// validateOpenPoints exige pontos para toda discursiva, entre 0 e o peso, e
// recusa pontos para questão que não é discursiva (objetiva sai do gabarito).
func validateOpenPoints(items []assessment.AssessmentItem, open map[int]float64) error {
	var fields []lessonplan.FieldError
	for i, item := range items {
		if item.Type != question.TypeOpen {
			continue
		}
		weight := item.Points
		if weight <= 0 {
			weight = 1
		}
		p, ok := open[i]
		switch {
		case !ok:
			fields = append(fields, lessonplan.FieldError{Field: fmt.Sprintf("open_points[%d]", i), Reason: "required"})
		case p < 0 || p > weight:
			fields = append(fields, lessonplan.FieldError{Field: fmt.Sprintf("open_points[%d]", i), Reason: "between_0_and_max"})
		}
	}
	for i := range open {
		if i < 0 || i >= len(items) || items[i].Type != question.TypeOpen {
			fields = append(fields, lessonplan.FieldError{Field: fmt.Sprintf("open_points[%d]", i), Reason: "not_open"})
		}
	}
	if len(fields) > 0 {
		return lessonplan.Invalid("dê os pontos de cada questão discursiva, entre 0 e o valor da questão", fields...)
	}
	return nil
}

// commentsFor guarda só os comentários das discursivas que foram para a IA.
func commentsFor(sent []ports.OpenGradeItem, fromAI map[int]string) map[int]string {
	out := map[int]string{}
	for _, it := range sent {
		if c := strings.TrimSpace(fromAI[it.ItemIndex]); c != "" {
			out[it.ItemIndex] = c
		}
	}
	return out
}

func allKeysFromAssessmentItems(items []assessment.AssessmentItem) []correction.ItemKey {
	keys := make([]correction.ItemKey, 0, len(items))
	for i, item := range items {
		keys = append(keys, correction.ItemKey{ItemIndex: i, Points: item.Points, Answer: item.Answer, Type: string(item.Type), Choices: item.Choices,
			QuestionID: item.QuestionID, SkillCodes: item.SkillCodes})
	}
	return keys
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
			Choices:   item.Choices,
		})
	}
	return keys
}

// mergeGradeFeedback combina a devolutiva do professor com o resumo da
// correção automática. O resumo anterior é substituído, não acumulado: antes,
// cada clique em "Corrigir pelo gabarito" anexava o mesmo texto de novo (B5).
// hasAutoSummary diz se a devolutiva tem o parágrafo da correção automática.
func hasAutoSummary(feedback string) bool {
	for _, para := range strings.Split(feedback, "\n\n") {
		if strings.HasPrefix(strings.TrimSpace(para), correction.AutoPrefix) {
			return true
		}
	}
	return false
}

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
