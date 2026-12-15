# PRD: didax — Arquitetura Modular Orientada a Serviços sobre MongoDB

**Produto:** didax  
**Versão:** 3.0 (Alinhada à Estrutura Modular Orientada a Serviços)  
**Banco de Dados:** MongoDB (instância única inicial, collections prefixadas e isoladas por serviço)  
**Metodologia:** Spec-Driven Development (SDD)  
**Escopo:** `specs/`, `backend/gateway`, `backend/shared`, `backend/services/*`, `frontend`, `backoffice`, `e2e`  

---

## 1. Visão Geral e Premissas Arquiteturais

O **didax** é uma plataforma EdTech SaaS multi-tenant para gestão pedagógica e planejamento/correção assistidos por IA alinhados à BNCC. Como a estrutura base do repositório já está montada em estilo de microsserviços dentro de um monólito modular (`backend/services/*`, `backend/gateway`, `backend/shared`), este PRD especifica **todos os requisitos funcionais, contratos entre serviços, modelagem MongoDB, regras de fronteira e critérios de aceite** para implementação direta via SDD.

### Regras Invariantes do Sistema
1. **Catálogo Curricular Padrão Global:** Séries/Anos (`curr_grade_levels`), Disciplinas Padrão (`curr_subjects`), Matriz Curricular (`curr_grade_subjects`) e Habilidades BNCC (`curr_bncc_skills`) existem como dados mestres geridos exclusivamente pela plataforma/backoffice. **Escolas nunca criam ou editam séries ou disciplinas.**
2. **Hierarquia Escolar:** `Escola (sch_schools) -> Ano Letivo (sch_academic_years) -> Turma (sch_class_groups) -> Disciplinas Ofertadas na Turma (sch_class_group_subjects)`.
3. **Isolamento de Serviço no Mesmo Banco:** Todos os serviços compartilham a mesma conexão MongoDB inicialmente, mas cada serviço possui **exclusividade absoluta** sobre suas collections (identificadas por prefixo) e não executa `$lookup` ou queries diretas em collections de outro serviço.
4. **Comunicação Desacoplada:**
   * **Síncrona:** Apenas através da interface pública `services/<nome>/api/client.*` (in-memory agora, substituível por HTTP/gRPC futuramente).
   * **Assíncrona:** Apenas através do `EventBus` (`shared/events`) usando contratos tipados em `specs/contracts/events.*`.

---

## 2. Personas e Matriz de Permissões (RBAC)

| Papel (`role`) | Escopo | Permissões |
| :--- | :--- | :--- |
| **`PLATFORM_ADMIN`** | Global (`backoffice`) | Gerenciar catálogo mestre (`curr_*`), criar/editar escolas, alterar planos/limites (`bill_*`), creditar/auditar carteiras de IA (`ai_*`). |
| **`SCHOOL_ADMIN`** | Escola ativa (`schoolId`) | Editar dados da escola, abrir/fechar anos letivos, criar/arquivar turmas, ativar disciplinas padrão nas turmas, convidar/gerenciar membros da escola, visualizar carteira e consumo de IA. |
| **`COORDINATOR`** | Escola ativa (`schoolId`) | Criar/editar turmas, ativar disciplinas padrão nas turmas, alocar professores (`teacherUserId`), gerenciar/distribuir cotas de créditos de IA e visualizar planos da escola. |
| **`TEACHER`** | Turmas atribuídas (`schoolId` + `teacherUserId`) | Listar apenas turmas e disciplinas padrão vinculadas a ele; gerar planos de aula, atividades e correções; consultar habilidades BNCC e saldo disponível. |

---

## 3. Especificação Funcional por Serviço

### 3.1 `gateway` + `shared` (Infraestrutura Transversal)
* **RF-GW-01:** Validar autenticação em todas as rotas privadas e injetar `RequestContext` (`{ userId, activeSchoolId, role, isPlatformAdmin }`).
* **RF-GW-02:** Exigir header/sessão de escola ativa (`activeSchoolId`) nas rotas `/api/v1/schools/current/*` e `/api/v1/ai/*`, validando vínculo ativo via `IdentityClient`.
* **RF-SH-01:** Padronizar conversão de erros de domínio e banco (`11000` -> `409 Conflict`, falha de schema/domínio -> `422 Unprocessable Entity`, falta de permissão -> `403 Forbidden`, recurso inexistente ou de outro tenant -> `404 Not Found`).
* **RF-SH-02:** Prover `EventBus` tipado (in-memory inicialmente) com suporte a múltiplos assinantes idempotentes.

---

### 3.2 `curriculum-service` (Prefixo MongoDB: `curr_`)
* **RF-CU-01:** Manter `curr_grade_levels` (Séries/Anos) com `code` único (`EF1_01`..`EF1_05`, `EF2_06`..`EF2_09`, `EM_01`..`EM_03`), `name`, `educationStage`, `sortOrder` e `isActive`.
* **RF-CU-02:** Manter `curr_subjects` (Disciplinas Padrão) com `code` único (`MAT`, `POR`, `CIE`, `HIS`, `GEO`, `ING`, `ART`, `EDF`, `BIO`, `FIS`, `QUI`, `FIL`, `SOC`), `name` e `isActive`.
* **RF-CU-03:** Manter `curr_grade_subjects` (Matriz Curricular Padrão) vinculando `gradeLevelId` e `subjectId`, com `isMandatory` e `weeklyLessonsDefault`.
* **RF-CU-04:** Manter `curr_bncc_skills` com `code` único (ex: `EF06MA01`), `gradeLevelId`, `subjectId` e `description`.
* **RF-CU-05:** Proibir exclusão física de registros com uso histórico; inativação ocorre apenas via `isActive: false`.
* **RF-CU-06 (`CurriculumClient`):** Expor métodos públicos para outros serviços:
  * `getActiveGradeLevelById(gradeLevelId)`
  * `listSubjectsByGradeLevel(gradeLevelId)`
  * `validateGradeAndSubjects(gradeLevelId, subjectIds)` -> retorna válido ou lista de IDs inválidos/inativos.
  * `getSubjectsByIds(subjectIds)` e `getGradeLevelsByIds(gradeLevelIds)` (para enriquecimento sem `$lookup` cruzado).

---

### 3.3 `identity-service` (Prefixo MongoDB: `id_`)
* **RF-ID-01:** Gerenciar `id_users` (`name`, `email`, `passwordHash`, `isPlatformAdmin`, `isActive`, `createdAt`, `updatedAt`).
* **RF-ID-02:** Gerenciar `id_memberships` (`userId`, `schoolId`, `role`, `status`: `INVITED` | `ACTIVE` | `SUSPENDED`, `invitedAt`, `activatedAt`), permitindo que um mesmo usuário participe de múltiplas escolas.
* **RF-ID-03:** Prover login (`POST /api/v1/auth/login`) retornando perfil do usuário e seus `memberships` ativos, além de endpoint de seleção/troca de escola (`POST /api/v1/auth/select-school`).
* **RF-ID-04:** Permitir que `SCHOOL_ADMIN` convide e gerencie membros (`COORDINATOR`, `TEACHER`) exclusivamente dentro do seu `activeSchoolId`.
* **RF-ID-05 (`IdentityClient`):** Expor `verifyMembership(userId, schoolId)` e `getUsersByIds(userIds)`.

---

### 3.4 `school-service` (Prefixo MongoDB: `sch_`)
* **RF-SC-01:** Criar e gerenciar `sch_schools` (`name`, `document`, `status`: `TRIAL` | `ACTIVE` | `SUSPENDED`, `createdAt`, `updatedAt`). Ao criar uma escola, inicializar o ano letivo vigente (`ACTIVE`) e publicar o evento `SchoolCreated`.
* **RF-SC-02:** Gerenciar `sch_academic_years` (`schoolId`, `year`, `status`: `DRAFT` | `ACTIVE` | `CLOSED`), garantindo unicidade de `(schoolId, year)`.
* **RF-SC-03:** Criar `sch_class_groups` (Turmas) vinculadas a `schoolId`, `academicYearId`, `gradeLevelId` (validado via `CurriculumClient`), `name`, `shift` (`MORNING` | `AFTERNOON` | `EVENING` | `FULL_TIME`) e `status` (`ACTIVE` | `ARCHIVED`).
* **RF-SC-04:** Validar via `BillingClient` se a escola possui assinatura ativa e não atingiu o limite máximo de turmas ativas antes de criar nova turma.
* **RF-SC-05:** Registrar em `sch_class_group_subjects` as disciplinas padrão selecionadas para a turma (`schoolId`, `classGroupId`, `subjectId`, `teacherUserId`, `weeklyLessons`), validando obrigatoriamente via `CurriculumClient.validateGradeAndSubjects(gradeLevelId, subjectIds)` e via `IdentityClient.verifyMembership(teacherUserId, schoolId)` quando houver professor atribuído.
* **RF-SC-06:** Aplicar filtro automático de visibilidade:
  * `SCHOOL_ADMIN` e `COORDINATOR` visualizam todas as turmas e disciplinas do `activeSchoolId`.
  * `TEACHER` visualiza apenas turmas e disciplinas em que `teacherUserId === context.userId`.
* **RF-SC-07 (`SchoolClient`):** Expor `validateClassSubjectAccess(schoolId, classGroupId, subjectId, userId, role)` retornando `{ gradeLevelId, academicYearId }` para consumo do `pedagogical-ai-service`.

---

### 3.5 `billing-service` (Prefixo MongoDB: `bill_`)
* **RF-BI-01:** Assinar o evento `SchoolCreated` e provisionar automaticamente `bill_subscriptions` em status `TRIALING` com limites padrão (ex: máx. turmas ativas, máx. usuários, créditos iniciais de IA).
* **RF-BI-02:** Permitir ao `PLATFORM_ADMIN` alterar plano, limites e status (`TRIALING`, `ACTIVE`, `PAST_DUE`, `CANCELED`, `SUSPENDED`) via `backoffice`, publicando `SubscriptionUpdated` / `SubscriptionSuspended`.
* **RF-BI-03 (`BillingClient`):** Expor `canCreateClassGroup(schoolId, currentActiveClassCount)` e `canConsumeAi(schoolId)`.

---

### 3.6 `pedagogical-ai-service` (Prefixo MongoDB: `ai_`)
* **RF-AI-01:** Assinar `SchoolCreated` e inicializar `ai_wallets` (`schoolId`, `balanceCredits`, `monthlyAllowance`, `updatedAt`).
* **RF-AI-02:** Na criação de planos de aula (`ai_lesson_plans`), atividades ou correções:
  1. Validar via `SchoolClient.validateClassSubjectAccess(...)` se a turma e a disciplina padrão pertencem à escola e se o usuário tem acesso.
  2. Validar via `BillingClient.canConsumeAi(schoolId)` e saldo suficiente em `ai_wallets`.
  3. Utilizar `gradeLevelId` retornado pela turma para filtrar habilidades BNCC compatíveis via `CurriculumClient`.
  4. Debitar créditos de forma atômica em `ai_wallets` e registrar a operação imutável em `ai_usage_ledger`.
* **RF-AI-03:** Bloquear geração com `402 Payment Required` / `422 Unprocessable Entity` quando `balanceCredits <= 0` ou assinatura suspensa.

---

## 4. Modelagem de Collections e Índices (MongoDB)

| Serviço | Collection | Campos Principais | Índices Obrigatórios |
| :--- | :--- | :--- | :--- |
| `identity` | `id_users` | `_id, name, email, passwordHash, isPlatformAdmin, isActive, createdAt, updatedAt` | `{ email: 1 }` (`unique`) |
| `identity` | `id_memberships` | `_id, userId, schoolId, role, status, invitedAt, activatedAt` | `{ userId: 1, schoolId: 1 }` (`unique`), `{ schoolId: 1, status: 1, role: 1 }` |
| `curriculum` | `curr_grade_levels` | `_id, code, name, educationStage, sortOrder, isActive` | `{ code: 1 }` (`unique`), `{ isActive: 1, sortOrder: 1 }` |
| `curriculum` | `curr_subjects` | `_id, code, name, isActive` | `{ code: 1 }` (`unique`), `{ isActive: 1, name: 1 }` |
| `curriculum` | `curr_grade_subjects` | `_id, gradeLevelId, subjectId, isMandatory, weeklyLessonsDefault` | `{ gradeLevelId: 1, subjectId: 1 }` (`unique`), `{ gradeLevelId: 1 }` |
| `curriculum` | `curr_bncc_skills` | `_id, code, gradeLevelId, subjectId, description` | `{ code: 1 }` (`unique`), `{ gradeLevelId: 1, subjectId: 1 }` |
| `school` | `sch_schools` | `_id, name, document, status, createdAt, updatedAt` | `{ document: 1 }` (`unique`, partial string), `{ status: 1 }` |
| `school` | `sch_academic_years` | `_id, schoolId, year, status, createdAt` | `{ schoolId: 1, year: 1 }` (`unique`), `{ schoolId: 1, status: 1 }` |
| `school` | `sch_class_groups` | `_id, schoolId, academicYearId, gradeLevelId, name, shift, status, createdAt, updatedAt` | `{ schoolId: 1, academicYearId: 1, gradeLevelId: 1, name: 1, shift: 1 }` (`unique`), `{ schoolId: 1, academicYearId: 1, status: 1 }` |
| `school` | `sch_class_group_subjects` | `_id, schoolId, classGroupId, subjectId, teacherUserId, weeklyLessons, createdAt` | `{ classGroupId: 1, subjectId: 1 }` (`unique`), `{ schoolId: 1, teacherUserId: 1 }`, `{ schoolId: 1, classGroupId: 1 }` |
| `billing` | `bill_subscriptions` | `_id, schoolId, planCode, status, limits, currentPeriodStart, currentPeriodEnd, updatedAt` | `{ schoolId: 1 }` (`unique`), `{ status: 1 }` |
| `pedagogical-ai` | `ai_wallets` | `_id, schoolId, balanceCredits, monthlyAllowance, updatedAt` | `{ schoolId: 1 }` (`unique`) |
| `pedagogical-ai` | `ai_usage_ledger` | `_id, schoolId, userId, classGroupId, subjectId, feature, model, inputTokens, outputTokens, creditsUsed, createdAt` | `{ schoolId: 1, createdAt: -1 }`, `{ schoolId: 1, userId: 1, createdAt: -1 }` |
| `pedagogical-ai` | `ai_lesson_plans` | `_id, schoolId, academicYearId, classGroupId, gradeLevelId, subjectId, authorUserId, title, bnccSkillCodes, content, createdAt, updatedAt` | `{ schoolId: 1, classGroupId: 1, subjectId: 1, createdAt: -1 }`, `{ schoolId: 1, authorUserId: 1 }` |

---

## 5. Contratos de Eventos (`specs/contracts/events`)

* **`SchoolCreated`**: `{ eventId, occurredAt, payload: { schoolId, schoolName, createdByUserId, initialAcademicYear } }`
  * *Consumidores:* `billing-service` (cria `bill_subscriptions` trial) e `pedagogical-ai-service` (cria `ai_wallets` com créditos iniciais).
* **`SubscriptionUpdated`**: `{ eventId, occurredAt, payload: { schoolId, planCode, status, limits } }`
  * *Consumidores:* `pedagogical-ai-service` e `school-service` (atualização de cache/regras se aplicável).
* **`ClassGroupSubjectsUpdated`**: `{ eventId, occurredAt, payload: { schoolId, classGroupId, activeSubjectIds } }`
  * *Consumidores:* auditoria/notificações futuras.

---

## 6. Contratos de API REST (`/api/v1`)

### Auth & Contexto
* `POST /api/v1/auth/login` -> Autentica e retorna `{ token, user, memberships }`.
* `POST /api/v1/auth/select-school` -> Body `{ schoolId }`; valida vínculo ativo e emite contexto atualizado.

### Catálogo Curricular (`curriculum-service`)
* `GET /api/v1/curriculum/grade-levels` -> Lista séries padrão ativas ordenadas por `sortOrder`.
* `GET /api/v1/curriculum/grade-levels/:gradeLevelId/subjects` -> Lista disciplinas padrão da matriz da série.
* `GET /api/v1/curriculum/bncc-skills?gradeLevelId=...&subjectId=...` -> Lista habilidades BNCC compatíveis.

### Escola, Anos Letivos e Turmas (`school-service`)
* `POST /api/v1/schools` -> Cria escola, ano letivo inicial e vínculo `SCHOOL_ADMIN` para o criador (ou admin informado).
* `GET /api/v1/schools/current/academic-years` & `POST /api/v1/schools/current/academic-years` -> Lista e abre anos letivos.
* `POST /api/v1/schools/current/class-groups` -> Cria turma e vincula disciplinas padrão selecionadas (`{ academicYearId, gradeLevelId, name, shift, subjects: [{ subjectId, teacherUserId?, weeklyLessons? }] }`).
* `GET /api/v1/schools/current/class-groups` -> Lista turmas enriquecidas com dados da série, disciplinas padrão e professor (respeitando escopo de `TEACHER`).
* `PUT /api/v1/schools/current/class-groups/:classGroupId/subjects` -> Atualiza disciplinas padrão ativas, carga horária e professores da turma.

### Pedagógico & IA (`pedagogical-ai-service`)
* `POST /api/v1/ai/lesson-plans` -> Gera/salva plano de aula (`{ classGroupId, subjectId, topic, bnccSkillCodes? }`) debitando créditos da escola.
* `GET /api/v1/ai/lesson-plans` -> Lista planos filtrados por `schoolId` (e por `authorUserId`/turmas atribuídas quando `TEACHER`).
* `GET /api/v1/ai/wallet` -> Consulta saldo e extrato recente do `ai_usage_ledger`.

### Backoffice (`PLATFORM_ADMIN`)
* `PUT /api/v1/backoffice/curriculum/grade-levels/:code` & `PUT /api/v1/backoffice/curriculum/subjects/:code` -> Upsert de séries e disciplinas padrão.
* `PUT /api/v1/backoffice/curriculum/matrix` -> Define matriz curricular (`gradeLevelCode`, `subjectCode`, `isMandatory`, `weeklyLessonsDefault`).
* `GET /api/v1/backoffice/schools` & `PATCH /api/v1/backoffice/schools/:schoolId/subscription` -> Gestão de escolas, planos e créditos.

---

## 7. Checklist Global de Aceite (Definition of Done)

* [ ] **DO-01 (Fronteiras):** Lint/CI valida que nenhum arquivo em `backend/services/<A>` importa internals de `backend/services/<B>` (apenas `api/client` e `shared/`).
* [ ] **DO-02 (Catálogo Padrão):** Seed idempotente popula séries, disciplinas, matriz curricular e BNCC; nenhuma rota escolar cria/edita séries ou disciplinas.
* [ ] **DO-03 (Integridade Curricular):** Vincular disciplina fora da matriz da série ou inativa retorna `422 Unprocessable Entity`.
* [ ] **DO-04 (Unicidade):** Duplicar ano letivo, turma (mesmo ano, série, nome e turno) ou vínculo de disciplina retorna `409 Conflict`.
* [ ] **DO-05 (Multi-Tenant & RBAC):** Usuário de uma escola nunca acessa recursos de outra (`403`/`404`); `TEACHER` enxerga apenas turmas/disciplinas atribuídas a ele.
* [ ] **DO-06 (Eventos & IA):** Criar escola provisiona assinatura e carteira de IA via `SchoolCreated`; gerar plano de aula debita créditos, grava no ledger e respeita bloqueio de saldo/assinatura.
* [ ] **DO-07 (E2E):** Suíte `e2e/` executa de ponta a ponta cobrindo todo o ciclo escolar, curricular, administrativo e de IA.