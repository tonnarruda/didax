package fluency

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/fluency"
)

// EngineAnalyzer chama o reading-engine (POST /v1/analyze).
type EngineAnalyzer struct {
	base   string
	key    string
	client *http.Client
}

// NewEngineAnalyzer monta o cliente do motor.
func NewEngineAnalyzer(baseURL, serviceKey string, client *http.Client) *EngineAnalyzer {
	if client == nil {
		client = &http.Client{Timeout: 90 * time.Second}
	}
	return &EngineAnalyzer{base: strings.TrimRight(baseURL, "/"), key: serviceKey, client: client}
}

type engineWord struct {
	Position   int      `json:"position"`
	Expected   string   `json:"expected"`
	Spoken     *string  `json:"spoken"`
	Status     string   `json:"status"`
	Start      *float64 `json:"start"`
	End        *float64 `json:"end"`
	Confidence *float64 `json:"confidence"`
}

type engineEvent struct {
	Type     string `json:"type"`
	Position int    `json:"position"`
}

type engineResult struct {
	Status       string        `json:"status"`
	Reasons      []string      `json:"reasons"`
	Words        []engineWord  `json:"words"`
	Events       []engineEvent `json:"events"`
	AudioSeconds float64       `json:"audio_seconds"`
}

// Analyze envia o áudio ao motor e traduz o resultado para o contrato do PRD.
func (e *EngineAnalyzer) Analyze(ctx context.Context, audio []byte, text string, grade int, kind ...fluency.MaterialKind) (fluency.Analysis, fluency.AudioQuality, error) {
	material := fluency.MaterialText
	if len(kind) > 0 {
		material = fluency.NormalizeKind(kind[0])
	}
	if material == fluency.MaterialWords {
		return e.analyzeWordList(ctx, audio, text, grade)
	}
	title, body := splitTitleBody(text)
	if body == "" {
		body = text
	}
	var tokens []fluency.Token
	review := false
	elapsed := 0.0
	if title != "" {
		raw, quality, err := e.analyzeSection(ctx, audio, title, grade, fluency.MaterialText)
		if err != nil || !quality.Valid {
			return fluency.Analysis{}, quality, err
		}
		tokens = append(tokens, mapEngineTokens(raw, "title", 0)...)
		review = raw.Status == "review_required"
		elapsed = raw.AudioSeconds
	}
	raw, quality, err := e.analyzeSection(ctx, audio, body, grade, fluency.MaterialText)
	if err != nil || !quality.Valid {
		return fluency.Analysis{}, quality, err
	}
	if noSpeechRecognized(raw) {
		return fluency.Analysis{}, fluency.AudioQuality{Valid: false, Flags: []string{"no_speech_recognized"}}, nil
	}
	tokens = append(tokens, mapEngineTokens(raw, "body", len(tokens))...)
	if raw.Status == "review_required" {
		review = true
	}
	if raw.AudioSeconds > elapsed {
		elapsed = raw.AudioSeconds
	}
	if dur := fluency.AudioDurationS(audio, "audio/wav"); dur > 0 {
		elapsed = dur
	}
	bodyTokens := tokens
	if title != "" {
		var onlyBody []fluency.Token
		for _, tok := range tokens {
			if tok.SectionType != "title" {
				onlyBody = append(onlyBody, tok)
			}
		}
		bodyTokens = onlyBody
	}
	elapsed = fluency.ReadingElapsed(material, bodyTokens, elapsed)
	bodyTokens = fluency.ReadingTokens(material, bodyTokens)
	metrics := fluency.ComputeMetrics(bodyTokens, elapsed, fluency.DefaultErrorRules())
	prosody := fluency.EstimateProsody(audio, "audio/wav")
	analysis := fluency.Analysis{
		Metrics: metrics,
		Prosody: prosody,
		Tokens:  tokens,
		Classification: fluency.Classify(fluency.ClassifyInput{
			Grade: grade, AccuracyPct: metrics.AccuracyPct, PCPM: metrics.PCPM, Prosody: prosody.SuggestedLevel,
			CompleteSentences: fluency.CountCompleteSentences(body, bodyTokens),
			TextSentences:     fluency.CountSentences(body),
			OmissionRate:      metrics.OmissionRate, SyllabificationRate: metrics.SyllabificationRate,
			AIConfidence: 0.7, NeedsPriorityReview: review,
		}, fluency.DefaultThresholds()),
	}
	return analysis, fluency.AudioQuality{SNRDB: 20, Valid: true}, nil
}

func (e *EngineAnalyzer) analyzeWordList(ctx context.Context, audio []byte, text string, grade int) (fluency.Analysis, fluency.AudioQuality, error) {
	raw, quality, err := e.analyzeSection(ctx, audio, text, grade, fluency.MaterialWords)
	if err != nil || !quality.Valid {
		return fluency.Analysis{}, quality, err
	}
	if noSpeechRecognized(raw) {
		return fluency.Analysis{}, fluency.AudioQuality{Valid: false, Flags: []string{"no_speech_recognized"}}, nil
	}
	tokens := mapEngineTokens(raw, "body", 0)
	elapsed := raw.AudioSeconds
	if dur := fluency.AudioDurationS(audio, "audio/wav"); dur > 0 {
		elapsed = dur
	}
	elapsed = fluency.ReadingElapsed(fluency.MaterialWords, tokens, elapsed)
	metrics := fluency.ComputeMetrics(tokens, elapsed, fluency.DefaultErrorRules())
	prosody := fluency.EstimateProsody(audio, "audio/wav")
	analysis := fluency.Analysis{
		Metrics: metrics,
		Prosody: prosody,
		Tokens:  tokens,
		Classification: fluency.Classify(fluency.ClassifyInput{
			Grade: grade, AccuracyPct: metrics.AccuracyPct, PCPM: metrics.PCPM, Prosody: prosody.SuggestedLevel,
			OmissionRate: metrics.OmissionRate, SyllabificationRate: metrics.SyllabificationRate,
			AIConfidence: 0.7, NeedsPriorityReview: raw.Status == "review_required",
			WordList: true,
		}, fluency.DefaultThresholds()),
	}
	return analysis, fluency.AudioQuality{SNRDB: 20, Valid: true}, nil
}

func (e *EngineAnalyzer) analyzeSection(ctx context.Context, audio []byte, expected string, grade int, kind fluency.MaterialKind) (engineResult, fluency.AudioQuality, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	_ = w.WriteField("request_id", "fluency")
	_ = w.WriteField("assessment_type", string(fluency.NormalizeKind(kind)))
	_ = w.WriteField("grade", strconv.Itoa(grade))
	_ = w.WriteField("language", "pt-BR")
	if fluency.NormalizeKind(kind) == fluency.MaterialWords {
		words, err := fluency.ParseWordList(expected)
		if err != nil {
			return engineResult{}, fluency.AudioQuality{}, err
		}
		encoded, err := json.Marshal(words)
		if err != nil {
			return engineResult{}, fluency.AudioQuality{}, err
		}
		_ = w.WriteField("expected_words", string(encoded))
	} else {
		_ = w.WriteField("expected_text", expected)
	}
	_ = w.WriteField("training_opt_out", "true")
	part, err := w.CreateFormFile("audio", "leitura.wav")
	if err != nil {
		return engineResult{}, fluency.AudioQuality{}, err
	}
	if _, err := part.Write(audio); err != nil {
		return engineResult{}, fluency.AudioQuality{}, err
	}
	if err := w.Close(); err != nil {
		return engineResult{}, fluency.AudioQuality{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.base+"/v1/analyze", &buf)
	if err != nil {
		return engineResult{}, fluency.AudioQuality{}, err
	}
	req.Header.Set("Authorization", "Bearer "+e.key)
	req.Header.Set("Content-Type", w.FormDataContentType())
	res, err := e.client.Do(req)
	if err != nil {
		return engineResult{}, fluency.AudioQuality{}, err
	}
	defer res.Body.Close()
	payload, _ := io.ReadAll(res.Body)
	if res.StatusCode == http.StatusBadRequest {
		return engineResult{}, fluency.AudioQuality{Valid: false, Flags: []string{"invalid_audio"}}, nil
	}
	if res.StatusCode >= 300 {
		return engineResult{}, fluency.AudioQuality{}, fmt.Errorf("reading-engine: %d", res.StatusCode)
	}
	var raw engineResult
	if err := json.Unmarshal(payload, &raw); err != nil {
		return engineResult{}, fluency.AudioQuality{}, err
	}
	return raw, fluency.AudioQuality{SNRDB: 20, Valid: true}, nil
}

func noSpeechRecognized(raw engineResult) bool {
	if len(raw.Words) == 0 {
		return true
	}
	for _, reason := range raw.Reasons {
		if reason == "no_speech_recognized" {
			return true
		}
	}
	return false
}

func mapEngineTokens(raw engineResult, section string, offset int) []fluency.Token {
	byPos := map[int]string{}
	for _, ev := range raw.Events {
		byPos[ev.Position] = ev.Type
	}
	out := make([]fluency.Token, 0, len(raw.Words))
	for _, w := range raw.Words {
		st := fluency.TokenCorrect
		switch byPos[w.Position] {
		case "SUBS":
			st = fluency.TokenSubstitution
		case "OMIT":
			st = fluency.TokenOmission
		case "INS":
			st = fluency.TokenInsertion
		case "REP":
			st = fluency.TokenRepetition
		case "SELF_CORR":
			st = fluency.TokenSelfCorrection
		case "SYLL":
			st = fluency.TokenSyllabification
		case "HES":
			st = fluency.TokenHesitation
		case "PRON":
			st = fluency.TokenCorrect
		default:
			if w.Status == "error" {
				st = fluency.TokenSubstitution
			}
		}
		conf := 0.8
		if w.Confidence != nil {
			conf = *w.Confidence
		} else if w.Status == "inconclusive" {
			conf = 0.5
		}
		tok := fluency.Token{Index: w.Position + offset, Expected: w.Expected, Status: st, Confidence: conf, SectionType: section}
		if byPos[w.Position] == "PRON" {
			tok.Flags = []string{"regional_variation"}
		}
		if w.Spoken != nil {
			tok.Spoken = *w.Spoken
		}
		if w.Start != nil {
			tok.StartMS = int(*w.Start * 1000)
		}
		if w.End != nil {
			tok.EndMS = int(*w.End * 1000)
		}
		out = append(out, tok)
	}
	return out
}
