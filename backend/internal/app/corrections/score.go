package corrections

import (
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
		return lessonplan.Conflict("correção já concluída e a prova tem questões discursivas: ajuste a nota manualmente")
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

func allKeysFromAssessmentItems(items []assessment.AssessmentItem) []correction.ItemKey {
	keys := make([]correction.ItemKey, 0, len(items))
	for i, item := range items {
		keys = append(keys, correction.ItemKey{ItemIndex: i, Points: item.Points, Answer: item.Answer, Type: string(item.Type)})
	}
	return keys
}

// singleParagraph junta o texto da IA num só parágrafo, para o resumo inteiro
// ser trocado no próximo clique por mergeGradeFeedback (que separa por linha
// em branco).
func singleParagraph(text string) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	kept := lines[:0]
	for _, l := range lines {
		if l = strings.TrimSpace(l); l != "" {
			kept = append(kept, l)
		}
	}
	return strings.Join(kept, "\n")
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
