# TASKS — Plano de Aula (backend)

Deriva de [plan.md](plan.md). Estado real ao fim da implementação.

`[x]` concluído · `[~]` concluído, verificação pendente · `[ ]` não feito

---

## 1. Esqueleto

- [x] `go.mod` — módulo `github.com/tonnarruda/didax/backend`, Go 1.23
- [x] `internal/config` — ambiente → struct, validação no boot
- [x] `internal/pkg/sys` — `Clock` e `IDGen` injetáveis (+ variantes de teste)

## 2. Domínio

- [x] `enums.go` — status, origem, papel, alvo/acesso de compartilhamento, metodologia, nível, recurso, formato, seção, 17 ações de IA
- [x] `errors.go` — códigos do contrato, acumulador de erros de campo
- [x] `content.go` — `Info`, `Content`, validação, cópia profunda, `SearchTerms`
- [x] `plan.go` — agregado, transições ST-01..ST-06, `Apply`, `Duplicate`, compartilhamento
- [x] `wizard.go` — `WizardInput`, normalização, validação
- [x] `version.go` — `Version`, motivos, `DiffSnapshots`
- [x] `permissions.go` — `Actor`, `Capability`, matriz PM-01..PM-06
- [x] `query.go` — filtros, cursor opaco, tokens de busca
- [x] `ai.go` — `Generated` (BR-03), `TransformInput`, `Transformed`, `BuildHandoff`
- [x] Testes: `permissions_test.go`, `plan_test.go`, `version_test.go`

## 3. Portas

- [x] `ports.go` — `Repository`, `PlanAI`, `Analytics`, nomes dos 10 eventos

## 4. Casos de uso

- [x] `service.go` — criar, gerar, duplicar, ler, listar, editar, favoritar, ciclo de vida, purga
- [x] `versions.go` — listar, buscar, restaurar, comparar
- [x] `shares.go` — conceder e revogar
- [x] `ai.go` — transformação, handoff, tratamento de falha da IA
- [x] `export.go` — JSON, Markdown, HTML
- [x] `memrepo` — repositório em memória
- [x] `service_test.go` — 35 testes cobrindo AC-01..AC-10 e TC-N01..TC-N12

## 5. Adaptadores

- [x] `ai/fake.go` — determinístico, com injeção de falha/timeout/sem-BNCC
- [x] `ai/claude.go` — Claude Opus 5, strict tool use, streaming, tratamento de recusa
- [x] `ai/prompts.go` — prompts de geração e transformação
- [x] `analytics/analytics.go` — emissor em log + coletor de teste
- [x] `mongo/doc.go` — mapeamento documento ↔ domínio
- [x] `mongo/repo.go` — CRUD, índices, lock otimista, filtros, purga
- [~] `mongo/repo_test.go` — escrito e compilando; **não executado** contra banco real (sem `mongod` nem Docker na máquina)

## 6. HTTP

- [x] `auth.go` — JWT HS256 verificado à mão (só HS256) + modo dev por cabeçalhos
- [x] `errors.go` — envelope do contrato, mapeamento código → status
- [x] `dto.go` — tipos de transporte, entrada e saída
- [x] `server.go` — 22 rotas, middlewares de log e recuperação de pânico
- [x] `server_test.go` — testes de contrato: rotas, status, envelope, JWT

## 7. Composição e infra

- [x] `cmd/api/main.go` — composição, shutdown graceful, job de purga
- [x] `Makefile` — build, run, test, test-integration, cover, check, mongo-up/down
- [x] `docker-compose.yml` — MongoDB de desenvolvimento
- [x] `.env.example`
- [x] `README.md`

## 8. Exclusão definitiva (FR-37)

- [x] Domínio: `EnsurePurgeable` — só a lixeira é purgável
- [x] Porta e repositórios: `DeleteVersions`
- [x] Serviço: `Purge`, `EmptyTrash` e o `purge` compartilhado com a purga automática
- [x] HTTP: `DELETE /{id}/purge` (204) e `POST /trash/empty` (200)
- [x] Frontend: ação no menu da lixeira e "Esvaziar lixeira", com confirmação
- [x] Regra BR-04 dividida em BR-04 e BR-04a — ver [spec.md §10](spec.md#10-mudança-de-regra-br-04-e-a-exclusão-definitiva)

## 9. Documentação da API (Swagger)

- [x] `api/openapi.yaml` — OpenAPI 3.0.3, 21 caminhos, 25 operações, 33 schemas
- [x] `api/api.go` — especificação embutida com `go:embed`
- [x] `httpapi/docs.go` — `GET /docs` (Swagger UI) e `GET /v1/openapi.yaml`, fora da autenticação
- [x] `docs_test.go` — teste de deriva: toda rota documentada existe no roteador

## 10. Rastreabilidade

- [x] [traceability.md](traceability.md) — requisito → código → teste

---

## Correções de spec feitas durante a implementação

O ciclo SDD serviu para pegar dois erros de projeto **antes** de virarem código
errado. Ambos estão corrigidos na spec, com o motivo registrado:

1. **Ordem de escrita plano/snapshot** ([data-model.md § Concorrência](data-model.md#concorrência)).
   A primeira versão dizia "snapshot antes do plano", justificando o snapshot
   órfão como inofensivo. Estava errado: com o índice único em
   `{plan_id, number}`, o órfão **bloqueia o escritor concorrente** que ganhou o
   lock. A ordem correta é plano → snapshot, que na falha deixa um buraco
   recuperável em vez de uma entrada falsa.

2. **Um contador virou dois** (`version` e `revision`).
   A spec original usava `version` tanto como número do snapshot quanto como
   token do lock otimista. Isso força uma escolha ruim: ou favoritar um plano
   abre lacuna na numeração do histórico, ou escritas sem snapshot escapam do
   lock. Separar resolve os dois.

3. **BR-04 dividida em BR-04 e BR-04a** ([spec.md §10](spec.md#10-mudança-de-regra-br-04-e-a-exclusão-definitiva)).
   A regra dizia "histórico de versões nunca é apagado", sem qualificação. Ao
   implementar FR-37 isso entrou em conflito com o pedido: se o histórico
   sobrevive, o conteúdo continua no banco e a exclusão não é exclusão. Ficou:
   editar e mandar para a lixeira preservam o histórico; excluir em definitivo
   (manual ou pelos 30 dias) apaga.

4. **`null` em PATCH** ([api.md](api.md)).
   O contrato dizia que `null` limpa um campo de texto. Em Go, chave ausente e
   `null` desserializam para o mesmo ponteiro nil; distingui-las exigiria um tipo
   envelope por campo. Trocado por `""` para limpar e `[]` para esvaziar.

---

## Não feito

| Item | Motivo |
|---|---|
| Executar os testes de integração do MongoDB | Máquina sem `mongod` e com o daemon do Docker parado. Rode `make test-integration`. |
| Exportação PDF / Word / Google Docs | Fora de escopo declarado — [spec.md §9](spec.md#9-fora-de-escopo-declarado). |
| Upload de mídia do editor | Fora de escopo declarado. |
| Chamada real à API da Anthropic | O adaptador está escrito e compila contra o SDK v1.61.0, mas nenhuma requisição foi feita (sem chave configurada). `AI_PROVIDER=fake` é o padrão. |
| Autenticação real (emissão de JWT) | Este módulo **verifica** o token; emitir é responsabilidade do serviço de identidade, que ainda não existe. |
