# TASKS — Contrato: mensalidades, pagamentos e ajustes

Deriva de [spec.md](spec.md).

- **Ordem:** F0 → F1 → F2 → F3 → F4 → F5 → F6 → F7 → F8. Uma entrega só.
- **Testes de IA:** não se aplica (nada aqui chama IA).
- **Antes do deploy:** configurar `DIDAX_WHATSAPP` (PA-01) e confirmar F0-01.

## F0 · Conferência (antes de codar)
- [ ] F0-01: confirmar que produção ainda só tem escolas de teste (nenhum contrato real). **Não verificado**: não tenho acesso a produção; fica para antes do deploy.
- [x] F0-02: listar todo uso de `Charge.PaidOn/PaidNote/PaidBy`, `ChargePaid/ChargeOpen/ChargeOverdue`, `SetChargePaid`, `ClearChargePaid`, `EnsureCharges`, `DueCharges` no backend e no front (arquivo e linha). Vira o checklist da F2 e da F6.
- [x] F0-03 (resolvido por desenho: índice único em `contract_ledger`, sem `findOneAndUpdate` condicional): confirmar se o Mongo local e o Atlas aceitam `findOneAndUpdate` condicional em `contracts` para a trava `ledger_version` (sem transação).

## F1 · Domínio (`domain/contract`)
- [x] `Schedule(c)`: cronograma inteiro (MS-01, MS-02, MS-04), substituindo `DueCharges`; vencimento nunca antes do início.
- [x] `Charge` sem campos de pago; `ContractVersion`, `CancelledAt`, `CancelReason`.
- [x] `Payment`, `Allocation`, `Adjustment` com validação (PG-01, AJ-01).
- [x] `Ledger` puro: saldo, situação (MS-05), parcial, situação da escola (MS-06) a partir de mensalidades + movimentos ativos.
- [x] `Allocate(charges, amount)`: ordem por período e teto (PG-02, PG-03).
- [x] `Reprice(charges, movements, next, from)`: quais recalculam e quais ficam (ED-02); estender/encurtar `ends_on` (ED-04).
- [x] `End(date)`: quais cancelam e bloqueio por movimento (EN-02, EN-03).
- [x] `Renew(c, edit)`: contrato novo com `renewed_from` (RV-02, RV-03).
- [x] Status `encerrado` e `renovado`.
- [x] Testes de unidade de cada função, incluindo T-01, T-02, T-04..T-07, T-09, T-11..T-15 no domínio e a propriedade T-25 (sequências aleatórias).

## F2 · Portas e adaptadores
- [x] `ports.ContractRepository`: sai `SetChargePaid`; entram `InsertPayment`, `ReversePayment`, `InsertAdjustment`, `ReverseAdjustment`, `ListMovements(schoolID)`, `CancelCharges`, `UpdateCharges` — todas condicionais a `ledger_version`.
- [x] memrepo com a mesma trava (mutex + versão).
- [x] Mongo: coleções `contract_payments` e `contract_adjustments`, índices da seção 3; remoção dos campos de pago em `contract_charges`.
- [x] T-16 contra Mongo real (container de teste).

## F3 · Serviço do backoffice (`app/backoffice/contracts.go`)
- [x] Criar contrato (aplicar, cadastrar direto) grava o cronograma inteiro (MS-01).
- [x] Leitura com a rede de segurança MS-07 (T-23) e a visão nova (devido, ajustado, recebido, saldo, situação, parcial, `previous_version`).
- [x] Pagamento, prévia, estorno (PG-01..PG-06); ajuste e estorno (AJ-01..AJ-03).
- [x] `UpdateContract` com `effective_from` e prévia (ED-01..ED-05).
- [x] `EndContract` (EN-01..EN-04) e `RenewContract` (RV-01..RV-04).
- [x] `billingBySchool` e `Billing` pelo `Ledger` (MS-06, TL-06, TL-07 "previsto 3 meses").
- [x] Auditoria: ações novas em `domain/operator` (`mensalidade.pagamento`, `mensalidade.pagamento_estorno`, `mensalidade.ajuste`, `mensalidade.ajuste_estorno`, `contrato.encerrar`, `contrato.renovar`); saem `cobranca.paga` e `cobranca.desfazer` (o histórico antigo continua legível pelo rótulo).
- [x] Testes de serviço T-03..T-15, T-23.

## F4 · HTTP
- [x] Rotas da seção 4 em `httpapi/backoffice_contracts.go`; saem `PUT/DELETE /charges/{id}/paid`.
- [x] Erros: 422 `amount_exceeds_balance` (com máximo), `adjustment_exceeds_balance`, data futura, valor ≤ 0; 409 `would_overpay`, `charges_with_movement` (com lista), conflito de `ledger_version`.
- [x] T-08, T-24 (401 em todas as rotas novas).

## F5 · Aviso de atraso (AV)
- [x] `access.SchoolBilling` (Read: diretor e administrador; demais `None`) e teste da matriz.
- [x] Porta mínima do serviço de notificações para "vencimento da mais antiga vencida" da escola (AV-08), sem valores.
- [x] `billingAlert` sintetizado ao lado de `creditsAlert`; `Kind` `billing_overdue` fora de `kindModules` (AV-01..AV-05).
- [x] Config `DIDAX_WHATSAPP` em `internal/config` e link `wa.me` (AV-06).
- [x] Testes T-17..T-20.

## F6 · Proposta
- [x] `DefaultValidity` = 5 e teste T-22 (PR-01). Conferir o texto da tela de proposta que mencione 15 dias.

## F7 · Front
- [x] App da escola: `notificationTarget` aceita link externo; `Topbar.jsx` abre `http…` em nova aba com `rel=noopener` (AV-07); teste em `lib/notifications.test.js`; T-21.
- [x] Backoffice `contracts.js`: situações novas (`a_vencer`, `vencida`, `paga`, `isenta`, `cancelada`, parcial), resumo, validações de pagamento/ajuste, prévia — com testes.
- [x] `api.js`: rotas novas; saem `setChargePaid`/`clearChargePaid`.
- [x] `ContractPanel.jsx`: TL-01..TL-05 (frase do fluxo, cronograma, registrar pagamento com prévia, ajustar, histórico com estorno, editar com "vale a partir de", encerrar, renovar).
- [x] `BillingPage.jsx` (TL-06) e `HomePage.jsx` (TL-07).
- [x] Varrer "cobrança" na interface do backoffice (TL-01).
- [x] `npm test`, `npm run lint`, `npm run build`, `npm run build:backoffice`.

## F8 · Verificação
- [x] `go vet ./...`, `go test ./...` (memrepo) e os testes de Mongo real.
- [x] QA no navegador (Playwright MCP) contra a API local com Mongo: T-01, T-03..T-07, T-09, T-10, T-12, T-14, T-15, T-17, T-21, em 375, 768 e 1440 px, com plano, casos detalhados e evidências fora do repositório.
- [x] Atualizar SPEC-024 (marcar BL-01, BL-03, BL-04, BL-05, CT-07 como substituídos pela SPEC-026) e preencher [traceability.md](traceability.md).
