# Didax — Backend

API do **Portal do Professor**. Go + MongoDB.

Módulo implementado: **Plano de Aula** (PRD-002). Especificado em
[specs/002-plano-aula/](../specs/002-plano-aula/) antes de escrever código —
cada requisito tem um ID, e cada teste referencia o ID que cobre.

---

## Subir em um minuto

Sem banco e sem chave de API, a API sobe com repositório em memória e IA
determinística — suficiente para o frontend integrar:

```sh
make run
```

```sh
curl -s localhost:8080/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"ana@escola.didax","password":"Didax!demo"}'
```

Com MongoDB:

```sh
docker compose up -d
make run-mongo
```

> `make run` usa `AUTH_MODE=jwt`. `AUTH_MODE=dev` (cabeçalhos `X-Didax-*` sem
> verificação) só sobe com o ambiente de desenvolvimento declarado:
> `ENV=development` (ou `dev`, `local`, `test`). Sem `ENV`, com qualquer outro
> valor (`staging`, `production`…) ou com túnel (`NGROK`, `NGROK_URL`,
> `NGROK_TUNNEL`), o boot recusa DevAuth (F0-03).

---

## Arquitetura

Hexagonal. A dependência aponta sempre para dentro: nenhum tipo de MongoDB, HTTP
ou do SDK da Anthropic aparece em `domain` ou `app`.

```
httpapi ──► app/plans ──► ports ◄── adapters/{mongo,ai,memrepo,analytics}
                 │
                 └──────► domain/lessonplan   (regras puras, sem I/O)
```

| Pacote | Responsabilidade |
|---|---|
| `internal/domain/lessonplan` | Regras: transições de estado, permissões, validação, diff de versões. Sem I/O, sem `context`. |
| `internal/app/plans` | Casos de uso. Orquestra domínio, repositório, IA e telemetria. |
| `internal/ports` | Interfaces dos adaptadores. |
| `internal/adapters/mongo` | `Repository` sobre MongoDB. |
| `internal/adapters/memrepo` | `Repository` em memória — testes e desenvolvimento local. |
| `internal/adapters/ai` | `PlanAI`: `Claude` (real) e `Fake` (determinístico). |
| `internal/adapters/analytics` | `Analytics`: log estruturado e coletor de teste. |
| `internal/httpapi` | Rotas, autenticação, DTOs, envelope de erro. |
| `internal/config` | Ambiente → struct, com validação no boot. |
| `internal/pkg/sys` | `Clock` e `IDGen` injetáveis, para testes determinísticos. |

Decisões e seus motivos: [plan.md](../specs/002-plano-aula/plan.md).

---

## Configuração

Copie [.env.example](.env.example) e ajuste. A configuração é validada no boot —
faltando algo obrigatório, o processo não sobe.

| Variável | Padrão | Nota |
|---|---|---|
| `PORT` | `8080` | |
| `MONGO_URI` | `mongodb://localhost:27017` | Compose local: `didax:didax-dev@…/?authSource=admin` |
| `MONGO_DB` | `didax` | |
| `ENV` | — | `production`/`prod` liga as travas de produção. `AUTH_MODE=dev` exige `development`, `dev`, `local` ou `test` |
| `AUTH_MODE` | `jwt` | `jwt` \| `dev` (dev só com `ENV` de desenvolvimento declarado e sem túnel) |
| `JWT_PRIVATE_KEY_FILE` | — | PEM Ed25519; obrigatório em `jwt` (ou `JWT_PRIVATE_KEY`) |
| `JWT_ISSUER` | `didax` | Claim `iss` |
| `JWT_AUDIENCE` | `didax-api` | Claim `aud` |
| `AUTH_DEMO_PASSWORD` | `Didax!demo` | Senha dos usuários de piloto. Com `ENV=production` e seed ligado, a senha padrão é recusada no boot |
| `AUTH_SEED_DEMO` | `true` fora de produção | Grava escola e usuários demo com diretório vazio. Em `ENV=production` fica desligado, salvo `AUTH_SEED_DEMO=true` (SPEC-015 LG-05) |
| `APP_BASE_URL` | — | URL pública do app, usada nos links de convite. Sem ela, o backoffice usa a origem da requisição |
| `SCHOOL_URL_TEMPLATE` | — | Endereço de cada escola, com `{slug}`: `https://{slug}-didax.app-edu.workers.dev`. Vale nos convites e no login. O slug é o ID sem `sch_`. Vazio: todas usam `APP_BASE_URL` |
| `TRUSTED_PROXIES` | — | CIDRs cujo `X-Forwarded-For` identifica o cliente no limite por IP do convite. Vazio: o cabeçalho é ignorado |
| `AI_PROVIDER` | `fake` | `claude` \| `fake` |
| `ANTHROPIC_API_KEY` | — | Obrigatório em `claude` |
| `AI_MODEL` | `claude-opus-5` | |
| `AI_TIMEOUT` | `120s` | |
| `TRASH_TTL` | `720h` | 30 dias na lixeira (BR-07) |
| `PURGE_INTERVAL` | `1h` | Cadência da varredura de purga |
| `LOG_LEVEL` | `info` | `debug` \| `info` \| `warn` \| `error` |

---

## Testes

```sh
make test              # unitários + casos de uso + contrato HTTP
make test-integration  # sobe um MongoDB efêmero e roda tudo
make check             # gofmt + build + vet + test
make cover             # relatório de cobertura
```

| Camada | Dependências | Cobre |
|---|---|---|
| `domain/lessonplan` | nenhuma | Transições de estado, permissões, validação, diff |
| `app/plans` | memrepo + `ai.Fake` + relógio fixo | Requisitos, critérios de aceite, casos negativos |
| `httpapi` | serviço real sobre memrepo | Rotas, códigos HTTP, envelope de erro, JWT |
| `adapters/mongo` | **MongoDB real** | Índices, lock otimista, filtros, purga, forma do documento |

Os testes do Mongo pulam com `t.Skip` quando `MONGO_URI` não está definida, para
que `go test ./...` passe em máquina sem banco.

> ⚠️ **Os testes de integração do Mongo ainda não foram executados** contra um
> banco real: a máquina onde este módulo foi escrito não tinha `mongod` nem o
> daemon do Docker ativo. Eles compilam e passam por `go vet`, mas rode
> `make test-integration` antes de confiar no adaptador.

---

## Backoffice e onboarding de escolas

Escolas, usuários e convites são cadastrados pela Didax, nunca pela escola
([SPEC-015](../specs/015-onboarding-convite/spec.md),
[SPEC-016](../specs/016-backoffice/spec.md)). Há dois caminhos, sobre o mesmo serviço:

- **Tela:** app próprio, fora do bundle da escola: `https://backoffice-didax.app-edu.workers.dev`
  em produção (Worker `backoffice-didax`, ver [docs/app-cloudflare.md](../docs/app-cloudflare.md)) e `http://backoffice.localhost:5173` no dev, servido pelo
  mesmo Vite e escolhido pelo host. Login de operador, painel, escolas, importação CSV,
  convites e auditoria. O token de operador tem audiência própria e não entra no app.
  Os links de convite usam `APP_BASE_URL`; sem ela, só o host `backoffice.<app>` do dev
  vira link (o prefixo cai), e qualquer outro host de backoffice dá erro.
- **CLI:** `didax-admin`, direto no Mongo, sem chave de IA nem JWT.

O operador só nasce pela CLI; a senha é gerada e aparece uma única vez:

```bash
cd backend
MONGO_URI='mongodb://didax:didax-dev@localhost:27017/?authSource=admin' \
  go run ./cmd/didax-admin operator create --email voce@didax.com.br --name "Seu Nome"
```

Depois, entre em `http://backoffice.localhost:5173` com esse e-mail e senha.
`go run ./cmd/didax-admin` sem argumentos lista os comandos (escolas, importação,
convites, usuários e operadores). Quem recebe o convite define a senha em
`/convite#token=…` e passa a entrar com e-mail **ou** usuário.

---

## API

**Swagger UI:** http://localhost:8080/docs · **Especificação:** [`api/openapi.yaml`](api/openapi.yaml)
(servida em `/v1/openapi.yaml`). Em `ENV=production` as duas rotas devolvem 404.

As duas ficam fora da autenticação **no ambiente local**. Em produção (`ENV=production`)
não são montadas. Para usar o *Try it out* local, suba com
`AUTH_MODE=dev` (nunca em produção nem no túnel de demo), clique em **Authorize**
e preencha os cabeçalhos `X-Didax-*`.

O Swagger UI vem de CDN — sem internet, a especificação continua em
`/v1/openapi.yaml` e abre em qualquer editor OpenAPI. Um teste
(`TestSpecMatchesRouter`) garante que toda rota documentada existe no roteador.

Contrato em prosa: [api.md](../specs/002-plano-aula/api.md).

| Método | Rota |
|---|---|
| `GET` | `/v1/healthz` |
| `GET` | `/v1/lesson-plans/onboarding` |
| `POST` | `/v1/lesson-plans` · `/generate` |
| `GET` | `/v1/lesson-plans` · `/{id}` |
| `PATCH` | `/v1/lesson-plans/{id}` |
| `DELETE` | `/v1/lesson-plans/{id}` (lixeira) · `/{id}/purge` (definitivo) |
| `POST` | `/v1/lesson-plans/trash/empty` |
| `POST` | `/{id}/publish` · `/duplicate` · `/archive` · `/unarchive` · `/restore` |
| `PUT`/`DELETE` | `/{id}/favorite` |
| `GET` | `/{id}/versions` · `/versions/{n}` · `/versions/diff` |
| `POST` | `/{id}/versions/{n}/restore` |
| `POST`/`DELETE` | `/{id}/shares` · `/shares/{shareId}` |
| `GET` | `/{id}/export?format=json\|markdown\|html` |
| `POST` | `/{id}/ai/{action}` |

### Erros

```json
{
  "error": {
    "code": "version_conflict",
    "message": "o plano foi alterado por outra pessoa: versão esperada 3, atual 4",
    "retryable": false,
    "details": []
  }
}
```

`retryable: true` só em `ai_unavailable` e `internal` — os únicos casos em que
repetir a mesma requisição pode dar outro resultado.

---

## Detalhes que costumam surpreender

**Duas contagens, não uma.** `version` é o número do último snapshot do
histórico; `revision` avança a cada escrita, inclusive as que não geram snapshot
(favoritar, arquivar). Estão separadas para que favoritar um plano não abra uma
lacuna na numeração das versões. O cliente vê e envia `version`; `revision` é o
token do lock otimista, interno.

**A ordem de escrita é plano → snapshot.** Sem transação, alguma ordem tem de
perder. Escolhemos a que, na falha, deixa um *buraco* no histórico (recuperável,
com o plano atual correto) em vez de uma *entrada falsa* (uma versão que nunca
foi adotada, que ainda travaria o escritor concorrente no índice único). Ver
[data-model.md § Concorrência](../specs/002-plano-aula/data-model.md#concorrência).

**Excluir tem dois passos.** `DELETE /{id}` manda para a lixeira e é reversível
por 30 dias. `DELETE /{id}/purge` apaga o plano **e o histórico**, e só funciona
sobre plano que já está na lixeira — um clique não deveria apagar conteúdo para
sempre. Isso dividiu a regra original "histórico nunca é apagado" em duas: ver
[spec.md §10](../specs/002-plano-aula/spec.md#10-mudança-de-regra-br-04-e-a-exclusão-definitiva).

**Plano de outro tenant devolve 404, não 403.** Responder "proibido" confirmaria
que o plano existe (PM-06).

**Exportação entrega `json`, `markdown` e `html`.** PDF, Word e Google Docs estão
fora de escopo nesta iteração — exigem serviço de renderização e credenciais
Google. O HTML gerado já é a entrada natural desse renderizador, com CSS
embutido e regras de `@media print`.

**`generate_slides` e `generate_assessment` não chamam IA.** São artefatos de
outros módulos: a resposta é `202` com um *handoff* — o payload-semente projetado
a partir de dados que já existem no plano. Transformação determinística, sem
custo e sem falha externa possível.

**A IA é uma porta com dois adaptadores.** `Fake` é determinístico e sabe simular
indisponibilidade, timeout e resposta sem BNCC, o que torna os casos negativos
testáveis sem chave de API e sem flakiness.

---

## Próximos passos

Rastreabilidade e o que ficou de fora:
[traceability.md](../specs/002-plano-aula/traceability.md) ·
[spec.md §9](../specs/002-plano-aula/spec.md#9-fora-de-escopo-declarado).
