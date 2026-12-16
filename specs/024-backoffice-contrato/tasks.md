# TASKS — Backoffice: contrato, onboarding e créditos por professor

Deriva de [spec.md](spec.md). Ordem: F0 → F1 → F2 → F3 → F4 → F5. Testes de IA só com o provedor simulado.
Estado em 15/12/2026: o que foi entregue, os desvios e o que ficou pendente estão em [spec.md, seção 9](spec.md#9-registro-da-entrega-15122026); a rastreabilidade em [traceability.md](traceability.md).

## F0 · Conferência do que existe (antes de codar)
- [x] Confirmar na `main` a trava de `TeacherLimit` em convite, importação e reativação (`app/backoffice/teachers.go`) e o estado real de LP-01..05 da SPEC-022
- [x] Confirmar como a liberação por professor é gravada (`TeacherCaps.Allocations`) e se dá para marcar a origem `padrao`/`coordenacao` sem migração (CP-03)
- [x] Confirmar o que `credits/consumption` (CR-20) já traz por professor e por ação (EX-02)
- [x] Procurar criação de plano em branco ou rota de plano sem IA no backend e no front (PL-01): achada `POST /v1/lesson-plans` (`httpapi/server.go:271`); no front, `createPlan` não é usado por nenhuma tela
- [x] Responder PA-01..PA-03 com o Ton (15/12/2026)

## F1 · Contrato (backend)
- [x] `domain/contract`: contrato com versão, validação (vagas ≥ 0, `credits_per_teacher` 0..10.000, datas) e franquia derivada (CT-01, CP-01)
- [x] Repositórios memrepo e Mongo (`school_contracts`, `contract_charges`), índice único parcial do vigente (seção 3)
- [x] Aplicar proposta aceita: cria contrato, vincula a proposta, 409 em reaplicação e em status ≠ `aceita` (CT-02)
- [x] Efeitos na escola numa escrita só com auditoria: `TeacherLimit`, `CreditsMonthly`, `Modules` (CT-03)
- [x] Editar contrato gera versão nova; redução de franquia agendada para o mês seguinte (CT-05, CP-02)
- [x] CR-04: redução de `CreditsMonthly` vale no mês seguinte; aumento no corrente; ajuste manual cancela a redução agendada (CP-02)
- [x] Divergência entre escola e contrato calculada na leitura (CT-04)
- [x] Cobranças geradas na leitura, idempotentes; vencimento (nunca antes do início); pagar e desfazer com auditoria; situação financeira calculada (BL-01..BL-05, CT-06)
- [x] Rotas `/v1/backoffice/schools/{id}/contract` (GET, PUT), `/v1/backoffice/proposals/{id}/apply` (POST), `/v1/backoffice/schools/{id}/charges/{chargeId}/paid` (PUT, DELETE), `/v1/backoffice/billing` (GET), com `operatorOnly`
- [x] ~~`openapi.yaml`~~: não se aplica, porque o `openapi.yaml` não descreve nenhuma rota do backoffice (ver spec, seção 9)
- [x] Testes T-01, T-02, T-03, T-04, T-08, T-09, T-09b, T-09c, T-12

## F2 · Créditos por professor (backend)
- [x] Liberação padrão = `credits_per_teacher` do contrato para professor sem liberação da coordenação (CP-03)
- [x] Ativação de professor (aceite de convite, reativação) libera `min(padrão, saldo livre)` (CP-04)
- [x] Professor desativado sai da soma liberada (CP-06)
- [x] Sinal de "começou com menos que o padrão" em `GET /v1/ai/credits` para coordenação e administração (CP-05)
- [x] Atualizar CR-18 e CR-04 na SPEC-018 com a referência a esta spec (D3, D4)
- [x] Testes T-05, T-06, T-07

## F3 · Onboarding e painel (backend)
- [x] Etapa do onboarding calculada na leitura da escola e da lista (ON-02)
- [x] Filtros da lista por etapa, situação financeira e contrato (ON-03)
- [x] Margem da IA por escola no mês (EX-03): calculada no dashboard; margem negativa entra em "Precisa de atenção"
- [x] "Precisa de atenção" e totais de billing no `GET dashboard` (PO-01, BL-06)
- [x] CSV do extrato (EX-01) e resumo do mês, reaproveitando CR-20 (EX-02)
- [x] Testes T-10, T-11 (T-11 sem filtro por professor: ver spec, seção 9)
- [ ] Teste Go dos itens de "Precisa de atenção" em `attention.go` (a margem da aba IA já tem TestSchoolCreditsMargin); hoje coberto só pelo QA no navegador (TC-08)

## F4 · Telas
- [x] Backoffice: aba Contrato da escola com contrato vigente, versões, "diferente do contrato", cobranças com pagar/desfazer e situação financeira (CT-01, CT-04, CT-06, BL-06)
- [x] Backoffice: página Financeiro com as cobranças de todas as escolas (BL-06); menu sem Módulos (`/modulos` → Propostas)
- [x] Backoffice: proposta aceita com "Aplicar a uma escola" (nova ou existente) e fluxo de escola nova com contrato e direção (CT-02, ON-01)
- [x] Backoffice: etapa do onboarding na lista e na ficha; filtros (ON-02, ON-03)
- [x] Backoffice: painel "Precisa de atenção" (PO-01)
- [x] Backoffice: margem do mês na aba IA da escola (EX-03): valor do contrato, custo de IA no câmbio do contrato e margem
- [x] Backoffice: extrato com resumo e botão CSV (EX-01, EX-02)
- [x] App da escola: aviso de professor que começou com menos no `AICreditsCard` (CP-05)
- [x] Verificação no navegador em 375, 768 e 1440 px (Contrato e Financeiro)

## F5 · Plano manual e fechamento
- [x] Testes E2E: fora desta entrega (pedido do Ton em 15/12/2026)
- [x] Remover criação de plano sem IA (PL-01): saíram a rota `POST /v1/lesson-plans`, o handler, o DTO, a entrada no `openapi.yaml` e o `createPlan` do front; os E2E não usavam a rota
- [ ] Onboarding cronometrado de uma escola fictícia, meta ≤ 15 min (ON-01)
- [x] QA no navegador pelo Playwright MCP com evidência por caso em `tmp/claude/SPEC-024/` e `qa_detailed_test_cases_SPEC-024.md`
- [x] `traceability.md` com `| ID | Código | Testes |`
