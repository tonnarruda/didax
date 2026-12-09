# RASTREABILIDADE — Plano de Aula

Requisito → implementação → teste. Caminhos relativos a `backend/`.

Legenda: **✅** implementado e testado · **⚠️** implementado, teste não executado ·
**⛔** fora de escopo (motivo em [spec.md §9](spec.md#9-fora-de-escopo-declarado)).

---

## Requisitos funcionais

| ID | Implementação | Teste | |
|---|---|---|:-:|
| FR-01 | `app/plans/service.go` `Create` | `TestCreateManual`, `TestCreateRequiresTitle`, `TestCreateReturns201WithPlan` | ✅ |
| FR-02 | `app/plans/service.go` `Generate` | `TestGenerateWithAI`, `TestGenerateReturns201` | ✅ |
| FR-03 | `domain/lessonplan/plan.go` `Duplicate` · `service.go` `Duplicate` | `TestDuplicate`, `TestDuplicateResetsOwnershipAndHistory`, `TestDuplicateIsDeepCopy` | ✅ |
| FR-04 | `domain/lessonplan/wizard.go` | `TestGenerateValidatesWizard`, `TestGenerateWithAI` | ✅ |
| FR-05 | `domain/lessonplan/content.go` `Info` | `TestNewPlanRequiresTitle`, `TestRoundTripPreservesEveryField` | ✅ |
| FR-06 | `content.go` `Content.Objectives` | `TestCreateManual`, `TestListFiltersAndSearch` | ✅ |
| FR-07 | `content.go` `Content.Competencies` | `TestGenerateWithAI` (AC-03), `TestGeneratedValidateRequiresBNCC` | ✅ |
| FR-08 | `content.go` `Content.Skills` | idem FR-07 | ✅ |
| FR-09 | `content.go` `Syllabus`/`Methodology`/`Notes` | `TestVersionHistory`, `TestExportFormats` | ✅ |
| FR-10 | `content.go` `Stage` | `TestAIActionOnSection`, `TestDiffStagesFieldByField` | ✅ |
| FR-11 | `content.go` `Resources`/`Assessment`/`Activity` | `TestAIGenerateActionsReplaceSections` | ✅ |
| FR-12 | `content.go` `Homework` | `TestAIGenerateActionsReplaceSections` | ✅ |
| FR-13 | `plan.go` `Apply` · `service.go` `Update` | `TestApplyPatchOnlyTouchesSentFields`, `TestUpdateIsPartialAndVersions` | ✅ |
| FR-14 | `service.go` `persistChange`/`writeSnapshot` | `TestUpdateIsPartialAndVersions`, `TestApplyPatchWithoutChangeDoesNotVersion` | ✅ |
| FR-15 | `app/plans/versions.go` `Versions`/`Version` | `TestVersionHistory`, `TestVersionRoutes` | ✅ |
| FR-16 | `versions.go` `RestoreVersion` | `TestVersionHistory`, `TestRestoreCurrentVersionConflicts` | ✅ |
| FR-17 | `domain/lessonplan/version.go` `DiffSnapshots` | `TestDiffDetectsScalarAndListChanges`, `TestDiffStagesFieldByField`, `TestDiffStageAddedAndRemoved` | ✅ |
| FR-18 | `service.go` `checkExpectedVersion` · `adapters/mongo/repo.go` `Update` | `TestConcurrentUpdateIsRejected`, `TestUpdateVersionConflictIs409`, `TestUpdateOptimisticLock` | ⚠️ |
| FR-19 | `domain/lessonplan/query.go` · `mongo/repo.go` `listFilter` | `TestListFiltersAndSearch`, `TestListHidesArchivedAndTrashedByDefault`, `TestListSharedOnly`, `TestListFilters` | ⚠️ |
| FR-20 | `content.go` `SearchTerms` · `query.go` `SearchTokens` | `TestSearchTermsCoversProseAndBNCCCodes`, `TestListFiltersAndSearch` | ✅ |
| FR-21 | `query.go` `Cursor` · `mongo/repo.go` `List` | `TestListPagination`, `TestListPaginationIsTotalOrdered` | ⚠️ |
| FR-22 | `plan.go` `SetFavorite` | `TestFavorite`, `TestFavoriteDoesNotVersion` | ✅ |
| FR-23 | `plan.go` `Archive`/`Unarchive` | `TestArchiveRoundTrip`, `TestArchiveRoundTripPreservesOriginStatus` | ✅ |
| FR-24 | `plan.go` `Trash`/`Restore` | `TestTrashRestoreAndPurge` | ✅ |
| FR-25 | `service.go` `PurgeTrash` · `cmd/api/main.go` `runPurgeJob` | `TestTrashRestoreAndPurge`, `TestPurgeDue`, `TestFindPurgeable` | ⚠️ |
| FR-26 | `service.go` `Onboarding` | `TestOnboarding`, `TestOnboardingRoute` | ✅ |
| FR-37 | `plan.go` `EnsurePurgeable` · `service.go` `Purge`/`EmptyTrash`/`purge` · `repo.go` `DeleteVersions` | `TestPurgeDeletesPlanAndHistory`, `TestPurgeIsOwnerOrAdminOnly`, `TestPurgeCrossTenantIsNotFound`, `TestEmptyTrashPurgesOnlyOwnTrashedPlans`, `TestEmptyTrashOnEmptyTrashIsNoop`, `TestPurgeRoutes`, `TestEmptyTrashRoute` | ✅ |
| FR-27 | `plan.go` `AddShare` · `app/plans/shares.go` | `TestShareAndSharedEditorCanEdit`, `TestAddShareIsIdempotentPerTarget`, `TestShareRoutes` | ✅ |
| FR-28 | `plan.go` `RemoveShare` | `TestShareAndSharedEditorCanEdit`, `TestRemoveShareNotFound` | ✅ |
| FR-29 | `permissions.go` `Can` | `TestShareEditGrantsEditButNotDeleteOrShare`, `TestShareViewIsReadOnly` | ✅ |
| FR-30 | `app/plans/export.go` | `TestExportFormats`, `TestExportRoutes` | ✅ |
| FR-31 | `app/plans/ai.go` `ApplyAI` | `TestAIActionOnSection`, `TestAIRoutes` | ✅ |
| FR-32 | `ai.go` `ApplyAI` · `adapters/ai/fake.go` | `TestAIGenerateActionsReplaceSections` | ✅ |
| FR-33 | `domain/lessonplan/ai.go` `BuildHandoff` | `TestAIHandoffDoesNotTouchPlan`, `TestBuildHandoffProjectsPlan`, `TestAIRoutes` | ✅ |
| FR-34 | `service.go` `wrapAIError` | `TestAIFailureLeavesPlanIntact`, `TestGenerateAIUnavailableLeavesNoTrace`, `TestGenerateAIFailureIs503AndRetryable` | ✅ |
| FR-35 | `ports/ports.go` · `adapters/analytics` | `TestAnalyticsEventCoverage` | ✅ |
| FR-36 | `analytics.Track` sem retorno de erro | garantido por assinatura (não há caminho de falha a testar) | ✅ |
| FR-38 | `domain/lessonplan/annual.go` `Kind` · `plan.go` `kindOf` · `adapters/mongo/doc.go` | `TestPlanKindAndAnnualPatch`, `TestAnnualPlanRoundTripAndKindFilter` (Mongo) | ✅ |
| FR-39 | `domain/lessonplan/annual.go` `Annual` | `TestAnnualValidateAndHelpers`, `TestAnnualCloneIsDeep`, `TestAnnualDiffAndSearch` | ✅ |
| FR-40 | `app/plans/service.go` `Generate`/`alignAnnual` · `adapters/ai/annual.go` · `prompts/plano-anual.md` | `TestGenerateAnnualUsesSchoolCalendar`, `TestClaudeGeneratesAnnualFromBook`, `TestGeneratedAnnualContract` | ✅ |
| FR-41 | `httpapi/dto_annual.go` · `app/plans/export_annual.go` · `frontend/src/components/AnnualPlanEditor.jsx` | `TestAnnualPlanLifecycle`, `TestExportAnnualPlan`, E2E `plano_anual_livro.spec.ts` | ✅ |
| FR-42 | `app/reports/coverage.go` `fillPlanned` | `TestCoveragePlannedVsCovered` | ✅ |
| FR-43 | `domain/lessonplan/ai.go` `BuildHandoff` | `TestAnnualHandoffSeed`, `TestApplyAIOnAnnualPlan` | ✅ |
| FR-44 | `app/plans/service.go` `termPeriods` | `TestGenerateAnnualUsesSchoolCalendar` | ✅ |
| FR-45 | `httpapi/generate_multipart.go` · `adapters/ai/annual.go` `generateBlocks` | `TestGenerateFromBook`, `TestGenerateFromBookRejectsBadInput`, `TestGenerateFromBookDropsPDF`, `TestWizardKindsAndBookBase`, E2E | ✅ |
| FR-46 | `adapters/mongo/repo.go` `listFilter` · `frontend/src/pages/PlansListPage.jsx` | `TestAnnualPlanLifecycle`, `TestAnnualPlanRoundTripAndKindFilter`, E2E | ✅ |
| FR-47 | `domain/lessonplan/annual.go` `AllowedForAnnual` · `app/plans/ai.go` · `adapters/ai/annual.go` `transformAnnual` | `TestApplyAIOnAnnualPlan`, `TestClaudeTransformAnnualKeepsStructure` | ✅ |

---

## Regras de negócio

| ID | Implementação | Teste | |
|---|---|---|:-:|
| BR-01 | `permissions.go` `CanCreate` | `TestCanCreate`, `TestCreateDeniedForCoordinator`, `TestForbiddenIs403` | ✅ |
| BR-02 | `permissions.go` `Can` (coordenador) | `TestCoordinatorViewsButDoesNotEdit`, `TestListVisibilityForCoordinator` | ⚠️ |
| BR-03 | `domain/lessonplan/ai.go` `Generated.Validate` | `TestGeneratedValidateRequiresBNCC`, `TestGenerateWithoutBNCCIsRejected` | ✅ |
| BR-04 | Edição e lixeira preservam o histórico; `Version` sem mutadores | `TestVersionHistory`, `TestSnapshotIsIndependentOfPlan`, `TestDeletePlanKeepsVersions` | ⚠️ |
| BR-04a | `service.go` `purge` apaga versões antes do plano | `TestPurgeDeletesPlanAndHistory`, `TestAutomaticPurgeAlsoDeletesHistory`, `TestTrashRestoreAndPurge` | ✅ |
| BR-05 | `service.go` `Duplicate` | `TestDuplicate`, `TestDuplicateByCoordinatorIsDenied` | ✅ |
| BR-06 | `permissions.go` `CapArchive` | `TestArchiveRoundTrip`, `TestCoordinatorViewsButDoesNotEdit` | ✅ |
| BR-07 | `plan.go` `Trash` + `TrashTTL` | `TestTrashRestoreAndPurge`, `TestPurgeDue` | ✅ |
| BR-08 | `permissions.go` `Can` (tenant) · repositórios | `TestCrossTenantIsInvisibleToEveryRole`, `TestCrossTenantAccessIsNotFound`, `TestFindByIDIsTenantScoped` | ⚠️ |
| BR-09 | `Version` sem mutadores · índice único | `TestSnapshotIsIndependentOfPlan`, `TestUniqueIndexOnVersionNumber`, `TestInsertVersionIsIdempotent` | ⚠️ |

---

## Estados e permissões

| ID | Implementação | Teste | |
|---|---|---|:-:|
| ST-01 | `plan.go` `NewPlan` | `TestNewPlanStartsAsDraft` | ✅ |
| ST-02 | `plan.go` `Publish` | `TestPublishTransition`, `TestPublish` | ✅ |
| ST-03 | `plan.go` `Archive`/`Unarchive` + `PreArchiveStatus` | `TestArchiveRoundTripPreservesOriginStatus` | ✅ |
| ST-04 | `plan.go` `Trash`/`Restore` + `PreTrashStatus` | `TestTrashSchedulesPurgeAndRestoresOriginStatus` | ✅ |
| ST-05 | `plan.go` `EnsureMutable` (lixeira) | `TestUpdateBlockedByStatus` | ✅ |
| ST-06 | `plan.go` `EnsureMutable` (arquivado) | `TestArchivedIsReadOnly`, `TestArchivedPlanEditIs409` | ✅ |
| PM-01 | `permissions.go` `CanCreate` | `TestCanCreate` | ✅ |
| PM-02 | `permissions.go` `ShareAccessFor` | `TestShareByClass`, `TestShareBySchool`, `TestListVisibilityForProfessor` | ⚠️ |
| PM-03 | `permissions.go` `Can` (coordenador) | `TestCoordinatorViewsButDoesNotEdit`, `TestDuplicateByCoordinatorIsDenied`, `TestPlanListRespectsCoordinatorScope`, `TestPermissionMatrix` | ✅ |
| PM-04 | `permissions.go` `Can` (admin) | `TestAdminHasFullAccess` | ✅ |
| PM-05 | `permissions.go` `Can` (delete/share) | `TestShareEditGrantsEditButNotDeleteOrShare`, `TestShareAndSharedEditorCanEdit` | ✅ |
| PM-06 | `permissions.go` `Authorize` | `TestProfessorWithoutShareSeesNothing`, `TestCrossTenantIs404` | ✅ |
| PM-07 | `review.go` `HiddenFromSchoolView`; `permissions.go` `Can`; `repo.go` `listFilter` | `TestCoordinationDraftVisibilityMatchesCan` | ✅ |
| PM-08 | `permissions.go` `Can` (direção) | `TestPermissionMatrix` | ✅ |
| PM-09 | `permissions.go` `Can` (publish/approve); `service.go` `SubmitForReview`/`ApproveWithReview`/`ReturnForRevision` | `TestProfessorOwnerCannotPublish`, `TestPublishByAdmin`, `TestApproveByProfessorIsDenied`, `TestReturnPlanRequiresCommentHTTP`, `TestPermissionMatrix` | ✅ |

---

## Critérios de aceite

| ID | Teste | |
|---|---|:-:|
| AC-01 | `TestCreateManual` | ✅ |
| AC-02 | `TestGenerateWithAI` | ✅ |
| AC-03 | `TestGenerateWithAI`, `TestGeneratedValidateRequiresBNCC` | ✅ |
| AC-04 | `TestUpdateIsPartialAndVersions` | ✅ |
| AC-05 | `TestPublish`, `TestLifecycleRoutes` | ✅ |
| AC-06 | `TestExportFormats`, `TestExportRoutes` | ✅ |
| AC-07 | `TestDuplicate`, `TestDuplicateReturns201` | ✅ |
| AC-08 | `TestVersionHistory`, `TestVersionRoutes` | ✅ |
| AC-09 | `TestConcurrentUpdateIsRejected`, `TestUpdateVersionConflictIs409`, `TestUpdateOptimisticLock` | ⚠️ |
| AC-10 | `TestTrashRestoreAndPurge` | ✅ |

### Documentação da API

| Item | Implementação | Teste | |
|---|---|---|:-:|
| OpenAPI 3.0.3 | `api/openapi.yaml` embutido em `api/api.go` | `TestSpecParsesAndCoversTheContract` | ✅ |
| `GET /v1/openapi.yaml` | `httpapi/docs.go` `spec` | `TestSpecIsServedPublicly` | ✅ |
| `GET /docs` (Swagger UI) | `httpapi/docs.go` `docs` | `TestDocsPageIsServedPublicly` | ✅ |
| Especificação não divergir do roteador | — | `TestSpecMatchesRouter`, `TestDocumentedRoutesRespondWithContractShape` | ✅ |

---

## Casos de teste

### Funcionais

| ID | Teste | |
|---|---|:-:|
| TC-F01 | `TestCreateManual` | ✅ |
| TC-F02 | `TestGenerateWithAI` | ✅ |
| TC-F03 | `TestUpdateIsPartialAndVersions` | ✅ |
| TC-F04 | `TestUpdateIsPartialAndVersions` (status permanece draft) | ✅ |
| TC-F05 | `TestPublish` | ✅ |
| TC-F06 | `TestDuplicate` | ✅ |
| TC-F07 | `TestVersionHistory` | ✅ |
| TC-F08 | `TestExportFormats` (markdown) | ✅ |
| TC-F09 | `TestExportFormats` (html, com escape) | ✅ |
| TC-F10 | `TestShareAndSharedEditorCanEdit` | ✅ |
| TC-F11 | `TestArchiveRoundTrip` | ✅ |
| TC-F12 | `TestTrashRestoreAndPurge` | ✅ |
| TC-F13 | `TestFavorite` | ✅ |
| TC-F14 | `TestListFiltersAndSearch`, `TestListQueryParameters` | ✅ |
| TC-F15 | `TestVersionHistory` (diff) | ✅ |
| TC-F16 | `TestAIActionOnSection` | ✅ |
| TC-F17 | `TestAIHandoffDoesNotTouchPlan` | ✅ |
| TC-F18 | `TestOnboarding` | ✅ |

### Negativos

| ID | Teste | |
|---|---|:-:|
| TC-N01 | `TestGenerateAIUnavailableLeavesNoTrace`, `TestAIFailureLeavesPlanIntact` | ✅ |
| TC-N02 | `TestGenerateAITimeout` | ✅ |
| TC-N03 | `TestGenerateWithoutBNCCIsRejected` | ✅ |
| TC-N04 | `TestExportUnsupportedFormat`, `TestExportRoutes` | ✅ |
| TC-N05 | `TestCreateDeniedForCoordinator`, `TestForbiddenIs403` | ✅ |
| TC-N06 | `TestTrashNonexistentPlan`, `TestGetNotFoundIs404` | ✅ |
| TC-N07 | `TestRestoreNonexistentVersion` | ✅ |
| TC-N08 | `TestShareWithoutPermission` | ✅ |
| TC-N09 | `TestUpdateBlockedByStatus`, `TestArchivedPlanEditIs409` | ✅ |
| TC-N10 | `TestUpdateBlockedByStatus` | ✅ |
| TC-N11 | `TestConcurrentUpdateIsRejected`, `TestUpdateVersionConflictIs409` | ✅ |
| TC-N12 | `TestCrossTenantAccessIsNotFound`, `TestCrossTenantIs404` | ✅ |

---

## Fora de escopo

| Item | Onde está registrado | |
|---|---|:-:|
| Exportação PDF / Word / Google Docs | `enums.go` `ExportFormat`; `422 unsupported_export_format` cobre a rejeição | ⛔ |
| Upload de arquivos e mídia do editor | spec.md §9 | ⛔ |
| Coautoria em tempo real | spec.md §9 — FR-18 entrega a detecção de conflito que é pré-requisito | ⛔ |
| Marketplace | spec.md §9 | ⛔ |
| Validação de código BNCC contra catálogo | `content.go` `BNCCRef`; BR-03 valida presença, não veracidade | ⛔ |

---

## Pendência de verificação

Os itens **⚠️** dependem dos testes de integração do MongoDB
(`adapters/mongo/repo_test.go`), que **ainda não foram executados** contra um
banco real: a máquina onde o módulo foi escrito não tinha `mongod` nem o daemon
do Docker ativo. Eles compilam e passam por `go vet`, e pulam com `t.Skip` sem
`MONGO_URI`.

Para fechar:

```sh
cd backend && make test-integration
```

Todo requisito ⚠️ tem **também** cobertura em memória (`memrepo`), que passa. O
que falta verificar é especificamente o comportamento do adaptador MongoDB:
índices, o filtro de visibilidade em BSON, o lock otimista via `updateOne` e a
forma do documento.
