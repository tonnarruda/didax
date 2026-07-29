# PLANO TÉCNICO — Plano de Aula (backend)

Deriva de [spec.md](spec.md), [data-model.md](data-model.md) e [api.md](api.md).

---

## Arquitetura

Hexagonal (ports & adapters). A dependência aponta sempre para dentro: nenhum
tipo de MongoDB, HTTP ou SDK da Anthropic aparece em `domain` ou `app`.

```
                       ┌──────────────────────────────┐
   HTTP  ──────────────►  httpapi   (adaptador de entrada)
                       └───────────────┬──────────────┘
                                       ▼
                       ┌──────────────────────────────┐
                       │  app/lessonplan  (casos de uso)
                       │  orquestra, versiona, autoriza│
                       └───────┬──────────────┬───────┘
                               ▼              ▼
                       ┌───────────────┐  ┌──────────┐
                       │     ports     │  │  domain  │
                       │ (interfaces)  │  │ (regras) │
                       └───────┬───────┘  └──────────┘
                               ▼
        ┌──────────────────────┼──────────────────────┐
        ▼                      ▼                      ▼
  adapters/mongo         adapters/ai            adapters/analytics
  (Repository)      (PlanAI: claude | fake)        (Analytics)
```

`domain` é puro: sem I/O, sem `context.Context`, testável sem mocks. É onde
vivem as transições de estado (ST-01..ST-06), a matriz de permissões
(PM-01..PM-06) e as validações. `app` só orquestra.

### Estrutura de diretórios

```
backend/
├── cmd/api/main.go                    composição e bootstrap
├── internal/
│   ├── config/                        env → struct, com validação
│   ├── domain/lessonplan/             ← regras puras
│   │   ├── enums.go  plan.go  content.go  wizard.go
│   │   ├── version.go  permissions.go  query.go  errors.go
│   ├── ports/                         interfaces dos adaptadores
│   ├── app/lessonplan/                casos de uso + export
│   ├── adapters/
│   │   ├── mongo/                     Repository
│   │   ├── ai/                         claude.go (real) + fake.go
│   │   └── analytics/                  logger
│   ├── httpapi/                       router, auth, DTO, handlers, erros
│   └── pkg/sys/                        Clock, IDGen (injetáveis)
└── specs → ../specs                   rastreabilidade
```

---

## Decisões

### D1 — Sem framework HTTP

`net/http` com o roteamento por padrão do `ServeMux` do Go 1.22
(`"POST /v1/lesson-plans/{id}/publish"`). O módulo tem ~22 rotas e nenhuma
necessidade de middleware exótico; um framework seria dependência sem retorno.

### D2 — Driver oficial do MongoDB, sem ODM

`go.mongodb.org/mongo-driver`. O repositório traduz entre o documento BSON e o
tipo de domínio explicitamente, em vez de anotar o tipo de domínio com tags
`bson`. Assim a forma do documento pode mudar sem tocar no domínio, e o domínio
não carrega dependência de driver.

### D3 — Plano gravado antes do snapshot de versão

Ver [data-model.md § Concorrência](data-model.md#concorrência). A ordem é
escolhida para que a única falha parcial possível seja um **buraco** no
histórico — recuperável, com o plano atual ainda correto — em vez de uma
**entrada falsa**, que mostraria uma versão nunca adotada e travaria o escritor
concorrente no índice único.

### D4 — Lock otimista, não transação

`expected_version` no filtro do `updateOne`. Transações multi-documento exigem
replica set; um `mongod` avulso — que é o que o desenvolvedor roda localmente —
não as suporta. O lock resolve FR-18 sem esse custo.

### D5 — IA: porta com dois adaptadores

```go
type PlanAI interface {
    Generate(ctx, WizardInput) (Generated, error)
    Transform(ctx, TransformInput) (Transformed, error)
}
```

- **`ai.Claude`** — Claude Opus 5 (`claude-opus-5`) via SDK oficial
  `anthropic-sdk-go`. A saída estruturada usa **strict tool use**: uma
  ferramenta cujo `input_schema` é o esquema do plano, com `strict: true` e
  `tool_choice` forçado. O `tool_use.input` chega validado contra o esquema, o
  que dispensa parsing defensivo de JSON embutido em prosa.
  *Thinking* fica no padrão adaptativo do Opus 5 — desligá-lo tem o efeito
  conhecido de o modelo às vezes escrever a chamada de ferramenta como texto
  visível, que é exatamente a falha que queremos evitar aqui.
- **`ai.Fake`** — determinístico, sem rede. Padrão em teste e em
  `AI_PROVIDER=fake`. Faz os testes de caso de uso cobrirem FR-02, FR-31 e
  FR-32 sem chave de API e sem flakiness.

A porta é o ponto de injeção de falha: o fake sabe simular indisponibilidade
(TC-N01), timeout (TC-N02) e resposta sem BNCC (TC-N03).

### D6 — Contrato de `Transform`: conteúdo completo, não patch

`Transform` devolve o **`Content` inteiro** já transformado, não um conjunto de
alterações. Um patch obrigaria a validar e mesclar campo a campo o resultado do
modelo; o conteúdo completo é validado uma vez pelas mesmas regras da criação e
vira snapshot direto. O custo é enviar de volta seções não alteradas — aceitável
para um documento desse tamanho.

### D7 — Handoff sem IA

`generate_slides` e `generate_assessment` (FR-33) projetam dados que **já
existem** no plano para o formato de entrada do outro módulo. Isso é uma
transformação determinística, não geração — resolvida em código, sem chamada de
modelo, sem custo e sem possibilidade de falha externa.

### D8 — JWT HS256 verificado à mão

~40 linhas de `crypto/hmac` + `encoding/base64` em vez de uma biblioteca de JWT.
Só precisamos verificar HS256 com um segredo compartilhado; uma lib traria
suporte a algoritmos que não usamos (e cujo mau uso é fonte clássica de CVE,
como o `alg: none`). O verificador aceita **exclusivamente** HS256.

### D9 — Analytics que não falha a operação

`Analytics.Track` não retorna erro (FR-36). O adaptador de log escreve em
`slog`; um adaptador futuro (fila, Amplitude) engole e registra a própria falha.
Nenhum caso de uso pode falhar por telemetria.

### D10 — `Clock` e `IDGen` injetáveis

Ambos são portas. Testes usam um relógio fixo, o que torna determinísticos os
30 dias da lixeira (FR-25, AC-10) sem esperar nem manipular o relógio do
sistema.

---

## Estratégia de testes

| Camada | Tipo | Dependências | Cobre |
|---|---|---|---|
| `domain/lessonplan` | unitário puro | nenhuma | ST-*, PM-*, validações, diff |
| `app/lessonplan` | caso de uso | repositório em memória + `ai.Fake` + relógio fixo | FR-*, BR-*, AC-*, TC-N* |
| `adapters/mongo` | integração | `mongod` real | índices, lock otimista, filtros, purga |
| `httpapi` | contrato | serviço real sobre repositório em memória | rotas, códigos HTTP, forma do erro |

Os testes de integração do Mongo pulam com `t.Skip` quando `MONGO_URI` não está
definida, para que `go test ./...` passe numa máquina sem banco. O CI define a
variável e eles rodam.

---

## Configuração

| Variável | Padrão | Uso |
|---|---|---|
| `PORT` | `8080` | Porta HTTP |
| `MONGO_URI` | `mongodb://localhost:27017` | Conexão |
| `MONGO_DB` | `didax` | Banco |
| `AUTH_MODE` | `jwt` | `jwt` \| `dev` |
| `JWT_SECRET` | — | Obrigatório quando `AUTH_MODE=jwt` |
| `AI_PROVIDER` | `fake` | `claude` \| `fake` |
| `ANTHROPIC_API_KEY` | — | Obrigatório quando `AI_PROVIDER=claude` |
| `AI_MODEL` | `claude-opus-5` | Modelo |
| `AI_TIMEOUT` | `120s` | Timeout da geração |
| `TRASH_TTL` | `720h` | 30 dias (BR-07) |
| `PURGE_INTERVAL` | `1h` | Cadência do job de purga |

A config falha no boot se uma obrigatória estiver ausente — melhor não subir do
que subir e falhar na primeira requisição.

---

## Ordem de implementação

Cada passo compila e tem teste antes do próximo. Detalhamento em
[tasks.md](tasks.md).

1. Esqueleto: `go.mod`, config, `pkg/sys`
2. Domínio: enums, conteúdo, plano, wizard, versão, permissões, erros + testes
3. Portas
4. Serviço: CRUD, versionamento, ciclo de vida + repositório em memória + testes
5. Export e handoff + testes
6. Adaptador de IA: fake, depois Claude
7. Adaptador Mongo + índices + testes de integração
8. HTTP: auth, DTO, handlers, erros + testes de contrato
9. `main`, Makefile, docker-compose, README
10. Rastreabilidade fechada em [traceability.md](traceability.md)
