# TASKS — Onboarding de escolas e convite

Deriva de [spec.md](spec.md). Estado real ao fim da implementação.

`[x]` concluído · `[~]` concluído, verificação pendente · `[ ]` não feito

---

## 1. Domínio

- [x] `domain/school` — escola, ID `sch_*`, status `active`/`suspended` (SC-01, SC-02)
- [x] `domain/identity/user.go` — `Username`, `Status`, `CanLogin`, `Login`, `ValidatePassword` (US-01..US-04, US-07)
- [x] `domain/identity/invite.go` — convite com hash, validade, uso e revogação (IV-01..IV-04)

## 2. Portas e adaptadores

- [x] `ports/identity.go` — `FindUserByUsername`, `ListUsersByTenant`, `InviteStore`, `SchoolRepository`
- [x] `memrepo` — índices de e-mail e usuário opcionais, convites, escolas
- [x] `mongo` — índices parciais únicos de e-mail e usuário, migração do índice legado `email_1`, coleção `invites` (TTL), coleção `schools`, consumo atômico de convite

## 3. Casos de uso

- [x] `app/identity` — login por e-mail ou usuário, bloqueio por status e escola no login e no refresh, usuário pendente, status, convites
- [x] `app/backoffice` — CSV (`;`/`,`, BOM, UTF-8), importação com validação total, dry-run, idempotência, matrícula nos dois lados, convites; escola; reemissão; status de usuário

## 4. HTTP

- [x] `POST /v1/auth/login` aceita `login` (mantém `email`)
- [x] `POST /v1/auth/invites/inspect` e `POST /v1/auth/invites/accept`, públicas, com limite por IP
- [x] Limitador com limpeza de chaves antigas

## 5. CLI do operador

- [x] `backend/cmd/didax-admin` — `school`, `import`, `invite`, `user`; saída `0600` com BOM

## 6. Boot

- [x] `cmd/api` liga convites e escolas no serviço de identidade
- [x] Seed de demonstração desligado em produção (`AUTH_SEED_DEMO`), escola demo `sch_a` criada com o seed

## 7. Frontend

- [x] `/convite` — lê o token do fragmento, mostra nome e login, valida senha, redireciona para `/login?convite=ok`
- [x] Login com "E-mail ou usuário", aviso pós-convite, credenciais de demo só em build de desenvolvimento

## 8. Testes

- [x] Unitários de domínio, serviço, CSV, importação, CLI, HTTP, memrepo
- [x] Integração Mongo (rodados contra Mongo 7 em Docker)
- [x] Frontend `node --test` (`lib/invite.test.js`)
- [x] E2E Playwright com API mockada (`onboarding_convite.spec.ts`) + canário de contrato
- [x] Teste ponta a ponta manual: CLI e API compiladas, `ENV=production`, Mongo real

## 9. Correções da auditoria independente

- [x] Validação de domínio antes de gravar (importação gravava pela metade)
- [x] CSV malformado não derruba a CLI
- [x] Reexecução emite convite para pendente sem convite válido
- [x] Arquivo de convites sempre `0600`; aberto antes de importar
- [x] Aceite do convite com escrita condicional (não reativa desativado nem apaga turmas)
- [x] Limite por IP atrás de proxy confiável (`TRUSTED_PROXIES`)
- [x] Coluna email/usuario nova em cadastro existente é gravada

## 10. Fora desta fase

- [x] Tela de backoffice → SPEC-016
- [x] Log de auditoria do operador → SPEC-016
- [ ] Cota de IA por escola no banco
- [ ] Envio automático do convite (e-mail/WhatsApp)
- [ ] Revogar sessões ativas ao redefinir senha
