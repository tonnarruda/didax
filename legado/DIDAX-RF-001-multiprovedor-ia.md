# DIDAX — Arquitetura multi-provedor de IA

**ID:** DIDAX-RF-001
**Data:** 18/12/2026
**Status:** implementada (camada de provedor, roteamento e preços); um provedor integrado (Anthropic)
**Relacionado:** [DIDAX-BACKOFFICE-001](DIDAX-BACKOFFICE-001.md) §3.5 e §3.6

---

# 1. Objetivo

Permitir que o Didax use N provedores de IA sem tocar nas regras de cada funcionalidade. Isso inclui escolher, no backoffice, qual provedor e qual modelo atende cada funcionalidade, e manter o custo correto para qualquer provedor.

Fora do escopo, conforme o §3.5 do backoffice:
- roteamento inteligente;
- escolha automática do modelo mais barato;
- **fallback**: se o provedor escolhido falha, a funcionalidade falha;
- balanceamento de chamadas;
- comparação automática de qualidade.

# 2. Camadas

```text
Domínio (ports.PlanAI, QuestionAI, CorrectionAI, ChatAI…)
        │  sem mudança
        ▼
Motor de tarefas — backend/internal/adapters/ai (ai.Engine)
   prompts, esquemas, validação, novas tentativas, progresso, registro de uso
        │  só tipos neutros
        ▼
Contrato — backend/internal/adapters/ai/llm
   Request, Part (texto, imagem, PDF), Tool, Response, Usage,
   Provider, Batcher (opcional), Registry
        │
        ├── anthropicllm  (Anthropic: streaming, strict tool use, cache, Message Batches)
        └── …             (próximos provedores)
```

O motor não importa nenhum SDK de provedor; o SDK da Anthropic vive só em `anthropicllm`.

# 3. Contrato do provedor (`llm.Provider`)

```go
type Provider interface {
    ID() string
    Complete(ctx context.Context, req Request) (Response, error)
}
```

Obrigações de quem implementa:

| Tema | Regra |
|---|---|
| Saída estruturada | `Request.Tools` com `Choice: ChoiceForce` exige que o modelo chame `ChoiceTool` com JSON conforme o `Schema`. Se o modelo não aceita a obrigação, o provedor usa a escolha automática com uma chamada só. |
| Ordem dos campos | `Schema.Properties` pode chegar ordenado (`orderedSchema`). O provedor serializa sem reordenar. |
| Progresso | `OnToolJSON` recebe os pedaços do JSON durante o stream. Quem não faz stream chama uma vez com o JSON inteiro, ou não chama. |
| Mídia | `Part` de imagem e de PDF em base64. Quem não aceita PDF devolve erro claro. |
| Erros | Usar o vocabulário do domínio: `lessonplan.AIUnavailable` (rede, tempo, 5xx) e `lessonplan.AIInvalidOutput` (recusa, saída malformada). Truncamento leva `llm.ErrTruncated` e JSON quebrado leva `llm.ErrMalformedToolJSON`, porque o motor decide novas tentativas por eles. |
| Uso | `Response.Usage` com entrada, saída, cache lido e cache gravado. Em erro, devolver o que já chegou: chamada que falhou no meio também é cobrada. `Final=false` com `StreamedBytes` quando o stream cai. |
| Conversa | `Response.Continuation` guarda a resposta opaca do provedor, que o motor devolve na ida seguinte (chat com consulta à BNCC). |
| Fila de lote | Opcional (`llm.Batcher`). Sem ela, a correção discursiva por fila falha com "o provedor não tem fila de lote", e a correção na hora segue funcionando. |

# 4. Como somar um provedor

1. Criar um pacote em `backend/internal/adapters/ai/<provedor>llm` que implemente `llm.Provider` (e `llm.Batcher`, se houver fila).
2. Ler a credencial no `config` a partir de uma variável de ambiente própria. A chave nunca vai para o banco nem para o backoffice.
3. Registrar o provedor em `aiProviders` (`backend/cmd/api/main.go`) quando a credencial estiver preenchida.
4. Incluí-lo na lista do catálogo (`aiCatalogInfo`) com o nome da variável de ambiente.
5. No backoffice, em **IA › Preços dos modelos**, cadastrar os preços dos modelos dele. Só modelo com preço pode ser escolhido para uma funcionalidade.
6. Em **IA › Configuração de funcionalidades**, apontar as funcionalidades desejadas para ele.
7. Validar com chamadas reais autorizadas. O mock local imita só a Anthropic.

O motor e as tarefas não mudam.

# 5. Qual provedor e modelo cada funcionalidade usa

Ordem de precedência, da mais forte para a mais fraca:

1. **Rota do backoffice** (`ai_routes`): provedor e modelo da funcionalidade.
2. **Cabeçalho do prompt** (`model:` no arquivo do prompt).
3. **`AI_MODEL`**, no provedor padrão (`anthropic`).

Regras da rota:
- cada gravação é uma versão nova da tabela inteira, com trava de versão (409), motivo obrigatório e auditoria (`ia.rotas`);
- só aceita provedor configurado no servidor e modelo com preço vigente;
- o motor lê as rotas com cache de 30 s: a troca vale sem deploy.

# 6. Preços e custo

- **Cadastro:** o cadastro `model_prices` guarda o preço por provedor e modelo, em US$ por milhão de tokens: entrada, saída, cache lido, cache gravado e faixa opcional de prompt longo.
- **Vigência:** cada preço tem vigência (hoje ou depois), nunca é editado e é auditado (`ia.preco`).
- **Custo gravado na hora:** o custo de cada chamada é calculado e gravado no momento da chamada, pelo preço em vigor. Mudar um preço não recalcula o passado.
- **Primeira subida:** o cadastro nasce da tabela de lista do código (`domain/usage/pricing.go`) com vigência desde 2000-01-01. Dali em diante vale o cadastro. A tabela do código fica só como semente e para testes.
- **Fila de lote:** o provedor informa o desconto (`BatchPriceFactor`); na Anthropic, 0,5.
- **Registro de uso:** cada chamada registra o `provider` (`ai_call_log` e `ai_usage`). Os registros anteriores, sem o campo, são da Anthropic.

# 7. Testes

| O que | Onde |
|---|---|
| Protocolo Anthropic intacto (requisição, stream, recusa, truncamento, cache, lote) | `backend/internal/adapters/ai/*_test.go`, os testes HTTP de antes, sem mudança |
| Tarefa roteada vai ao provedor e modelo da rota; provedor desconhecido falha sem fallback; uso registra o provedor | `backend/internal/adapters/ai/provider_routes_test.go` |
| Rota salva no backoffice troca o provedor do motor, e o custo sai do cadastro | `backend/cmd/api/aiconfig_test.go` |
| Validações, trava de versão, permissão e auditoria de rotas e preços | `backend/internal/httpapi/backoffice_aiconfig_test.go` |
| Semente reproduz a tabela do código; preço vale por vigência | `backend/internal/domain/modelprice/modelprice_test.go` |

# 8. Pendências

- **Segundo provedor:** nenhum foi integrado ainda (decisão de 18/12/2026: escolher depois).
- **Esforço de raciocínio:** `Request.Effort` segue os valores da Anthropic (`low`, `medium`, `high`). O próximo provedor define como traduzir.
- **Mock local:** só imita a Anthropic. Validar outro provedor exige chamadas reais autorizadas.
