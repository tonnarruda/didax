# Rastreabilidade — SPEC-015

Cada requisito → onde está no código → que teste o prova. Testes Go em `backend/`,
E2E em `e2e/spec/`. Verificado em 2026-11-07: `go test ./...` com Mongo 7 real,
`npm test` (frontend), `npx playwright test`, e o fluxo ponta a ponta com CLI e API
compiladas em `ENV=production`.

| ID | Código | Testes |
|---|---|---|
| SC-01 | `internal/domain/school/school.go` | `school_test.go` TestNewValidatesIDAndName |
| SC-02 | `app/backoffice/service.go` CreateSchool, SetSchoolStatus; CLI `school` | TestOperatorOperations; CLI TestSchoolCommands; mongo TestSchoolRepositoryMongo |
| SC-03 | `app/identity/service.go` mayAccess (Login e Refresh) | TestSuspendedSchoolBlocksAccess; httpapi TestLoginHTTPSuspendedSchool |
| SC-04 | `service.go` schoolActive (NotFound → permite) | TestTenantWithoutSchoolRecordStillLogsIn; cmd/api TestSeedDemoSchool |
| SC-05 | sem checagem por requisição (decisão); aviso na CLI e na tela | CLI TestSchoolCommands ("15 minutos"); E2E "suspender escola pede confirmação" |
| US-01 | `domain/identity/user.go`; índices parciais `email_unique`/`username_unique` | TestUserValidateLoginIdentifiers; memrepo TestUserDirectoryUsernameAndOptionalEmail; mongo TestUserDirectoryUsernameStatusAndOptionalEmail, TestEnsureIndexesMigratesLegacyEmailIndex |
| US-02 | `user.go` ValidUsername, IsEmailLogin | TestUserValidateLoginIdentifiers, TestIsEmailLogin |
| US-03 | `user.go` Status.Effective | TestUserStatusAndCanLogin; mongo TestEnsureIndexesMigratesLegacyEmailIndex (legado ativo) |
| US-04 | `user.go` CanLogin; `service.go` Login (accessDeniedError só após a senha) /Refresh; `httpapi/errors.go` (403 com motivo); `frontend/src/lib/loginError.js` | TestPendingUserCannotLogin, TestDisabledUser (senha certa × errada), TestRefreshRefusedAfterUserDisabled; httpapi TestLoginHTTPSuspendedSchool; `loginError.test.js`; E2E "senha errada, conta desativada e escola desativada têm mensagens próprias" |
| US-05 | `service.go` CreateUser, CreatePendingUser | TestCreatePendingUser |
| US-06 | `service.go` SetUserStatus; CLI `user` | TestDisabledUser; CLI TestUserCommands |
| US-07 | `user.go` ValidatePassword; `frontend/src/lib/invite.js` | TestValidatePassword; `invite.test.js` |
| LG-01 | `httpapi/session.go` loginRequest | httpapi TestInviteHTTPFlow (`login`); session_test (`email` legado) |
| LG-02 | `service.go` FindByLogin | TestInviteLifecycle; TestInviteHTTPFlow (`Ana.Souza.5A`) |
| LG-03 | `frontend/src/pages/LoginPage.jsx` | E2E onboarding_convite "aluno sem e-mail ativa a conta" |
| LG-04 | `LoginPage.jsx` `import.meta.env.DEV` | verificação do build: `grep "Didax!demo" dist/` vazio |
| LG-05 | `config.go` SeedDemo; `cmd/api/main.go` | config TestSeedDemoDefaults; ponta a ponta em produção (login demo → 401) |
| IV-01 | `app/identity/invites.go` IssueInvite (hash) | TestInviteLifecycle |
| IV-02 | `domain/identity/invite.go` InviteTTLDefault | TestInviteExpires, TestInviteUsable; CLI TestImportCommand (~14 dias) |
| IV-03 | `ConsumeInvite` (memrepo sob lock; Mongo UpdateOne condicional) | TestInviteIsSingleUse, TestInviteConcurrentAcceptOnlyOneWins; mongo TestInviteStoreMongo (10 goroutines) |
| IV-04 | `invites.go` RevokeUserInvites | TestReissueRevokesPreviousInvite; TestImportReissuePending |
| IV-05 | `invites.go` | TestInviteResetsPasswordOfActiveUser, TestDisabledUser |
| IV-06 | `invites.go` InspectInvite; `httpapi/invites.go` | TestInviteHTTPFlow, TestInviteHTTPInvalidToken, TestInspectEmptyOrUnknownToken |
| IV-07 | `invites.go` AcceptInvite → `ActivateWithPassword` | TestInviteHTTPFlow, TestWeakPasswordKeepsInviteUsable; memrepo/mongo TestActivateWithPassword* |
| IV-08 | `invites.go` usableInvite | TestSuspendedSchoolBlocksAccess, TestDisabledUser |
| IV-09 | link `/convite#token=`; rotas POST | TestInviteHTTPRejectsGet; E2E "token vai no fragmento"; ponta a ponta (token fora do log) |
| IV-10 | `httpapi/invites.go` limitByIP, clientIP | TestInviteHTTPRateLimitedByIP, TestInviteRateLimitBehindTrustedProxy |
| IV-11 | `pages/InviteAcceptPage.jsx` | E2E "aluno sem e-mail…", "senhas diferentes não chegam ao servidor" |
| IV-12 | `InviteAcceptPage.jsx` | E2E "convite já usado, desconhecido ou sem token" |
| IM-01 | `app/backoffice/csv.go` | TestParseClassesCSVComma, TestParseUsersCSVExcelSemicolonBOM |
| IM-02 | `csv.go` readTable | TestParseRejectsLatin1, TestParseReportsMalformedLine, TestParseMalformedFirstFieldDoesNotPanic |
| IM-03 | `import.go` planUsers/planClasses/simulate | TestImportValidationErrors (17 casos), TestImportOneBadRowBlocksAll, TestImportDomainRulesFailBeforeWriting |
| IM-04 | `import.go` DryRun | TestImportDryRunWritesNothing, TestImportDryRunCountsEnrollments |
| IM-05 | `slug.go` ClassID; `import.go` | TestImportIsIdempotent, TestImportUpdatesExistingClass, TestClassIDDeterministic |
| IM-06 | `slug.go` GenerateUsername | TestGenerateUsername, TestImportCreatesSchoolDirectory |
| IM-07 | `import.go` planUsers | TestImportValidationErrors ("mesmo nome na mesma turma", "usuário gerado já é de outro aluno") |
| IM-08 | `import.go` findExisting | TestImportValidationErrors (outra escola, outro papel, pessoas diferentes); TestImportFillsMissingLoginOnExistingUser |
| IM-09 | `import.go` resolveOwner | TestImportValidationErrors, TestImportInStagesUsesExistingRecords |
| IM-10 | `import.go` (ID determinístico) | TestImportInStagesUsesExistingRecords |
| IM-11 | `import.go` simulate + mergeClassIDs | TestImportCreatesSchoolDirectory |
| IM-12 | `import.go` apply passo 4 | TestImportIsIdempotent, TestImportReissuePending, TestImportRerunIssuesMissingInvites |
| IM-13 | `cmd/didax-admin` openPrivate, writeInvites | CLI TestImportCommand, TestImportOutputPermissionOnExistingFile |
| IM-14 | `import.go` | TestImportRequiresSchool |
| CL-01 | `cmd/didax-admin` connectMongo | ponta a ponta com Mongo real (não há teste automatizado) |
| CL-02..CL-05 | `cmd/didax-admin/main.go` | TestUsageErrors, TestSchoolCommands, TestImportCommand, TestUserCommands, TestNormalizeBaseURL |
