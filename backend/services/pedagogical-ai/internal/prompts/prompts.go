// Package prompts tem os prompts da IA pedagógica, portados da main
// (adapters/ai/prompts/*.md e prompts.go, plan_bncc.go, annual.go), e monta as
// mensagens de cada ação (SPEC-004 §4.5, BR-48). Não conhece o SDK: devolve
// texto e blocos neutros que o adaptador (internal/llm) traduz.
package prompts

import (
	"bytes"
	"embed"
	"fmt"
	"strconv"
	"strings"

	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/domain"
)

// Cada tarefa tem um arquivo files/<nome>.md com um cabeçalho (modelo, esforço,
// limite de saída) seguido do prompt de sistema, como na main. Campo ausente
// usa o padrão da configuração (AI_MODEL, AI_EFFORT, AI_MAX_TOKENS). Arquivo
// ausente ou cabeçalho inválido derrubam o processo ao iniciar, não na
// primeira chamada. Todo prompt de sistema termina com a regra de isolamento.

//go:embed files/*.md
var files embed.FS

// Task é o prompt de sistema de uma tarefa e o modelo que a executa.
type Task struct {
	Name      string
	System    string
	Model     string // vazio: AI_MODEL
	Effort    string // vazio: AI_EFFORT
	MaxTokens int    // zero: AI_MAX_TOKENS
}

// Tarefas desta spec (§4.5).
var (
	GenerateLesson  = mustLoad("plano-gerar")
	GenerateAnnual  = mustLoad("plano-anual")
	Clarify         = mustLoad("perguntas-plano")
	TransformLesson = mustLoad("plano-revisar")
	TransformAnnual = mustLoad("plano-anual-revisar")
)

var efforts = map[string]bool{"low": true, "medium": true, "high": true, "xhigh": true, "max": true}

func mustRead(name string) string {
	b, err := files.ReadFile("files/" + name + ".md")
	if err != nil {
		panic(fmt.Sprintf("prompts: %s.md ausente: %v", name, err))
	}
	return string(b)
}

func mustLoad(name string) Task {
	t, err := parse(name, mustRead(name))
	if err != nil {
		panic(err)
	}
	return t
}

// parse lê o cabeçalho "---\nchave: valor\n---" e o corpo. Chave desconhecida
// ou valor inválido → erro (a main fazia o mesmo com YAML).
func parse(name, raw string) (Task, error) {
	t := Task{Name: name}
	body := raw
	if rest, ok := strings.CutPrefix(raw, "---\n"); ok {
		head, after, found := strings.Cut(rest, "\n---\n")
		if !found {
			return Task{}, fmt.Errorf("prompts: %s.md: cabeçalho sem fechamento", name)
		}
		body = after
		for _, line := range strings.Split(head, "\n") {
			if strings.TrimSpace(line) == "" {
				continue
			}
			k, v, ok := strings.Cut(line, ":")
			k, v = strings.TrimSpace(k), strings.TrimSpace(v)
			switch {
			case !ok:
				return Task{}, fmt.Errorf("prompts: %s.md: linha inválida no cabeçalho: %q", name, line)
			case k == "model":
				t.Model = v
			case k == "effort":
				if !efforts[v] {
					return Task{}, fmt.Errorf("prompts: %s.md: effort %q inválido", name, v)
				}
				t.Effort = v
			case k == "max_tokens":
				n, err := strconv.Atoi(v)
				if err != nil || n < 256 || n > 64000 {
					return Task{}, fmt.Errorf("prompts: %s.md: max_tokens %q inválido", name, v)
				}
				t.MaxTokens = n
			default:
				return Task{}, fmt.Errorf("prompts: %s.md: campo desconhecido no cabeçalho: %q", name, k)
			}
		}
	}
	body = strings.TrimSpace(body)
	if body == "" {
		return Task{}, fmt.Errorf("prompts: %s.md sem prompt", name)
	}
	// A regra de isolamento (BR-48) fecha todo prompt de sistema.
	t.System = body + "\n\n" + strings.TrimSpace(mustRead("isolamento"))
	return t, nil
}

// Defaults aplica os padrões da configuração ao que a tarefa não fixa.
func (t Task) Defaults(model, effort string, maxTokens int) Task {
	if t.Model == "" {
		t.Model = model
	}
	if t.Effort == "" {
		t.Effort = effort
	}
	if t.MaxTokens == 0 {
		t.MaxTokens = maxTokens
	}
	return t
}

// ForTransform escolhe o prompt da revisão pelo tipo do plano.
func ForTransform(kind domain.Kind) Task {
	if kind == domain.KindAnnual {
		return TransformAnnual
	}
	return TransformLesson
}

// ForGenerate escolhe o prompt da geração pelo tipo do plano.
func ForGenerate(kind domain.Kind) Task {
	if kind == domain.KindAnnual {
		return GenerateAnnual
	}
	return GenerateLesson
}

// BlockType é o tipo de um bloco da mensagem do usuário.
type BlockType string

// Tipos de bloco.
const (
	BlockText     BlockType = "text"
	BlockDocument BlockType = "document" // PDF
	BlockImage    BlockType = "image"
)

// Block é um pedaço da mensagem do usuário, neutro em relação ao SDK.
type Block struct {
	Type      BlockType
	Text      string
	MediaType string
	Data      []byte
}

// Message é o que vai ao modelo: a tarefa (sistema e modelo) e os blocos do usuário.
type Message struct {
	Task   Task
	Blocks []Block
}

// quote põe o texto do usuário dentro de uma tag de dados, sem cópias da própria
// tag (BR-48, main: quoteUser).
func quote(tag, content string) string {
	open, end := "<"+tag+">", "</"+tag+">"
	safe := strings.NewReplacer(open, "", end, "").Replace(content)
	return open + "\n" + safe + "\n" + end
}

func fileBlock(f *domain.File) (Block, bool) {
	if f == nil || len(f.Data) == 0 {
		return Block{}, false
	}
	t := BlockImage
	if f.ContentType == "application/pdf" {
		t = BlockDocument
	}
	return Block{Type: t, MediaType: f.ContentType, Data: bytes.Clone(f.Data)}, true
}
