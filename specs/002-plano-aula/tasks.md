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

## 8. Rastreabilidade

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

3. **`null` em PATCH** ([api.md](api.md)).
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
