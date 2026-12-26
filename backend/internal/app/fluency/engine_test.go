package fluency_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	app "github.com/tonnarruda/didax/backend/internal/app/fluency"
	"github.com/tonnarruda/didax/backend/internal/domain/fluency"
)

func TestEngineAnalyzerMapsTokensAndMetrics(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/analyze" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer secret" {
			t.Fatal("chave de serviço ausente")
		}
		_ = r.ParseMultipartForm(1 << 20)
		if r.FormValue("expected_text") == "" || r.FormValue("grade") != "3" {
			t.Fatalf("campos = %v", r.MultipartForm.Value)
		}
		if r.FormValue("training_opt_out") != "true" {
			t.Fatal("envio ao motor deve recusar treino com voz de menor")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status": "completed",
			"words": []map[string]any{
				{"position": 0, "expected": "O", "spoken": "O", "status": "correct", "start": 0.1, "end": 0.2},
				{"position": 1, "expected": "gato", "spoken": "pato", "status": "error", "start": 0.2, "end": 0.5},
			},
			"events": []map[string]any{
				{"type": "SUBS", "position": 1, "expected": "gato", "spoken": "pato"},
			},
			"audio_seconds": 60,
		})
	}))
	t.Cleanup(srv.Close)

	a := app.NewEngineAnalyzer(srv.URL, "secret", srv.Client())
	got, q, err := a.Analyze(context.Background(), []byte("RIFF"), "O gato.", 3)
	if err != nil {
		t.Fatal(err)
	}
	if !q.Valid {
		t.Fatalf("qualidade = %+v", q)
	}
	if len(got.Tokens) != 2 || got.Tokens[1].Status != fluency.TokenSubstitution {
		t.Fatalf("tokens = %+v", got.Tokens)
	}
	if got.Metrics.UncorrectedErrors != 1 {
		t.Fatalf("métricas = %+v", got.Metrics)
	}
	if got.Metrics.ElapsedS != 59.9 {
		t.Fatalf("elapsed_s = %v, quer 59.9 (primeira emissão aos 0,1s até 60s)", got.Metrics.ElapsedS)
	}
}

func TestEngineAnalyzerMapsWordConfidence(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status": "completed",
			"words": []map[string]any{
				{"position": 0, "expected": "O", "spoken": "O", "status": "correct", "start": 0.1, "end": 0.2, "confidence": 0.42},
				{"position": 1, "expected": "gato", "spoken": "gato", "status": "correct", "start": 0.2, "end": 0.5, "confidence": 0.91},
			},
			"audio_seconds": 60,
		})
	}))
	t.Cleanup(srv.Close)
	a := app.NewEngineAnalyzer(srv.URL, "secret", srv.Client())
	got, _, err := a.Analyze(context.Background(), []byte("RIFF"), "O gato.", 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Tokens) != 2 || got.Tokens[0].Confidence != 0.42 || got.Tokens[1].Confidence != 0.91 {
		t.Fatalf("confiança do ASR deve chegar ao token: %+v", got.Tokens)
	}
}

func TestEngineAnalyzerUsesAcousticProsody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status": "completed",
			"words": []map[string]any{
				{"position": 0, "expected": "O", "spoken": "O", "status": "correct", "start": 0.1, "end": 0.2},
			},
			"audio_seconds": 1,
		})
	}))
	t.Cleanup(srv.Close)
	audio := app.TestWAV(0.4)
	a := app.NewEngineAnalyzer(srv.URL, "secret", srv.Client())
	got, _, err := a.Analyze(context.Background(), audio, "O.", 3)
	if err != nil {
		t.Fatal(err)
	}
	want := fluency.EstimateProsody(audio, "audio/wav")
	if got.Prosody.SuggestedLevel != want.SuggestedLevel {
		t.Fatalf("prosódia = %+v, acústica = %+v", got.Prosody, want)
	}
	if got.Prosody.SuggestedLevel == 2 && got.Prosody.Confidence == 0.5 {
		t.Fatal("motor não pode devolver prosódia fixa")
	}
}

func TestEngineAnalyzerMarksRegionalVariation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status": "review_required",
			"words": []map[string]any{
				{"position": 0, "expected": "para", "spoken": "pra", "status": "inconclusive", "start": 0.1, "end": 0.3},
			},
			"events": []map[string]any{
				{"type": "PRON", "position": 0, "expected": "para", "spoken": "pra"},
			},
			"audio_seconds": 1,
		})
	}))
	t.Cleanup(srv.Close)
	a := app.NewEngineAnalyzer(srv.URL, "secret", srv.Client())
	got, _, err := a.Analyze(context.Background(), app.TestWAV(0.4), "para", 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Tokens) != 1 || got.Tokens[0].Status != fluency.TokenCorrect {
		t.Fatalf("variação regional não é erro de decodificação: %+v", got.Tokens)
	}
	if len(got.Tokens[0].Flags) == 0 || got.Tokens[0].Flags[0] != "regional_variation" {
		t.Fatalf("flag regional: %+v", got.Tokens[0])
	}
}

func TestEngineAnalyzerIsolatesTitleTokens(t *testing.T) {
	var expected []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseMultipartForm(1 << 20)
		text := r.FormValue("expected_text")
		expected = append(expected, text)
		words := []map[string]any{}
		for i, w := range splitForTest(text) {
			words = append(words, map[string]any{
				"position": i, "expected": w, "spoken": w, "status": "correct", "start": 0.1, "end": 0.2,
			})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "completed", "words": words, "audio_seconds": 1})
	}))
	t.Cleanup(srv.Close)
	a := app.NewEngineAnalyzer(srv.URL, "secret", srv.Client())
	got, _, err := a.Analyze(context.Background(), app.TestWAV(0.4), "O gato\nO gato subiu na árvore.", 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(expected) < 2 {
		t.Fatalf("título e corpo devem ir ao motor: %v", expected)
	}
	if len(got.Tokens) < 2 || got.Tokens[0].SectionType != "title" || got.Tokens[0].Expected != "O" {
		t.Fatalf("título isolado: %+v", got.Tokens)
	}
	body := 0
	for _, tok := range got.Tokens {
		if tok.SectionType == "body" {
			body++
		}
	}
	if body != 5 {
		t.Fatalf("corpo com 5 palavras, veio %d em %+v", body, got.Tokens)
	}
}

func splitForTest(text string) []string {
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

func TestEngineAnalyzerInvalidAudio(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"error":{"code":"invalid_audio"}}`)
	}))
	t.Cleanup(srv.Close)
	a := app.NewEngineAnalyzer(srv.URL, "secret", srv.Client())
	_, q, err := a.Analyze(context.Background(), []byte("x"), "O gato.", 3)
	if err != nil {
		t.Fatal(err)
	}
	if q.Valid {
		t.Fatal("motor invalid_audio deve invalidar a qualidade")
	}
}

func TestEngineAnalyzerNoSpeechIsInvalidAudio(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status": "review_required", "reasons": []string{"no_speech_recognized"},
			"words": []any{}, "metrics": nil, "audio_seconds": 2,
		})
	}))
	t.Cleanup(srv.Close)
	a := app.NewEngineAnalyzer(srv.URL, "secret", srv.Client())
	got, q, err := a.Analyze(context.Background(), app.TestWAV(0.4), "O gato.", 3)
	if err != nil {
		t.Fatal(err)
	}
	if q.Valid {
		t.Fatalf("silêncio sem fala reconhecida deve invalidar o áudio: %+v %+v", q, got)
	}
	if len(q.Flags) == 0 || q.Flags[0] != "no_speech_recognized" {
		t.Fatalf("flag de silêncio: %+v", q)
	}
}

func TestEngineAnalyzerTitleWithoutSpeechStillReadsBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseMultipartForm(1 << 20)
		text := r.FormValue("expected_text")
		if text == "O gato" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"status": "review_required", "reasons": []string{"no_speech_recognized"},
				"words": []any{}, "audio_seconds": 1,
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status": "completed",
			"words": []map[string]any{
				{"position": 0, "expected": "O", "spoken": "O", "status": "correct", "start": 0.1, "end": 0.2},
				{"position": 1, "expected": "gato", "spoken": "gato", "status": "correct", "start": 0.2, "end": 0.4},
			},
			"audio_seconds": 1,
		})
	}))
	t.Cleanup(srv.Close)
	a := app.NewEngineAnalyzer(srv.URL, "secret", srv.Client())
	got, q, err := a.Analyze(context.Background(), app.TestWAV(0.4), "O gato\nO gato.", 3)
	if err != nil {
		t.Fatal(err)
	}
	if !q.Valid {
		t.Fatalf("corpo lido não pode invalidar só porque o título não foi falado: %+v", q)
	}
	if len(got.Tokens) != 2 || got.Tokens[0].SectionType != "body" {
		t.Fatalf("tokens do corpo: %+v", got.Tokens)
	}
}

func TestEngineAnalyzerSendsWordList(t *testing.T) {
	var gotType, gotWords, gotText string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseMultipartForm(1 << 20)
		gotType = r.FormValue("assessment_type")
		gotWords = r.FormValue("expected_words")
		gotText = r.FormValue("expected_text")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status": "completed",
			"words": []map[string]any{
				{"position": 0, "expected": "casa", "spoken": "casa", "status": "correct", "start": 0.1, "end": 0.3},
				{"position": 1, "expected": "bola", "spoken": "bola", "status": "correct", "start": 0.4, "end": 0.6},
			},
			"audio_seconds": 2,
		})
	}))
	t.Cleanup(srv.Close)
	a := app.NewEngineAnalyzer(srv.URL, "secret", srv.Client())
	got, q, err := a.Analyze(context.Background(), app.TestWAV(0.4), "casa\nbola", 1, fluency.MaterialWords)
	if err != nil {
		t.Fatal(err)
	}
	if !q.Valid {
		t.Fatalf("qualidade = %+v", q)
	}
	if gotType != "words" || gotWords == "" || gotText != "" {
		t.Fatalf("motor recebeu type=%q words=%q text=%q", gotType, gotWords, gotText)
	}
	if got.Classification.Tier != fluency.TierLeitorFluente {
		t.Fatalf("lista correta no 1º ano = fluente, veio %s", got.Classification.Tier)
	}
}
