# Rastreabilidade — SPEC-004 IA pedagógica e créditos

Requisito → código → teste. Caminhos relativos a `backend/`; `ai/` = `services/pedagogical-ai/`. Testes marcados
com ⓘ são de integração: rodam com `MONGO_TEST_URI` (`make test-integration`; os de ponta a ponta também com
`make test-e2e`) e são pulados sem ela. `e2e` = `cmd/api/e2e/`, a API inteira pela mesma montagem da produção
(`cmd/api/compose`), com o adaptador real da Anthropic contra o mock local (`cmd/mock-anthropic/anthropicmock`).

Estado em 2026-12-15, branch `reestruturacao-didax`, depois da T-15. Sem CI (T-15 da SPEC-001 adiada): tudo foi
verificado localmente. Nenhum teste chama a API real da Anthropic (NF-11).

---

## 1. Arquitetura (§3)

| ID | Código | Testes |
|---|---|---|
| AR-11 | `ai/internal/llm/claude.go` (único import do SDK); `ai/internal/llm/generator.go` (porta `Generator`); `archtest/rules.go` (regra AR-11, todas as versões do SDK) | `archtest`: `TestImportRules` (casos AR-11), `TestAC14RealCodebase` |
| AR-12 | `config/config.go` (`ANTHROPIC_BASE_URL` → `AI.BaseURL`); `ai/internal/llm/claude.go` (`Config.BaseURL`); `ai/module.go` | `config`: `TestAIValues`, `TestAIRealCallsGuard`; `pedagogical-ai/internal/llm`: `TestConfigBaseURL`; ⓘ`e2e`: `TestIntegrationAICycle` |

## 2. Regras de negócio (§4)

| ID | Código | Testes |
|---|---|---|
| BR-40 | `ai/internal/domain/credits.go` (`Cost`, `CreditTableVersion`); `ai/internal/domain/ledger.go` (versão em cada débito) | `pedagogical-ai/internal/domain`: `TestCreditTable`, `TestLedgerEntries`; ⓘ`pedagogical-ai/internal/app`: `TestIntegrationGenerateLesson` |
| BR-41 | `ai/internal/store/store.go` (`SaveWallet` por `version`); `ai/internal/app/wallet.go` (`updateWallet`: laço do compare-and-set e `MONTHLY_RESET` na renovação) | ⓘ`pedagogical-ai/internal/store`: `TestIntegrationWallet`, `TestIntegrationConcurrentReservations`; ⓘ`pedagogical-ai/internal/app`: `TestIntegrationUpdateWalletConcurrent`, `TestIntegrationUpdateWalletGivesUp`, `TestIntegrationSubscriptionUpdated` |
| BR-42 | `ai/internal/domain/wallet.go` (`Reserve`: cota, depois extras); `ai/internal/app/charge.go` (`reserve`) | `pedagogical-ai/internal/domain`: `TestReserve`; ⓘ`pedagogical-ai/internal/app`: `TestIntegrationGenerateInsufficient`, `TestIntegrationGenerateMixedOrigins` |
| BR-43 | `ai/internal/app/charge.go` (`settle`: resultado → débito → retirada; `release` sem cancelamento); `ai/internal/app/generate.go`, `transform.go` | ⓘ`pedagogical-ai/internal/app`: `TestIntegrationGenerateFailures`, `TestIntegrationGenerateClientGone`, `TestIntegrationGenerateLedgerDown`, `TestIntegrationTransformAttempts`; ⓘ`e2e`: `TestIntegrationAICycle` |
| BR-44 | `ai/internal/app/wallet.go` (`Sweep`, `Sweeper`); `ai/internal/app/service.go` (`StaleAfter`); `ai/module.go` (`Start`/`Stop`); `cmd/api/main.go` (sobe com o despachante) | `pedagogical-ai/internal/domain`: `TestStale`, `TestConfirmAndRelease`; `pedagogical-ai/internal/app`: `TestStaleAfter`; ⓘ`pedagogical-ai/internal/app`: `TestIntegrationSweep`, `TestIntegrationSweepKeepsGoingOnError`, `TestIntegrationSweeperStartStop`; ⓘ`pedagogical-ai/internal/store`: `TestIntegrationStaleWallets` |
| BR-45 | `ai/internal/store/store.go` (`InsertLedger` só inserção, `_id` idempotente); `ai/internal/domain/ledger.go` | `pedagogical-ai/internal/domain`: `TestLedgerEntries`; ⓘ`pedagogical-ai/internal/store`: `TestIntegrationLedger` |
| BR-46 | `ai/internal/app/ratelimit.go` | `pedagogical-ai/internal/app`: `TestRateLimitPerUser`, `TestRateLimitPerSchool`; ⓘ`pedagogical-ai/internal/app`: `TestIntegrationGenerateRateLimited`, `TestIntegrationTransformRefusals`; `pedagogical-ai/internal/httpapi`: `TestErrorMapping` (429 com `Retry-After`) |
| BR-47 | `ai/internal/llm/generator.go` (`Call`), `pricing.go`; `ai/internal/app/charge.go` (`recordCall` sem cancelamento); `ai/internal/store/store.go` (`InsertCall`, `CostBetween`) | `pedagogical-ai/internal/llm`: `TestCost`, `TestFailures`, `TestCutMidStream`; ⓘ`pedagogical-ai/internal/store`: `TestIntegrationCalls`; ⓘ`pedagogical-ai/internal/app`: `TestIntegrationGenerateLesson`, `TestIntegrationGenerateFailures`, `TestIntegrationClarify`; ⓘ`e2e`: `TestIntegrationAICycle` |
| BR-48 | `ai/internal/prompts/prompts.go` (`quote`, regra de isolamento no sistema); `ai/internal/prompts/messages.go` | `pedagogical-ai/internal/prompts`: `TestGenerateMessageIsolation`, `TestTasks`, `TestTransformMessageLesson` |
| BR-49 | `ai/internal/llm/schemas.go` (ferramentas estritas); `ai/internal/llm/claude.go` (recusa, `max_tokens`, JSON inválido → 502); `ai/internal/domain/postprocess.go` (`InvalidOutput`); `shared/httpx/httpx.go` (502 com a mensagem do serviço) | `pedagogical-ai/internal/llm`: `TestFailures`, `TestToolChoiceAuto`; `pedagogical-ai/internal/domain`: `TestGeneratedValidate`; `shared/httpx`: `TestWriteErrorGatewayKeepsServiceMessage`; `pedagogical-ai/internal/httpapi`: `TestErrorMapping`; ⓘ`e2e`: `TestIntegrationAICycle` |
| BR-50 | `ai/internal/domain/postprocess.go` (`PostProcess`, `CleanBNCC`, `FitStageDurations`, `AlignAnnual`) | `pedagogical-ai/internal/domain`: `TestPostProcessLesson`, `TestPostProcessAnnual`, `TestFitStageDurations`; ⓘ`pedagogical-ai/internal/app`: `TestIntegrationGenerateFailures`; ⓘ`e2e`: `TestIntegrationAIBookUpload` |
| BR-51 | `ai/internal/app/charge.go` (`actionCtx`); `ai/internal/httpapi/httpapi.go` (`extendDeadline`); `ai/internal/llm/claude.go` (streaming, erro → 503) | ⓘ`pedagogical-ai/internal/app`: `TestIntegrationGenerateDeadline`; `pedagogical-ai/internal/httpapi`: `TestActionOutlivesServerWriteTimeout`, `TestErrorMapping`; `pedagogical-ai/internal/llm`: `TestFailures`; ⓘ`e2e`: `TestIntegrationAICycle` |
| BR-52 | `ai/internal/app/transform.go` (`revise`: até 3 tentativas, um débito) | ⓘ`pedagogical-ai/internal/app`: `TestIntegrationTransformAttempts`, `TestIntegrationTransformRefusals` |
| BR-53 | `ai/internal/domain/actions.go` (`CheckRevision` e guardas) | `pedagogical-ai/internal/domain`: `TestCheckRevisionSection`, `TestCheckRevisionAll`, `TestKeepTeacherFields`, `TestRevisedDuration`, `TestCheckRevisionBNCC`, `TestCheckRevisionAnnual`, `TestKeepAnnualStructure`; ⓘ`pedagogical-ai/internal/app`: `TestIntegrationTransform` |

## 3. Modelo de dados (§5)

| Item | Código | Testes |
|---|---|---|
| `ai_wallets`, `ai_usage_ledger`, `ai_calls`, `ai_lesson_plans` e índices (único em `schoolId`, parcial das reservas, únicos parciais de idempotência e adaptação) | `ai/internal/store/docs.go`, `store.go` (`EnsureIndexes`); `cmd/api/compose/compose.go` | ⓘ`pedagogical-ai/internal/store`: `TestIntegrationIndexes`, `TestIntegrationPlanUniqueness`; ⓘ`compose`: `TestIntegrationComposeIndexes`; ⓘ`pedagogical-ai`: `TestIntegrationModule` |

## 4. Requisitos funcionais (§6)

| ID | Código | Testes |
|---|---|---|
| FR-57 | `ai/internal/app/wallet.go` (`HandleSchoolCreated`, `Subscribe`); `cmd/api/compose/compose.go` | ⓘ`pedagogical-ai/internal/app`: `TestIntegrationSchoolCreatedIdempotent`, `TestIntegrationSubscribeThroughBus`; ⓘ`compose`: `TestIntegrationComposeAIWallet`; ⓘ`e2e`: `TestIntegrationAICycle` |
| FR-58 | `ai/internal/app/wallet.go` (`HandleSubscriptionUpdated`); `ai/internal/domain/wallet.go` (`SetAllowance`) | `pedagogical-ai/internal/domain`: `TestSetAllowance`; ⓘ`pedagogical-ai/internal/app`: `TestIntegrationSubscriptionUpdated`; ⓘ`compose`: `TestIntegrationComposeAIWallet` |
| FR-59 | `ai/internal/app/wallet.go` (`Wallet`); `ai/internal/httpapi/httpapi.go` (`wallet`) | ⓘ`pedagogical-ai/internal/app`: `TestIntegrationWalletView`, `TestIntegrationLedgerLimits`; `pedagogical-ai/internal/httpapi`: `TestWallet`; ⓘ`e2e`: `TestIntegrationAICycle` |
| FR-60 | `ai/internal/app/wallet.go` (`BackofficeWallet`, `monthBounds`); `ai/internal/httpapi/httpapi.go` (`backofficeWallet`) | ⓘ`pedagogical-ai/internal/app`: `TestIntegrationGrantAndBackofficeWallet`, `TestIntegrationLedgerLimits`; `pedagogical-ai/internal/app`: `TestMonthBounds`; `pedagogical-ai/internal/httpapi`: `TestWallet`; ⓘ`e2e`: `TestIntegrationAICycle` |
| FR-61 | `ai/internal/domain/wallet.go` (`Grant`); `ai/internal/app/wallet.go` (`Grant`); `ai/internal/httpapi/httpapi.go` (`grant`) | `pedagogical-ai/internal/domain`: `TestGrant`; ⓘ`pedagogical-ai/internal/app`: `TestIntegrationGrantAndBackofficeWallet`; `pedagogical-ai/internal/httpapi`: `TestWallet`; ⓘ`e2e`: `TestIntegrationAICycle` |
| FR-62 | `billing/api/limits.go`; `billing/internal/domain`, `store`, `httpapi` (`aiMonthlyCredits`); `school/internal/domain` (`CreateSchoolInput`); `school/internal/httpapi`; eventos em `specs/contracts/events.md` | `billing/internal/domain`: `TestSubscriptionAICredits`; ⓘ`billing/internal/app`: `TestIntegrationAIMonthlyCredits`; `school/internal/domain`: `TestNormalizeCreateSchoolAICredits`; `school/internal/httpapi`: `TestCreateSchoolInviteErrors`, `TestListSchoolsSubscription`; `billing/api`: `TestContractsDocumentMatchesCode`; ⓘ`e2e`: `TestIntegrationSeatsAndSubscription` |
| FR-63 | `ai/internal/domain/briefing.go` (`Normalize`, `Validate`); `ai/internal/httpapi/json.go` (`BriefingJSON`) | `pedagogical-ai/internal/domain`: `TestBriefingNormalize`, `TestBriefingValidate`, `TestEnumsAndLabels`; `pedagogical-ai/internal/httpapi`: `TestGenerateJSON`, `TestPlanJSONRoundTrip` |
| FR-64 | `ai/internal/domain/briefing.go` (`DetectContentType`, `checkFile`, `Stored`); `ai/internal/httpapi/httpapi.go` (`readBriefing`); `ai/internal/prompts/prompts.go` (`fileBlock`) | `pedagogical-ai/internal/domain`: `TestBriefingValidate`; `pedagogical-ai/internal/httpapi`: `TestGenerateMultipart`; ⓘ`pedagogical-ai/internal/app`: `TestIntegrationGenerateBook`; ⓘ`e2e`: `TestIntegrationAIBookUpload` |
| FR-65 | `ai/internal/app/generate.go` (`prepare`, `prepareCharge`); `ai/internal/app/charge.go` (`canConsume`, `preferred`) | ⓘ`pedagogical-ai/internal/app`: `TestIntegrationGenerateRefusedBeforeReserving`; ⓘ`e2e`: `TestIntegrationAICycle` |
| FR-66 | `ai/internal/app/generate.go` (`Clarify`); `ai/internal/domain/actions.go` (`CleanQuestions`, `SkipsClarify`); `ai/internal/prompts/messages.go` (`ClarifyMessage`) | `pedagogical-ai/internal/domain`: `TestCleanQuestions`; ⓘ`pedagogical-ai/internal/app`: `TestIntegrationClarify`; `pedagogical-ai/internal/httpapi`: `TestClarify`; ⓘ`e2e`: `TestIntegrationAICycle` |
| FR-67 | `ai/internal/app/generate.go` (`SearchSkills`); `ai/internal/prompts/messages.go` (`Fold`) | ⓘ`pedagogical-ai/internal/app`: `TestIntegrationSearchSkills`, `TestIntegrationSearchSkillsNoSchool`; `pedagogical-ai/internal/httpapi`: `TestSkills`; ⓘ`e2e`: `TestIntegrationAICycle` |
| FR-68 | `ai/internal/app/generate.go` (`Generate`, `runGenerate`); `ai/internal/prompts/messages.go` (`GenerateMessage`, `SelectScope`); `ai/internal/httpapi/httpapi.go` (`generate`) | `pedagogical-ai/internal/prompts`: `TestGenerateMessageFull`, `TestGenerateMessageVariants`, `TestSelectScope`; ⓘ`pedagogical-ai/internal/app`: `TestIntegrationGenerateLesson`, `TestIntegrationGenerateAnnual`; `pedagogical-ai/internal/httpapi`: `TestGenerateJSON`; ⓘ`e2e`: `TestIntegrationAICycle` |
| FR-69 | `ai/internal/llm/progress.go` (`keyScanner`); `ai/internal/httpapi/httpapi.go` (`eventStream`); `cmd/mock-anthropic/anthropicmock` (um parâmetro por delta, como a API real) | `pedagogical-ai/internal/llm`: `TestKeyScanner`, `TestGenerateLesson`; `pedagogical-ai/internal/httpapi`: `TestGenerateStream`; `cmd/mock-anthropic/anthropicmock`: `TestLessonStream`, `TestParameterChunks`; ⓘ`e2e`: `TestIntegrationAICycle` |
| FR-70 | `ai/internal/app/generate.go` (`replay`); `ai/internal/app/charge.go` (`opPrefix`, `checkKey`); `ai/internal/store/store.go` (índice único parcial) | ⓘ`pedagogical-ai/internal/app`: `TestIntegrationGenerateIdempotency`, `TestIntegrationGenerateKeyRace`; ⓘ`pedagogical-ai/internal/store`: `TestIntegrationPlanUniqueness`; ⓘ`e2e`: `TestIntegrationAICycle` |
| FR-71 | `ai/internal/app/transform.go` (`Transform`, `revise`); `ai/internal/domain/actions.go` (`NewTransformRequest`); `ai/internal/prompts/messages.go` (`TransformMessage`) | `pedagogical-ai/internal/domain`: `TestActionsCatalog`, `TestNewTransformRequest`; `pedagogical-ai/internal/prompts`: `TestTransformMessageLesson`; ⓘ`pedagogical-ai/internal/app`: `TestIntegrationTransform`, `TestIntegrationTransformRefusals`, `TestIntegrationTransformConcurrentEdit`; `pedagogical-ai/internal/httpapi`: `TestTransformAndAdapt` |
| FR-72 | `ai/internal/domain/actions.go` (`AllowedForAnnual`, seção forçada); `ai/internal/prompts/prompts.go` (`ForTransform`) | `pedagogical-ai/internal/domain`: `TestNewTransformRequest`, `TestCheckRevisionAnnual`; `pedagogical-ai/internal/prompts`: `TestTransformMessageAnnual`; ⓘ`pedagogical-ai/internal/app`: `TestIntegrationTransformAnnual` |
| FR-73 | `ai/internal/app/transform.go` (`Adapt`, `existingAdaptation`); `ai/internal/app/plans.go` (`Adaptations`); `ai/internal/domain/actions.go` (`CheckAdaptable`, `AdaptationLabel`) | `pedagogical-ai/internal/domain`: `TestCheckAdaptable`; ⓘ`pedagogical-ai/internal/app`: `TestIntegrationAdapt`, `TestIntegrationAdaptFailureAndRace`, `TestIntegrationAdaptInProgress`; `pedagogical-ai/internal/httpapi`: `TestTransformAndAdapt`; ⓘ`e2e`: `TestIntegrationAICycle` |
| FR-74 | `ai/internal/app/plans.go` (`CreateManual`); `ai/internal/domain/plan.go` (`CheckManual`) | `pedagogical-ai/internal/domain`: `TestManualAndEdit`; ⓘ`pedagogical-ai/internal/app`: `TestIntegrationCreateManual`; `pedagogical-ai/internal/httpapi`: `TestPlans` |
| FR-75 | `ai/internal/app/plans.go` (`ListPlans`, `GetPlan`, `authorNames`); `ai/internal/store/store.go` (`ListPlans`, cursor); `ai/internal/domain/access.go` | `pedagogical-ai/internal/domain`: `TestAccess`; ⓘ`pedagogical-ai/internal/store`: `TestIntegrationListPlans`; ⓘ`pedagogical-ai/internal/app`: `TestIntegrationListAndGet`; `pedagogical-ai/internal/httpapi`: `TestPlans`; ⓘ`e2e`: `TestIntegrationAICycle` |
| FR-76 | `ai/internal/app/plans.go` (`UpdatePlan`, `DeletePlan`); `ai/internal/domain/plan.go` (`Apply`); `ai/internal/domain/access.go` (`CheckDelete`) | `pedagogical-ai/internal/domain`: `TestManualAndEdit`, `TestAccess`; ⓘ`pedagogical-ai/internal/app`: `TestIntegrationUpdateAndDelete`, `TestIntegrationUpdatePlanRace`; `pedagogical-ai/internal/httpapi`: `TestPlans` |

## 5. Critérios de aceite (§7)

| ID | Código | Testes |
|---|---|---|
| AC-58 | `ai/internal/app/wallet.go` (`HandleSchoolCreated`) | ⓘ`pedagogical-ai/internal/app`: `TestIntegrationSchoolCreatedIdempotent`; ⓘ`e2e`: `TestIntegrationAICycle` |
| AC-59 | `ai/internal/app/generate.go` | ⓘ`pedagogical-ai/internal/app`: `TestIntegrationGenerateLesson`; ⓘ`e2e`: `TestIntegrationAICycle` |
| AC-60 | `ai/internal/domain/wallet.go` (`Reserve`) | ⓘ`pedagogical-ai/internal/app`: `TestIntegrationGenerateInsufficient`; ⓘ`e2e`: `TestIntegrationAICycle` |
| AC-61 | `ai/internal/domain/wallet.go` (`Reserve`); `ai/internal/domain/ledger.go` (`DebitEntry`) | `pedagogical-ai/internal/domain`: `TestReserve`; ⓘ`pedagogical-ai/internal/app`: `TestIntegrationGenerateMixedOrigins` |
| AC-62 | `ai/internal/app/generate.go`, `charge.go` (`release`) | ⓘ`pedagogical-ai/internal/app`: `TestIntegrationGenerateFailures`; `pedagogical-ai/internal/llm`: `TestFailures`; ⓘ`e2e`: `TestIntegrationAICycle` |
| AC-63 | `ai/internal/app/wallet.go` (`Sweep`) | ⓘ`pedagogical-ai/internal/app`: `TestIntegrationSweep` |
| AC-64 | `ai/internal/store/store.go` (compare-and-set); `ai/internal/app/charge.go` (`reserve`) | ⓘ`pedagogical-ai/internal/store`: `TestIntegrationConcurrentReservations`; ⓘ`pedagogical-ai/internal/app`: `TestIntegrationGenerateConcurrent` |
| AC-65 | `ai/internal/domain/wallet.go` (`Rollover`); `ai/internal/app/wallet.go` (`updateWallet` grava o `MONTHLY_RESET`) | `pedagogical-ai/internal/domain`: `TestRollover`; ⓘ`pedagogical-ai/internal/app`: `TestIntegrationSubscriptionUpdated`, `TestIntegrationWalletView` |
| AC-66 | `ai/internal/app/generate.go` (`replay`), `charge.go` (`opPrefix`) | ⓘ`pedagogical-ai/internal/app`: `TestIntegrationGenerateIdempotency`; ⓘ`e2e`: `TestIntegrationAICycle` |
| AC-67 | `ai/internal/app/charge.go` (`canConsume`); `billing/internal/domain` (`CanConsumeAi`, D-31) | `billing/internal/domain`: `TestBlockedAndAi`; ⓘ`pedagogical-ai/internal/app`: `TestIntegrationGenerateRefusedBeforeReserving`; ⓘ`e2e`: `TestIntegrationAICycle` |
| AC-68 | `ai/internal/app/generate.go` (acesso pelo `SchoolClient`) | ⓘ`pedagogical-ai/internal/app`: `TestIntegrationGenerateRefusedBeforeReserving`; ⓘ`e2e`: `TestIntegrationAICycle` |
| AC-69 | `ai/internal/app/generate.go` (`Clarify`); `ai/internal/prompts/messages.go` (respostas na tag de dados) | `pedagogical-ai/internal/prompts`: `TestGenerateMessageFull`; ⓘ`pedagogical-ai/internal/app`: `TestIntegrationClarify`, `TestIntegrationGenerateLesson`; ⓘ`e2e`: `TestIntegrationAICycle` |
| AC-70 | `ai/internal/httpapi/httpapi.go` (`eventStream`) | `pedagogical-ai/internal/httpapi`: `TestGenerateStream`; ⓘ`pedagogical-ai/internal/app`: `TestIntegrationGenerateFailures`; ⓘ`e2e`: `TestIntegrationAICycle` |
| AC-71 | `ai/internal/domain/postprocess.go` (`AlignAnnual`) | `pedagogical-ai/internal/domain`: `TestPostProcessAnnual`; ⓘ`pedagogical-ai/internal/app`: `TestIntegrationGenerateAnnual`; ⓘ`e2e`: `TestIntegrationAICycle` |
| AC-72 | `ai/internal/httpapi/httpapi.go` (`readBriefing`); `ai/internal/domain/briefing.go` | `pedagogical-ai/internal/httpapi`: `TestGenerateMultipart`; ⓘ`pedagogical-ai/internal/app`: `TestIntegrationGenerateBook`; ⓘ`e2e`: `TestIntegrationAIBookUpload` |
| AC-73 | `ai/internal/app/transform.go`; `ai/internal/domain/actions.go` (`MergeSection`, `KeepTeacherFields`) | ⓘ`pedagogical-ai/internal/app`: `TestIntegrationTransform`; ⓘ`e2e`: `TestIntegrationAICycle` |
| AC-74 | `ai/internal/app/transform.go` (`revise`) | ⓘ`pedagogical-ai/internal/app`: `TestIntegrationTransformAttempts` |
| AC-75 | `ai/internal/app/transform.go` (`Adapt`) | ⓘ`pedagogical-ai/internal/app`: `TestIntegrationAdapt`; ⓘ`e2e`: `TestIntegrationAICycle` |
| AC-76 | `ai/internal/app/plans.go`; `ai/internal/domain/access.go` | ⓘ`pedagogical-ai/internal/app`: `TestIntegrationListAndGet`; ⓘ`e2e`: `TestIntegrationAICycle` |
| AC-77 | `ai/internal/app/wallet.go` (`Grant`, `HandleSubscriptionUpdated`) | ⓘ`pedagogical-ai/internal/app`: `TestIntegrationSubscriptionUpdated`, `TestIntegrationGrantAndBackofficeWallet`; ⓘ`compose`: `TestIntegrationComposeAIWallet` |
| AC-78 | `ai/internal/app/ratelimit.go` | `pedagogical-ai/internal/app`: `TestRateLimitPerUser`; ⓘ`pedagogical-ai/internal/app`: `TestIntegrationGenerateRateLimited` |
| AC-79 | `ai/internal/prompts/prompts.go` (`quote`); `ai/internal/llm/schemas.go` (saída sempre pelo schema) | `pedagogical-ai/internal/prompts`: `TestGenerateMessageIsolation`, `TestPromptsAskForTool`; `pedagogical-ai/internal/llm`: `TestFailures` |
| AC-80 | `ai/internal/domain/postprocess.go` (`CleanBNCC`) | `pedagogical-ai/internal/domain`: `TestPostProcessLesson`; ⓘ`pedagogical-ai/internal/app`: `TestIntegrationGenerateFailures`; ⓘ`e2e`: `TestIntegrationAIBookUpload` |

## 6. Requisitos não funcionais

| ID | Código | Testes |
|---|---|---|
| NF-11 | `config/config.go` (`AI_ALLOW_REAL_CALLS`, `RealCallsBlocked`); `ai/module.go` (sem gerador quando bloqueado); `cmd/mock-anthropic`; `Makefile` (`run-mock-ai`, `run-jwt-mock`) | `config`: `TestAIRealCallsGuard`; ⓘ`pedagogical-ai`: `TestIntegrationModuleNoGeneratorWhenBlocked`, `TestIntegrationModuleStatus`; `pedagogical-ai/internal/llm`: `TestConfigBaseURL`; `cmd/mock-anthropic/anthropicmock`: `TestLessonStream`, `TestFaults`; ⓘ`e2e`: `TestIntegrationAICycle` |
| NF-12 | `ai/internal/domain` (97,7% de cobertura em 2026-12-15) | `pedagogical-ai/internal/domain`: `TestReserve`, `TestPostProcessLesson`, `TestCheckRevisionAll` (suíte do pacote) |
| NF-13 | `ai/internal/app/charge.go` (`loadTarget`: 3 chamadas fixas ao catálogo); `ai/internal/app/plans.go` (`authorNames` numa ida) | ⓘ`pedagogical-ai/internal/app`: `TestIntegrationGenerateLesson`, `TestIntegrationTransform` (mapa inteiro de chamadas), `TestIntegrationListAndGet` |

## 7. Decisões

| ID | Código | Testes |
|---|---|---|
| D-29 | `ai/internal/domain/credits.go` | `pedagogical-ai/internal/domain`: `TestCreditTable` |
| D-30 | `ai/internal/domain/wallet.go` (`Rollover` sem acumular, `Grant`, `SetAllowance`); FR-62 | `pedagogical-ai/internal/domain`: `TestRollover`, `TestGrant`, `TestSetAllowance`; ⓘ`billing/internal/app`: `TestIntegrationAIMonthlyCredits` |
| D-31 | `billing/internal/domain` (`CanConsumeAi` só com `ACTIVE`) | `billing/internal/domain`: `TestBlockedAndAi`; ⓘ`e2e`: `TestIntegrationAICycle` (`SUSPENDED` e `PAST_DUE`) |
| D-32 | `ai/internal/prompts/files/*.md` (cabeçalhos de modelo, esforço e limite); `config/config.go` (`AI_MODEL`) | `pedagogical-ai/internal/prompts`: `TestTasks`; `pedagogical-ai/internal/llm`: `TestAnnualClarifyTransform`; ⓘ`e2e`: `TestIntegrationAICycle` (modelo por ferramenta) |
| D-33 | escopo: bloco A (geração, ações, adaptações, plano gravado simples) | ⓘ`e2e`: `TestIntegrationAICycle` |
| D-34 | `ai/internal/store/store.go` (`InsertCall`, `CostBetween`); ledger só de créditos | ⓘ`pedagogical-ai/internal/store`: `TestIntegrationCalls`; ⓘ`pedagogical-ai/internal/app`: `TestIntegrationGrantAndBackofficeWallet` |
| D-35 | `ai/internal/domain/wallet.go` (reservas embutidas); `ai/internal/app/wallet.go` (`Sweep`) | ⓘ`pedagogical-ai/internal/store`: `TestIntegrationConcurrentReservations`; ⓘ`pedagogical-ai/internal/app`: `TestIntegrationSweep` |
| D-36 | `ai/internal/httpapi/httpapi.go` (rotas) | `pedagogical-ai/internal/httpapi`: `TestPlans`, `TestGenerateJSON`; ⓘ`pedagogical-ai`: `TestIntegrationModule` (14 rotas) |

## 8. Cobertura do PRD

| ID | Código | Testes |
|---|---|---|
| DO-06 | carteira pelo `SchoolCreated`, débito no ledger, bloqueio por saldo e por assinatura | ⓘ`e2e`: `TestIntegrationAICycle`; ⓘ`compose`: `TestIntegrationComposeAIWallet` |
| DO-01 | AR-11 somada às fronteiras da SPEC-001 | `archtest`: `TestImportRules`, `TestAC14RealCodebase` |
