package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

// AI_DEBUG_DIR: cada chamada do Letramento vira um arquivo com a entrada e a
// saída bruta, inclusive quando a saída depois é rejeitada; as outras tarefas
// não são gravadas.
func TestDebugDirRecordsLiteracyCalls(t *testing.T) {
	t.Parallel()

	out := `{"lines":[{"page":1,"text":"O cachoro","confidence":0.62}]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		streamToolUse(w, "emitir_transcricao", out, "tool_use")
	}))
	defer srv.Close()

	dir := filepath.Join(t.TempDir(), "ia-debug")
	c := testClaude(t, srv.URL, 0)
	if err := c.SetDebugDir(dir); err != nil {
		t.Fatal(err)
	}
	ctx := usage.WithOrigin(context.Background(), usage.Origin{TenantID: "sch_a", UserID: "usr_prof", Feature: usage.FeatureLiteracyTranscribe})

	if _, err := c.callTool(ctx, literacyTranscribeTask, "<dados_da_atividade>x</dados_da_atividade>", "emitir_transcricao", "d", transcriptionSchema()); err != nil {
		t.Fatal(err)
	}
	other := taskPrompt{name: "feedback", system: "s", model: "claude-haiku-5-5"}
	if _, err := c.callTool(ctx, other, "u", "emitir_transcricao", "d", transcriptionSchema()); err != nil {
		t.Fatal(err)
	}

	files, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	if len(files) != 1 {
		t.Fatalf("arquivos = %v, quer só o da transcrição", files)
	}
	info, _ := os.Stat(files[0])
	if info.Mode().Perm() != 0o600 {
		t.Errorf("permissão = %v, quer 0600 (texto de aluno)", info.Mode().Perm())
	}
	b, _ := os.ReadFile(files[0])
	var rec debugRecord
	if err := json.Unmarshal(b, &rec); err != nil {
		t.Fatal(err)
	}
	if rec.Task != "letramento-transcricao" || rec.PromptHash != promptHash(literacyTranscribeTask) || !rec.OK ||
		rec.TenantID != "sch_a" || rec.Input != "<dados_da_atividade>x</dados_da_atividade>" {
		t.Fatalf("registro = %+v", rec)
	}
	var got, want any
	_ = json.Unmarshal(rec.Output, &got)
	_ = json.Unmarshal([]byte(out), &want)
	if g, _ := json.Marshal(got); string(g) != mustJSON(want) {
		t.Fatalf("saída = %s, quer %s", rec.Output, out)
	}
}

func TestDebugDirOffWritesNothing(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		streamToolUse(w, "emitir_transcricao", `{"lines":[]}`, "tool_use")
	}))
	defer srv.Close()

	c := testClaude(t, srv.URL, 0)
	if c.debugDir != "" {
		t.Fatal("depuração deveria começar desligada")
	}
	if _, err := c.callTool(context.Background(), literacyTranscribeTask, "u", "emitir_transcricao", "d", transcriptionSchema()); err != nil {
		t.Fatal(err)
	}
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
