# Playwright Guidelines — Didax E2E

## Stack

- Playwright Test + Serenity/JS Screenplay (`@serenity-js/playwright-test`).
- Pasta da suíte: `e2e/`.
- Specs: `e2e/spec/*.spec.ts`.
- Screenplay: `e2e/spec/screenplay/`.
- Mocks da API: `e2e/spec/screenplay/mock/`.

Um `describe` externo por arquivo. O nome do `describe` segue o nome do arquivo (`ciclo_pedagogico.spec.ts` → `Ciclo pedagogico`).

Tags vão no título do cenário (`@critical`).

## Mock first

A suíte **não sobe o backend**. Toda chamada a `/v1/**` é interceptada por `DidaxApi` via `page.route`.

Regras:

1. Instalar o mock **antes** de qualquer `Navigate`.
2. Semear o estado no `DidaxApi` do teste (plano, notificação, papel).
3. Mutar o mock quando a UI dispara POST/PATCH (devolver, aprovar, marcar lida), para o reload da tela ver o novo estado.
4. Não chamar Mongo, JWT real, nem IA.
5. Não inventar contrato: corpos mockados copiam campos lidos em `frontend/src` e nos DTOs HTTP.

O frontend sobe com o `webServer` do Playwright (`npm run dev` em `frontend/`). `reuseExistingServer` é permitido em local.

## Selectors

Ordem: `id` → `role`/`aria-label` → texto visível lido no produto → classe CSS **já existente** no repositório.

É proibido inventar `data-testid`. Gap de seletor se reporta; não se altera código de produto sem pedido.

## Auth

Login só pela UI (`#login-email`, `#login-password`, `button.login__submit`).

Contas piloto (texto da própria tela de login):

- `ana@escola.didax` — professor
- `celia@escola.didax` — coordenador
- `ana.beatriz@aluno.didax` — aluno
- senha `Didax!demo`

`POST /v1/auth/refresh` no boot responde 401 para a sessão começar vazia.

## Independência

Cada teste cria o próprio `DidaxApi` e títulos únicos. Nenhum teste depende do estado de outro.

## Não fazer

- `waitForTimeout` fixo.
- Retry ou assertion frouxa para forçar verde.
- Segundo spec que só reloga e asserta mais um campo da mesma jornada — estenda o existente.
- Alterar código de produto.
