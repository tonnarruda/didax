# E2E — Didax

Suíte Playwright + Serenity/JS do epic **Ciclo pedagógico (DDX-16)**.

## Escopo

Esta pasta cobre jornadas UI do ciclo pedagógico (fila, aprovação, hoje do aluno, handoff, BNCC, notificações, authZ de rota).

**Verde aqui não significa o produto Didax inteiro aprovado.** Módulos como fluência, correções, turmas, IA e avaliações completas ficam fora até um epic próprio justificar smoke E2E.

Contrato HTTP do ciclo: `backend/internal/httpapi/cycle_http_test.go`.  
Canário de path/shape do mock: `e2e/spec/ciclo_contrato.spec.ts`.

## Como rodar

```bash
cd e2e
npm ci
npx playwright install chromium
npm test                 # suíte completa
npm run test:smoke       # só @smoke
```

Guidelines: [`playwright-guidelines.md`](./playwright-guidelines.md).  
Casos: [`casos.md`](./casos.md).

## CI

Workflow: `.github/workflows/e2e.yml` — job `smoke` (`@smoke`) e, em seguida, job `e2e` (suíte completa). Em falha publica `test-results`.
