// Package stt tem os reconhecedores de fala da Fluência Leitora (SPEC-023
// Fase 3, D-12): um compatível com a API de transcrição da OpenAI e um
// simulado para desenvolvimento e testes.
package stt

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// OpenAICompatible fala com POST {BaseURL}/audio/transcriptions, no formato
// verbose_json com tempo por palavra. Serve à OpenAI e a serviços compatíveis
// (Whisper local, por exemplo).
type OpenAICompatible struct {
	BaseURL string
	APIKey  string
	Model   string
	Client  *http.Client
}

var _ ports.SpeechRecognitionProvider = (*OpenAICompatible)(nil)

// NewOpenAICompatible monta o adaptador. baseURL e model vazios usam os padrões.
func NewOpenAICompatible(baseURL, apiKey, model string) *OpenAICompatible {
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}
	if model == "" {
		model = "whisper-1"
	}
	return &OpenAICompatible{BaseURL: strings.TrimRight(baseURL, "/"), APIKey: apiKey, Model: model, Client: &http.Client{Timeout: 90 * time.Second}}
}

func extensionFor(ct string) string {
	switch {
	case strings.Contains(ct, "webm"):
		return "webm"
	case strings.Contains(ct, "ogg"):
		return "ogg"
	case strings.Contains(ct, "mp4"), strings.Contains(ct, "m4a"), strings.Contains(ct, "aac"):
		return "m4a"
	case strings.Contains(ct, "mpeg"), strings.Contains(ct, "mp3"):
		return "mp3"
	case strings.Contains(ct, "wav"):
		return "wav"
	}
	return "webm"
}

// RecognizeSpeech envia o áudio e devolve as palavras com tempo. A confiança
// de cada palavra vem do segmento em que ela está (exp(avg_logprob)), porque
// a API não dá probabilidade por palavra.
func (o *OpenAICompatible) RecognizeSpeech(ctx context.Context, audio []byte, contentType, language string) (ports.SpeechRecognition, error) {
	if len(audio) == 0 {
		return ports.SpeechRecognition{}, lessonplan.Invalid("áudio vazio", lessonplan.FieldError{Field: "audio", Reason: "required"})
	}
	if language == "" {
		language = "pt"
	}
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, err := mw.CreateFormFile("file", "leitura."+extensionFor(contentType))
	if err != nil {
		return ports.SpeechRecognition{}, err
	}
	if _, err := fw.Write(audio); err != nil {
		return ports.SpeechRecognition{}, err
	}
	for k, v := range map[string]string{"model": o.Model, "language": strings.SplitN(language, "-", 2)[0], "response_format": "verbose_json", "temperature": "0"} {
		_ = mw.WriteField(k, v)
	}
	_ = mw.WriteField("timestamp_granularities[]", "word")
	_ = mw.WriteField("timestamp_granularities[]", "segment")
	_ = mw.Close()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.BaseURL+"/audio/transcriptions", &body)
	if err != nil {
		return ports.SpeechRecognition{}, err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+o.APIKey)
	resp, err := o.Client.Do(req)
	if err != nil {
		return ports.SpeechRecognition{}, lessonplan.AIUnavailable(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if resp.StatusCode >= 500 || resp.StatusCode == http.StatusTooManyRequests {
		return ports.SpeechRecognition{}, lessonplan.AIUnavailable(fmt.Errorf("reconhecimento de fala: HTTP %d", resp.StatusCode))
	}
	if resp.StatusCode != http.StatusOK {
		return ports.SpeechRecognition{}, lessonplan.AIInvalidOutput(fmt.Sprintf("reconhecimento de fala recusou o áudio (HTTP %d)", resp.StatusCode), nil)
	}
	var out struct {
		Duration float64 `json:"duration"`
		Text     string  `json:"text"`
		Words    []struct {
			Word  string  `json:"word"`
			Start float64 `json:"start"`
			End   float64 `json:"end"`
		} `json:"words"`
		Segments []struct {
			Start      float64 `json:"start"`
			End        float64 `json:"end"`
			AvgLogprob float64 `json:"avg_logprob"`
		} `json:"segments"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return ports.SpeechRecognition{}, lessonplan.AIInvalidOutput("resposta do reconhecimento de fala inválida", err)
	}
	res := ports.SpeechRecognition{Duration: out.Duration, Model: o.Model, Transcript: strings.TrimSpace(out.Text)}
	for _, w := range out.Words {
		conf := 0.9
		for _, s := range out.Segments {
			if w.Start >= s.Start && w.Start <= s.End {
				conf = math.Max(0, math.Min(1, math.Exp(s.AvgLogprob)))
				break
			}
		}
		res.Words = append(res.Words, literacy.RecognizedWord{Text: strings.TrimSpace(w.Word), Start: w.Start, End: w.End, Confidence: conf})
	}
	return res, nil
}

// Fake devolve um texto configurado como se tivesse sido lido, uma palavra a
// cada 0,4 s. Para desenvolvimento e testes.
type Fake struct {
	// Text é o que o "aluno leu"; vazio devolve nenhuma palavra.
	Text       string
	Confidence float64
	Err        error
	Calls      int
}

var _ ports.SpeechRecognitionProvider = (*Fake)(nil)

// RecognizeSpeech devolve o texto configurado.
func (f *Fake) RecognizeSpeech(_ context.Context, audio []byte, _, _ string) (ports.SpeechRecognition, error) {
	f.Calls++
	if f.Err != nil {
		return ports.SpeechRecognition{}, f.Err
	}
	conf := f.Confidence
	if conf == 0 {
		conf = 0.95
	}
	res := ports.SpeechRecognition{Model: "fake", Transcript: f.Text}
	t := 0.5
	for _, w := range strings.Fields(f.Text) {
		res.Words = append(res.Words, literacy.RecognizedWord{Text: w, Start: t, End: t + 0.3, Confidence: conf})
		t += 0.4
	}
	res.Duration = t + 0.5
	_ = audio
	return res, nil
}
