package ai

import (
	"bytes"
	"embed"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// Cada tarefa de IA tem um arquivo em prompts/<nome>.md com um cabeçalho YAML
// (modelo, esforço, limite de saída) seguido do system prompt:
//
//	---
//	model: claude-sonnet-5
//	effort: medium
//	max_tokens: 8192
//	---
//	# Título do prompt
//	...
//
// Campo ausente no cabeçalho usa o valor global (AI_MODEL, AI_EFFORT,
// AI_MAX_TOKENS). Os arquivos entram no binário via go:embed: editar exige
// novo build/deploy, mas não exige mexer em Go. Arquivo ausente, cabeçalho com
// campo desconhecido ou valor inválido derrubam o processo na inicialização,
// não na primeira chamada à IA. Todo system prompt recebe no final a regra de
// isolamento (prompts/isolamento.md), que não tem cabeçalho.

//go:embed prompts/*.md
var promptFS embed.FS

// taskPrompt é o system prompt de uma tarefa e a configuração do modelo que a executa.
type taskPrompt struct {
	name      string
	system    string
	model     string // vazio: AI_MODEL
	effort    string // vazio: AI_EFFORT
	maxTokens int    // zero: AI_MAX_TOKENS
	// loose desliga o strict da ferramenta. Nas questões, o strict fez o
	// modelo devolver um item vazio (válido no esquema) em vez das questões
	// pedidas; sem ele, a saída é conferida e saneada no código.
	loose bool
}

type taskHeader struct {
	Model     string `yaml:"model"`
	Effort    string `yaml:"effort"`
	MaxTokens int    `yaml:"max_tokens"`
	// Strict false desliga o strict da ferramenta (padrão: ligado).
	Strict *bool `yaml:"strict"`
}

// userContentIsolationRule impede que texto do professor ou do aluno vire instrução.
var userContentIsolationRule = loadPrompt("isolamento")

var (
	planGenerateTask  = mustLoadTask("plano-gerar")
	planTransformTask = mustLoadTask("plano-revisar")
	planAnnualTask    = mustLoadTask("plano-anual")
	planAnnualReview  = mustLoadTask("plano-anual-revisar")
	planSequenceTask  = mustLoadTask("sequencia-unidade")
	planClarifyTask   = mustLoadTask("perguntas-plano")
	chatTask          = mustLoadTask("chat-tuco")
	questionsTask     = mustLoadTask("questoes")
	scanGradeTask     = mustLoadTask("correcao-scan")
	openGradeTask     = mustLoadTask("correcao-aberta")
	// Correção por questão para a turma inteira (P3), com o bloco da questão
	// no prefixo em cache.
	openGradeBatchTask = mustLoadTask("correcao-aberta-lote")
	// Transcrição da página de respostas discursivas (PRD correcao-unificada).
	handwritingTask = mustLoadTask("transcricao-discursiva")
	materialsTask   = mustLoadTask("materiais")
	answerKeyTask   = mustLoadTask("materiais-gabarito")
	feedbackTask    = mustLoadTask("feedback")
	quizTask        = mustLoadTask("quiz")
	quizEditTask    = mustLoadTask("quiz-editar")
	quizAnswersTask = mustLoadTask("quiz-respostas")
	// Letramento (SPEC-023).
	literacyPromptTask     = mustLoadTask("letramento-proposta")
	literacyTranscribeTask = mustLoadTask("letramento-transcricao")
	literacyEvaluateTask   = mustLoadTask("letramento-correcao")
	literacyEnemTask       = mustLoadTask("letramento-enem")
	literacyEnemTopicTask  = mustLoadTask("letramento-enem-tema")
)

// allTasks lista as tarefas para log de inicialização e testes.
func allTasks() []taskPrompt {
	return []taskPrompt{
		planGenerateTask, planTransformTask, planAnnualTask, planAnnualReview, planSequenceTask, planClarifyTask, chatTask, questionsTask,
		scanGradeTask, openGradeTask, openGradeBatchTask, handwritingTask, materialsTask, feedbackTask, quizTask, quizEditTask,
		literacyPromptTask, literacyTranscribeTask, literacyEvaluateTask, literacyEnemTask, literacyEnemTopicTask,
	}
}

// TaskModels devolve "tarefa=modelo" de cada prompt, com defaultModel quando o
// arquivo não fixa modelo. Serve para o log de inicialização.
func TaskModels(defaultModel string) []string {
	out := make([]string, 0, len(allTasks()))
	for _, t := range allTasks() {
		m := t.model
		if m == "" {
			m = defaultModel + " (AI_MODEL)"
		}
		out = append(out, t.name+"="+m)
	}
	return out
}

// TaskModel é o modelo que uma tarefa de IA usa (backoffice §3.5).
type TaskModel struct {
	Task string
	// Model é o modelo efetivo; Default indica que veio de AI_MODEL.
	Model   string
	Default bool
}

// TaskModelList devolve o modelo de cada tarefa, para o backoffice exibir.
func TaskModelList(defaultModel string) []TaskModel {
	out := make([]TaskModel, 0, len(allTasks()))
	for _, t := range allTasks() {
		if t.model == "" {
			out = append(out, TaskModel{Task: t.name, Model: defaultModel, Default: true})
			continue
		}
		out = append(out, TaskModel{Task: t.name, Model: t.model})
	}
	return out
}

// loadPrompt lê prompts/<name>.md sem espaços nas pontas.
func loadPrompt(name string) string {
	b, err := promptFS.ReadFile("prompts/" + name + ".md")
	if err != nil {
		panic(fmt.Sprintf("ai: prompt %q não encontrado: %v", name, err))
	}
	text := strings.TrimSpace(string(b))
	if text == "" {
		panic(fmt.Sprintf("ai: prompt %q está vazio", name))
	}
	return text
}

func mustLoadTask(name string) taskPrompt {
	t, err := parseTask(name, loadPrompt(name))
	if err != nil {
		panic(fmt.Sprintf("ai: prompt %q: %v", name, err))
	}
	return t
}

// parseTask separa o cabeçalho do corpo e valida os campos.
func parseTask(name, raw string) (taskPrompt, error) {
	t := taskPrompt{name: name}
	body := raw
	if rest, ok := strings.CutPrefix(raw, "---\n"); ok {
		header, after, found := strings.Cut(rest, "\n---\n")
		if !found {
			return t, fmt.Errorf("cabeçalho sem a linha --- de fechamento")
		}
		var h taskHeader
		dec := yaml.NewDecoder(bytes.NewReader([]byte(header)))
		dec.KnownFields(true)
		if err := dec.Decode(&h); err != nil {
			return t, fmt.Errorf("cabeçalho inválido: %w", err)
		}
		t.model = strings.TrimSpace(h.Model)
		t.effort = strings.ToLower(strings.TrimSpace(h.Effort))
		t.maxTokens = h.MaxTokens
		t.loose = h.Strict != nil && !*h.Strict
		body = after
	}

	switch t.effort {
	case "", "low", "medium", "high", "xhigh", "max":
	default:
		return t, fmt.Errorf("effort inválido %q (use low, medium, high, xhigh ou max)", t.effort)
	}
	if t.maxTokens != 0 && (t.maxTokens < 1024 || t.maxTokens > 32000) {
		return t, fmt.Errorf("max_tokens %d fora de 1024–32000", t.maxTokens)
	}

	body = strings.TrimSpace(body)
	if body == "" {
		return t, fmt.Errorf("prompt vazio")
	}
	t.system = body + "\n\n" + userContentIsolationRule
	return t, nil
}

// rejectsForcedToolChoice indica os modelos em que tool_choice "tool" devolve
// 400. Neles a chamada usa "auto" com strict: true, e o prompt manda emitir
// pela ferramenta; se o modelo responder sem ela, a chamada falha com
// "o modelo não emitiu a saída estruturada".
func rejectsForcedToolChoice(model string) bool {
	for _, p := range []string{
		"claude-opus-5-5", "claude-sonnet-5-5",
		"claude-fable-5-1", "claude-fable-5-2",
		"claude-mythos-5-1", "claude-mythos-5-2",
	} {
		if model == p || strings.HasPrefix(model, p+"-") || strings.HasPrefix(model, "anthropic."+p) {
			return true
		}
	}
	return false
}
