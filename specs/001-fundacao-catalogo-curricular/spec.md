# SPEC-001 — Fundação da plataforma e Catálogo Curricular

- **Fonte:** [prd/prd.md](../../prd/prd.md) (PRD v3.0)
- **Requisitos do PRD cobertos:** RF-GW-01 (parcial), RF-SH-01, RF-SH-02, RF-CU-01..RF-CU-06, DO-01, DO-02, DO-03 (lado do catálogo)
- **Escopo:** `backend/shared`, `backend/gateway`, `backend/services/curriculum`, `backend/cmd/api`, `backend/archtest`
- **Fora de escopo:** identity (login real, JWT), school, billing, pedagogical-ai, frontend, backoffice web, e2e
- **Stack:** Go 1.25+ (mínimo exigido pelo driver), MongoDB 7, `go.mongodb.org/mongo-driver/v2` v2.11, roteamento com `net/http` (`ServeMux` com padrões de método)
- **Status:** Implementada em 2026-12-15 (T-00..T-14 e T-16), exceto a T-15 (CI), adiada por custo. Rastreabilidade em [traceability.md](traceability.md). Decisões D-01, D-02, D-04, D-05 aceitas; D-07 revista e D-08 aceita no mesmo dia.

Cada requisito tem um ID estável. Código e testes citam esses IDs no nome do teste ou num comentário
(`// SPEC-001 BR-07`). A rastreabilidade está em [traceability.md](traceability.md).

---

## 1. Por que esta spec vem primeiro

O catálogo curricular é a raiz do grafo de dependências do PRD: `school-service` valida turma e
disciplinas contra ele (RF-SC-03, RF-SC-05) e `pedagogical-ai-service` filtra BNCC por ele (RF-AI-02).
Ele não depende de nenhum outro serviço. A fundação (`shared`, `gateway`, teste de fronteiras) é
pré-requisito de todos os serviços e só se prova útil com pelo menos um serviço real em cima.

Ordem prevista das próximas specs: SPEC-002 identity + autenticação real no gateway; SPEC-003 school +
billing + evento `SchoolCreated`; SPEC-004 pedagogical-ai; SPEC-005 frontend/backoffice; SPEC-006 e2e; SPEC-007 ciclo de vida do plano de aula (bloco B da SPEC-004).

---

## 2. Glossário

| Termo | Definição |
|---|---|
| **Serviço** | Pasta `backend/services/<nome>`. Dono exclusivo das collections com seu prefixo. |
| **Client** | Pacote `backend/services/<nome>/api`. Única superfície que outro serviço pode importar. |
| **Módulo** | Pacote raiz `backend/services/<nome>`. Monta o serviço (store, casos de uso, rotas, client). Só `cmd/api` o importa. |
| **Série** | Registro de `curr_grade_levels` (ex.: `EF2_06` = 6º ano). |
| **Disciplina padrão** | Registro de `curr_subjects` (ex.: `MAT`). |
| **Matriz** | Registro de `curr_grade_subjects`: a disciplina X é ofertada na série Y. |
| **Alvo BNCC** | Par `(gradeLevelId, subjectId)` a que uma habilidade BNCC se aplica. Uma habilidade tem 1..N alvos. |

---

## 3. Arquitetura

### 3.1 Layout

```
backend/
  go.mod                         módulo único (monólito modular)
  cmd/api/main.go                composição: config → mongo → módulos → gateway → HTTP
  gateway/                       roteador, middlewares, autenticação (porta), envelope de erro
  shared/
    errs/                        tipos de erro de domínio (Kind)
    events/                      EventBus tipado em memória
    mongox/                      conexão, criação de índices, tradução de erro do driver
    reqctx/                      RequestContext
    httpx/                       decode/encode JSON, escrita do envelope de erro
    sys/                         Clock e IDGen injetáveis
  services/curriculum/
    module.go                    package curriculum: New(deps) *Module; Routes(); Client()
    api/client.go                interface CurriculumClient + DTOs (sem tipos de internal/)
    internal/domain/             entidades, validações, mapeamento BNCC → alvos
    internal/store/              repositório Mongo (só collections curr_*)
    internal/app/                casos de uso
    internal/httpapi/            handlers públicos e de backoffice
    internal/seed/               seed idempotente + data/*.json via go:embed
  config/                        leitura e validação do ambiente (§6, BR-10)
  archtest/                      teste de fronteiras (DO-01)
  docker-compose.yml             MongoDB local em 127.0.0.1:27028
  Makefile
```

### 3.2 Regras de fronteira

| ID | Regra | Como é garantida |
|---|---|---|
| **AR-01** | Código em `services/A/**` não importa nada de `services/B/**`, exceto `services/B/api`. | `internal/` bloqueia no compilador; `archtest` bloqueia o pacote raiz `services/B`. |
| **AR-02** | `shared/**` não importa `services/**` nem `gateway/**`. | `archtest` |
| **AR-03** | `gateway/**` não importa `services/**`. Os módulos chegam ao gateway como `gateway.Module` (interface com `Mount(mux)`). | `archtest` |
| **AR-04** | `services/<x>/api` importa só a biblioteca padrão e `shared/**`. | `archtest` |
| **AR-05** | Pacotes de `services/<x>` só citam literais de collection com o próprio prefixo (`curr_`, `id_`, `sch_`, `bill_`, `ai_`). | `archtest` varre literais string que casam `^(id|curr|sch|bill|ai)_[a-z_]+$`. |
| **AR-06** | Só `cmd/api` importa o pacote raiz `services/<x>`. | `archtest` |

O `archtest` tem teste de falsificação: um grafo de imports sintético que viola cada regra precisa
falhar (T-03).

Cada import proibido gera **uma** violação, da primeira regra que casar na ordem AR-02, AR-03, AR-01, AR-04,
AR-06 (ex.: `services/school/x → services/curriculum` é AR-01, não AR-01 + AR-06). Imports e literais de
arquivos `_test.go` também são verificados.

---

## 4. Infraestrutura transversal

### 4.1 Erros (RF-SH-01)

`shared/errs` define `Kind` e o gateway traduz para HTTP. Nenhum handler escreve status de erro à mão.

| `Kind` | HTTP | `error.code` | Origem típica |
|---|---|---|---|
| `Invalid` | 422 | `UNPROCESSABLE` | Validação de domínio, campo inválido, ID mal formado |
| `BadRequest` | 400 | `BAD_REQUEST` | JSON mal formado, corpo ausente |
| `Unauthenticated` | 401 | `UNAUTHENTICATED` | Sem credencial ou credencial inválida |
| `Forbidden` | 403 | `FORBIDDEN` | Papel sem permissão |
| `NotFound` | 404 | `NOT_FOUND` | Inexistente **ou** de outro tenant |
| `Conflict` | 409 | `CONFLICT` | Erro `11000` do Mongo, unicidade de domínio |
| `PaymentRequired` | 402 | `PAYMENT_REQUIRED` | Reservado para SPEC-004 |
| `RateLimited` | 429 | `RATE_LIMITED` | Tentativas demais; envia `Retry-After` em segundos, arredondado para cima (SPEC-002 BR-23) |
| qualquer outro | 500 | `INTERNAL` | Mensagem genérica; detalhe só no log |

| ID | Regra |
|---|---|
| **BR-01** | Envelope único: `{"error":{"code":"...","message":"...","details":[{"field":"...","reason":"..."}]}}`. `details` é omitido quando vazio. |
| **BR-02** | `mongox.Translate(err)` converte `mongo.IsDuplicateKeyError` em `Conflict` e `mongo.ErrNoDocuments` em `NotFound`. Todo repositório passa os erros do driver por ela. |
| **BR-03** | Erro 500 nunca expõe mensagem do driver, stack ou nome de collection na resposta. |
| **BR-04** | Pânico em handler vira 500 com o envelope de BR-01 e é logado com `request_id`. |

### 4.2 EventBus (RF-SH-02)

```go
type Envelope[P any] struct {
    EventID    string    `json:"eventId"`
    Type       string    `json:"type"`
    OccurredAt time.Time `json:"occurredAt"`
    Payload    P         `json:"payload"`
}
type Bus interface {
    Publish(ctx context.Context, eventType string, eventID string, payload any) error
    Subscribe(eventType, subscriber string, h Handler) // subscriber: nome estável, ex. "billing.provision-trial"
}
```

| ID | Regra |
|---|---|
| **BR-05** | Entrega síncrona, na goroutine do `Publish`, a todos os assinantes do tipo, na ordem de inscrição. |
| **BR-06** | Falha de um assinante não impede os demais. `Publish` devolve `errors.Join` das falhas e loga cada uma com `eventId` e `subscriber`. |
| **BR-07** | Idempotência por `(tipo, subscriber, eventId)` (o tipo entra porque a BR-08 permite o mesmo nome de assinante em tipos diferentes): o mesmo evento publicado duas vezes chega uma vez a cada assinante que já o processou com sucesso. Um assinante que falhou recebe de novo numa republicação. |
| **BR-08** | `Subscribe` duplicado com o mesmo `subscriber` para o mesmo tipo entra em pânico no boot (erro de composição). |

Limitação conhecida, aceita nesta fase: o bus em memória não sobrevive a reinício. Evento publicado e não
entregue por queda do processo se perde. A SPEC-003 decide se precisa de outbox antes do piloto.

**Restrição (2026-12-15):** a mensageria não usa serviço de terceiros (broker, fila gerenciada) por enquanto.
Se for preciso durabilidade, a saída é um outbox numa collection do próprio serviço publicador no MongoDB,
consumido pelo processo da API.

### 4.3 RequestContext e autenticação (RF-GW-01, parcial)

```go
type RequestContext struct {
    UserID          string
    ActiveSchoolID  string // vazio fora de /schools/current/* e /ai/*
    Role            string // PLATFORM_ADMIN | SCHOOL_ADMIN | COORDINATOR | TEACHER | ""
    IsPlatformAdmin bool
    RequestID       string
}
```

O gateway define a porta `Authenticator.Authenticate(*http.Request) (reqctx.RequestContext, error)`.
Esta spec entrega só `DevHeaderAuthenticator`; a SPEC-002 entrega a implementação com token do identity.

| ID | Regra |
|---|---|
| **BR-09** | `DevHeaderAuthenticator` lê `X-Dev-User-Id` (obrigatório), `X-Dev-Platform-Admin` (`true`/`false`), `X-Dev-Role`, `X-Dev-School-Id`. Sem `X-Dev-User-Id` → 401. |
| **BR-10** | A API recusa subir com `AUTH_MODE=dev` quando `ENV` não é `local` nem `test`. Mensagem de boot explícita; código de saída ≠ 0. |
| **BR-11** | Rotas públicas (sem autenticação): só `GET /api/v1/healthz`. Todo o resto passa pelo `Authenticator`. |
| **BR-12** | Rotas `/api/v1/backoffice/**` exigem `IsPlatformAdmin=true`; caso contrário 403. |
| **BR-13** | Todo request recebe `X-Request-Id` (gerado se ausente), devolvido na resposta e presente em todo log do request. |

### 4.4 Mongo

| ID | Regra |
|---|---|
| **BR-14** | Uma conexão (`*mongo.Client`) criada em `cmd/api` e entregue a cada módulo como `*mongo.Database`. Nenhum módulo abre conexão própria. |
| **BR-15** | Cada módulo expõe `EnsureIndexes(ctx)`. O boot chama todos com prazo próprio (`MONGO_INDEX_TIMEOUT`, padrão 60s) e falha se algum falhar. |
| **BR-16** | A collection legada `bncc_skills` (e qualquer outra sem prefixo de serviço) nunca é lida, escrita, renomeada nem apagada por esta spec. |

---

## 5. Catálogo curricular

### 5.1 Modelo de dados

| Collection | Campos | Índices |
|---|---|---|
| `curr_grade_levels` | `_id ObjectID, code, name, educationStage (EI\|EF1\|EF2\|EM), ageGroup (só EI: 01\|02\|03), sortOrder int, isActive bool, createdAt, updatedAt` | `{code:1}` unique; `{isActive:1, sortOrder:1}` |
| `curr_subjects` | `_id, code, name, isActive, createdAt, updatedAt` | `{code:1}` unique; `{isActive:1, name:1}` |
| `curr_grade_subjects` | `_id, gradeLevelId, subjectId, isMandatory bool, weeklyLessonsDefault int, isActive bool, createdAt, updatedAt` | `{gradeLevelId:1, subjectId:1}` unique; `{gradeLevelId:1}` |
| `curr_bncc_skills` | `_id, code, stage (EI\|EF\|EM), bnccComponent, ageGroup (só EI), description, targets: [{gradeLevelId, subjectId}], isActive, createdAt, updatedAt` | `{code:1}` unique; `{"targets.gradeLevelId":1, "targets.subjectId":1}` |

Diferenças em relação ao PRD §4, com motivo na §9: `isActive` em `curr_grade_subjects` (D-03) e
`targets[]` no lugar de `gradeLevelId`/`subjectId` escalares em `curr_bncc_skills` (D-01).

### 5.2 Requisitos funcionais

| ID | Requisito | PRD |
|---|---|---|
| **FR-01** | Séries: `code` ∈ {`EI_BER`, `EI_MAT1`, `EI_MAT2`, `EI_INF4`, `EI_INF5`, `EF1_01`..`EF1_05`, `EF2_06`..`EF2_09`, `EM_01`..`EM_03`} (17), `name` não vazio (≤ 80), `educationStage` coerente com o prefixo do código, `sortOrder` ≥ 0. Código fora da lista → 422. Nas séries de EI, `ageGroup` sai do código e não é editável: `EI_BER→01`, `EI_MAT1`/`EI_MAT2→02`, `EI_INF4`/`EI_INF5→03` (D-07, D-08). | RF-CU-01 |
| **FR-02** | Disciplinas: `code` ∈ {`MAT`,`POR`,`CIE`,`HIS`,`GEO`,`ING`,`ART`,`EDF`,`BIO`,`FIS`,`QUI`,`FIL`,`SOC`,`ER`,`EI`} (15), `name` não vazio (≤ 80). Código fora da lista → 422. `ER` = Ensino Religioso; `EI` = Educação Infantil, disciplina única da etapa (D-07, D-08). | RF-CU-02 |
| **FR-03** | Matriz: par `(série, disciplina)` único; `weeklyLessonsDefault` entre 0 e 20; `isMandatory` booleano. | RF-CU-03 |
| **FR-04** | Habilidade BNCC: `code` único, `description` não vazia, `targets` com ao menos 1 par válido. | RF-CU-04 |
| **FR-05** | Nenhuma rota, client ou comando remove documento de `curr_*`. Inativar é `isActive:false`. Não existe rota `DELETE` no catálogo. | RF-CU-05 |
| **FR-06** | Os `code` de série e disciplina são imutáveis: o upsert do backoffice identifica o registro pelo código da URL e nunca o altera. | RF-CU-01/02 |

### 5.3 Seed (DO-02)

| ID | Regra |
|---|---|
| **BR-17** | Dados embutidos em `internal/seed/data/` via `go:embed`: `grade_levels.json`, `subjects.json`, `matrix.json`, `bncc.json` (este recuperado de `git show d0d46d2:backend/data/bncc.json`). |
| **BR-18** | O seed só insere o que falta: `updateOne` por `code` (ou par na matriz) com `$setOnInsert` em todos os campos e `upsert:true`. Registro existente não é alterado, para não desfazer inativação feita no backoffice. |
| **BR-19** | Roda no boot quando `SEED_CURRICULUM=true` (padrão `true`) e também por `go run ./cmd/api -seed-only`. Rodar N vezes deixa as contagens iguais às de 1 vez. |
| **BR-20** | Mapeamento BNCC → alvos (D-01, D-02, D-07): componente EF `LP→POR, MA→MAT, CI→CIE, HI→HIS, GE→GEO, LI→ING, AR→ART, EF→EDF, ER→ER`; anos pelo campo `years` (`15` = 1º ao 5º, `69` = 6º ao 9º etc.). EM (`EM13…`) vale para `EM_01..EM_03`, área `LGG→POR,ING,ART,EDF`, `MAT→MAT`, `CNT→BIO,FIS,QUI`, `CHS→HIS,GEO,FIL,SOC`, `LP→POR`. EI (`EI…`) vale para as 5 séries de EI com a disciplina `EI`, e guarda o `ageGroup` do código (`EI03CG01` → `03`). Alvos são o produto cartesiano séries × disciplinas. |
| **BR-21** | Nenhuma habilidade fica fora: resultado esperado **1.580** (93 EI + 1.304 EF, das quais 63 de ER, + 183 EM), **606** com mais de um alvo, **3.707** alvos ao todo. Dado fora do mapeamento é erro (BR-22), nunca descarte. |
| **BR-22** | Habilidade cujo alvo aponta para série ou disciplina ausente do seed aborta o seed com erro que nomeia o código BNCC (integridade, não silêncio). |

### 5.4 API REST

Todas exigem autenticação (BR-11). Respostas usam `id` (hex do ObjectID) e camelCase. Listas vêm em `{"items": [...]}` (lista vazia é `[]`, nunca `null`), para admitir paginação sem quebrar clientes. Nos `PUT` do backoffice, **todo campo do corpo é obrigatório** (ausente → 422 `required`): um `PUT` sem `isActive` não pode desativar o registro em silêncio. Campo desconhecido → 422 `unknown_field`.

| Método e rota | Quem | Comportamento |
|---|---|---|
| `GET /api/v1/curriculum/grade-levels` | autenticado | Séries ativas por `sortOrder` asc. |
| `GET /api/v1/curriculum/grade-levels/{gradeLevelId}/subjects` | autenticado | Disciplinas ativas com entrada de matriz ativa para a série, por `name` asc, com `isMandatory` e `weeklyLessonsDefault`. Série inexistente ou inativa → 404. ID mal formado → 422. |
| `GET /api/v1/curriculum/bncc-skills?gradeLevelId=&subjectId=` | autenticado | `gradeLevelId` obrigatório (ausente → 422); `subjectId` opcional. Habilidades ativas com um alvo que case **o mesmo par** (`$elemMatch`), por `code` asc. Em série de EI, as do `ageGroup` da série vêm primeiro, cada parte por `code` asc (comportamento do sistema anterior). Série inexistente → 404. |
| `PUT /api/v1/backoffice/curriculum/grade-levels/{code}` | platform admin | Body `{name, educationStage, sortOrder, isActive}`. Cria (201) ou atualiza (200). |
| `PUT /api/v1/backoffice/curriculum/subjects/{code}` | platform admin | Body `{name, isActive}`. 201 ou 200. |
| `PUT /api/v1/backoffice/curriculum/matrix` | platform admin | Body `{gradeLevelCode, subjectCode, isMandatory, weeklyLessonsDefault, isActive}`. Série ou disciplina inexistente → 422 com `details` nomeando o campo. 201 ou 200. |
| `GET /api/v1/healthz` | público | `{"status":"ok"}` quando o `Ping` do Mongo responde em até 2s; senão 503. |

### 5.5 `CurriculumClient` (RF-CU-06)

Interface em `services/curriculum/api`, com DTOs próprios. Usa as mesmas regras de "ativo" da API REST.

| Método | Retorno | Regras |
|---|---|---|
| `GetActiveGradeLevelByID(ctx, id)` | `GradeLevel` | Inexistente ou inativa → `errs.NotFound`. |
| `ListSubjectsByGradeLevel(ctx, gradeLevelID)` | `[]GradeSubject` | Igual à rota REST equivalente. |
| `ValidateGradeAndSubjects(ctx, gradeLevelID, subjectIDs)` | `Validation{Valid bool; Invalid []InvalidSubject{SubjectID, Reason}}` | `Reason` ∈ `NOT_FOUND`, `INACTIVE`, `NOT_IN_MATRIX`. Série inexistente/inativa → `errs.Invalid` (o consumidor devolve 422, DO-03). Lista vazia → válido. IDs duplicados avaliados uma vez. |
| `GetSubjectsByIDs(ctx, ids)` | `map[string]Subject` | Inclui inativos (enriquecimento histórico). ID ausente simplesmente não aparece. Máx. 500 IDs por chamada, senão `errs.Invalid`. |
| `GetGradeLevelsByIDs(ctx, ids)` | `map[string]GradeLevel` | Idem. |
| `ListBnccSkills(ctx, gradeLevelID, subjectID)` | `[]BnccSkill` | Mesma regra da rota REST; usado pela SPEC-004 (RF-AI-02 passo 3). |

---

## 6. Configuração

| Variável | Padrão | Uso |
|---|---|---|
| `ENV` | — | Obrigatória: `local` \| `test` \| `production`. Sem padrão para que um deploy sem `ENV` não suba com `AUTH_MODE=dev` (desvio da proposta inicial, que previa `local`). |
| `PORT` | `8090` | Porta HTTP (8080 costuma estar ocupada nesta máquina) |
| `MONGO_URI` | — | Obrigatória; sem ela o boot falha |
| `MONGO_DB` | `didax` | Local: banco `didax` num Mongo novo (volume recriado em 2026-12-15). Produção: ver D-04. |
| `MONGO_INDEX_TIMEOUT` | `60s` | BR-15 |
| `MONGO_LOCAL_PORT` | `27028` | Trava de banco local: com `ENV=local`, `MONGO_URI` só pode apontar para `localhost`/`127.0.0.1`/`::1` nesta porta (sem `mongodb+srv://`). Evita gravar no Mongo da Educbank (27017) ou no Atlas por engano. |
| `AUTH_MODE` | `dev` | Só `dev` nesta spec (BR-10) |
| `SEED_CURRICULUM` | `true` | BR-19 |
| `LOG_LEVEL` | `info` | `slog` em JSON |

A API lê também o arquivo `-env-file` (padrão `.env` no diretório de execução) para as variáveis ausentes ou vazias no ambiente: **o ambiente vence o arquivo**. O conteúdo nunca é impresso; linha mal formada é erro citando só o número da linha.

---

## 7. Critérios de aceite

Cada AC vira ao menos um teste automatizado. "Integração" = contra Mongo real (`MONGO_TEST_URI`).

| ID | Cenário | Esperado | Tipo |
|---|---|---|---|
| **AC-01** | Banco vazio, seed roda 3 vezes | 17 séries, 15 disciplinas, matriz da D-05, 1.580 habilidades; contagens idênticas após a 1ª e a 3ª execução | integração |
| **AC-02** | Backoffice inativa `ING`, seed roda de novo | `ING` continua `isActive:false` | integração |
| **AC-03** | `GET /grade-levels` | 17 itens em `EI_BER … EI_INF5, EF1_01 … EM_03`, nenhum inativo | integração |
| **AC-04** | `GET /bncc-skills?gradeLevelId=<EF2_07>&subjectId=<POR>` | Contém `EF07LP01`, `EF67LP01`, `EF69LP01`; não contém `EF06LP01` nem `EF07MA01` | integração |
| **AC-05** | `GET /bncc-skills?gradeLevelId=<EM_02>&subjectId=<FIS>` | Contém `EM13CNT101`; não contém `EM13CHS101` | integração |
| **AC-06** | `ValidateGradeAndSubjects(EF1_03, [MAT, FIS, <inexistente>, <ING inativa>])` | `Valid=false`; `FIS→NOT_IN_MATRIX`, inexistente→`NOT_FOUND`, `ING→INACTIVE`; `MAT` fora de `Invalid` | integração |
| **AC-07** | `PUT /backoffice/curriculum/subjects/MAT` sem `X-Dev-Platform-Admin:true` | 403, envelope BR-01 | unidade (HTTP) |
| **AC-08** | `PUT /backoffice/curriculum/subjects/XYZ` como admin | 422, `details[0].field = "code"` | unidade (HTTP) |
| **AC-09** | Documento com `code` repetido gravado direto em `curr_grade_levels`, `curr_subjects` ou `curr_bncc_skills`; 20 upserts simultâneos do mesmo código novo | Índice único recusa e `mongox.Translate` devolve `errs.Conflict` (→ 409 no handler); os upserts deixam 1 documento. O repositório não tem caminho de inserção sem upsert, então a garantia testada é o índice. | integração |
| **AC-10** | Qualquer rota exceto healthz sem `X-Dev-User-Id` | 401 | unidade (HTTP) |
| **AC-11** | Boot com `ENV=production AUTH_MODE=dev` | Processo sai com código ≠ 0 e mensagem citando BR-10 | unidade |
| **AC-12** | Handler que entra em pânico | 500, corpo sem stack, `X-Request-Id` presente | unidade (HTTP) |
| **AC-13** | EventBus: 2 assinantes, o 1º falha; publicar o mesmo `eventId` 2 vezes | 2º assinante executa 1 vez; 1º executa 2 vezes; `Publish` devolve erro nas duas | unidade |
| **AC-14** | `go test ./archtest/...` com o código real | Passa | unidade |
| **AC-15** | Rotas registradas | Nenhum `DELETE` sob `/api/v1/curriculum` nem `/api/v1/backoffice/curriculum` | unidade (HTTP) |
| **AC-16** | Seed contra banco que já tem a collection legada `bncc_skills` com 1 documento | `bncc_skills` intacta (mesma contagem e mesmo documento) | integração |
| **AC-17 (falsificação)** | Grafo sintético em que `services/school/x` importa `services/curriculum` (raiz) e `shared/y` importa `gateway` | `archtest` reporta exatamente as 2 violações (AR-01, AR-02) | unidade |
| **AC-18** | `GET /bncc-skills?gradeLevelId=<EI_INF5>&subjectId=<EI>` | 93 itens; os 32 primeiros são `EI03…` em ordem de código, depois os demais | integração |
| **AC-19** | `GET /bncc-skills?gradeLevelId=<EF2_07>&subjectId=<ER>` | Contém `EF07ER01`; não contém `EF06ER01` | integração |

---

## 8. Requisitos não funcionais

| ID | Requisito |
|---|---|
| **NF-01** | `go vet ./...` e `gofmt -l` limpos. |
| **NF-02** | Cobertura ≥ 80% em `services/curriculum/internal/domain` e `shared/**`. |
| **NF-03** | `GET /bncc-skills` responde em < 100 ms p95 local com o catálogo completo (o índice multikey cobre a query). A consulta fixa o índice dos alvos com `hint` (sem ele, o planejador pode preferir `code_1` para evitar a ordenação e percorrer o índice inteiro). Verificado com `explain`: `IXSCAN` no índice dos alvos, sem `COLLSCAN`. |
| **NF-04** | Testes de integração são pulados (com `t.Skip` explícito) quando `MONGO_TEST_URI` não existe; `make test-integration` sobe o Mongo e os roda. |

---

## 9. Decisões e desvios do PRD

| ID | Decisão | Motivo | Status |
|---|---|---|---|
| **D-01** | `curr_bncc_skills.targets[]` em vez de `gradeLevelId`/`subjectId` escalares. | Das 1.580 habilidades, **606 (38%)** valem para mais de uma série ou disciplina: 330 do EF são faixas (`EF15`, `EF35`, `EF67`, `EF69`, `EF89`, `EF12`), as 183 do EM são por área e para os 3 anos e as 93 de EI valem para as 5 séries da etapa (números revistos com a D-07; eram 513 de 1.424). O modelo do PRD obrigaria duplicar o `code`, que é `unique`. Pares num único array evitam o erro "cannot index parallel arrays" do Mongo e permitem `$elemMatch` no índice. | Aceita 2026-12-15 |
| **D-02** | EM mapeado por área (`CNT→BIO,FIS,QUI` etc.). | A BNCC do EM não tem habilidade por disciplina; sem o mapeamento, BIO/FIS/QUI/FIL/SOC não teriam nenhuma habilidade. | Aceita 2026-12-15 |
| **D-03** | `isActive` em `curr_grade_subjects`. | RF-CU-05 proíbe exclusão física; sem o campo não há como tirar disciplina da matriz. | Adotada |
| **D-04** | Nada do sistema antigo é migrado nesta spec. Banco padrão `didax` (revisto em 2026-12-15; antes `didax_v3`): localmente é um Mongo novo e vazio. **Em produção, o banco `didax` do Atlas é o do sistema antigo**: apontar a API nova para ele mistura as collections novas com as antigas (inclusive 9 antigas com prefixo `ai_`). Qual banco de produção usar é decisão da hora do deploy. | Os nomes de collection mudam (prefixos) e o modelo muda. Migração de dados de escolas reais, se houver, é spec própria. | Aceita 2026-12-15; banco de produção pendente |
| **D-05** | Matriz padrão inicial: EF1 = POR, MAT, CIE, HIS, GEO, ART, EDF (obrigatórias) + ING (opcional); EF2 = as 8, todas obrigatórias; EM = POR, MAT, BIO, FIS, QUI, HIS, GEO, FIL, SOC, ING, ART, EDF; `ER` opcional em EF1 e EF2 (1 aula); `EI` obrigatória nas 5 séries de EI com `weeklyLessonsDefault` 0 (a etapa não se organiza em aulas semanais). `weeklyLessonsDefault` em `matrix.json` com valores provisórios. | O PRD não define a matriz. Os números de aulas semanais são palpite e precisam de validação de quem cuida do conteúdo. | Aceita 2026-12-15 (números de aulas seguem provisórios) |
| **D-06** | Prefixo de rotas passa de `/v1` (legado) para `/api/v1` (PRD). | Segue o PRD. Consequência: `render.yaml` (`healthCheckPath`) e o rewrite da Vercel precisam mudar antes de qualquer deploy. | Adotada |
| **D-07** | Revista em 2026-12-15. Ensino Religioso volta como disciplina `ER` do EF, opcional na matriz. Educação Infantil entra com as 5 séries do sistema anterior (`EI_BER` Berçário, `EI_MAT1` Maternal I, `EI_MAT2` Maternal II, `EI_INF4` Infantil 4, `EI_INF5` Infantil 5), cada uma com o grupo etário da BNCC, e uma disciplina única `EI`: os 93 objetivos valem para todas as séries da etapa, e o grupo etário da série ordena a consulta. | A versão inicial descartava as duas etapas, o que seria regressão: a `main` (`d0d46d2`) oferecia ER como disciplina e EI por grupo etário, ignorando disciplina. Campos de experiência como disciplinas ficaram para quando uma escola pedir. | Aceita 2026-12-15 |
| **D-08** | O catálogo vai além das listas do PRD (RF-CU-01: +5 séries de EI; RF-CU-02: +`ER`, +`EI`). | Consequência da D-07. | Aceita 2026-12-15 |

---

## 10. Perguntas respondidas

| # | Pergunta | Resposta (2026-12-15) |
|---|---|---|
| 1 | Mongo ou Postgres? O PRD v3.0 volta a MongoDB, contrariando a decisão de 2026-12-08 de migrar para Postgres. | **MongoDB, por ora.** A migração para Postgres fica suspensa. |
| 2 | Funcionalidades do sistema anterior (letramento, correção por QR, quiz, banco de questões, boletim etc.) que não estão no PRD v3.0. | **Ficam para um PRD posterior.** Não entram na reimplementação das SPEC-001..006. |
