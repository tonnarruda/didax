package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/app/readingbench"
)

func TestTranscribeOnlyLeavesTheMachineWithPermission(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{"a.wav": "x", "t.txt": "O menino", "gravacoes.csv": "id;audio;texto;aluno;cronometrada\ng1;a.wav;t.txt;al1;nao\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	out := filepath.Join(dir, "m.json")
	args := []string{"transcrever", "-saida", out, dir}
	t.Setenv("STT_API_KEY", "teste")
	t.Setenv("STT_MODEL", "m")
	for _, base := range []string{"", "https://api.exemplo.com/v1", "http://localhost.exemplo.com"} {
		t.Setenv("STT_BASE_URL", base)
		if err := run(context.Background(), args); err == nil || !strings.Contains(err.Error(), "autorização") {
			t.Fatalf("%q sem permissão = %v", base, err)
		}
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"duration":2,"text":"o menino","words":[{"word":"o","start":0,"end":0.2},{"word":"menino","start":0.2,"end":0.8}]}`))
	}))
	defer srv.Close()
	t.Setenv("STT_BASE_URL", srv.URL)
	if err := run(context.Background(), args); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(out)
	var r readingbench.Run
	if err := json.Unmarshal(raw, &r); err != nil || r.Recordings[0].Status != "completed" || len(r.Recordings[0].Words) != 2 || r.Recordings[0].AudioSeconds != 2 {
		t.Errorf("saída = %s %v", raw, err)
	}
}
