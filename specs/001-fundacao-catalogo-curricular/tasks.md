# TASKS — SPEC-001 Fundação e Catálogo Curricular

Deriva de [spec.md](spec.md). Cada task cita os IDs que implementa e termina com um comando de
verificação. Uma task só vira `[x]` quando esse comando passa; `[~]` = feito, verificação pendente.

`[ ]` não feito · `[~]` feito, verificação pendente · `[x]` concluído

Ordem: T-00 → T-01 → (T-02, T-04, T-05, T-06 em paralelo) → T-03 → T-07..T-14 → T-15 → T-16.

---

## Fase 0 — Proteção do ambiente

- [x] **T-00 · Branch e produção.** Trabalho na branch `reestruturacao-didax` (criada pelo Ton; a remoção do
  código antigo entrou no commit `cd8573b`). Nada vai direto para a `main`: o `render.yaml` tem `autoDeploy: true`
  na `main` e builda `./cmd/api`, então um merge derruba a produção. O merge na `main` fica bloqueado até a
  decisão de corte (D-04, D-06).
  - **Verificação (2026-12-15):** `git branch --show-current` = `reestruturacao-didax`; `git log origin/main..main`
    vazio; `origin/main` = `d0d46d2`.
  - **Ajuste (2026-12-15):** a "Reestruturação" apagou os `vercel.json` de `frontend/`, `backoffice/` e `landing-page/`,
    que travavam deploy fora da `main`; cada push na branch passou a disparar preview com falha nos 3 projetos Vercel
    (`didax-app`, `didax-backoffice`, `didax-landing`). Restaurado só o bloco de proteção da `main` em cada pasta:
    `git.deploymentEnabled` (`main: true`, `*` e `**: false`) e `ignoreCommand` (cancela build fora de produção).
    Confirmação depende do próximo push: os commits devem chegar sem status `Vercel – …`.

## Fase 1 — Esqueleto

- [x] **T-01 · Módulo Go e ferramentas.** `backend/go.mod` (`github.com/tonnarruda/didax/backend`, Go 1.25),
  `Makefile` (`build`, `run`, `test`, `test-integration`, `lint`, `mongo-up`, `mongo-down`),
  `docker-compose.yml` com `mongo:7` em `127.0.0.1:27028`, `.env.example` com as variáveis da §6.
  `backend/prompts/` permanece intocada.
  - **Refs:** §3.1, §6, NF-01
  - **Verificação:** `cd backend && make mongo-up && go build ./... && make lint`
  - **Resultado (2026-12-15):** `make mongo-up` → `didax-mongo` saudável (Mongo 7.0.48 em 127.0.0.1:27028);
    `go build ./...` sai com 0. `make lint` só passou depois da T-02 (antes não havia pacote Go para o `vet`).
    O `go.mod` subiu de Go 1.24 para 1.25 na T-02: mínimo exigido pelo driver `mongo-driver/v2` v2.11.
  - **Revisão (2026-12-15, pedido do Ton):** Mongo local com autenticação, na estrutura de URI do sistema antigo:
    `mongodb://didax:didax-dev@localhost:27028/?authSource=admin` (usuário root criado pelo `docker-compose.yml` num
    volume vazio); banco padrão `didax` em vez de `didax_v3` (D-04 revista; o banco de produção fica pendente porque o
    `didax` do Atlas é o do sistema antigo). Ajustados `docker-compose.yml`, `Makefile`, `.env.example`, `config` e testes;
    `make test-integration` verde nos 13 pacotes com a URI nova; acesso sem senha recusado.

- [x] **T-02 · `shared/sys` e `shared/reqctx`.** `Clock` (real + fixo para teste), `IDGen` (ObjectID + fixo),
  `RequestContext` com `From(ctx)`/`With(ctx, rc)`.
  - **Refs:** §4.3
  - **Verificação:** `go test ./shared/sys/... ./shared/reqctx/...`
  - **Resultado (2026-12-15):** `go test -race -cover` → `shared/sys` 100%, `shared/reqctx` 100%; `make lint` limpo.
    Extras ao previsto: `sys.IsObjectIDHex` (para o 422 de ID mal formado da §5.4), tipo `reqctx.Role` com `Valid()`
    e `RequestContext.Authenticated()`. Os relógios devolvem UTC truncado em milissegundos, a precisão do BSON Date.

## Fase 2 — Infraestrutura transversal

- [x] **T-04 · `shared/errs` e `shared/httpx`.** `Kind`, construtores (`errs.Invalid(field, reason)`, `errs.NotFound(...)` …),
  acumulador de erros de campo, `httpx.WriteError` com o envelope e a tabela da §4.1, `httpx.DecodeJSON`
  (JSON mal formado → `BadRequest`; campos desconhecidos → `Invalid`).
  - **Refs:** RF-SH-01, BR-01, BR-03
  - **Verificação:** `go test ./shared/errs/... ./shared/httpx/...` com um caso por linha da tabela §4.1
  - **Resultado (2026-12-15):** `go test -race` verde; cobertura `errs` 100%, `httpx` 98,4% (o trecho não coberto é o log
    de falha ao escrever no socket). Prova de que os testes pegam erro: trocar 409 por 400 na tabela faz
    `TestWriteErrorTable/Conflict` falhar. Decisões: corpo limitado a 1 MiB (acima → 400); erro sem `Kind` vira 500
    (valor zero de `Kind` é `Internal`); 4xx usa a `Message` do `*Error`, nunca o texto da causa.

- [x] **T-05 · `shared/mongox`.** `Connect(ctx, uri, db)`, `Translate(err)`, helper `EnsureIndexes(ctx, coll, []IndexModel)`
  com prazo, `Ping` para healthz.
  - **Refs:** BR-02, BR-14, BR-15
  - **Verificação:** `MONGO_TEST_URI=mongodb://localhost:27028 go test ./shared/mongox/...`: inserção duplicada
    num índice único → `errs.Conflict`; `FindOne` vazio → `errs.NotFound`
  - **Resultado (2026-12-15):** com `MONGO_TEST_URI`, `go test -race` verde em `shared/...`; cobertura `mongox` 100%,
    `mongotest` 89,2%. Sem a variável, os 7 testes de integração aparecem como `SKIP` e os de unidade passam (NF-04).
    Extra ao previsto: `shared/mongox/mongotest`, que cria um banco `didax_test_*` por teste e o apaga no fim (recusa
    apagar banco sem o prefixo). Outras decisões: `ServerSelectionTimeout` de 10s (o padrão do driver é 30s); índice
    existente com definição diferente faz o boot falhar. `go mod tidy` acrescentou as dependências do driver completo.

- [x] **T-06 · `shared/events`.** `Envelope`, `Bus`, implementação em memória com dedupe por `(subscriber, eventId)`.
  - **Refs:** RF-SH-02, BR-05..BR-08, AC-13
  - **Verificação:** `go test -race ./shared/events/...` cobrindo AC-13, ordem de entrega e pânico do BR-08
  - **Resultado (2026-12-15):** `go test -race` verde, cobertura 100%. Sem a deduplicação, AC-13 falha (prova de que o
    teste pega o erro). Bug achado pelo próprio teste e corrigido: a chave de dedupe era `(subscriber, eventId)` e
    descartava evento de outro tipo com assinante de mesmo nome; virou `(tipo, subscriber, eventId)` e a BR-07 foi
    ajustada. Extras ao previsto: `Topic[P]` com `Publish`/`Subscribe` genéricos (payload errado não compila); o bus
    converte o payload para JSON e de volta a cada entrega (isola assinantes e exercita o contrato); pânico de
    assinante vira erro dele; `Publish` aninhado dentro de um assinante não trava.

- [x] **T-03 · `archtest` (DO-01).** Função pura `Check(graph map[string][]string, literals map[string][]string) []Violation`
  que aplica AR-01..AR-06; teste que monta o grafo real com `go list -json ./...` e varre literais com
  `go/parser`; teste de falsificação com grafo sintético.
  - **Refs:** AR-01..AR-06, DO-01, AC-14, AC-17
  - **Verificação:** `go test ./archtest/...` passa; mudar temporariamente um import para violar AR-01 faz falhar
    (anotar o resultado no PR)
  - **Resultado (2026-12-15):** `go test -race ./archtest/` verde, cobertura 91%. Três níveis: 26 casos de regra
    isolada + AC-17 (grafo sintético → exatamente AR-01 e AR-02); um módulo de mentira em `testdata/badmodule` com
    5 violações em código Go real, que o carregador acha; AC-14 no código real, com guarda contra passar no vazio
    (falha se o grafo não tiver `shared/errs` etc.). Falsificação no código real: um pacote temporário em
    `services/school/` citando `"curr_subjects"` e um em `shared/` importando-o fizeram o AC-14 acusar AR-05 e AR-02;
    removidos em seguida. Regra de precedência (uma violação por import) registrada na §3.2 da spec.

## Fase 3 — Gateway

- [x] **T-07 · Roteador e middlewares.** `gateway.New(cfg, auth Authenticator, modules ...Module) http.Handler`;
  middlewares na ordem: request id → log → recuperação de pânico → autenticação (exceto healthz) →
  exigência de platform admin em `/api/v1/backoffice/**`. `GET /api/v1/healthz`.
  - **Refs:** RF-GW-01 (parcial), BR-04, BR-11..BR-13, AC-10, AC-12
  - **Verificação:** `go test ./gateway/...` com `httptest`
  - **Resultado (2026-12-15):** `go test -race` verde, cobertura 97,7%; `archtest` e `make lint` verdes. Mutações
    pegas pelos testes: checagem de admin desligada (`TestBackofficeRequiresPlatformAdmin`), autenticação desligada
    (4 testes, entre eles AC-10), request id do cliente aceito sem validação (`TestRequestID`). Desvios e extras:
    o log de acesso fica **por fora** da recuperação de pânico (na ordem original o pânico não aparecia no log com
    status 500); rota inexistente → 404 e método errado → 405 com `Allow`, ambos no envelope (o `ServeMux` devolve
    texto puro); `Router` só aceita `MÉTODO /api/v1/...` e expõe `Routes()` para o AC-15; request id do cliente só é
    aceito com até 64 caracteres `[A-Za-z0-9._-]`; sem autenticação, rota inexistente dá 401 (não revela rotas) e
    rota inexistente sob `/backoffice` dá 403 para não admin. AC-10 foi testado com um autenticador de teste; com o
    `DevHeaderAuthenticator` real, na T-08.

- [x] **T-08 · `DevHeaderAuthenticator` e guarda de boot.** Leitura dos cabeçalhos X-Dev-*, validação de `ENV`×`AUTH_MODE` em `config`.
  - **Refs:** BR-09, BR-10, AC-11
  - **Verificação:** `go test ./gateway/... ./cmd/api/...` incluindo AC-11
  - **Resultado (2026-12-15):** `go test -race` verde; cobertura `config` 100%, `gateway` 98,1%; `make lint` verde.
    Pacote novo `backend/config`: lê todas as variáveis da §6 e reporta todos os problemas de uma vez. **`ENV` virou
    obrigatória** (a §6 previa padrão `local`, que faria um deploy sem `ENV` subir com autenticação por cabeçalho).
    BR-10 em duas barreiras: `config.Load` e `NewDevHeaderAuthenticator`. O autenticador recusa com 401 cabeçalho
    mal formado (usuário fora de `[A-Za-z0-9._-]{1,64}`, admin diferente de true/false, papel desconhecido, escola
    fora do formato ObjectID, papel sem escola ou vice-versa). AC-10 testado também com o autenticador real.
    Mutações pegas: trava BR-10 removida do config; autenticador aceitando qualquer `ENV`; archtest tratando pasta do
    módulo como stdlib. **Bug corrigido no archtest:** pacote do módulo sem ponto no caminho (ex. `config`) passava
    por biblioteca padrão e o `api` de um serviço poderia importá-lo sem violar a AR-04. **Pendente:** a parte do
    AC-11 que exige o processo sair com código ≠ 0 depende do `cmd/api` (T-14).

## Fase 4 — curriculum-service

- [x] **T-09 · Domínio.** Entidades `GradeLevel`, `Subject`, `GradeSubject`, `BnccSkill`; validações FR-01..FR-04, FR-06;
  conversão BNCC → alvos com o mapeamento do BR-20, sem descarte (BR-21), em dois passos:
  1. `TargetCodesFor(rawSkill)` → pares `(código da série, código da disciplina)`. Função pura,
     sem IDs nem banco.
  2. `ResolveTargets(pares, gradeByCode, subjectByCode)` → `[]Target` com IDs. Série ou disciplina ausente é erro que
     nomeia o código BNCC (BR-22). Usado pelo seed (T-11).
  - **Refs:** FR-01..FR-04, FR-06, BR-20, BR-21, BR-22, D-01, D-02, D-07, D-08
  - **Verificação:** `go test -cover ./services/curriculum/internal/domain/...` ≥ 80%; tabela de casos para
    `EF15LP01` (5 alvos), `EF69LP01` (4), `EM13CNT101` (9 = 3 anos × BIO,FIS,QUI), `EM13LP01` (3), `EI01CG01` (5: as séries de EI com `EI`), `EF01ER01` (1: `EF1_01/ER`).
    O teste contra o `bncc.json` inteiro (1.580 habilidades) fica na T-11, quando o arquivo entra no repositório.
  - **Resultado (2026-12-15):** `go test -race` verde, cobertura 99,2%; suíte completa, `archtest` e `make lint` verdes.
    Arquivos: `catalog.go` (códigos, etapas, grupos etários de EI, entidades), `validate.go` (FR-01..FR-04 com todos
    os erros de campo de uma vez; nome com no máximo 80 caracteres contados em runas, não bytes), `bncc.go` (dois
    passos). **Revisada com a D-07:** a primeira versão descartava EI e ER, o que seria regressão em relação à `main`;
    agora entram 5 séries de EI com grupo etário, as disciplinas `ER` e `EI`, e nenhuma habilidade é descartada.
    Checagem contra a cópia do `bncc.json` no scratchpad, com teste temporário já apagado: **1.580 carregadas, 606
    com mais de um alvo, 3.707 alvos**, nenhum erro de mapeamento, todos os códigos no formato aceito, as 15
    disciplinas com habilidades (EI 93, ER 63, POR 473 com `LP` + `LGG` no EM). Dado fora do mapeamento (etapa,
    componente, área, anos ou grupo etário desconhecidos, ou que não batem com o código) é erro citando a habilidade.
    Mutações pegas: área CNT sem QUI; faixa de anos sem o último ano; etapa incoerente com o código; ER sem
    disciplina; EI sem a série Infantil 5; Maternal I no grupo etário errado.

- [x] **T-10 · Store Mongo.** Repositório com as 4 collections `curr_*`, `EnsureIndexes` (§5.1), upserts do backoffice,
  inserção do seed com `$setOnInsert`, consultas da §5.4. Erros sempre por `mongox.Translate`. Nenhum método de remoção.
  - **Refs:** §5.1, FR-05, BR-02, BR-18, AC-09, NF-03
  - **Verificação:** `make test-integration` com teste de `explain` em `IXSCAN` para a consulta BNCC
  - **Resultado (2026-12-15):** com Mongo, `go test -race` verde, cobertura 90,5%; sem Mongo, os 14 testes de integração
    aparecem como `SKIP`; suíte completa e `make lint` verdes. Arquivos: `docs.go` (documentos BSON ↔ domínio, IDs
    `ObjectID` no banco e hex no domínio) e `store.go`. Backoffice: upsert pelo código (ou pelo par, na matriz) que nunca
    muda `_id`, `code` nem `createdAt`; `ageGroup` sai do código. Seed: `BulkWrite` de upserts só com `$setOnInsert`.
    Leitura: séries ativas, por ID/código, lotes de até 500 IDs (inclui inativos, ignora inválidos e duplicados),
    disciplinas ativas da série (duas consultas no próprio serviço, ordem por nome), matriz completa para a validação,
    habilidades por `$elemMatch` com `hint` no índice dos alvos. **AC-09 reescrito na spec:** nenhum caminho do
    repositório insere sem upsert, então o teste prova o índice único (duplicado gravado direto → `Conflict`) e que 20
    upserts simultâneos do mesmo código deixam 1 documento. **NF-03:** `hint` fixo (sem ele o planejador pode escolher
    `code_1` e percorrer o índice inteiro); `explain` confirma `IXSCAN` no índice dos alvos e a consulta real usa o mesmo
    hint. FR-05 garantido por teste que falha se o `Repo` ganhar método com nome de remoção. Mutações pegas: consulta
    sem `$elemMatch` (casava par cruzado de alvos diferentes); seed com `$set` (sobrescrevia inativação do backoffice);
    disciplina inativa listada na série; consulta BNCC sem hint. Ordem por grupo etário da EI fica no caso de uso (T-12).

- [x] **T-11 · Dados e seed.** `grade_levels.json`, `subjects.json`, `matrix.json` (D-05), `bncc.json` restaurado com
  `git show d0d46d2:backend/data/bncc.json`; `seed.Run(ctx)` com log das contagens por collection.
  Nome da disciplina `POR` no `subjects.json`: **"Língua Portuguesa"** (decisão de 2026-12-15; o código continua `POR`).
  - **Refs:** DO-02, BR-17..BR-22, AC-01, AC-02, AC-16
  - **Verificação:** `make test-integration` cobrindo AC-01, AC-02, AC-16. A flag `-seed-only` e a contagem no
    `mongosh` passaram para a T-14, porque dependem do `cmd/api`.
  - **Resultado (2026-12-15):** com Mongo, `go test -race` verde, cobertura 92,2%; sem Mongo, os 5 testes de integração
    aparecem como `SKIP`; suíte completa com Mongo e `make lint` verdes. `bncc.json` idêntico byte a byte ao da `main`.
    Dados: 17 séries (EI com Berçário, Maternal I/II, Infantil 4/5; EM como "1ª série do Ensino Médio"), 15
    disciplinas (`ING` continua "Inglês"), matriz com 122 pares em 4 grupos (`ER` opcional em EF1 e EF2; `EI` com 0
    aulas), 1.580 habilidades, 606 com mais de um alvo, 3.707 alvos. `Load`/`LoadFS` valida **tudo antes de gravar** e
    reporta todos os problemas, nomeando arquivo e item; `RunFS` permite testar dado inválido de ponta a ponta (nada é
    gravado). Arquivos próprios são lidos em modo estrito (campo desconhecido é erro); o `bncc.json` em modo tolerante
    (tem campos que o seed não usa). Testes: AC-01 (3 execuções, 17/15/122/1.580, nada inserido na 2ª e 3ª, datas
    preservadas), AC-02 (inativação e renomeação do backoffice sobrevivem), AC-16 (`bncc_skills` legada intacta) e os
    pares que AC-04, AC-05 e AC-19 vão consultar pela API, mais POR no EM com `LP` + `LGG` e EI com 93 objetivos por série
    (29/32/32 por grupo). Mutações pegas: validação desligada; série de EI sem grupo etário; `ER` obrigatório no EF2.

- [x] **T-12 · Casos de uso e `CurriculumClient`.** `internal/app` com listagens, upserts e validação; `api/client.go`
  com interface e DTOs; implementação do client em `internal/app` adaptada para os DTOs; `module.go` expondo `Client()`.
  - **Refs:** RF-CU-06, §5.5, AC-06
  - **Verificação:** `make test-integration` cobrindo AC-06, limite de 500 IDs e IDs duplicados
  - **Resultado (2026-12-15):** com Mongo, `go test -race` verde; cobertura `app` 96,3%, módulo 100%; sem Mongo, os 9
    testes de integração do `app` aparecem como `SKIP`; suíte completa, `archtest` e `make lint` verdes. `api/client.go`
    importa só `context` (AR-04). `internal/app`: casos de uso sobre uma interface de repositório; `Client` traduz o
    domínio para os tipos públicos; `module.go` monta store, serviço, client e seed. Regras fixadas: cada disciplina
    recebe o motivo mais grave (`NOT_FOUND` > `INACTIVE` > `NOT_IN_MATRIX`); ID de disciplina mal formado é `NOT_FOUND`;
    entrada de matriz inativa conta como fora da matriz; na validação, série inexistente ou inativa é `Invalid` no campo
    `gradeLevelId` (`not_found`/`inactive`); nas consultas, é `NotFound`; IDs repetidos contam uma vez, inclusive para o
    limite de 500; disciplina inexistente na consulta BNCC devolve lista vazia; matriz do backoffice com série ou
    disciplina ausente do banco → `Invalid` nos dois campos. AC-06, AC-18 e AC-19 testados pelo client com o catálogo
    semeado. Mutações pegas: disciplina inativa aceita; EI sem ordenação por grupo etário; entrada de matriz inativa
    aceita; lote sem remover repetidos.

- [x] **T-13 · HTTP.** Handlers públicos e de backoffice da §5.4, montados via `Module.Mount(mux)`.
  - **Refs:** §5.4, FR-05, AC-03..AC-05, AC-07, AC-08, AC-15, AC-18, AC-19
  - **Verificação:** `go test ./services/curriculum/internal/httpapi/...` (unidade) e `make test-integration` (AC-03..AC-05, AC-18, AC-19)
  - **Resultado (2026-12-15):** `go test -race` verde; cobertura `httpapi` 97,8%, módulo 100%; suíte completa com Mongo e
    `make lint` verdes. Unidade (serviço falso, gateway e autenticador reais): JSON exato de cada rota, lista vazia como
    `[]`, erros no envelope, 201/200, campos obrigatórios, campo desconhecido, AC-07 (403 sem chegar ao serviço), AC-08,
    AC-15 (6 rotas, nenhum DELETE; DELETE numa rota existente dá 405 com `Allow: PUT`). Integração (módulo + catálogo
    semeado): AC-03, AC-04, AC-05, AC-18, AC-19, erros de parâmetro (422/404) e o ciclo do backoffice (inativar
    disciplina tira da listagem, reativar devolve; tirar da matriz; renomear série mantendo código, ID e grupo etário).
    Decisões registradas na §5.4: listas em `{"items": [...]}`; todo campo do `PUT` obrigatório. Mutações pegas: `PUT`
    sem exigir `isActive` (o handler entraria em pânico → 500); criação respondendo 200; rota DELETE no backoffice;
    consulta BNCC ignorando a disciplina.

## Fase 5 — Composição

- [x] **T-14 · `cmd/api`.** Config → conexão Mongo → `curriculum.New` → `EnsureIndexes` com prazo → seed (se ligado) →
  gateway → servidor com shutdown gracioso (SIGINT/SIGTERM, 10s).
  - **Refs:** BR-14, BR-15, BR-19, §6, AC-11 (saída do processo com código ≠ 0 e mensagem citando BR-10)
  - **Trava de banco local (pedida em 2026-12-15):** com `ENV=local`, a API recusa subir se `MONGO_URI` não apontar
    para `localhost`/`127.0.0.1` na porta `MONGO_LOCAL_PORT` (padrão `27028`). Evita gravar o seed no Mongo da Educbank
    (porta 27017) ou no Atlas por engano. Teste com URI do Atlas, porta 27017 e `localhost:27028` (aceita).
  - **Herdado da T-11:** flag `-seed-only` (roda o seed e sai) e conferência manual: `go run ./cmd/api -seed-only` duas
    vezes e `db.curr_bncc_skills.countDocuments()` = 1580 no `mongosh`.
  - **Verificação:** `make run` e, em outro terminal:
    `curl -s localhost:8090/api/v1/healthz` → `{"status":"ok"}`;
    `curl -s -H 'X-Dev-User-Id: u1' localhost:8090/api/v1/curriculum/grade-levels | jq '.items | length'` → `17`
  - **Resultado (2026-12-15):** `go test -race` verde (`cmd/api` 80,2%, `config` 98,1%); suíte completa com Mongo e
    `make lint` verdes. **AC-11 completo:** o teste reexecuta o binário de teste como `main`, com argumentos e ambiente
    controlados, e confere código de saída 2 e a mensagem com BR-10. Trava de banco local em `config`
    (`MONGO_LOCAL_PORT`, padrão 27028): recusa porta 27017, host remoto e `mongodb+srv://` com `ENV=local`, antes de
    conectar. Leitor de `.env` sem dependência (`config.WithDotEnv`): o ambiente vence o arquivo, nada é impresso,
    linha mal formada cita só o número. Códigos de saída: 0 ok, 1 falha em tempo de execução, 2 configuração.
    **Verificação manual** (`make run` com o `backend/.env`): `healthz` → `{"status":"ok"}`; séries → 17; sem
    cabeçalho → 401; log de boot com 17/15/122/1.580 inseridos e "API no ar" em `:8080`, banco `didax`; `mongosh`
    confirma `curr_bncc_skills`=1580, `curr_grade_levels`=17, `curr_subjects`=15, `curr_grade_subjects`=122;
    `-seed-only` duas vezes → 0 inseridos; consulta real Infantil 5 + EI → 93, os 32 de `EI03` primeiro; SIGTERM →
    "desligando" e saída 0. Mutações pegas: trava desligada; BR-10 removida do `config` (o processo ainda sai com 2
    pela barreira do autenticador, só a mensagem muda); `.env` vencendo o ambiente. **Não feito:** `render.yaml` continua
    com `/v1/healthz` e `MONGO_DB=didax` do legado (D-04, D-06): ajustar no momento do deploy.

- [ ] **T-15 · CI.** ⏸ **Adiada em 2026-12-15 por custo do GitHub Actions** (decisão do Ton). O
  `.github/workflows/backend.yml` continua na versão antiga, pausada desde 10/12 (só disparo manual) e ainda com o
  layout do sistema anterior: rodá-lo à mão hoje falharia. Ao retomar: Mongo 7 em tmpfs, `go test -race ./...`, passo
  próprio do `archtest` (DO-01), prova de que a integração rodou (falha se `TestIntegrationAC01SeedIsIdempotent` for
  pulado) e árvore limpa com `--ignored`. Uma versão com esses passos foi escrita e simulada localmente (todos verdes;
  a prova falhou sem `MONGO_TEST_URI`, como deve), mas foi descartada junto com a T-15.
  - **Refs:** DO-01, NF-01, NF-04

## Fase 6 — Fechamento

- [x] **T-16 · Rastreabilidade e revisão da spec.** `traceability.md` com requisito → arquivo → teste para todo ID da
  spec; seção "Correções de spec feitas durante a implementação" ao fim deste arquivo, se houver.
  - **Refs:** todos
  - **Verificação:** todo AC-01..AC-17 aparece com ao menos um teste; `make test-integration` verde
  - **Resultado (2026-12-15):** [traceability.md](traceability.md) com todos os IDs da spec (AR, BR, FR, AC-01..AC-19,
    NF, D) ligados a código e testes; conferido por script que cada um dos 106 testes citados existe e que nenhum ID
    da spec ficou de fora. NF-02 medida (domínio 99,2%, `shared` de 89,2% a 100%). **NF-03 medida pela primeira vez**:
    300 chamadas por cenário à API local com o catálogo completo, p95 de 3,0 a 4,8 ms (limite 100 ms). Lacunas
    conhecidas listadas na §9 da matriz. `make test-integration` e `make lint` verdes.

---

## Correções de spec feitas durante a implementação

| Onde | Antes | Depois | Por quê |
|---|---|---|---|
| D-07, D-08, FR-01, FR-02, BR-20, BR-21 | EI e ER descartados; 12 séries, 13 disciplinas, 1.424 habilidades | 5 séries de EI com grupo etário, disciplinas `ER` e `EI`; 17 séries, 15 disciplinas, 1.580 habilidades | Descartar seria regressão: a `main` oferecia as duas etapas |
| §5.4 (EI) | Habilidades por `code` | Em série de EI, as do grupo etário da série primeiro | Comportamento do sistema anterior |
| BR-07 | Dedupe por `(subscriber, eventId)` | `(tipo, subscriber, eventId)` | O teste mostrou perda de evento de outro tipo com assinante de mesmo nome (BR-08 permite) |
| §3.2 | Sem regra para import que viola duas regras | Uma violação por import, na ordem AR-02, AR-03, AR-01, AR-04, AR-06 | Sem isso o AC-17 daria 3 violações, não 2 |
| §6 `ENV` | Padrão `local` | Obrigatória | Deploy sem `ENV` subiria com autenticação por cabeçalho |
| §6 `MONGO_DB`, D-04 | `didax_v3` | `didax`, com o banco de produção pendente | Pedido do Ton; o `didax` do Atlas é o legado |
| §6 `MONGO_LOCAL_PORT`, `.env` | Não existiam | Trava de banco local; leitura do `.env` com o ambiente vencendo | Pedido do Ton; evitar gravar no Mongo da Educbank ou no Atlas |
| AC-09 | "Inserir série com código repetido via repositório" | Índice único recusa duplicado gravado direto; upserts simultâneos deixam 1 documento | O repositório só grava por upsert: não há caminho que crie duplicado |
| NF-03 | Índice multikey cobre a consulta | Consulta fixa o índice com `hint` | O planejador podia escolher `code_1` e percorrer o índice inteiro |
| §5.4 | Formato das respostas não definido | Listas em `{"items": [...]}`; todo campo do `PUT` obrigatório | Paginação futura sem quebra; `PUT` sem `isActive` desativaria em silêncio |
| T-07 (ordem dos middlewares) | request id → recuperação → log | request id → log → recuperação | Pânico precisa aparecer no log de acesso com 500 |
| T-15 | CI em PR | Adiada; workflow antigo, pausado | Custo do GitHub Actions |

## Bloqueios

Nenhum. D-01, D-02, D-04 e D-05 aceitas em 2026-12-15. Os valores de `weeklyLessonsDefault` (D-05) seguem
provisórios até validação de conteúdo, sem bloquear a T-11.
