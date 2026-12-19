# Playwright Guidelines — Didax E2E

## Stack

- Playwright Test + Serenity/JS Screenplay (`@serenity-js/playwright-test`).
- Pasta da suíte: `e2e/`.
- Specs: `e2e/spec/*.spec.ts`.
- Screenplay: `e2e/spec/screenplay/`.
- Mocks da API: `e2e/spec/screenplay/mock/`.

Um `describe` externo por arquivo. O nome do `describe` segue o nome do arquivo (`ciclo_pedagogico.spec.ts` → `Ciclo pedagogico`).

Tags vão no título do cenário (`@smoke`, `@critical`, `@regression`).

- `@smoke` — jornadas cross-role mínimas para PR (`npm run test:smoke`)
- `@critical` — regressão do epic
- `@regression` — superfícies alternativas do mesmo outcome (ex.: aprovar no editor/lista); entram no `npm test` completo

```bash
npx playwright test --grep @smoke
npx playwright test --grep @critical
npx playwright test
```

## Mock first

A suíte **não sobe o backend**. Toda chamada a `/v1/**` é interceptada por `DidaxApi` via `page.route`.

Regras:

1. Instalar o mock **antes** de qualquer `Navigate`.
2. Semear o estado no `DidaxApi` do teste (plano, notificação, papel).
3. Mutar o mock quando a UI dispara POST/PATCH (devolver, aprovar, marcar lida), para o reload da tela ver o novo estado.
4. Não chamar Mongo, JWT real, nem IA.
5. Não inventar contrato: corpos mockados copiam campos lidos em `frontend/src` e nos DTOs HTTP.
6. Rota `/v1/**` não implementada no mock deve responder **404** (nunca 200 genérico).
7. Handlers do mock ficam em `screenplay/mock/handlers.ts` (auth, homes, plans, handoff, reports).

O frontend sobe com o `webServer` do Playwright (`npm run dev` em `frontend/`). `reuseExistingServer` é permitido em local; em CI (`CI=true`) o server é sempre iniciado pelo Playwright.

Contrato HTTP do ciclo pedagógico: `backend/internal/httpapi/cycle_http_test.go` (semântica). O spec `ciclo_contrato.spec.ts` confere paths em `server.go` e o shape do mock (`contractFields.ts`). Factories do mock: `screenplay/mock/factories.ts`.

**Escopo:** verde nesta suíte não aprova o produto inteiro — ver `e2e/README.md`.

## Selectors

Ordem: `id` → `role`/`aria-label` → texto visível lido no produto → classe CSS **já existente** no repositório.

É proibido inventar `data-testid`. Gap de seletor se reporta; não se altera código de produto sem pedido.

## Auth

- Jornadas que **exercitam login/logout ou troca de papel**: login pela UI (`#login-email`, `#login-password`, `button.login__submit`).
- Demais testes de um único papel: `DidaxApi.seedSession(email)` + `Authenticate.as*Seeded()` (refresh no boot restaura a sessão do mock).

Contas piloto (texto da própria tela de login):

- `ana@escola.didax` — professor
- `celia@escola.didax` — coordenador
- `ana.beatriz@aluno.didax` — aluno
- senha `Didax!demo`

`POST /v1/auth/refresh` no boot responde 401 quando não há `seedSession`, para a sessão começar vazia.

## Independência

Cada teste cria o próprio `DidaxApi`, títulos únicos e IDs gerados (`crypto.randomUUID`). Nenhum teste depende do estado de outro. A suíte roda em paralelo (`fullyParallel`, 2 workers).

## CI

Workflow: `.github/workflows/e2e.yml`. Em falha, publica `e2e/test-results` (trace/screenshot).

## Não fazer

- `waitForTimeout` fixo.
- Retry ou assertion frouxa para forçar verde.
- Segundo spec que só reloga e asserta mais um campo da mesma jornada — estenda o existente.
- Alterar código de produto.
- Catch-all 200 no mock para rotas desconhecidas.
