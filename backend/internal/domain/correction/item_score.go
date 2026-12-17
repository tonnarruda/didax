package correction

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// ScoreSource diz de onde veio a nota de uma questão.
type ScoreSource string

const (
	// SourceAnswerKey: objetiva corrigida pelo gabarito.
	SourceAnswerKey ScoreSource = "answer_key"
	// SourceAI: discursiva pontuada pela IA (sugestão até o professor salvar).
	SourceAI ScoreSource = "ai"
	// SourceTeacher: discursiva pontuada ou ajustada pelo professor.
	SourceTeacher ScoreSource = "teacher"
	// SourceSheet: discursiva com a nota que o professor marcou na folha de
	// respostas, lida pelo OMR (PRD correcao-impressa-sem-ia, RN-P2-07).
	SourceSheet ScoreSource = "sheet"
	// SourcePending: discursiva respondida que ainda não tem nota. Aparece
	// quando a correção por questão (P3) sugeriu outra questão da mesma
	// submissão; vale 0 até alguém pontuar.
	SourcePending ScoreSource = "pending"
)

// ItemScore é a nota de uma questão da prova. É o que o aluno vê questão a
// questão depois da correção. Max é o peso da questão na correção (peso <= 0
// conta como 1, como em toda a correção automática).
type ItemScore struct {
	ItemIndex int
	Points    float64
	Max       float64
	Comment   string
	Source    ScoreSource
	// QuestionID e SkillCodes são a cópia da questão da prova no momento da
	// correção (F0-08). Editar as habilidades da prova depois não muda o
	// histórico: o diagnóstico por habilidade lê daqui, não da prova atual.
	// Vazios em correção anterior a essa cópia.
	QuestionID string
	SkillCodes []string
	// Reviewed: a questão foi concluída pelo professor na correção por
	// questão (P3). A submissão só fica concluída quando toda discursiva
	// respondida está revisada (RN-P3-22).
	Reviewed bool
	// CacheSource: a nota veio do cache de resultado da escola, e de que
	// origem lá ("ai" ou "teacher"); vazio quando não veio. CacheTeacher é
	// quem deu a nota guardada, quando foi um professor (RN-P3-15).
	CacheSource  ScoreSource
	CacheTeacher string
}

// ScoreItems pontua cada questão: objetivas pelo gabarito e discursivas pelos
// pontos dados de fora (open, por ItemIndex: IA ou professor), limitados a
// [0, peso]. Discursiva ausente de open vale 0. comments e sources, quando
// têm a questão, dão o comentário e a origem da discursiva (padrão: IA).
func ScoreItems(keys []ItemKey, answers []Answer, open map[int]float64, comments map[int]string, sources map[int]ScoreSource) []ItemScore {
	byIndex := make(map[int]string, len(answers))
	for _, a := range answers {
		byIndex[a.ItemIndex] = a.Text
	}
	out := make([]ItemScore, 0, len(keys))
	for _, key := range keys {
		weight := key.Points
		if weight <= 0 {
			weight = 1
		}
		item := ItemScore{ItemIndex: key.ItemIndex, Max: weight,
			QuestionID: key.QuestionID, SkillCodes: cloneCodes(key.SkillCodes)}
		if key.Type == "open" {
			item.Points = math.Max(0, math.Min(weight, open[key.ItemIndex]))
			item.Comment = comments[key.ItemIndex]
			item.Source = SourceAI
			if s, ok := sources[key.ItemIndex]; ok {
				item.Source = s
			}
		} else {
			item.Source = SourceAnswerKey
			if answersMatchChoices(key.Type, key.Answer, byIndex[key.ItemIndex], key.Choices) {
				item.Points = weight
			}
		}
		out = append(out, item)
	}
	return out
}

// ScoreFromItems converte a soma dos pontos para a escala 0–10, com uma casa
// decimal (a mesma conta de ScoreOutOfTen e ScoreWithOpen).
func ScoreFromItems(items []ItemScore) float64 {
	var earned, total float64
	for _, it := range items {
		earned += it.Points
		total += it.Max
	}
	if total <= 0 {
		return 0
	}
	return round1(earned / total * 10)
}

// SummaryFromItems monta o resumo da correção automática (parágrafo
// AutoPrefix da devolutiva) a partir da nota de cada questão, para que ele
// sempre bata com a nota salva. final=false é a sugestão da IA ainda não
// revisada ("pontos sugeridos pela IA"); final=true é a correção concluída pelo
// professor. Os comentários das discursivas vêm numerados pela posição na tela
// ("Questão N: ..."), nunca pela IA.
func SummaryFromItems(items []ItemScore, final bool) string {
	if len(items) == 0 {
		return ""
	}
	var objCount, objRight int
	var openEarned, openTotal float64
	var wrong, comments []string
	fromSheet, fromAI := false, false
	for _, it := range items {
		label := strconv.Itoa(it.ItemIndex + 1)
		if it.Source == SourceAnswerKey {
			objCount++
			if it.Points >= it.Max {
				objRight++
			} else {
				wrong = append(wrong, label)
			}
			continue
		}
		openEarned += it.Points
		openTotal += it.Max
		fromSheet = fromSheet || it.Source == SourceSheet
		fromAI = fromAI || it.Source == SourceAI
		if c := strings.TrimSpace(it.Comment); c != "" {
			comments = append(comments, fmt.Sprintf("Questão %s: %s", label, c))
		}
	}
	parts := make([]string, 0, 2)
	if objCount > 0 {
		p := fmt.Sprintf("objetivas %d/%d certas pelo gabarito", objRight, objCount)
		if len(wrong) > 0 {
			p += fmt.Sprintf(" (erradas ou em branco: %s)", strings.Join(wrong, ", "))
		}
		parts = append(parts, p)
	}
	if openTotal > 0 {
		how := "pontos dados pelo professor"
		switch {
		case !final && fromSheet:
			how = "pontos marcados pelo professor na folha, a confirmar"
		case !final && fromAI:
			how = "pontos sugeridos pela IA"
		case !final:
			how = "pontos a dar pelo professor"
		}
		parts = append(parts, fmt.Sprintf("discursivas %s/%s %s", formatPoints(round2(openEarned)), formatPoints(round2(openTotal)), how))
	}
	out := fmt.Sprintf("%s: %s. Nota %s/10.", AutoPrefix, strings.Join(parts, "; "), formatPoints(ScoreFromItems(items)))
	if len(comments) > 0 {
		out += "\n" + strings.Join(comments, "\n")
	}
	return out
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// cloneCodes copia os códigos para que a submissão não compartilhe o slice da
// prova (editar a prova não pode alterar a cópia). Vazio vira nil.
func cloneCodes(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	return append([]string(nil), in...)
}

// GradeItems registra a nota questão a questão; a nota total é a soma
// (ScoreFromItems), nunca digitada. final=false deixa a submissão pendente
// (nota sugerida para o professor revisar), como Prefill.
func (s *Submission) GradeItems(items []ItemScore, feedback string, final bool, now time.Time) error {
	if len(items) == 0 {
		return lessonplan.Invalid("correção sem questões", lessonplan.FieldError{Field: "items", Reason: "required"})
	}
	score := ScoreFromItems(items)
	apply := s.Prefill
	if final {
		apply = s.Grade
	}
	if err := apply(score, feedback, now); err != nil {
		return err
	}
	s.ItemScores, s.DetailVersion = append([]ItemScore(nil), items...), DetailWithSnapshot
	return nil
}
