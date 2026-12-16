package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/anthropics/anthropic-sdk-go"

	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

// Depuração para calibrar os prompts do Letramento (AI_DEBUG_DIR). Grava em
// disco, por chamada, a entrada em texto e a saída bruta da ferramenta: é
// onde ficam a resposta de uma correção que o domínio rejeitou e a confiança
// de cada linha da transcrição, que o sistema não guarda. Grava texto de
// aluno, por isso a configuração recusa a variável em produção.

// debugPrefixes limitam a gravação às tarefas do Letramento e às do plano de
// aula: estas não levam texto de aluno e são as que mais falham na validação
// do domínio (QA IA-PROFESSOR A-01), sem o que não se vê o que o modelo mandou.
var debugPrefixes = []string{"letramento-", "plano-"}

func debugTask(name string) bool {
	for _, p := range debugPrefixes {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

var debugSeq atomic.Uint64

// SetDebugDir liga a gravação das chamadas do Letramento em dir. Vazio desliga.
func (c *Claude) SetDebugDir(dir string) error {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		c.debugDir = ""
		return nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("ai: pasta de depuração: %w", err)
	}
	c.debugDir = dir
	return nil
}

type debugRecord struct {
	At         time.Time       `json:"at"`
	Task       string          `json:"tarefa"`
	Model      string          `json:"model"`
	PromptHash string          `json:"prompt_hash"`
	Tool       string          `json:"tool"`
	TenantID   string          `json:"escola,omitempty"`
	UserID     string          `json:"usuario,omitempty"`
	Feature    string          `json:"funcionalidade,omitempty"`
	OK         bool            `json:"ok"`
	Error      string          `json:"erro,omitempty"`
	StopReason string          `json:"stop_reason,omitempty"`
	TokensIn   int64           `json:"tokens_entrada"`
	TokensOut  int64           `json:"tokens_saida"`
	Input      string          `json:"entrada"`
	Images     int             `json:"imagens,omitempty"`
	Output     json.RawMessage `json:"saida,omitempty"`
}

// dumpCall grava uma chamada do Letramento. Falha aqui só vira aviso no log.
func (c *Claude) dumpCall(ctx context.Context, task taskPrompt, model anthropic.Model, tool string,
	blocks []anthropic.ContentBlockParamUnion, msg anthropic.Message, callErr error) {
	if c.debugDir == "" || !debugTask(task.name) {
		return
	}
	now := time.Now()
	rec := debugRecord{At: now, Task: task.name, Model: string(model), PromptHash: promptHash(task), Tool: tool,
		OK: callErr == nil, StopReason: string(msg.StopReason), TokensIn: msg.Usage.InputTokens, TokensOut: msg.Usage.OutputTokens}
	if callErr != nil {
		rec.Error = callErr.Error()
	}
	if o, ok := usage.OriginFrom(ctx); ok {
		rec.TenantID, rec.UserID, rec.Feature = o.TenantID, o.UserID, string(o.Feature)
	}
	var texts []string
	for _, b := range blocks {
		switch {
		case b.OfText != nil:
			texts = append(texts, b.OfText.Text)
		case b.OfImage != nil:
			rec.Images++
		}
	}
	rec.Input = strings.Join(texts, "\n\n")
	for _, block := range msg.Content {
		if tu, ok := block.AsAny().(anthropic.ToolUseBlock); ok && tu.Name == tool {
			if raw := tu.JSON.Input.Raw(); json.Valid([]byte(raw)) {
				rec.Output = json.RawMessage(raw)
			}
		}
	}
	b, err := json.MarshalIndent(rec, "", "  ")
	if err == nil {
		name := fmt.Sprintf("%s-%s-%04d.json", now.Format("20060102-150405"), task.name, debugSeq.Add(1)%10000)
		path := filepath.Join(c.debugDir, name)
		if err = os.WriteFile(path, b, 0o600); err == nil && c.log != nil {
			c.log.InfoContext(ctx, "ia: depuração gravada", slog.String("tarefa", task.name), slog.String("arquivo", path))
		}
	}
	if err != nil && c.log != nil {
		c.log.WarnContext(ctx, "ia: depuração não gravada", slog.String("error", err.Error()))
	}
}
