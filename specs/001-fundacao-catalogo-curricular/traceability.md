# Rastreabilidade — SPEC-001 Fundação e Catálogo Curricular

Requisito → código → teste. Caminhos relativos a `backend/`. Testes marcados com ⓘ são de integração: rodam com
`MONGO_TEST_URI` (`make test-integration`) e são pulados sem ela (NF-04).

Estado em 2026-12-15, branch `reestruturacao-didax`, depois da T-14. A T-15 (CI) foi adiada: tudo abaixo foi
verificado localmente, nada roda em CI.

---

## 1. Fronteiras (§3.2, DO-01)

| ID | Código | Testes |
|---|---|---|
| AR-01 | `archtest/rules.go` (`checkImport`); pastas `internal/` bloqueiam no compilador | `archtest`: `TestImportRules`, `TestAC17SyntheticViolations`, `TestLoaderFindsViolationsInFixtureModule`, `TestAC14RealCodebase` |
| AR-02 | `archtest/rules.go` | `TestImportRules`, `TestAC17SyntheticViolations`, `TestLoaderFindsViolationsInFixtureModule` |
| AR-03 | `archtest/rules.go`; `gateway/gateway.go` recebe `Module`, não importa serviço | `TestImportRules`, `TestLoaderFindsViolationsInFixtureModule` |
| AR-04 | `archtest/rules.go` (`isStdlib`, `moduleRoots`); `services/curriculum/api/client.go` importa só `context` | `TestImportRules`, `TestNewModuleRootIsNotStdlib`, `TestLoaderFindsViolationsInFixtureModule` |
| AR-05 | `archtest/rules.go` (`checkLiterals`, `ServicePrefixes`) | `TestLiteralRules`, `TestUnknownServiceNeedsPrefix`, `TestServicePrefixesCoverPRD`, `TestLoaderFindsViolationsInFixtureModule` |
| AR-06 | `archtest/rules.go` | `TestImportRules` |

## 2. Infraestrutura transversal (§4)

| ID | Código | Testes |
|---|---|---|
| BR-01 | `shared/httpx/httpx.go` (`WriteError`, `ErrorBody`) | `shared/httpx`: `TestWriteErrorTable`, `TestWriteErrorDetails`, `TestWriteErrorDefaultMessage` |
| BR-02 | `shared/mongox/mongox.go` (`Translate`); todo erro do `store` passa por ela | `shared/mongox`: `TestTranslateUnit`, ⓘ`TestIntegrationDuplicateKeyIsConflict`, ⓘ`TestIntegrationFindOneEmptyIsNotFound` |
| BR-03 | `shared/httpx/httpx.go` | `TestWriteErrorInternalHidesEverything`, `TestWriteErrorClientErrorHidesCause`, `TestTranslateKeepsDriverMessageOutOfMessage`, `gateway`: `TestAuthenticatorInternalErrorIs500` |
| BR-04 | `gateway/middleware.go` (`recoverPanics`) | `gateway`: `TestAC12PanicBecomes500WithoutStack`, `TestPanicAfterWriteKeepsStatus`, `TestAbortHandlerIsRepanicked` |
| BR-05 | `shared/events/events.go` (`MemoryBus.Publish`) | `shared/events`: `TestDeliveryOrderAndSynchronous`, `TestNestedPublishDoesNotDeadlock` |
| BR-06 | `shared/events/events.go` (`deliver`, `SubscriberError`) | `TestAC13FailingSubscriberDoesNotBlockAndDedupe`, `TestPanicInSubscriberIsContained`, `TestAllFailuresJoined` |
| BR-07 | `shared/events/events.go` (`deliveryKey` com o tipo) | `TestAC13FailingSubscriberDoesNotBlockAndDedupe`, `TestDedupeIsPerSubscriberAndEventID` |
| BR-08 | `shared/events/events.go` (`Subscribe`) | `TestDuplicateSubscriberPanics`, `TestSubscribeRejectsEmptyArguments` |
| BR-09 | `gateway/devauth.go` | `gateway`: `TestDevHeaderAuthenticate` |
| BR-10 | `config/config.go` (`Load`, `DevAuthAllowed`); `gateway/devauth.go` (`NewDevHeaderAuthenticator`) | `config`: `TestBR10DevAuthOnlyInLocalOrTest`; `gateway`: `TestNewDevHeaderAuthenticatorBR10`; `cmd/api`: `TestAC11ProductionWithDevAuthExits` |
| BR-11 | `gateway/middleware.go` (`authenticate`) | `TestAC10EveryRouteButHealthzRequiresAuth`, `TestAC10WithDevHeaderAuthenticator`, `TestHealthzIsPublicAndOK`, `TestAuthenticatorWithoutUserIsUnauthenticated` |
| BR-12 | `gateway/middleware.go` (`requirePlatformAdmin`) | `TestBackofficeRequiresPlatformAdmin`; `httpapi`: `TestAC07BackofficeRequiresAdmin` |
| BR-13 | `gateway/middleware.go` (`requestID`, `accessLog`) | `TestRequestID`, `TestAccessLogHasUser` |
| BR-14 | `cmd/api/main.go` (um `mongo.Client`, `Database` entregue ao módulo); `shared/mongox/mongox.go` (`Connect`) | ⓘ`cmd/api`: `TestIntegrationServeAndShutdown`; ⓘ`TestIntegrationConnectAndPing` |
| BR-15 | `cmd/api/main.go` (`MONGO_INDEX_TIMEOUT`); `shared/mongox/mongox.go` (`EnsureIndexes`); `store.EnsureIndexes` | ⓘ`TestIntegrationEnsureIndexesIsIdempotent`, ⓘ`TestIntegrationEnsureIndexesConflictingDefinitionFails`, ⓘ`TestIntegrationEnsureIndexesRespectsDeadline`, ⓘ`store`: `TestIntegrationIndexes` |
| BR-16 | Nenhum código cita `bncc_skills` | ⓘ`seed`: `TestIntegrationAC16LegacyCollectionUntouched` |

## 3. Catálogo curricular (§5)

| ID | Código | Testes |
|---|---|---|
| FR-01 | `domain/catalog.go` (`GradeLevelCodes`, `StageForGradeCode`, `AgeGroupForGradeCode`); `domain/validate.go` (`NormalizeGradeLevel`) | `domain`: `TestCatalogCodes`, `TestNormalizeGradeLevel` |
| FR-02 | `domain/catalog.go` (`SubjectCodes`); `domain/validate.go` (`NormalizeSubject`) | `TestCatalogCodes`, `TestNormalizeSubject` |
| FR-03 | `domain/validate.go` (`ValidateMatrix`); `app/service.go` (`UpsertMatrix`) | `TestValidateMatrix`; ⓘ`app`: `TestIntegrationBackoffice`, `TestIntegrationMatrixUnknownInDatabase` |
| FR-04 | `domain/validate.go` (`ValidateBnccSkill`) | `TestValidateBnccSkill` |
| FR-05 | `store/store.go` sem métodos de remoção; `httpapi/httpapi.go` sem `DELETE` | `store`: `TestFR05RepoHasNoDeleteMethods`; `httpapi`: `TestAC15NoDeleteRoutes` |
| FR-06 | `store/store.go` (upserts com `$setOnInsert` de `_id`, `code`, `createdAt`) | ⓘ`store`: `TestIntegrationUpsertGradeLevel`, `TestIntegrationUpsertSubject`; ⓘ`TestIntegrationBackofficeCycle` |
| BR-17 | `seed/seed.go` (`go:embed data/*.json`); `seed/data/bncc.json` idêntico ao da `d0d46d2` | `seed`: `TestLoadEmbeddedData` |
| BR-18 | `store/store.go` (`insertMissing`) | ⓘ`store`: `TestIntegrationSeedOnlyInsertsMissing`; ⓘ`seed`: `TestIntegrationAC02SeedKeepsBackofficeChanges` |
| BR-19 | `cmd/api/main.go` (`SEED_CURRICULUM`, `-seed-only`) | ⓘ`seed`: `TestIntegrationAC01SeedIsIdempotent`; ⓘ`cmd/api`: `TestIntegrationSeedOnly` |
| BR-20 | `domain/bncc.go` (`TargetCodesFor`, `efComponentSubject`, `emAreaSubjects`, `eiTargets`) | `domain`: `TestTargetCodesForTable`, `TestYearRangeAllFaixasDoDataset`, `TestBnccComponent` |
| BR-21 | `domain/bncc.go` (sem descarte) | `seed`: `TestLoadEmbeddedData` (1.580 / 606 / 3.707) |
| BR-22 | `domain/bncc.go` (`ResolveTargets`); `seed/seed.go` (`LoadFS` valida antes de gravar) | `TestResolveTargets`, `TestTargetCodesForRejectsUnknownData`; `seed`: `TestLoadFSTargetOutsideCatalog`, `TestLoadFSRejectsBadData`; ⓘ`TestIntegrationInvalidDataWritesNothing` |
| §5.4 | `httpapi/httpapi.go`; `services/curriculum/module.go` (`Mount`) | `httpapi`: todos; ⓘ`services/curriculum`: `TestIntegrationQueryErrors`, `TestIntegrationBackofficeCycle` |
| §5.5, RF-CU-06 | `api/client.go`; `app/client.go`; `app/service.go`; `module.go` (`Client`) | ⓘ`app`: `TestIntegrationGradeQueries`, `TestIntegrationBatches`, `TestIntegrationValidateBadGrade`, `TestIntegrationValidateInactiveMatrixEntry`; ⓘ`TestIntegrationModuleEndToEnd` |

## 4. Critérios de aceite (§7)

| AC | Teste | Pacote |
|---|---|---|
| AC-01 | ⓘ`TestIntegrationAC01SeedIsIdempotent` (e manual: boot + `mongosh`) | `seed` |
| AC-02 | ⓘ`TestIntegrationAC02SeedKeepsBackofficeChanges` | `seed` |
| AC-03 | ⓘ`TestIntegrationAC03GradeLevels` | `services/curriculum` |
| AC-04 | ⓘ`TestIntegrationAC04BnccEF`; ⓘ`TestIntegrationSeededSkillsByPair` | `services/curriculum`, `seed` |
| AC-05 | ⓘ`TestIntegrationAC05BnccEM`; ⓘ`TestIntegrationSeededSkillsByPair` | `services/curriculum`, `seed` |
| AC-06 | ⓘ`TestIntegrationAC06Validate` | `app` |
| AC-07 | `TestAC07BackofficeRequiresAdmin` | `httpapi` |
| AC-08 | `TestUpsertServiceErrors`; ⓘ`TestIntegrationBackofficeCycle` | `httpapi`, `services/curriculum` |
| AC-09 | ⓘ`TestIntegrationAC09UniqueIndexIsConflict`, ⓘ`TestIntegrationConcurrentUpsertsSameCode` | `store` |
| AC-10 | `TestAC10EveryRouteButHealthzRequiresAuth`, `TestAC10WithDevHeaderAuthenticator` | `gateway` |
| AC-11 | `TestAC11ProductionWithDevAuthExits` (processo real); `TestBR10DevAuthOnlyInLocalOrTest` | `cmd/api`, `config` |
| AC-12 | `TestAC12PanicBecomes500WithoutStack` | `gateway` |
| AC-13 | `TestAC13FailingSubscriberDoesNotBlockAndDedupe` | `shared/events` |
| AC-14 | `TestAC14RealCodebase` | `archtest` |
| AC-15 | `TestAC15NoDeleteRoutes` | `httpapi` |
| AC-16 | ⓘ`TestIntegrationAC16LegacyCollectionUntouched` | `seed` |
| AC-17 | `TestAC17SyntheticViolations` | `archtest` |
| AC-18 | ⓘ`TestIntegrationAC18BnccEI` (API); ⓘ`TestIntegrationAC18EIOrdering` (client) | `services/curriculum`, `app` |
| AC-19 | ⓘ`TestIntegrationAC19BnccER` (API); ⓘ`TestIntegrationAC19AndEFOrder` (client) | `services/curriculum`, `app` |

## 5. Não funcionais (§8)

| ID | Como foi verificado | Resultado |
|---|---|---|
| NF-01 | `make lint` (gofmt + go vet) | Verde. Sem CI (T-15 adiada): só local. |
| NF-02 | `go test -cover` | `domain` 99,2%; `shared/errs` 100%, `events` 100%, `httpx` 98,4%, `mongox` 100%, `mongotest` 89,2%, `reqctx` 100%, `sys` 100%. |
| NF-03 | ⓘ`store`: `TestIntegrationNF03BnccQueryUsesTargetsIndex` (`explain`: `IXSCAN` no índice dos alvos, sem `COLLSCAN`; a consulta real usa o mesmo `hint`). Medição: 300 chamadas por cenário à API local com o catálogo completo. | p95: 7º ano + POR (108 itens) 4,2 ms; Infantil 5 + EI (93) 3,0 ms; 7º ano sem disciplina (277) 4,8 ms. Limite: 100 ms. |
| NF-04 | `shared/mongox/mongotest` (`URI` faz `t.Skip`) | Sem `MONGO_TEST_URI`, os testes ⓘ aparecem como `SKIP` e a suíte passa. |

## 6. Decisões (§9)

| ID | Onde está | Teste que a sustenta |
|---|---|---|
| D-01 | `curr_bncc_skills.targets[]`: `store/docs.go`, `store/store.go` (`$elemMatch`) | ⓘ`TestIntegrationListBnccSkills` (par cruzado não casa) |
| D-02 | `domain/bncc.go` (`emAreaSubjects`) | `TestTargetCodesForTable` (`EM13CNT101`, `EM13LGG101`, `EM13CHS101`) |
| D-03 | `isActive` em `curr_grade_subjects` | ⓘ`TestIntegrationValidateInactiveMatrixEntry`, ⓘ`TestIntegrationSubjectsForGrade` |
| D-04 | `config/config.go` (padrão `didax`); `docker-compose.yml` | `config`: `TestDefaults`. Banco de produção pendente. |
| D-05 | `seed/data/matrix.json` | `seed`: `TestLoadEmbeddedMatrix`. Cargas semanais provisórias. |
| D-06 | `gateway/gateway.go` (`APIPrefix = /api/v1/`) | `gateway`: `TestRouterRejectsBadPatterns`. `render.yaml` ainda em `/v1` (ajustar no deploy). |
| D-07 | `domain/catalog.go`, `domain/bncc.go`, `seed/data/*.json`, `app/service.go` (`OrderForGrade`) | `TestTargetCodesForTable`, `TestOrderForGrade`, AC-18, AC-19 |
| D-08 | `domain/catalog.go` (17 séries, 15 disciplinas) | `TestCatalogCodes`, `TestLoadEmbeddedData` |

## 7. Cobertura do PRD

| PRD | Estado nesta spec |
|---|---|
| RF-GW-01 | **Parcial.** Gateway, `RequestContext` e porta `Authenticator` prontos; só o autenticador por cabeçalhos (local/test). Token real na SPEC-002. |
| RF-GW-02 | Fora de escopo (SPEC-002/003). |
| RF-SH-01 | Completo (BR-01..BR-04). |
| RF-SH-02 | Completo, em memória (BR-05..BR-08). Sem durabilidade; sem serviço de terceiros por decisão de 15/12. |
| RF-CU-01..RF-CU-05 | Completo (FR-01..FR-06, com o catálogo ampliado por D-07/D-08). |
| RF-CU-06 | Completo (§5.5), mais `ListBnccSkills` para a SPEC-004. |
| DO-01 | Completo localmente (`archtest`). Sem CI (T-15 adiada). |
| DO-02 | Completo (seed idempotente; nenhuma rota escolar cria série ou disciplina: só o backoffice). |
| DO-03 | Lado do catálogo completo (`ValidateGradeAndSubjects` → `errs.Invalid`). O 422 na rota de turma é da SPEC-003. |

## 8. Além da spec

| Item | Código | Testes |
|---|---|---|
| Trava de banco local (`MONGO_LOCAL_PORT`) | `config/config.go` (`checkLocalMongo`) | `config`: `TestLocalMongoLock`; `cmd/api`: `TestRunLocalLockBlocksBoot` |
| Leitura do `.env` (ambiente vence o arquivo) | `config/dotenv.go` | `TestWithDotEnv`, `TestWithDotEnvBadLineHidesContent`, `cmd/api`: `TestRunReadsEnvFile` |
| Banco descartável por teste | `shared/mongox/mongotest` | `TestDBName`, `TestDropRefusesForeignDatabase`, ⓘ`TestIntegrationDatabaseIsDroppedAfterTest` |
| Deploy da Vercel só na `main` | `frontend/`, `backoffice/`, `landing-page/vercel.json` | Sem teste automatizado; confirmação no próximo push (sem status `Vercel – …` nos commits da branch). |

## 9. Lacunas conhecidas

1. **Sem CI** (T-15 adiada): lint, testes e `archtest` só rodam localmente. Nada impede um PR de entrar com fronteira quebrada.
2. **BR-16 não tem guarda estática.** O `archtest` (AR-05) só reconhece nomes com prefixo de serviço; uma referência a `bncc_skills` passaria. Hoje nenhum código a cita, e o AC-16 testa o seed.
3. **`render.yaml`** ainda aponta para o sistema antigo (`/v1/healthz`, `MONGO_DB=didax`); o banco de produção está pendente (D-04).
4. **EventBus sem durabilidade**: evento não entregue se perde num reinício. A SPEC-003 decide sobre outbox no Mongo.
5. **Cargas semanais da matriz** (D-05) são provisórias.
