# Rastreabilidade — SPEC-026

Cada requisito → regra do PRD ([prd/contrato-reformulacao.md](../../prd/contrato-reformulacao.md)) → onde vai
estar no código → teste. Testes Go em `backend/` (`ledger_test.go`, `mensalidades_test.go`, `billing_test.go`, `contracts_ledger_test.go`), do front em `frontend/src/**.test.js`. QA no navegador em 16/12/2026 (TC-01..TC-11, evidências fora do repositório).

| ID | PRD | Código | Testes |
|---|---|---|---|
| MS-01 | RN-02 | `domain/contract/ledger.go` Schedule, termMonths, NewBook; `app/backoffice/contracts.go` ApplyProposal, fillLedger | T-01 |
| MS-02 | RN-03 | `domain/contract/ledger.go` Schedule, termMonths, NewBook; `app/backoffice/contracts.go` ApplyProposal, fillLedger | T-02 |
| MS-03 | RN-01 | `domain/contract/ledger.go` Schedule, termMonths, NewBook; `app/backoffice/contracts.go` ApplyProposal, fillLedger | T-01 |
| MS-04 | RN-04 | `domain/contract/ledger.go` Schedule, termMonths, NewBook; `app/backoffice/contracts.go` ApplyProposal, fillLedger | T-02 |
| MS-05 | RN-11 | `domain/contract/ledger.go` Schedule, termMonths, NewBook; `app/backoffice/contracts.go` ApplyProposal, fillLedger | T-03, T-04, T-09, T-25 |
| MS-06 | RN-12 | `domain/contract/ledger.go` Book.Finance; `app/backoffice/contracts.go` billingBySchool | T-03, T-04 |
| MS-07 | — (SD-02) | `app/backoffice/contracts.go` SchoolContract (EnsureCharges do cronograma) | T-23 |
| PG-01 | RN-05, RN-07 | `domain/contract/ledger.go` Allocate; `app/backoffice/contracts.go` RegisterPayment, PreviewPayment, ReverseEntry; `ContractPanel.jsx` PaymentModal | T-07, T-08 |
| PG-02 | RN-05 | `domain/contract/ledger.go` Allocate; `app/backoffice/contracts.go` RegisterPayment, PreviewPayment, ReverseEntry; `ContractPanel.jsx` PaymentModal | T-05 |
| PG-03 | RN-09 | `domain/contract/ledger.go` Allocate; `app/backoffice/contracts.go` RegisterPayment, PreviewPayment, ReverseEntry; `ContractPanel.jsx` PaymentModal | T-06 |
| PG-04 | RN-06 | `domain/contract/ledger.go` Allocate; `app/backoffice/contracts.go` RegisterPayment, PreviewPayment, ReverseEntry; `ContractPanel.jsx` PaymentModal | T-04 |
| PG-05 | RF-04 | `domain/contract/ledger.go` Allocate; `app/backoffice/contracts.go` RegisterPayment, PreviewPayment, ReverseEntry; `ContractPanel.jsx` PaymentModal | T-05 |
| PG-06 | RN-10 | `domain/contract/ledger.go` Allocate; `app/backoffice/contracts.go` RegisterPayment, PreviewPayment, ReverseEntry; `ContractPanel.jsx` PaymentModal | T-10 |
| PG-07 | RF-13 | `domain/contract/ledger.go` Allocate; `app/backoffice/contracts.go` RegisterPayment, PreviewPayment, ReverseEntry; `ContractPanel.jsx` PaymentModal | T-10 |
| AJ-01 | RN-08 | `domain/contract/ledger.go` CheckAdjustment, CheckReversal; `app/backoffice/contracts.go` AddAdjustment; `ContractPanel.jsx` AdjustModal, HistoryModal | T-09 |
| AJ-02 | RN-08 | `domain/contract/ledger.go` CheckAdjustment, CheckReversal; `app/backoffice/contracts.go` AddAdjustment; `ContractPanel.jsx` AdjustModal, HistoryModal | T-09 |
| AJ-03 | RN-10 | `domain/contract/ledger.go` CheckAdjustment, CheckReversal; `app/backoffice/contracts.go` AddAdjustment; `ContractPanel.jsx` AdjustModal, HistoryModal | T-11 |
| AJ-04 | RF-13 | `domain/contract/ledger.go` CheckAdjustment, CheckReversal; `app/backoffice/contracts.go` AddAdjustment; `ContractPanel.jsx` AdjustModal, HistoryModal | T-09 |
| ED-01 | RN-13 | `domain/contract/ledger.go` PlanEdit; `app/backoffice/contracts.go` UpdateContract, effectiveFrom; `ContractPanel.jsx` ContractForm | T-12 |
| ED-02 | RN-13 | `domain/contract/ledger.go` PlanEdit; `app/backoffice/contracts.go` UpdateContract, effectiveFrom; `ContractPanel.jsx` ContractForm | T-12 |
| ED-03 | RF-07 | `domain/contract/ledger.go` PlanEdit; `app/backoffice/contracts.go` UpdateContract, effectiveFrom; `ContractPanel.jsx` ContractForm | T-12 |
| ED-04 | — (SD-04) | `domain/contract/ledger.go` PlanEdit; `app/backoffice/contracts.go` UpdateContract, effectiveFrom; `ContractPanel.jsx` ContractForm | T-13 |
| ED-05 | CT-05 | `domain/contract/ledger.go` PlanEdit; `app/backoffice/contracts.go` UpdateContract, effectiveFrom; `ContractPanel.jsx` ContractForm | T-12 |
| EN-01 | RN-14 | `domain/contract/ledger.go` PlanEnd; `app/backoffice/contracts.go` EndContract; `ContractPanel.jsx` EndModal | T-14 |
| EN-02 | RN-14 | `domain/contract/ledger.go` PlanEnd; `app/backoffice/contracts.go` EndContract; `ContractPanel.jsx` EndModal | T-14 |
| EN-03 | RN-15 | `domain/contract/ledger.go` PlanEnd; `app/backoffice/contracts.go` EndContract; `ContractPanel.jsx` EndModal | T-13 |
| EN-04 | RN-16 | `domain/contract/ledger.go` PlanEnd; `app/backoffice/contracts.go` EndContract; `ContractPanel.jsx` EndModal | T-14 |
| EN-05 | RF-13 | `domain/contract/ledger.go` PlanEnd; `app/backoffice/contracts.go` EndContract; `ContractPanel.jsx` EndModal | T-14 |
| RV-01 | RN-17 | `domain/contract/ledger.go` Renew, CanRenew; `app/backoffice/contracts.go` RenewContract; `ContractPanel.jsx` RenewModal | T-15 |
| RV-02 | RN-17 | `domain/contract/ledger.go` Renew, CanRenew; `app/backoffice/contracts.go` RenewContract; `ContractPanel.jsx` RenewModal | T-15 |
| RV-03 | RN-17 | `domain/contract/ledger.go` Renew, CanRenew; `app/backoffice/contracts.go` RenewContract; `ContractPanel.jsx` RenewModal | T-15 |
| RV-04 | — (SD-05) | `domain/contract/ledger.go` Renew, CanRenew; `app/backoffice/contracts.go` RenewContract; `ContractPanel.jsx` RenewModal | T-15 |
| RV-05 | RF-13 | `domain/contract/ledger.go` Renew, CanRenew; `app/backoffice/contracts.go` RenewContract; `ContractPanel.jsx` RenewModal | T-15 |
| AV-01 | RN-18, RN-19 | `app/notifications/service.go` billingAlert, WithBilling; `domain/access/access.go` SchoolBilling; `config.go` DidaxWhatsApp | T-17 |
| AV-02 | RN-18 | `app/notifications/service.go` billingAlert, WithBilling; `domain/access/access.go` SchoolBilling; `config.go` DidaxWhatsApp | T-17 |
| AV-03 | RN-19 | `app/notifications/service.go` billingAlert, WithBilling; `domain/access/access.go` SchoolBilling; `config.go` DidaxWhatsApp | T-18 |
| AV-04 | RN-18 | `app/notifications/service.go` billingAlert, WithBilling; `domain/access/access.go` SchoolBilling; `config.go` DidaxWhatsApp | T-19 |
| AV-05 | RN-19b | `app/notifications/service.go` billingAlert, WithBilling; `domain/access/access.go` SchoolBilling; `config.go` DidaxWhatsApp | T-19 |
| AV-06 | RN-19c | `app/notifications/service.go` billingAlert, WithBilling; `domain/access/access.go` SchoolBilling; `config.go` DidaxWhatsApp | T-20 |
| AV-07 | RN-19c | `frontend/src/lib/notifications.js` isExternalLink; `Topbar.jsx` | T-21 |
| AV-08 | RN-18 | `app/notifications/service.go` billingAlert, WithBilling; `domain/access/access.go` SchoolBilling; `config.go` DidaxWhatsApp | T-17 |
| PR-01 | RN-21 | `domain/proposal/proposal.go` DefaultValidity; `backoffice/proposals.js` DEFAULT_VALIDITY_DAYS | T-22 |
| TL-01..TL-08 | RF-02..RF-11, RNF | `ContractPanel.jsx`, `BillingPage.jsx`, `HomePage.jsx`, `contracts.js`, `contracts.css` | QA F8 |
| Concorrência | RNF | `adapters/mongo/contracts.go` AppendEntry (índice `school_seq_unique`) | T-16 |
| Segurança | §12 | `httpapi/backoffice_contracts.go` (operatorOnly) | T-24 |
| Invariante de saldo | §15 item 17 | `domain/contract/ledger.go` NewBook | T-25 |
