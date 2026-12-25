package stt

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// O adaptador manda multipart com tempo por palavra e lê o verbose_json.
func TestOpenAICompatible(t *testing.T) {
	var gotAuth, gotForm string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Fatal(err)
		}
		gotForm = strings.Join(r.MultipartForm.Value["timestamp_granularities[]"], ",") + "|" + r.FormValue("language") + "|" + r.FormValue("response_format")
		f, _, _ := r.FormFile("file")
		data, _ := io.ReadAll(f)
		if string(data) != "AUDIO" {
			t.Fatalf("áudio = %q", data)
		}
		_, _ = w.Write([]byte(`{"duration":3.2,"text":" O menino.","words":[{"word":" O","start":0.1,"end":0.3},{"word":"menino","start":0.4,"end":0.9}],
			"segments":[{"start":0,"end":3.2,"avg_logprob":-0.1}]}`))
	}))
	defer srv.Close()
	o := NewOpenAICompatible(srv.URL, "sk-teste", "")
	res, err := o.RecognizeSpeech(context.Background(), []byte("AUDIO"), "audio/webm;codecs=opus", "pt-BR")
	if err != nil {
		t.Fatal(err)
	}
	if gotAuth != "Bearer sk-teste" || gotForm != "word,segment|pt|verbose_json" {
		t.Fatalf("pedido: auth=%q form=%q", gotAuth, gotForm)
	}
	if len(res.Words) != 2 || res.Words[0].Text != "O" || res.Words[1].Start != 0.4 || res.Words[0].Confidence < 0.9 || res.Duration != 3.2 {
		t.Fatalf("resposta = %+v", res)
	}
}

func TestOpenAICompatibleErrors(t *testing.T) {
	for status, want := range map[int]lessonplan.Code{500: lessonplan.CodeAIUnavailable, 429: lessonplan.CodeAIUnavailable, 400: lessonplan.CodeAIInvalidOutput} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) }))
		_, err := NewOpenAICompatible(srv.URL, "k", "m").RecognizeSpeech(context.Background(), []byte("x"), "audio/webm", "pt")
		srv.Close()
		if lessonplan.CodeOf(err) != want {
			t.Errorf("HTTP %d → %v, quer %s", status, err, want)
		}
	}
}
