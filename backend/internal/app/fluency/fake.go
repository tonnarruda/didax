package fluency

import (
	"context"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/fluency"
)

// FakeAnalyzer devolve um rascunho determinístico para testes e desenvolvimento.
type FakeAnalyzer struct {
	Quality fluency.AudioQuality
	Calls   int
	Err     error
	Repeat  bool
}

// NewFakeAnalyzer começa com áudio válido.
func NewFakeAnalyzer() *FakeAnalyzer {
	return &FakeAnalyzer{Quality: fluency.AudioQuality{SNRDB: 22, Valid: true}}
}

// Analyze monta tokens a partir do texto esperado. A primeira linha é título
// quando o serviço envia "título\ncorpo".
func (f *FakeAnalyzer) Analyze(_ context.Context, audio []byte, text string, grade int, kind ...fluency.MaterialKind) (fluency.Analysis, fluency.AudioQuality, error) {
	f.Calls++
	if f.Err != nil {
		return fluency.Analysis{}, fluency.AudioQuality{}, f.Err
	}
	material := fluency.MaterialText
	if len(kind) > 0 {
		material = fluency.NormalizeKind(kind[0])
	}
	title, body := "", text
	if material != fluency.MaterialWords {
		title, body = splitTitleBody(text)
	}
	var tokens []fluency.Token
	idx := 0
	for _, w := range splitWords(title) {
		tokens = append(tokens, fluency.Token{
			Index: idx, Expected: w, Status: fluency.TokenCorrect,
			StartMS: idx * 200, EndMS: idx*200 + 180, Confidence: 0.95, SectionType: "title",
		})
		idx++
	}
	bodyStart := len(tokens)
	for _, w := range splitWords(body) {
		tokens = append(tokens, fluency.Token{
			Index: idx, Expected: w, Status: fluency.TokenCorrect,
			StartMS: idx * 200, EndMS: idx*200 + 180, Confidence: 0.95, SectionType: "body",
		})
		idx++
	}
	subAt := 2
	if title != "" {
		subAt = bodyStart + 2
	}
	if f.Repeat && bodyStart+1 < len(tokens) {
		tokens[bodyStart+1].Status = fluency.TokenRepetition
		tokens[bodyStart+1].Spoken = tokens[bodyStart+1].Expected
	} else if subAt < len(tokens) {
		tokens[subAt].Status = fluency.TokenSubstitution
		tokens[subAt].Spoken = "xxx"
		tokens[subAt].Confidence = 0.55
	}
	quality := f.Quality
	flags := append([]string{}, quality.Flags...)
	if fluency.DetectOverlappingSpeech(audio, "audio/wav") && !containsFlag(flags, "overlapping_speech") {
		flags = append(flags, "overlapping_speech")
	}
	quality.Flags = flags
	bodyTokens := tokens[bodyStart:]
	metrics := fluency.ComputeMetrics(bodyTokens, 60, fluency.DefaultErrorRules())
	priority := containsFlag(flags, "overlapping_speech")
	prosody := fluency.EstimateProsody(audio, "audio/wav")
	analysis := fluency.Analysis{
		Metrics: metrics,
		Prosody: prosody,
		Tokens:  tokens,
		Flags:   flags,
		Classification: fluency.Classify(fluency.ClassifyInput{
			Grade: grade, AccuracyPct: metrics.AccuracyPct, PCPM: metrics.PCPM, Prosody: prosody.SuggestedLevel,
			CompleteSentences: fluency.CountCompleteSentences(body, bodyTokens),
			TextSentences:     fluency.CountSentences(body),
			OmissionRate:      metrics.OmissionRate, SyllabificationRate: metrics.SyllabificationRate,
			AIConfidence: 0.8, NeedsPriorityReview: priority,
			WordList: material == fluency.MaterialWords,
		}, fluency.DefaultThresholds()),
	}
	return analysis, quality, nil
}

func splitTitleBody(text string) (string, string) {
	title, body, ok := strings.Cut(text, "\n")
	if !ok {
		return "", text
	}
	return strings.TrimSpace(title), strings.TrimSpace(body)
}

func splitWords(text string) []string {
	var out []string
	cur := ""
	for _, r := range text {
		if r == ' ' || r == '.' || r == ',' || r == '\n' {
			if cur != "" {
				out = append(out, cur)
				cur = ""
			}
			continue
		}
		cur += string(r)
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

func containsFlag(flags []string, want string) bool {
	for _, f := range flags {
		if f == want {
			return true
		}
	}
	return false
}
