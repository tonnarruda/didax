# Rastreabilidade — SPEC-024

Cada requisito → onde está no código → que teste o prova. Testes Go em `backend/`, testes do front
em `frontend/src/**.test.js` (`npm test`). Verificado em 15/12/2026: `go vet ./...` e `go test ./...`
(memrepo), `npm test` (468), `npm run lint`, os dois builds, e QA no navegador pelo Playwright MCP
contra a API local com Mongo e IA simulada (casos TC-01..TC-12). E2E fora desta entrega.

| ID | Código | Testes |
|---|---|---|
| CT-01 | `domain/contract/contract.go` (Contract, Validate, Franchise); `adapters/{memrepo,mongo}/contracts.go`; `frontend/src/backoffice/ContractPanel.jsx` | TestFromProposalCopiesTermsAndFranchise, TestValidateLimits; front "contrato: resumo…"; QA TC-01 |
| CT-02 | `app/backoffice/contracts.go` ApplyProposal; `httpapi/backoffice_contracts.go` POST `/proposals/{id}/apply`; `ApplyProposal.jsx` | TestApplyProposalCreatesContractAndAppliesToSchool, TestApplyProposalConflicts; QA TC-01, TC-05 |
| CT-03 | `app/backoffice/contracts.go` applyContract (TeacherLimit, CreditsMonthly, TeacherCredits, Modules, auditoria) | TestApplyProposalCreatesContractAndAppliesToSchool |
| CT-04 | `app/backoffice/contracts.go` divergences; `ContractPanel.jsx`; `contracts.js` divergenceValue | TestManualChangeShowsDivergence; front "divergenceValue…"; QA TC-04 |
| CT-05 | `domain/contract` Apply/Diff/VersionConflict; `app/backoffice/contracts.go` UpdateContract | TestApplyNewVersionRecalculatesPerTeacherPrice, TestUpdateContractSchedulesReduction; front "contrato: edição…"; QA TC-03 |
| CT-06 | `domain/contract` Finance; `app/backoffice/contracts.go` SchoolBilling; `httpapi/backoffice.go` finance | TestChargesAndFinance; QA TC-02, TC-07 |
| CT-07 | `domain/contract` Expired/Expiring; `app/backoffice/attention.go` | TestExpiry; QA TC-08 (sem teste Go de `attention.go`) |
| CT-08 | `app/backoffice/contracts.go` SchoolContract sem contrato | TestSchoolWithoutContract |
| BL-01 | `domain/contract` DueCharges; `app/backoffice/contracts.go` ensureCharges (idempotente); mongo `contract_charges` com `$setOnInsert` | TestDueChargesMonthly, TestChargesAndFinance; QA TC-02 |
| BL-02 | `domain/contract` DueCharges (vencimento não antes do início) | TestDueChargesMonthly, TestFirstChargeNotOverdueOnStartDay |
| BL-03 | `app/backoffice/contracts.go` SetChargePaid/ClearChargePaid; PUT/DELETE `/charges/{id}/paid` | TestChargesAndFinance, TestValidPaid; front "cobranças: pagamento…"; QA TC-02 |
| BL-04 | `domain/contract` Charge.Status | TestChargesAndFinance; front "cobranças: soma por situação" |
| BL-05 | `domain/contract` Apply + cobranças já geradas preservadas | TestApplyNewVersionRecalculatesPerTeacherPrice |
| BL-06 | `app/backoffice/contracts.go` Billing; GET `/billing`; `BillingPage.jsx`; `HomePage.jsx` "Recebido no mês" | front "Financeiro: vencidas primeiro…", "cobranças: filtro…"; QA TC-06, TC-08, TC-11 |
| BL-07 | (nada a implementar: sem gateway) | — |
| CP-01 | `domain/contract` Franchise | TestFromProposalCopiesTermsAndFranchise |
| CP-02 | `domain/school` CreditsAt/ScheduleCredits; `app/backoffice/credits.go` SetSchoolCredits cancela a redução agendada | TestUpdateContractSchedulesReduction, TestManualChangeCancelsScheduledReduction; front "contrato: efeitos da edição…" |
| CP-03 | `app/credits/service.go` autoAllocate, allocationPool | TestDefaultAllocationFromContract, TestDefaultAllocationKeepsCoordinatorValue, TestNoDefaultKeepsWaiting |
| CP-04 | `app/credits/service.go` autoAllocate (`min(padrão, saldo livre)`) | TestDefaultAllocationForLateTeacher, TestDefaultAllocationCappedByPool |
| CP-05 | `httpapi/credits.go` default_cap; `lib/aiCredits.js` belowDefault; `components/AICreditsCard.jsx` | front belowDefault |
| CP-06 | `app/credits` ReleaseTeacher (já existia) | TestBackofficeDisableTeacherReleasesCredits |
| CP-07, CP-08 | regra existente (CR-18; unidade "créditos") | — |
| ON-01 | `NewSchoolPage.jsx` `?proposta=` + aplicar; `SchoolForm.jsx` | QA TC-05 (cronometragem ≤ 15 min não feita) |
| ON-02 | `app/backoffice/onboarding.go` onboardingStage, schoolsWithPlans | TestOnboardingStageAdvances; QA TC-07 |
| ON-03 | `SchoolsPage.jsx`; `contracts.js` filterByContract | front "lista: filtro por etapa e situação financeira"; QA TC-07 |
| EX-01 | GET `/schools/{id}/credits/statement.csv` (`period`, `pessoa`); `StatementPage.jsx` (filtro, movimentações por dia); `statement.js` linesOf, linesByDay | TestBackofficeSchoolStatementCSV; front "filtro por pessoa…", "agrupa por dia…"; QA TC-09, TC-14 |
| EX-02 | `StatementPage.jsx` by_user/by_feature (reaproveitado de CR-20) | TestBackofficeSchoolStatement |
| EX-03 | `app/backoffice/attention.go` marginCents, schoolMargin; `dashboard.go` MarginMonthCents; `httpapi/backoffice_credits.go` `margin`; `SchoolCreditsTab.jsx` MarginCard; `contracts.js` marginFacts | TestSchoolCreditsMargin; front "marginFacts…"; QA TC-13 |
| PO-01 | `app/backoffice/attention.go`; `HomePage.jsx`; `contracts.js` contractAttention | front "painel: itens de atenção…"; QA TC-08 (sem teste Go de `attention.go`) |
| PL-01 | rota `POST /v1/lesson-plans` removida (`httpapi/server.go`, `dto.go`, `api/openapi.yaml`); `createPlan` removido de `frontend/src/api/lessonPlans.js` | TestManualPlanRouteRemoved |
| T-12 | `httpapi/backoffice_contracts.go` (todas com `operatorOnly`) | TestContractRoutesOperatorOnly; QA TC-12 |
