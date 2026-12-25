package literacy

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

// Índice de confiança da leitura (PRD FL-001 §5.6). Diz quanto se pode confiar
// na análise automática, não se o aluno leu bem.

// ConfidenceLevel é a faixa do índice.
type ConfidenceLevel string

const (
	ConfidenceLow    ConfidenceLevel = "baixa"
	ConfidenceMedium ConfidenceLevel = "media"
	ConfidenceHigh   ConfidenceLevel = "alta"
)

// ConfidencePolicy são os limites das faixas, de 0 a 100.
type ConfidencePolicy struct {
	ReviewBelow int // abaixo disso a revisão é obrigatória
	HighFrom    int
}

// DefaultConfidencePolicy são os limites sugeridos no PRD. PROVISÓRIOS: só o
// benchmark com especialistas (V04, S05) pode validá-los. Nenhuma faixa
// publica sozinha.
var DefaultConfidencePolicy = ConfidencePolicy{ReviewBelow: 70, HighFrom: 90}

// Validate confere a ordem dos limites.
func (p ConfidencePolicy) Validate() error {
	if p.ReviewBelow < 1 || p.HighFrom < p.ReviewBelow || p.HighFrom > 100 {
		return errors.New("limites de confiança: use 1 <= revisão <= alta <= 100")
	}
	return nil
}

// ReadingConfidence é o índice e do que ele é feito (cada parte de 0 a 1). Os
// limites usados ficam gravados para auditoria.
type ReadingConfidence struct {
	Score       int
	Level       ConfidenceLevel
	Recognition float64 // confiança média do reconhecedor
	Match       float64 // quanto do que foi ouvido tem relação com o texto
	Clarity     float64 // palavras sem dúvida de reconhecimento ou acento
	ReviewBelow int
	HighFrom    int
}

// Pesos provisórios, como os limites.
const (
	weightRecognition = 0.5
	weightMatch       = 0.3
	weightClarity     = 0.2
	// longOmission é o trecho omitido que pode ser falha do reconhecedor.
	longOmission = 3
)

// assessConfidence calcula o índice do alinhamento, já sem o que não foi
// alcançado. Troca parecida e omissão curta são erros comuns de leitura e não
// baixam a confiança: senão, quem lê pior teria sempre a análise "duvidosa".
func assessConfidence(al []AlignedWord) ReadingConfidence {
	var c ReadingConfidence
	var heard, doubts, unrelated, gap int
	var sum float64
	for _, a := range al {
		if a.Op == OpOmission {
			gap++
			if gap == longOmission {
				unrelated += longOmission
			} else if gap > longOmission {
				unrelated++
			}
			continue
		}
		gap = 0
		heard++
		sum += min(1, max(0, a.Confidence))
		if a.LowRec || a.Accent {
			doubts++
		}
		if a.Op == OpInsertion || (a.Op == OpSubstitution && similarity(foldWord(a.Ref), foldWord(a.Read)) < 0.5) {
			unrelated++
		}
	}
	if heard == 0 {
		return c
	}
	round := func(v float64) float64 { return math.Round(v*100) / 100 }
	rec, match, clarity := sum/float64(heard), 1-float64(unrelated)/float64(len(al)), 1-float64(doubts)/float64(heard)
	c.Recognition, c.Match, c.Clarity = round(rec), round(match), round(clarity)
	c.Score = int(math.Round(100 * (weightRecognition*rec + weightMatch*match + weightClarity*clarity)))
	return c
}

// apply põe o índice na faixa e, na faixa baixa, pede revisão com o motivo.
func (p ConfidencePolicy) apply(m *ReadingMetrics) {
	c := m.Confidence
	c.ReviewBelow, c.HighFrom = p.ReviewBelow, p.HighFrom
	switch {
	case c.Score < p.ReviewBelow:
		c.Level = ConfidenceLow
	case c.Score < p.HighFrom:
		c.Level = ConfidenceMedium
	default:
		c.Level = ConfidenceHigh
	}
	if c.Level != ConfidenceLow {
		return
	}
	m.NeedsReview = true
	if c.Recognition == 0 && c.Match == 0 && c.Clarity == 0 {
		return // nada foi ouvido: já há motivo próprio
	}
	var why []string
	if c.Recognition < 0.7 {
		why = append(why, "o reconhecedor teve pouca certeza")
	}
	if c.Match < 0.7 {
		why = append(why, "parte do que foi ouvido não corresponde ao texto")
	}
	if c.Clarity < 0.7 {
		why = append(why, "há muitas palavras duvidosas")
	}
	reason := fmt.Sprintf("confiança da análise em %d de 100 (mínimo %d)", c.Score, p.ReviewBelow)
	if len(why) > 0 {
		reason += ": " + strings.Join(why, ", ")
	}
	m.ReviewReasons = append(m.ReviewReasons, reason)
}
