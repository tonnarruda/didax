# Rastreabilidade — SPEC-002 Identity e autenticação

Requisito → código → teste. Caminhos relativos a `backend/`; `identity/` = `services/identity/`. Testes marcados com ⓘ
são de integração: rodam com `MONGO_TEST_URI` (`make test-integration`) e são pulados sem ela.

Estado em 2026-12-15, branch `reestruturacao-didax`, depois da T-11. Sem CI (T-15 da SPEC-001 adiada): tudo foi
verificado localmente.

---

## 1. Arquitetura (§3)

| ID | Código | Testes |
|---|---|---|
| AR-07 | `identity/module.go` (`Authenticator`, `MembershipVerifier`); `gateway/gateway.go` (portas `Authenticator` e `MembershipVerifier`); `cmd/api/main.go` faz a fiação | `archtest`: `TestAC14RealCodebase`; ⓘ`cmd/api`: `TestIntegrationServeJWT` |
| AR-08 | `identity/api/client.go` (só `context` e `time`) | `archtest`: `TestAC14RealCodebase` |

## 2. Infraestrutura (§4)

| ID | Código | Testes |
|---|---|---|
| BR-23 | `shared/errs/errs.go` (`RateLimited`, `RetryAfter`); `shared/httpx/httpx.go` (`retryAfterSeconds`) | `shared/errs`: `TestNewRateLimitedCarriesRetryAfter`; `shared/httpx`: `TestWriteErrorTable`, `TestRetryAfterHeader`, `TestRetryAfterNeverOnInternal` |
| BR-24 | `identity/module.go` (`BearerAuthenticator`); `identity/internal/app/session.go` (`Authenticate`) | ⓘ`identity`: `TestIntegrationBearerAuthenticator`; ⓘ`app`: `TestIntegrationAuthenticateReadsDatabase` |
| BR-25 | `gateway/gateway.go` (`Router.HandlePublic`, `PublicRoutes`); `identity/internal/httpapi/httpapi.go` (`Mount`) | `gateway`: `TestPublicRoutes`; ⓘ`identity`: `TestIntegrationBR25PublicRoutes` (lista exata) |
| BR-26 | `gateway/middleware.go` (`activeSchool`, `requiresSchool`); `identity/internal/store/store.go` (`ActiveRole`) | `gateway`: `TestSchoolRoutesRequireActiveMembership`; ⓘ`store`: `TestIntegrationMemberships`; ⓘ`identity`: `TestIntegrationMembershipVerifier`, `TestIntegrationAC25ActiveSchool` |
| BR-27 | `gateway/middleware.go` (`activeSchool`) | `gateway`: `TestSchoolHeaderOnOtherRoutes` |
| BR-28 | `gateway/middleware.go`; `identity/internal/httpapi/httpapi.go` (`schoolScope` usa o papel do vínculo) | `gateway`: `TestPlatformAdminHasNoSchoolAccess`; ⓘ`identity`: `TestIntegrationAC26PlatformAdminWithoutMembership` |
| BR-29 | Vínculo lido a cada request (`ActiveRole`), nunca do token | ⓘ`identity`: `TestIntegrationAC27SuspensionImmediate` |
| BR-30 | `gateway/middleware.go` (`activeSchool` sem verificador) | `gateway`: `TestDevModeSchoolFromHeaders`, `TestVerifierModeIgnoresAuthenticatorSchool` |
| §4.3 | `config/config.go` (`Auth`, `loadPrivateKey`, `durationIn`, `checkAppBaseURL`) | `config`: `TestJWTKeyInline`, `TestJWTKeyFile`, `TestJWTKeyErrors`, `TestDevModeIgnoresKey`, `TestAuthDurationsAndCost`, `TestAppBaseURL`, `TestProductionAuth` |

## 3. Modelo de dados (§5)

| Item | Código | Testes |
|---|---|---|
| 4 collections `id_*` e índices (TTL de sessões, únicos de e-mail e usuário) | `identity/internal/store/store.go` (`EnsureIndexes`), `docs.go` | ⓘ`store`: `TestIntegrationIndexes`, `TestIntegrationUsers` |

## 4. Requisitos funcionais (§6)

| ID | Código | Testes |
|---|---|---|
| FR-07 | `identity/internal/domain/user.go` (`NormalizeEmail`) | `domain`: `TestNormalizeEmail` |
| FR-08 | `domain/user.go` (`NormalizeName`) | `TestNormalizeName` |
| FR-09 | `domain/user.go` (`ValidatePassword`); `internal/token/secret.go` (`Hasher`) | `TestValidatePassword`; `token`: `TestHasher` |
| FR-10 | `app/session.go` (`Login`: 403 só com a senha certa; `Authenticate`) | ⓘ`app`: `TestIntegrationAC32InactiveUser` |
| FR-11 | `app/session.go` (`Login`); `httpapi.go` (`login`, `writeSession`) | `domain`: `TestParseLogin`; ⓘ`app`: `TestIntegrationAC20Login`, `TestIntegrationAC37LoginByUsernameOrEmail`; ⓘ`identity`: `TestIntegrationHTTPLoginAndCookie` |
| FR-12 | `app/session.go` (`Login`); `token/secret.go` (`CompareDummy`, `Matches`) | ⓘ`app`: `TestIntegrationAC21SameAnswer`, `TestIntegrationAC21SameTime`, `TestIntegrationLoginWithoutPassword`; `token`: `TestCompareDummyUsesSameCost` |
| FR-13 | `app/session.go` (`Refresh`); `store.go` (`RotateSession`) | ⓘ`app`: `TestIntegrationAC23Refresh`, `TestIntegrationRefreshInvalid`; ⓘ`store`: `TestIntegrationRotateSessionConcurrent` |
| FR-14 | `domain/session.go` (`JudgeRefresh`, `RefreshReuseGrace`); `app/session.go` | `domain`: `TestJudgeRefresh`; ⓘ`app`: `TestIntegrationAC23Refresh` |
| FR-15 | `app/session.go` (`Logout`); `httpapi.go` (`logout`, `clearCookie`) | ⓘ`app`: `TestIntegrationLogout`; ⓘ`identity`: `TestIntegrationHTTPSessionFlow` |
| FR-16 | `app/session.go` (`SelectSchool`) | ⓘ`app`: `TestIntegrationMeAndSelectSchool`; ⓘ`identity`: `TestIntegrationHTTPInvitesAndMembers` |
| FR-17 | `app/session.go` (`Me`) | ⓘ`app`: `TestIntegrationMeAndSelectSchool`; ⓘ`identity`: `TestIntegrationHTTPSessionFlow` |
| FR-18 | `app/session.go` (`ChangePassword`) | ⓘ`app`: `TestIntegrationChangePassword`; ⓘ`identity`: `TestIntegrationHTTPSessionFlow` |
| FR-19 | `domain/session.go` (`RegisterFailure`, `LockRemaining`); `store.go` (`RecordLoginFailure`, pipeline atômico) | `domain`: `TestLockout`; ⓘ`store`: `TestIntegrationLoginFailures`, `TestIntegrationLoginFailuresConcurrent`; ⓘ`app`: `TestIntegrationAC22Lockout` |
| FR-20 | `app/session.go` (bloqueio antes da senha; login inexistente nunca bloqueia) | ⓘ`app`: `TestIntegrationAC22Lockout`, `TestIntegrationAC21SameAnswer` |
| FR-21 | `app/members.go` (`Invite`, `userForInvite`); `domain/membership.go` (`CanInvite`) | `domain`: `TestCanInvite`; ⓘ`app`: `TestIntegrationAC28InviteNewEmail`, `TestIntegrationAC30Permissions` |
| FR-22 | `domain/membership.go` (`PlanInvite`); `app/members.go` (`membershipForInvite`) | `domain`: `TestPlanInvite`; ⓘ`app`: `TestIntegrationReinvite` |
| FR-23 | `app/members.go` (`PreviewInvite`, `usableInvite`) | `domain`: `TestInviteUsable`; ⓘ`app`: `TestIntegrationAC28InviteNewEmail`, `TestIntegrationInviteExpired` |
| FR-24 | `app/members.go` (`AcceptInvite`); `store.go` (`MarkInviteUsed`, `SetPasswordIfEmpty`) | ⓘ`app`: `TestIntegrationAC28InviteNewEmail`, `TestIntegrationAC29InviteExistingUser`, `TestIntegrationAcceptConcurrent`; ⓘ`store`: `TestIntegrationSetPasswordIfEmpty`; ⓘ`identity`: `TestIntegrationHTTPAcceptLoggedIn` |
| FR-25 | `app/members.go` (`ListMembers`, `ListInvites`, `RevokeInvite`); `domain/membership.go` (`InviteVisibleTo`, `CanListMembers`) | `domain`: `TestInviteVisibilityAndListing`; ⓘ`app`: `TestIntegrationAC30Permissions` |
| FR-26 | `domain/membership.go` (`CanChangeMember`, `SetStatus`); `app/members.go` (`ChangeMember`) | `domain`: `TestCanChangeMember`, `TestMembershipTransitions`; ⓘ`store`: `TestIntegrationSaveMembership` |
| FR-27 | `app/members.go` (busca por `(userId, schoolId)`; convite de outra escola → 404) | ⓘ`app`: `TestIntegrationAC31OtherSchool` |
| FR-28 | `app/admin.go` (`EnsurePlatformAdmin`); `cmd/api/main.go` (`-create-platform-admin`) | ⓘ`app`: `TestIntegrationEnsurePlatformAdmin`; ⓘ`cmd/api`: `TestIntegrationAC33CreatePlatformAdmin` |
| FR-29 | `domain/username.go` (`UsernameFromName`, `UsernameCandidate`, `PickUsername`) | `domain`: `TestUsernameFromName`, `TestUsernameCandidate`, `TestPickUsername`, `TestPickUsernameErrors`, `TestValidUsername`; ⓘ`app`: `TestIntegrationAC38Usernames` |
| FR-30 | `httpapi.go` (`UserJSON.username`, preview) | ⓘ`app`: `TestIntegrationAC38Usernames`; ⓘ`identity`: `TestIntegrationHTTPInvitesAndMembers` |
| FR-31 | `app/members.go` (`Invite` com ator de backoffice); `httpapi.go` (`backofficeScope`) | ⓘ`app`: `TestIntegrationAC39Backoffice`; ⓘ`identity`: `TestIntegrationHTTPInvitesAndMembers` |
| FR-32 | `domain/membership.go` (`CanChangeMember` para backoffice); rotas `/backoffice/schools/{schoolId}/…` | `domain`: `TestCanChangeMember`; ⓘ`app`: `TestIntegrationAC39Backoffice` |
| FR-33 | `app/members.go` (só confere o formato do `schoolId`) | ⓘ`app`: `TestIntegrationInviteValidation` |
| §6.7, RF-ID-05 | `identity/api/client.go`; `app/client.go` | ⓘ`identity`: `TestIntegrationClient` |
| BR-31 | `token/jwt.go` (`Sign`, `Verify`) | `token`: `TestSignAndVerify`, `TestClockLeeway`, `TestMalformedTokens` |
| BR-32 | `token/secret.go` (`NewOpaque`, `HashOpaque`, `ValidOpaque`) | `token`: `TestOpaque` |
| BR-33 | `httpapi.go` (`setCookie`, `clearCookie`); `module.go` (`CookieSecure`) | ⓘ`identity`: `TestIntegrationHTTPLoginAndCookie` |
| BR-34 | `domain/user.go` (`MaskEmail`); `shared/httpx/httpx.go` (`LogRoute`, `redactPath`); `gateway/middleware.go` (`tagRoute`) | `domain`: `TestMaskEmail`; `shared/httpx`: `TestLogRoute`; ⓘ`app`: `TestIntegrationAC34LogsHaveNoSecrets`; ⓘ`identity`: `TestIntegrationAC34HTTPLogs` |
| BR-35 | `app/session.go` (`Authenticate` relê o usuário) | ⓘ`app`: `TestIntegrationAuthenticateReadsDatabase`; ⓘ`identity`: `TestIntegrationAC36PlatformAdminRevoked` |

## 5. Critérios de aceite (§7)

| AC | Teste | Pacote |
|---|---|---|
| AC-20 | ⓘ`TestIntegrationAC20Login`; ⓘ`TestIntegrationHTTPLoginAndCookie` | `app`, `identity` |
| AC-21 | ⓘ`TestIntegrationAC21SameAnswer`, ⓘ`TestIntegrationAC21SameTime` | `app` |
| AC-22 | ⓘ`TestIntegrationAC22Lockout`; ⓘ`TestIntegrationHTTPLockout` | `app`, `identity` |
| AC-23 | ⓘ`TestIntegrationAC23Refresh` | `app` |
| AC-24 | `TestAC24TamperedTokens` | `token` |
| AC-25 | ⓘ`TestIntegrationAC25ActiveSchool` | `identity` |
| AC-26 | ⓘ`TestIntegrationAC26PlatformAdminWithoutMembership` | `identity` |
| AC-27 | ⓘ`TestIntegrationAC27SuspensionImmediate` | `identity` |
| AC-28 | ⓘ`TestIntegrationAC28InviteNewEmail` | `app` |
| AC-29 | ⓘ`TestIntegrationAC29InviteExistingUser`; ⓘ`TestIntegrationHTTPAcceptLoggedIn` | `app`, `identity` |
| AC-30 | ⓘ`TestIntegrationAC30Permissions` | `app` |
| AC-31 | ⓘ`TestIntegrationAC31OtherSchool` | `app` |
| AC-32 | ⓘ`TestIntegrationAC32InactiveUser` | `app` |
| AC-33 | ⓘ`TestIntegrationAC33CreatePlatformAdmin` | `cmd/api` |
| AC-34 | ⓘ`TestIntegrationAC34LogsHaveNoSecrets`; ⓘ`TestIntegrationAC34HTTPLogs` | `app`, `identity` |
| AC-35 | `TestAC35ProductionAuthConfig`; `TestProductionAuth` | `cmd/api`, `config` |
| AC-36 | ⓘ`TestIntegrationAC36PlatformAdminRevoked` | `identity` |
| AC-37 | ⓘ`TestIntegrationAC37LoginByUsernameOrEmail` | `app` |
| AC-38 | `TestPickUsername`; ⓘ`TestIntegrationAC38Usernames` | `domain`, `app` |
| AC-39 | ⓘ`TestIntegrationAC39Backoffice`; ⓘ`TestIntegrationHTTPInvitesAndMembers` (admin de escola no backoffice → 403) | `app`, `identity` |
| AC-40 | `TestAC40SubjectSwapKeepingSignature` | `token` |

## 6. Não funcionais (§8)

| ID | Como foi verificado | Resultado |
|---|---|---|
| NF-05 | 300 logins pela API local (`make run-jwt`), bcrypt custo 12 | Todos 200; p50 190 ms, **p95 202 ms** (limite 500 ms). Hash no banco: `$2a$12$`. |
| NF-06 | ⓘ`store`: `TestIntegrationNF06ActiveRoleUsesIndex` (`explain`) | `IXSCAN` em `userId_1_schoolId_1`, sem `COLLSCAN`; a consulta usa `hint` e só traz papel e status. |
| NF-07 | `go test -cover` | `domain` 99,3%; `token` 95,9%. |

## 7. Decisões (§10)

| ID | Onde está | Teste que a sustenta |
|---|---|---|
| D-09 | `store/docs.go`, `store/store.go` (`id_sessions`, `id_invites`) | ⓘ`store`: `TestIntegrationSessions`, `TestIntegrationInvites` |
| D-10 | `gateway/middleware.go` (`X-School-Id` a cada request); `app/session.go` (`SelectSchool` sem token novo) | ⓘ`identity`: `TestIntegrationAC27SuspensionImmediate` |
| D-11 | `identity/api/client.go` (`InviteMember`, sem `GrantMembership`) | ⓘ`identity`: `TestIntegrationClient` |
| D-12 | `store.go` (`RecordLoginFailure` no usuário) | ⓘ`store`: `TestIntegrationLoginFailures` |
| D-13 | `gateway/middleware.go`; `httpapi.go` (`schoolScope`) | ⓘ`identity`: `TestIntegrationAC26PlatformAdminWithoutMembership` |
| D-14 | `token/jwt.go` | `token`: `TestAC24TamperedTokens`, `TestMalformedTokens` |
| D-15 | `domain/user.go` (`ParseLogin`), `domain/username.go` | ⓘ`app`: `TestIntegrationAC37LoginByUsernameOrEmail` |
| D-16 | `domain/membership.go` (`CanInvite`) | `domain`: `TestCanInvite`; ⓘ`app`: `TestIntegrationAC30Permissions`, `TestIntegrationAC39Backoffice` |

## 8. Cobertura do PRD

| PRD | Estado |
|---|---|
| RF-ID-01 | Completo (FR-07..FR-10), mais nome de usuário (D-15). |
| RF-ID-02 | Completo (vínculo, status, várias escolas por usuário). |
| RF-ID-03 | Completo (login, refresh, logout, select-school), com o desvio da D-10 (sem token novo). |
| RF-ID-04 | Completo com o desvio da D-16 (backoffice convida admin e coordenador; escola convida só professor). |
| RF-ID-05 | Completo, mais `InviteMember` (D-11). |
| RF-GW-01 | Completo (o que a SPEC-001 deixou parcial). |
| RF-GW-02 | Completo (BR-26..BR-28). |
| DO-05 | Lado da identidade completo (escola ativa, isolamento de membros e convites). Turmas e disciplinas do professor ficam na SPEC-003. |

## 9. Além da spec

| Item | Código | Testes |
|---|---|---|
| Chave efêmera no modo dev | `identity/module.go` (`New`) | ⓘ`identity`: `TestIntegrationEphemeralKey` |
| `make run-jwt` e `make jwt-key` | `Makefile` | Verificação manual da T-11 |
| Correção de nome no aceite | `app/members.go` (`AcceptInput.Name`) | ⓘ`app`: `TestIntegrationAC28InviteNewEmail` |

## 10. Lacunas conhecidas

1. **Sessões sem limite por usuário.** Cada login cria uma sessão; o teste de carga da NF-05 deixou 302. Expiram em 7 dias
   pelo TTL, mas quem tem a senha pode criar milhares. Proposta: teto (ex.: 20 ativas), derrubando a mais antiga.
   **Adiada por decisão do Ton em 2026-12-15**; fazer antes de publicar a API nova em produção. O sistema anterior também
   não tinha limite.
2. **"Esqueci minha senha"** fora desta spec (§11, pergunta 1).
3. ~~**A escola não é conferida** nas rotas do backoffice (FR-33): qualquer ID bem formado é aceito até a SPEC-003.~~
   **Fechada pela SPEC-003** (T-08, AC-55): escola inexistente → 404 nas operações do backoffice.
4. **Sem desativação de usuário pela API.** `SetActive` existe no repositório e o FR-10 é respeitado, mas nenhuma rota
   desativa uma conta; hoje só pelo banco.
5. **Sem CI** (T-15 da SPEC-001 adiada).
6. **Eventos de convite e vínculo** não são publicados no EventBus; nenhuma spec pediu ainda.
