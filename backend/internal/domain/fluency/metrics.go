package fluency

// TokenStatus é o estado primário de cada palavra esperada (PRD §5.2).
type TokenStatus string

const (
	TokenCorrect         TokenStatus = "correct"
	TokenSubstitution    TokenStatus = "substitution"
	TokenOmission        TokenStatus = "omission"
	TokenInsertion       TokenStatus = "insertion"
	TokenRepetition      TokenStatus = "repetition"
	TokenSelfCorrection  TokenStatus = "self_correction"
	TokenSyllabification TokenStatus = "syllabification"
	TokenHesitation      TokenStatus = "hesitation"
)

// Token é uma palavra alinhada ao áudio.
type Token struct {
	Index       int         `json:"index"`
	Expected    string      `json:"expected"`
	Spoken      string      `json:"spoken,omitempty"`
	Status      TokenStatus `json:"status"`
	StartMS     int         `json:"start_ms"`
	EndMS       int         `json:"end_ms"`
	Confidence  float64     `json:"confidence"`
	SectionType string      `json:"section_type,omitempty"`
	Flags       []string    `json:"flags,omitempty"`
}

// ErrorRules define se repetição e silabação entram em erros não corrigidos.
type ErrorRules struct {
	CountRepetition      bool `json:"count_repetition" bson:"count_repetition"`
	CountSyllabification bool `json:"count_syllabification" bson:"count_syllabification"`
}

// DefaultErrorRules é a regra v1: repetição e silabação ficam de fora até a rede configurar.
func DefaultErrorRules() ErrorRules { return ErrorRules{} }

// Metrics são os indicadores determinísticos do PRD §5.3.
type Metrics struct {
	ElapsedS            float64 `json:"elapsed_s"`
	TotalTokensRead     int     `json:"total_tokens_read"`
	CorrectTokens       int     `json:"correct_tokens"`
	UncorrectedErrors   int     `json:"uncorrected_errors"`
	PPM                 float64 `json:"ppm"`
	PCPM                float64 `json:"pcpm"`
	AccuracyPct         float64 `json:"accuracy_pct"`
	SyllabificationRate float64 `json:"syllabification_rate"`
	RepetitionRate      float64 `json:"repetition_rate"`
	SelfCorrectionCount int     `json:"self_correction_count"`
	SelfCorrectionRate  float64 `json:"self_correction_rate"`
	HesitationRate      float64 `json:"hesitation_rate"`
	OmissionRate        float64 `json:"omission_rate"`
}

const readingWindowS = 60.0

// ElapsedSeconds é o tempo entre a primeira emissão válida e o encerramento
// da janela, normalizado em 60s quando a leitura cobre a janela completa.
func ElapsedSeconds(tokens []Token, audioDurationS float64) float64 {
	first := -1.0
	for _, tok := range tokens {
		if tok.Status == TokenOmission {
			continue
		}
		if tok.StartMS == 0 && tok.EndMS == 0 {
			continue
		}
		first = float64(tok.StartMS) / 1000
		break
	}
	windowEnd := audioDurationS
	if windowEnd <= 0 {
		windowEnd = readingWindowS
	}
	if first < 0 {
		if windowEnd > readingWindowS {
			return readingWindowS
		}
		return windowEnd
	}
	if first+readingWindowS < windowEnd {
		windowEnd = first + readingWindowS
	}
	elapsed := windowEnd - first
	if elapsed > readingWindowS {
		return readingWindowS
	}
	if elapsed < 0 {
		return 0
	}
	return elapsed
}

// ReadingElapsed é o tempo que vale para a velocidade: a janela de 60s no
// texto; a leitura inteira na lista, em que todas as palavras contam.
func ReadingElapsed(kind MaterialKind, tokens []Token, audioDurationS float64) float64 {
	if NormalizeKind(kind) != MaterialWords || audioDurationS <= 0 {
		return ElapsedSeconds(tokens, audioDurationS)
	}
	start := 0.0
	for _, tok := range tokens {
		if tok.EndMS > 0 {
			start = float64(tok.StartMS) / 1000
			break
		}
	}
	return max(audioDurationS-start, 0)
}

// ReadingTokens devolve as palavras que contam no tempo de ReadingElapsed. No
// texto, a palavra que começa depois da janela sai da conta, com tudo o que vem
// depois; as omissões logo antes dela também, porque não se sabe se a criança
// passou por elas dentro da janela.
func ReadingTokens(kind MaterialKind, tokens []Token) []Token {
	if NormalizeKind(kind) == MaterialWords {
		return tokens
	}
	first := -1
	for i, tok := range tokens {
		if tok.EndMS <= 0 {
			continue
		}
		if first < 0 {
			first = tok.StartMS
		}
		if tok.StartMS < first+int(readingWindowS*1000) {
			continue
		}
		for i > 0 && tokens[i-1].EndMS <= 0 && tokens[i-1].Status == TokenOmission {
			i--
		}
		return tokens[:i]
	}
	return tokens
}

// ComputeMetrics calcula PPM, PCPM, precisão e taxas a partir dos tokens.
func ComputeMetrics(tokens []Token, elapsedS float64, rules ErrorRules) Metrics {
	var read, correct, errors, omissions, syll, rep, self, hes int
	expected := 0
	for _, tok := range tokens {
		if tok.Status != TokenInsertion {
			expected++
		}
		if tok.Status != TokenOmission {
			read++
		}
		switch tok.Status {
		case TokenCorrect:
			correct++
		case TokenSubstitution, TokenOmission, TokenInsertion:
			errors++
		case TokenRepetition:
			if rules.CountRepetition {
				errors++
			}
		case TokenSyllabification:
			if rules.CountSyllabification {
				errors++
			}
		}
		if tok.Status == TokenOmission {
			omissions++
		}
		if tok.Status == TokenSyllabification {
			syll++
		}
		if tok.Status == TokenRepetition {
			rep++
		}
		if tok.Status == TokenSelfCorrection {
			self++
		}
		if tok.Status == TokenHesitation {
			hes++
		}
	}
	m := Metrics{
		ElapsedS:            elapsedS,
		TotalTokensRead:     read,
		CorrectTokens:       correct,
		UncorrectedErrors:   errors,
		SelfCorrectionCount: self,
	}
	if expected > 0 {
		m.SyllabificationRate = float64(syll) / float64(expected)
		m.RepetitionRate = float64(rep) / float64(expected)
		m.SelfCorrectionRate = float64(self) / float64(expected)
		m.HesitationRate = float64(hes) / float64(expected)
		m.OmissionRate = float64(omissions) / float64(expected)
	}
	if read > 0 {
		m.AccuracyPct = float64(correct) / float64(read) * 100
	}
	if elapsedS > 0 {
		m.PPM = float64(read) / elapsedS * 60
		m.PCPM = float64(read-errors) / elapsedS * 60
	}
	return m
}
