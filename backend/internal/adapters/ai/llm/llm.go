// Package llm é o contrato entre as tarefas de IA do Didax e os provedores
// (DIDAX-RF-001). As tarefas (prompts, esquemas, validação, novas tentativas)
// falam só com estes tipos; cada provedor traduz para o seu protocolo. Somar
// um provedor é implementar Provider (e, se houver fila barata, Batcher) e
// registrá-lo. Não há roteamento automático nem fallback (§3.5 do backoffice):
// qual provedor e modelo cada tarefa usa é configuração explícita.
package llm

import (
	"context"
	"encoding/json"
	"errors"
)

// Schema é o esquema JSON da saída estruturada de uma ferramenta.
// Properties costuma ser map[string]any (ou um objeto já ordenado);
// ExtraFields leva chaves além de properties/required (ex.: additionalProperties).
type Schema struct {
	Properties  any
	Required    []string
	ExtraFields map[string]any
}

// PartKind é o tipo de um pedaço da mensagem.
type PartKind int

const (
	PartText PartKind = iota
	PartImage
	PartPDF
)

// Part é um pedaço do conteúdo enviado ao modelo.
type Part struct {
	Kind PartKind
	Text string
	// MediaType e Data (base64) valem para imagem e PDF.
	MediaType string
	Data      string
	// Cache pede ao provedor para guardar o prefixo até aqui em cache, quando
	// ele oferece; quem não oferece ignora.
	Cache bool
}

// Text é um pedaço de texto.
func Text(s string) Part { return Part{Kind: PartText, Text: s} }

// CachedText é um texto que fecha um prefixo reaproveitável (cache de prompt).
func CachedText(s string) Part { return Part{Kind: PartText, Text: s, Cache: true} }

// Image é uma imagem em base64.
func Image(mediaType, base64Data string) Part {
	return Part{Kind: PartImage, MediaType: mediaType, Data: base64Data}
}

// PDF é um documento PDF em base64.
func PDF(base64Data string) Part {
	return Part{Kind: PartPDF, MediaType: "application/pdf", Data: base64Data}
}

// Role é quem fala na mensagem.
type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

// ToolResult é a resposta a uma chamada de ferramenta feita pelo modelo.
type ToolResult struct {
	CallID  string
	Content string
	IsError bool
}

// Message é uma mensagem da conversa.
type Message struct {
	Role        Role
	Parts       []Part
	ToolResults []ToolResult
	// Continuation é a resposta anterior do modelo, opaca, para devolvê-la
	// inteira na próxima ida (blocos de raciocínio incluídos). Só o provedor
	// que a gerou sabe lê-la.
	Continuation any
}

// User monta uma mensagem do usuário.
func User(parts ...Part) Message { return Message{Role: RoleUser, Parts: parts} }

// Tool é uma ferramenta que o modelo pode chamar; a saída estruturada é uma
// ferramenta com o esquema da resposta.
type Tool struct {
	Name        string
	Description string
	Schema      Schema
	// Strict pede que o provedor garanta a entrada conforme o esquema.
	Strict bool
	// EagerStreaming pede o JSON da ferramenta em pedaços, para o progresso
	// por item; o provedor pode deixar de validar o esquema nesse modo.
	EagerStreaming bool
}

// ChoiceMode diz se o modelo é obrigado a usar uma ferramenta.
type ChoiceMode int

const (
	// ChoiceAuto deixa o modelo escolher (pode responder em texto).
	ChoiceAuto ChoiceMode = iota
	// ChoiceForce obriga a ferramenta Request.ChoiceTool. O provedor cujo
	// modelo não aceita a obrigação usa a escolha automática com uma chamada só.
	ChoiceForce
)

// Request é uma ida ao modelo.
type Request struct {
	Model     string
	System    string
	Effort    string
	MaxTokens int64
	Messages  []Message
	Tools     []Tool
	Choice    ChoiceMode
	// ChoiceTool é a ferramenta obrigatória em ChoiceForce.
	ChoiceTool string
	// OnToolJSON recebe cada pedaço do JSON das ferramentas durante o stream
	// (progresso na tela). Opcional.
	OnToolJSON func(partial string)
}

// StopReason é por que o modelo parou.
type StopReason string

const (
	StopEnd       StopReason = "end"
	StopToolUse   StopReason = "tool_use"
	StopMaxTokens StopReason = "max_tokens"
	StopRefusal   StopReason = "refusal"
	StopOther     StopReason = "other"
)

// ToolCall é uma chamada de ferramenta feita pelo modelo.
type ToolCall struct {
	ID    string
	Name  string
	Input json.RawMessage
}

// Usage é o consumo informado pelo provedor.
type Usage struct {
	Input      int64 // entrada sem cache
	Output     int64
	CacheRead  int64
	CacheWrite int64
}

// Response é o que voltou do modelo. Volta preenchida até onde chegou mesmo
// com erro: a chamada que falhou no meio já foi cobrada.
type Response struct {
	Model      string
	StopReason StopReason
	// RawStopReason é o motivo como o provedor escreveu (para log).
	RawStopReason string
	// RefusalCategory é a política que motivou a recusa (ex.: "cyber",
	// "general_harms"), quando o provedor informa. Vazio fora da recusa.
	RefusalCategory string
	Text            string
	ToolCalls       []ToolCall
	Usage           Usage
	// Final indica que o uso é o definitivo. Sem ele (stream cortado),
	// StreamedBytes é a base para estimar a saída cobrada.
	Final         bool
	StreamedBytes int
	// Continuation é esta resposta, opaca, para a próxima ida da conversa.
	Continuation any
}

// Tool devolve a entrada da ferramenta name, se o modelo a chamou.
func (r Response) Tool(name string) (json.RawMessage, bool) {
	for _, tc := range r.ToolCalls {
		if tc.Name == name {
			return tc.Input, true
		}
	}
	return nil, false
}

// Provider fala com um provedor de IA.
type Provider interface {
	// ID é o identificador estável do provedor (ex.: "anthropic").
	ID() string
	// Complete faz uma ida ao modelo. Erros já vêm no vocabulário do domínio
	// (indisponível, saída inválida); ErrTruncated e ErrMalformedToolJSON
	// marcam os casos que as tarefas tratam de forma própria.
	Complete(ctx context.Context, req Request) (Response, error)
}

// BatchItem é uma requisição da fila de lote.
type BatchItem struct {
	CustomID string
	Request  Request
}

// BatchResult é o resultado de um item da fila.
type BatchResult struct {
	Response Response
	Err      error
}

// Batcher é a fila de lote (mais barata, sem resposta na hora). Opcional.
type Batcher interface {
	SubmitBatch(ctx context.Context, items []BatchItem) (string, error)
	BatchEnded(ctx context.Context, batchID string) (bool, error)
	BatchResults(ctx context.Context, batchID string) (map[string]BatchResult, error)
	// BatchPriceFactor é a fração do preço normal cobrada na fila (ex.: 0,5).
	BatchPriceFactor() float64
}

// ErrTruncated marca a resposta cortada pelo limite de tokens. Não ganha nova
// tentativa: o mesmo pedido seria cortado de novo.
var ErrTruncated = errors.New("stop_reason max_tokens")

// ErrRefused marca a recusa dos classificadores do provedor. Como a recusa
// não é determinística, a tarefa pode repetir o pedido uma vez.
var ErrRefused = errors.New("stop_reason refusal")

// ErrMalformedToolJSON marca o JSON de ferramenta que não pôde ser montado no
// fim do stream.
var ErrMalformedToolJSON = errors.New("json da ferramenta malformado")

// Registry guarda os provedores configurados, por ID.
type Registry struct {
	providers map[string]Provider
	order     []string
}

// NewRegistry monta o registro.
func NewRegistry(ps ...Provider) *Registry {
	r := &Registry{providers: map[string]Provider{}}
	for _, p := range ps {
		r.Add(p)
	}
	return r
}

// Add registra (ou troca) um provedor.
func (r *Registry) Add(p Provider) {
	if _, ok := r.providers[p.ID()]; !ok {
		r.order = append(r.order, p.ID())
	}
	r.providers[p.ID()] = p
}

// Get devolve o provedor pelo ID.
func (r *Registry) Get(id string) (Provider, bool) {
	p, ok := r.providers[id]
	return p, ok
}

// IDs lista os provedores na ordem em que foram registrados.
func (r *Registry) IDs() []string { return append([]string(nil), r.order...) }
