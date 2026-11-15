# TASKS — Backoffice

- [x] Domínio `operator` (conta e entrada de auditoria)
- [x] Portas `OperatorRepository`, `AuditLog`; memrepo e Mongo (`operators` com e-mail único, `audit_log`)
- [x] `app/backoffice`: login, verificação por requisição, logout, auditoria, visões de escola
- [x] HTTP `/v1/backoffice/*` com token de audiência própria, `no-store`, limite de login
- [x] CLI `operator create|disable|enable`
- [x] Frontend `/backoffice` (lazy): login, escolas, usuários, turmas, importação com validação obrigatória, convites, auditoria
- [x] Testes: domínio, serviço, HTTP, Mongo, `format.test.js`, E2E (`backoffice.spec.ts` + contrato)
- [x] Verificação real no navegador contra a API: importar → baixar convites → aluno ativa a conta → entra
- [ ] MFA do operador
