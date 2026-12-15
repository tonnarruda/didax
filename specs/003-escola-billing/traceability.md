# Rastreabilidade — SPEC-003 Escola, turmas e assinatura

Requisito → código → teste. Caminhos relativos a `backend/`; `school/` = `services/school/`, `billing/` =
`services/billing/`, `identity/` = `services/identity/`. Testes marcados com ⓘ são de integração: rodam com
`MONGO_TEST_URI` (`make test-integration`; os de ponta a ponta também com `make test-e2e`) e são pulados sem ela.
`e2e` = `cmd/api/e2e/`, a API inteira pela mesma montagem da produção (`cmd/api/compose`).

Estado em 2026-12-15, branch `reestruturacao-didax`, depois da T-13. Sem CI (T-15 da SPEC-001 adiada): tudo foi
verificado localmente.

---

## 1. Arquitetura (§3)

| ID | Código | Testes |
|---|---|---|
| AR-09 | `identity/internal/app/ports.go` (`SeatPolicy`, `SchoolDirectory`, `SetPorts`); `identity/module.go` (`SetPorts`); `cmd/api/compose/compose.go` liga as portas depois de montar os módulos | ⓘ`identity/internal/app`: `TestIntegrationAC52Seats`, `TestIntegrationAC55SchoolMustExist` (inclui "sem porta não confere"); ⓘ`compose`: `TestIntegrationComposeIndexes`; ⓘ`e2e`: `TestIntegrationSeatsAndSubscription` |
| AR-10 | `school/api/events.go`, `billing/api/events.go` (tipos e tópicos no `api` do publicador) | `school/api`: `TestEventJSONShape`, `TestContractsDocumentMatchesCode`; `billing/api`: `TestSubscriptionUpdatedJSONShape`, `TestContractsDocumentMatchesCode`; `archtest`: `TestAC14RealCodebase` |

## 2. Eventos e outbox (§4)

| ID | Código | Testes |
|---|---|---|
| BR-36 | `shared/events/outbox.go` (`OutboxStore`, `Dispatcher`); `school/internal/store/store.go` (`CreateSchool` com o outbox no documento, `Pending`, `MarkPublished`, `MarkFailed`); `school/internal/app/school.go` (publicação imediata pelo `OutboxFlusher`); `cmd/api/main.go` (despachante sobe e para com a API) | `shared/events`: `TestDispatcherRetriesUntilDelivered`, `TestDispatcherAfterRestartRedelivers`, `TestDispatcherStoreErrors`, `TestDispatcherStartStop`, `TestDispatcherStopsWithContext`; ⓘ`school/internal/store`: `TestIntegrationOutbox`, `TestIntegrationOutboxWithDispatcher`, `TestIntegrationPendingUsesIndex`; ⓘ`cmd/api`: `TestIntegrationOutboxOnBootAndRoutes`; ⓘ`e2e`: `TestIntegrationAC42BillingDown` |
| BR-37 | `billing/internal/store/store.go` (`CreateIfAbsent` e índice único em `schoolId`) | ⓘ`billing/internal/store`: `TestIntegrationCreateIfAbsent`, `TestIntegrationCreateIfAbsentRace`; ⓘ`billing/internal/app`: `TestIntegrationAC42`; ⓘ`e2e`: `TestIntegrationAC42BillingDown` |
| BR-38 | `school/internal/app/class_groups.go` (`ReplaceSubjects` publica direto); `billing/internal/app/service.go` (`UpdateSubscription`); `school/internal/app/mirror.go` | ⓘ`school/internal/app`: `TestIntegrationAC50ReplaceSubjects`, `TestIntegrationMirrorSubscriptionStatus`; ⓘ`billing/internal/app`: `TestIntegrationUpdateSubscription` |
| BR-39 | `specs/contracts/events.md`; `school/api/events.go`; `billing/api/events.go` | `school/api`: `TestEventJSONShape`, `TestSchoolCreatedThroughBus`, `TestContractsDocumentMatchesCode`; `billing/api`: `TestSubscriptionUpdatedJSONShape`, `TestContractsDocumentMatchesCode`; ⓘ`school/internal/app`: `TestIntegrationAC41CreateSchool` (payload publicado) |

## 3. Modelo de dados (§5)

| Item | Código | Testes |
|---|---|---|
| 4 collections `sch_*`, índices (único parcial de CNPJ, único parcial do ano `ACTIVE`, parcial do outbox, turma única, disciplina única por turma) | `school/internal/store/store.go` (`EnsureIndexes`), `docs.go` | ⓘ`school/internal/store`: `TestIntegrationIndexes`, `TestIntegrationOneActiveYearUnderRace`; ⓘ`compose`: `TestIntegrationComposeIndexes` |
| `bill_subscriptions` e índices | `billing/internal/store/store.go` | ⓘ`billing/internal/store`: `TestIntegrationIndexes`; ⓘ`compose`: `TestIntegrationComposeIndexes` |
| `searchName` (busca sem acento) | `school/internal/store/docs.go` (`searchKey`) | ⓘ`school/internal/store`: `TestIntegrationListSchools` |

## 4. Requisitos funcionais (§6)

| ID | Código | Testes |
|---|---|---|
| FR-34 | `school/internal/app/school.go` (`CreateSchool`: ano antes da escola, outbox, convites); `school/internal/httpapi/httpapi.go` (`createSchool`) | ⓘ`school/internal/app`: `TestIntegrationAC41CreateSchool`, `TestIntegrationCreateSchoolValidationAndInviteErrors`, `TestIntegrationCreateSchoolYearFailureWritesNothing`; `school/internal/httpapi`: `TestCreateSchoolInviteErrors`; ⓘ`e2e`: `TestIntegrationSchoolHTTP` |
| FR-35 | `school/internal/domain/school.go` (`NormalizeCreateSchool`, `ValidCNPJ`, `CurrentYear`) | `school/internal/domain`: `TestValidCNPJ`, `TestNormalizeDocument`, `TestNormalizeSchoolName`, `TestNormalizeCreateSchool`, `TestCurrentYearSaoPaulo`; ⓘ`school/internal/app`: `TestIntegrationAC43Document` |
| FR-36 | `school/internal/app/school.go` (`ListSchools`); `school/internal/store/store.go` (`ListSchools`) | ⓘ`school/internal/app`: `TestIntegrationListSchools`; ⓘ`school/internal/store`: `TestIntegrationListSchools`; `school/internal/httpapi`: `TestListSchoolsSubscription`; ⓘ`e2e`: `TestIntegrationSchoolHTTP` |
| FR-37 | `school/internal/app/school.go` (`CurrentSchool`, `UpdateCurrentSchool`); `school/internal/domain/school.go` (`Apply`) | `school/internal/domain`: `TestSchoolApply`; ⓘ`school/internal/app`: `TestIntegrationCurrentSchool`; ⓘ`e2e`: `TestIntegrationSchoolHTTP` |
| FR-38 | `school/internal/app/years.go` (`ListAcademicYears`, `CreateAcademicYear`) | `school/internal/domain`: `TestAcademicYearTransitions`; ⓘ`school/internal/app`: `TestIntegrationAC44AcademicYears` |
| FR-39 | `school/internal/domain/academic_year.go` (`Activate`, `Close`); `school/internal/store/store.go` (`UpdateAcademicYearStatus`) | `school/internal/domain`: `TestAcademicYearTransitions`; ⓘ`school/internal/store`: `TestIntegrationAcademicYears`, `TestIntegrationOneActiveYearUnderRace`; ⓘ`school/internal/app`: `TestIntegrationAC44AcademicYears` |
| FR-40 | `school/internal/domain/academic_year.go` (`AllowsClassGroupChanges`) | ⓘ`school/internal/app`: `TestIntegrationAC44AcademicYears`, `TestIntegrationAC50ReplaceSubjects`; ⓘ`e2e`: `TestIntegrationSchoolHTTP` |
| FR-41 | `school/internal/app/class_groups.go` (`CreateClassGroup`, `resolveSubjects`, `checkTeachers`) | `school/internal/domain`: `TestCheckSubjectRequests`, `TestPlanSubjectsCreate`; ⓘ`school/internal/app`: `TestIntegrationCreateClassGroup`, `TestIntegrationAC45Matrix`, `TestIntegrationAC46Duplicates`, `TestIntegrationAC47Teachers` |
| FR-42 | `school/internal/domain/class_group.go` (`NameKey`, `NewClassGroup`, `Shift`) | `school/internal/domain`: `TestNameKey`, `TestNewClassGroup` |
| FR-43 | `school/internal/app/class_groups.go` (`ListClassGroups`, `enrich`) | ⓘ`school/internal/app`: `TestIntegrationAC48TeacherVisibility`, `TestIntegrationNF08FixedCalls`; ⓘ`e2e`: `TestIntegrationSchoolHTTP` |
| FR-44 | `school/internal/app/class_groups.go` (`GetClassGroup`) | ⓘ`school/internal/app`: `TestIntegrationAC48TeacherVisibility`, `TestIntegrationAC49OtherSchool` |
| FR-45 | `school/internal/domain/access.go` (`VisibleSubjects`); `school/internal/store/store.go` (`ClassGroupIDsForTeacher`) | `school/internal/domain`: `TestVisibleSubjects`; ⓘ`school/internal/store`: `TestIntegrationClassGroupIDsForTeacher`; ⓘ`school/internal/app`: `TestIntegrationAC48TeacherVisibility` |
| FR-46 | `school/internal/app/class_groups.go` (`ReplaceSubjects`); `school/internal/domain/class_group.go` (`PlanSubjects`); `school/internal/store/store.go` (`SaveSubjects`) | `school/internal/domain`: `TestPlanSubjectsReplace`; ⓘ`school/internal/store`: `TestIntegrationSubjects`; ⓘ`school/internal/app`: `TestIntegrationAC50ReplaceSubjects` |
| FR-47 | `school/internal/domain/class_group.go` (`Apply`); `school/internal/domain/access.go` (`CanChangeClassGroup`); `school/internal/app/class_groups.go` (`UpdateClassGroup`) | `school/internal/domain`: `TestClassGroupApply`, `TestCanChangeClassGroup`; ⓘ`school/internal/app`: `TestIntegrationAC56Permissions` |
| FR-48 | `billing/internal/app/service.go` (`HandleSchoolCreated`); `billing/internal/domain/subscription.go` (`NewSubscription`); `billing/module.go` (assina no bus) | `billing/internal/domain`: `TestNewSubscription`; ⓘ`billing/internal/app`: `TestIntegrationHandleSchoolCreated`, `TestIntegrationAC42`; ⓘ`billing`: `TestIntegrationModuleClient` |
| FR-49 | `billing/internal/app/service.go` (`GetSubscription`, `UpdateSubscription`); `billing/internal/httpapi/httpapi.go` | `billing/internal/domain`: `TestSubscriptionApply`; ⓘ`billing/internal/app`: `TestIntegrationUpdateSubscription`; ⓘ`billing`: `TestIntegrationSubscriptionHTTP` |
| FR-50 | `billing/api/client.go` (`BillingClient`); `billing/internal/app/service.go` (`TeacherSeats`, `GetSubscriptions`, `CanConsumeAi`, `CheckSeatEntry`) | `billing/internal/domain`: `TestBlockedAndAi`; ⓘ`billing/internal/app`: `TestIntegrationBillingClient`, `TestIntegrationCheckSeatEntry`; ⓘ`billing/internal/store`: `TestIntegrationBySchools` |
| FR-51 | `identity/internal/store/store.go` (`CountTeacherSeats`, `HasPendingInvite`); `identity/internal/app/ports.go` (`occupiesSeat`) | ⓘ`identity/internal/store`: `TestIntegrationCountTeacherSeats`; ⓘ`identity/internal/app`: `TestIntegrationSeatCountPendingOnly` |
| FR-52 | `billing/internal/domain/seats.go` (`CheckSeatEntry`); `identity/internal/app/ports.go` (`checkSeats`), `members.go` (convite, reativação, troca de papel) | `billing/internal/domain`: `TestCheckSeatEntry`; ⓘ`identity/internal/app`: `TestIntegrationAC52Seats`; ⓘ`e2e`: `TestIntegrationSeatsAndSubscription` |
| FR-53 | `billing/internal/domain/subscription.go` (`Apply` aceita reduzir); `billing/internal/domain/seats.go` (`Usage`) | `billing/internal/domain`: `TestSubscriptionApply`, `TestUsage`; ⓘ`e2e`: `TestIntegrationSeatsAndSubscription` |
| FR-54 | `billing/internal/domain/subscription.go` (`Blocked`); `billing/internal/domain/seats.go` | `billing/internal/domain`: `TestBlockedAndAi`, `TestCheckSeatEntry`; ⓘ`identity/internal/app`: `TestIntegrationAC53Suspended`; ⓘ`e2e`: `TestIntegrationSeatsAndSubscription` |
| FR-55 | `school/internal/app/school.go` (`SeatUsage`); `school/internal/httpapi/httpapi.go` (`seats`) | ⓘ`school/internal/app`: `TestIntegrationSeatUsage`; ⓘ`e2e`: `TestIntegrationSchoolHTTP`, `TestIntegrationSeatsAndSubscription` |
| FR-56 | `school/internal/app/mirror.go`; `school/internal/domain/school.go` (`StatusForSubscription`) | `school/internal/domain`: `TestStatusForSubscription`; ⓘ`school/internal/app`: `TestIntegrationMirrorSubscriptionStatus`; ⓘ`e2e`: `TestIntegrationSeatsAndSubscription` |

## 5. Critérios de aceite (§7)

| ID | Testes | Pacote |
|---|---|---|
| AC-41 | ⓘ`TestIntegrationAC41CreateSchool` (escola, ano, convites, `SchoolCreated`); ⓘ`TestIntegrationSchoolHTTP` (pela API, com assinatura de 10 vagas na listagem) | `school/internal/app`; `e2e` |
| AC-42 | ⓘ`TestIntegrationAC42BillingDown` (Mongo recusando a gravação de verdade, reentrega depois de reinício); ⓘ`TestIntegrationAC42`; ⓘ`TestIntegrationAC42OutboxPendingAfterFailure` | `e2e`; `billing/internal/app`; `school/internal/app` |
| AC-43 | ⓘ`TestIntegrationAC43Document`; ⓘ`TestIntegrationSchoolHTTP` | `school/internal/app`; `e2e` |
| AC-44 | ⓘ`TestIntegrationAC44AcademicYears`; ⓘ`TestIntegrationSchoolHTTP` | `school/internal/app`; `e2e` |
| AC-45 | ⓘ`TestIntegrationAC45Matrix`; ⓘ`TestIntegrationSchoolHTTP` (Inglês desativado pelo backoffice do catálogo, Física fora da matriz) | `school/internal/app`; `e2e` |
| AC-46 | ⓘ`TestIntegrationAC46Duplicates`; ⓘ`TestIntegrationSchoolHTTP` | `school/internal/app`; `e2e` |
| AC-47 | ⓘ`TestIntegrationAC47Teachers` (os quatro casos); ⓘ`TestIntegrationSchoolHTTP` | `school/internal/app`; `e2e` |
| AC-48 | ⓘ`TestIntegrationAC48TeacherVisibility`; ⓘ`TestIntegrationSchoolHTTP` | `school/internal/app`; `e2e` |
| AC-49 | ⓘ`TestIntegrationAC49OtherSchool`; ⓘ`TestIntegrationSchoolHTTP` | `school/internal/app`; `e2e` |
| AC-50 | ⓘ`TestIntegrationAC50ReplaceSubjects` (mesmo `_id`, evento com as ativas); ⓘ`TestIntegrationSchoolHTTP` | `school/internal/app`; `e2e` |
| AC-51 | `TestCheckSubjectAccess`; ⓘ`TestIntegrationAC51SubjectAccess` | `school/internal/domain`; `school/internal/app` |
| AC-52 | ⓘ`TestIntegrationSeatsAndSubscription` (pela API); ⓘ`TestIntegrationAC52Seats`; `TestCheckSeatEntry` | `e2e`; `identity/internal/app`; `billing/internal/domain` |
| AC-53 | ⓘ`TestIntegrationSeatsAndSubscription`; ⓘ`TestIntegrationAC53Suspended` | `e2e`; `identity/internal/app` |
| AC-54 | ⓘ`TestIntegrationSeatsAndSubscription`; ⓘ`TestIntegrationMirrorSubscriptionStatus`; ⓘ`TestIntegrationSubscriptionHTTP` | `e2e`; `school/internal/app`; `billing` |
| AC-55 | ⓘ`TestIntegrationAC55SchoolMustExist` (5 operações do backoffice); ⓘ`TestIntegrationSchoolHTTP` | `identity/internal/app`; `e2e` |
| AC-56 | ⓘ`TestIntegrationAC56Permissions`; ⓘ`TestIntegrationAC44AcademicYears`; `TestPermissionMatrix`; ⓘ`TestIntegrationSchoolHTTP` | `school/internal/app`; `school/internal/domain`; `e2e` |
| AC-57 | `TestCheckSubjectAccess` (caso "AC-57"); ⓘ`TestIntegrationAC51SubjectAccess` (caso "AC-57 professor de POR pede MAT") | `school/internal/domain`; `school/internal/app` |

## 6. Não funcionais (§8)

| ID | Como foi verificado | Resultado |
|---|---|---|
| NF-08 | ⓘ`school/internal/app`: `TestIntegrationNF08FixedCalls` (catálogo e identity falsos contando chamadas) | 30 turmas → 1 chamada de séries, 1 de disciplinas, 1 de usuários, 0 de vínculo. A busca das turmas do professor usa `IXSCAN` em `schoolId_1_teacherUserId_1` (ⓘ`TestIntegrationTeacherQueryUsesIndex`, `explain` sem hint). |
| NF-09 | `go test -cover` | `school/internal/domain` 99,0%; `billing/internal/domain` 100%. |
| NF-10 | `shared/events`: `TestDispatcherStartStop` (roda no início e a cada intervalo); ⓘ`cmd/api`: `TestIntegrationOutboxOnBootAndRoutes` (pendente publicado no boot) | Intervalo padrão de 30 s (`events.DefaultOutboxInterval`); o cadastro também publica na hora (`SetFlusher`). |

## 7. Decisões (§10)

| ID | Onde está | Teste que a sustenta |
|---|---|---|
| D-17 | `school/internal/store/store.go` (`CreateSchool` com `outbox[]`) | ⓘ`school/internal/store`: `TestIntegrationOutbox`; ⓘ`e2e`: `TestIntegrationAC42BillingDown` |
| D-18 | Sem `TRIAL`/`TRIALING` (`billing/api/events.go`, `billing/internal/domain/subscription.go`); sem limite de turmas; vagas de professor | `billing/internal/domain`: `TestBlockedAndAi` (`TRIALING` inválido); ⓘ`school/internal/app`: `TestIntegrationNF08FixedCalls` (30 turmas sem limite) |
| D-19 | `identity/internal/app/ports.go` (`occupiesSeat`); `identity/internal/store/store.go` (`CountTeacherSeats`) | ⓘ`identity/internal/store`: `TestIntegrationCountTeacherSeats`; `billing/internal/domain`: `TestCheckSeatEntry` ("coordenador não ocupa vaga") |
| D-20 | `billing/internal/domain/subscription.go` (`Blocked`) | ⓘ`e2e`: `TestIntegrationSeatsAndSubscription` (turmas seguem com a assinatura suspensa) |
| D-21 | `school/internal/app/mirror.go` | ⓘ`school/internal/app`: `TestIntegrationMirrorSubscriptionStatus` |
| D-22 | `identity/internal/app/ports.go` (`SetPorts`); `cmd/api/compose/compose.go` | ⓘ`e2e`: todos (usam a montagem real); ⓘ`identity/internal/app`: `TestIntegrationAC55SchoolMustExist` |
| D-23 | `school/internal/domain/academic_year.go`; índice único parcial `schoolId_1_activeYear` | `school/internal/domain`: `TestAcademicYearTransitions`; ⓘ`school/internal/store`: `TestIntegrationOneActiveYearUnderRace` |
| D-24 | `school/internal/domain/class_group.go` (`PlanSubjects`) | `school/internal/domain`: `TestPlanSubjectsReplace`; ⓘ`school/internal/store`: `TestIntegrationSubjects` |
| D-25 | `school/internal/app/class_groups.go` (`teacherProblem`) | ⓘ`school/internal/app`: `TestIntegrationAC47Teachers` |
| D-26 | `school/internal/domain/class_group.go` (`NameKey`) | `school/internal/domain`: `TestNameKey`; ⓘ`school/internal/app`: `TestIntegrationAC46Duplicates` |
| D-27 | `school/api/events.go` (`TeacherSeats`, `PlanCode` no `SchoolCreated`) | `school/api`: `TestEventJSONShape`; ⓘ`billing/internal/app`: `TestIntegrationHandleSchoolCreated` |
| D-28 | `identity/internal/app/ports.go` (conferência antes da gravação, sem contador); `billing/internal/app/service.go` (sem assinatura = `ACTIVE` com zero vagas) | ⓘ`billing/internal/app`: `TestIntegrationCheckSeatEntry`. A corrida aceita não tem teste (é a lacuna). |

## 8. Cobertura do PRD

| PRD | Estado |
|---|---|
| RF-SC-01 | Completo (FR-34..FR-37), com o cadastro pelo backoffice (D-11 da SPEC-002). |
| RF-SC-02 | Completo (FR-38..FR-40), com as transições da D-23. |
| RF-SC-03 | Completo (FR-41, FR-42, FR-47). |
| RF-SC-04 | Substituído (D-18): sem limite de turmas, a criação de turma não consulta o billing. A assinatura suspensa também não barra turma (corte suave, D-20; AC-53). |
| RF-SC-05 | Completo (FR-41, FR-46), com histórico de disciplinas (D-24). |
| RF-SC-06 | Completo (FR-43..FR-45). |
| RF-SC-07 | Completo (`SchoolClient`, §6.4). |
| RF-BI-01 | Adaptado (D-18): a assinatura nasce `ACTIVE` com as vagas e o plano do cadastro (D-27), sem `TRIALING` nem limites genéricos. |
| RF-BI-02 | Adaptado: o backoffice altera plano, status, vagas e fim do período. Só `SubscriptionUpdated` é publicado; a suspensão vai nele (`status`), sem um `SubscriptionSuspended` à parte. |
| RF-BI-03 | Adaptado (FR-50): `canCreateClassGroup` saiu (D-18); `CanConsumeAi` fica, e entram `TeacherSeats`, `GetSubscriptions` e `CheckSeatEntry`. Cobrança real fora. |
| DO-03..DO-06 | Completos; DO-05 com o lado da escola (turmas e disciplinas do professor). |
| SPEC-002 FR-33 | Fechada (AC-55). |

## 9. Além da spec

| Item | Código | Testes |
|---|---|---|
| Montagem única da API (`compose`) usada pelo `main` e pelos testes | `cmd/api/compose/compose.go` | ⓘ`compose`: `TestIntegrationComposeIndexes`; ⓘ`e2e`: todos |
| Testes de ponta a ponta da API e `make test-e2e` | `cmd/api/e2e/`, `Makefile` | ⓘ`e2e`: `TestIntegrationSchoolHTTP`, `TestIntegrationSeatsAndSubscription`, `TestIntegrationAC42BillingDown` |
| `httpx.Code` (código do envelope em resposta de sucesso) | `shared/httpx/httpx.go` | `shared/httpx`: `TestWriteErrorTable` |
| Ano letivo gravado antes da escola (sem duplicata em nova tentativa) | `school/internal/app/school.go`; `school/internal/store/store.go` (`DeleteAcademicYear`) | ⓘ`school/internal/app`: `TestIntegrationCreateSchoolYearFailureWritesNothing`, `TestIntegrationAC43Document` |
| Aceite concorrente de convite: perdedor sempre recebe 404 (defeito da SPEC-002) | `identity/internal/app/members.go` (`AcceptInvite`) | ⓘ`identity/internal/app`: `TestIntegrationAcceptConcurrent` (100 de 100 rodadas) |
| Verificação manual com `make run-jwt` | — | T-12: escola com 2 vagas, aceite, turma, 3º professor → 402 |

## 10. Lacunas conhecidas

1. **Corrida na última vaga** (D-28): dois convites ou reativações simultâneos na última vaga podem passar juntos.
   Aceito, sem contador atômico.
2. **Histórico da assinatura:** cada PATCH sobrescreve plano, status e vagas; só ficam o último autor e a data. Criar
   `bill_subscription_events` quando a cobrança real entrar.
3. **`PAST_DUE` sem IA** (FR-50, `CanConsumeAi` só `ACTIVE`): levantado na T-04 como mais duro que o corte suave da
   D-20; ficou como a spec manda. Decidir até a SPEC-004, que é onde tem efeito.
4. **Espelho de status sem outbox** (BR-38): se o assinante falhar, a escola fica com o status anterior até a próxima
   alteração da assinatura.
5. **Sem CI** (T-15 da SPEC-001 adiada): os testes só rodam quando alguém roda. Opção sem custo: hook local de
   `pre-push` com `make test-integration`.
6. **Herdadas da SPEC-002** e ainda abertas: teto de sessões (antes de publicar), "esqueci minha senha", desativação de
   usuário pela API.
