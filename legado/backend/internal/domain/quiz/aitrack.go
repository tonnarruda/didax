package quiz

import (
	"strconv"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/aiquality"
)

// StartAITrack começa o acompanhamento de qualidade do quiz gerado pela IA
// (F2-10). O quiz não tem publicação: o painel compara o gerado com as
// perguntas que foram para a primeira partida (QuestionUnits da partida).
func (q *Quiz) StartAITrack(feature string, now time.Time) {
	q.AITrack = aiquality.New(feature, QuestionUnits(q.Questions), now)
}

// QuestionUnits é a impressão de cada pergunta: enunciado, tipo,
// alternativas e a correta. Tempo, imagem e habilidade são ajustes de
// aplicação, não conteúdo gerado.
func QuestionUnits(qs []Question) []string {
	out := make([]string, 0, len(qs))
	for _, q := range qs {
		out = append(out, aiquality.Fingerprint(strings.TrimSpace(q.Prompt), string(q.Type),
			strings.Join(q.Choices, "\x1e"), strconv.Itoa(q.Correct)))
	}
	return out
}
