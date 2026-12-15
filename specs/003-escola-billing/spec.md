# SPEC-003 — Escola, turmas e assinatura

- **Fonte:** [prd/prd.md](../../prd/prd.md) (PRD v3.0), com as decisões do Ton de 2026-12-15 (§1)
- **Requisitos do PRD cobertos:** RF-SC-01..RF-SC-07, RF-BI-01..RF-BI-03 (adaptados), DO-03, DO-04, DO-05 (turmas), DO-06 (assinatura); fecha a FR-33 da SPEC-002
- **Depende de:** SPEC-001 (catálogo, `CurriculumClient`), SPEC-002 (identity, `IdentityClient`, convites)
- **Escopo:** `backend/services/school`, `backend/services/billing`, mudanças em `backend/services/identity` (vagas e escola existente), `backend/shared/events` (outbox), `backend/cmd/api`, `specs/contracts/events.md`
- **Fora de escopo:** IA e créditos (SPEC-004), cobrança e pagamento reais, alunos, frontend (SPEC-005)
- **Status:** Implementada em 2026-12-15 (T-01..T-14). Rastreabilidade em [traceability.md](traceability.md). D-17, D-19, D-20 (corte suave) e D-21 aceitas; D-28 registrada como lacuna aceita.

Numeração dos IDs continua a das SPEC-001 e SPEC-002.

---

## 1. O que muda em relação ao PRD

| PRD | Agora | Origem |
|---|---|---|
| Escola nasce em `TRIAL`, assinatura `TRIALING` | **Sem período de teste.** A escola nasce `ACTIVE`, com assinatura `ACTIVE` | Ton, 2026-12-15 |
| `BillingClient.canCreateClassGroup` com máximo de turmas ativas | **Sem limite de turmas** | Ton, 2026-12-15 |
| Limites genéricos (turmas, usuários, créditos) | **Venda por quantidade de professores** (vagas de professor) | Ton, 2026-12-15 |
| `POST /api/v1/schools` dá `SCHOOL_ADMIN` ao criador | `POST /api/v1/backoffice/schools`, com admin e coordenador convidados | D-11 (SPEC-002) |
| Professor vê só as próprias turmas | Igual: o professor é associado à turma pelas disciplinas que dá | Ton, 2026-12-15 |

## 2. Glossário

| Termo | Definição |
|---|---|
| **Escola** | Registro de `sch_schools`. Criada só pelo backoffice. |
| **Ano letivo** | Registro de `sch_academic_years`: `DRAFT`, `ACTIVE` ou `CLOSED`. No máximo um `ACTIVE` por escola. |
| **Turma** | Registro de `sch_class_groups`, de uma escola, num ano letivo, numa série do catálogo. **A turma é da escola**, nunca de um professor. |
| **Disciplina da turma** | Registro de `sch_class_group_subjects`: a disciplina padrão ofertada na turma, com carga semanal e, opcionalmente, o professor. |
| **Professor da turma** | Quem está em `teacherUserId` de alguma disciplina ativa da turma. |
| **Assinatura** | Registro de `bill_subscriptions`: plano, status e **vagas de professor** contratadas. |
| **Vaga de professor** | Uma unidade da quantidade contratada. Ocupada por um vínculo `TEACHER` que conta (D-19). |

## 3. Arquitetura

```
backend/services/school/      (sch_)  escola, anos letivos, turmas; SchoolClient; eventos SchoolCreated e ClassGroupSubjectsUpdated
backend/services/billing/     (bill_) assinatura e vagas; BillingClient; evento SubscriptionUpdated
backend/services/identity/    ganha duas portas: vagas (billing) e escola existente (school)
backend/shared/events/        outbox (BR-36)
specs/contracts/events.md     contratos dos eventos (PRD §5)
```

Quem chama quem (sempre pelo `api` do outro serviço, AR-01):

| De | Para | Para quê |
|---|---|---|
| school | curriculum | série ativa, disciplinas da matriz, enriquecimento |
| school | identity | professor com vínculo `TEACHER` ativo; nomes; convites do cadastro da escola |
| school | billing | assinatura e vagas na listagem do backoffice |
| identity | billing | vagas disponíveis ao convidar ou reativar professor |
| identity | school | escola existe (fecha FR-33) |
| billing | — | só assina `SchoolCreated` |

| ID | Regra |
|---|---|
| **AR-09** | identity e school dependem um do outro pelos clients. O ciclo é resolvido na composição: o identity recebe as portas `SeatPolicy` (billing) e `SchoolDirectory` (school) depois de os módulos existirem. Sem as portas (testes, modo isolado), o identity não confere vagas nem escola. |
| **AR-10** | Os tipos dos eventos ficam no `api` do serviço que publica (`services/school/api`, `services/billing/api`); os assinantes os importam por ali. |

## 4. Eventos e outbox

| ID | Regra |
|---|---|
| **BR-36** | Evento que cria estado em outro serviço (`SchoolCreated`) sai por **outbox**: o evento é gravado dentro do próprio documento da escola (`sch_schools.outbox[]`), na mesma escrita que cria a escola (atômico sem transação). Um despachante no processo publica os pendentes no boot e a cada 30 s e marca `publishedAt`. Assinante que falha deixa o evento pendente; ele é republicado (entrega pelo menos uma vez). Sem serviço de terceiros (decisão de 15/12). |
| **BR-37** | Todo assinante de evento com outbox é idempotente pelo banco: a assinatura tem índice único em `schoolId`, e uma segunda entrega não cria nada. |
| **BR-38** | `ClassGroupSubjectsUpdated` e `SubscriptionUpdated` são publicados direto no bus, sem outbox: nesta spec o único efeito é o espelho de status (FR-56), que se refaz na próxima alteração. |
| **BR-39** | Contratos em `specs/contracts/events.md` e no `api` do publicador: `SchoolCreated {schoolId, schoolName, createdByUserId, initialAcademicYear, teacherSeats, planCode}`; `SubscriptionUpdated {schoolId, planCode, status, teacherSeats}`; `ClassGroupSubjectsUpdated {schoolId, classGroupId, activeSubjectIds}`. `teacherSeats` e `planCode` no `SchoolCreated` vão além do PRD §5. |

## 5. Modelo de dados

| Collection | Campos | Índices |
|---|---|---|
| `sch_schools` | `_id, name, searchName (nome minúsculo e sem acento, para a busca da FR-36), document (CNPJ, só dígitos, opcional), status (ACTIVE\|SUSPENDED), outbox[{eventId, type, payload, createdAt, publishedAt, pending, attempts, lastError}], createdBy, createdAt, updatedAt` | `{document:1}` unique parcial (só string); `{status:1}`; `{"outbox.pending":1}` parcial (`pending: true` só enquanto não publicado) |
| `sch_academic_years` | `_id, schoolId, year, status (DRAFT\|ACTIVE\|CLOSED), createdAt, updatedAt` | `{schoolId:1, year:1}` unique; `{schoolId:1, status:1}`; `{schoolId:1}` unique parcial só para `status: ACTIVE` (um ativo por escola, D-23) |
| `sch_class_groups` | `_id, schoolId, academicYearId, gradeLevelId, name, nameKey, shift, status (ACTIVE\|ARCHIVED), createdAt, updatedAt` | `{schoolId:1, academicYearId:1, gradeLevelId:1, nameKey:1, shift:1}` unique; `{schoolId:1, academicYearId:1, status:1}` |
| `sch_class_group_subjects` | `_id, schoolId, classGroupId, subjectId, teacherUserId (opcional), weeklyLessons, isActive, createdAt, updatedAt` | `{classGroupId:1, subjectId:1}` unique; `{schoolId:1, teacherUserId:1}`; `{schoolId:1, classGroupId:1}` |
| `bill_subscriptions` | `_id, schoolId, planCode, status (ACTIVE\|PAST_DUE\|SUSPENDED\|CANCELED), teacherSeats, currentPeriodStart, currentPeriodEnd (opcional), updatedBy, updatedAt` | `{schoolId:1}` unique; `{status:1}` |

Diferenças do PRD §4: `outbox[]`, `searchName` e `createdBy` em `sch_schools`; `nameKey` em turmas (D-26); `isActive` em disciplinas da turma (D-24); `teacherSeats` no lugar de `limits` genéricos; status `TRIAL`/`TRIALING` removidos.

Ajustes da T-05 (2026-12-15): o índice do outbox é `{"outbox.pending":1}` e não `{"outbox.publishedAt":1}`, porque o Mongo não aceita índice parcial com `$exists:false`; o índice único parcial do ano `ACTIVE` faz o banco garantir a D-23 com pedidos simultâneos; `searchName` existe porque `$regex` não usa collation, e a busca precisa achar "Colégio" digitando "colegio".

## 6. Requisitos funcionais

### 6.1 Escola (RF-SC-01)

| ID | Requisito |
|---|---|
| **FR-34** | `POST /api/v1/backoffice/schools` `{name, document?, initialAcademicYear?, teacherSeats, planCode?, admin: {name, email}, coordinator?: {name, email}}` (platform admin). Grava a escola com o `SchoolCreated` no outbox, cria o ano letivo inicial `ACTIVE` e convida admin e coordenador por `IdentityClient.InviteMember`. Resposta 201 `{school, academicYear, invites: [{role, username, link, expiresAt}], inviteErrors: [...]}`. Convite que falha não desfaz a escola: aparece em `inviteErrors` e pode ser refeito pela FR-31 da SPEC-002. |
| **FR-35** | Nome de 2 a 160 caracteres. CNPJ opcional: só dígitos guardados, 14 dígitos com verificadores válidos (regra da `main`), único (409). `teacherSeats` de 0 a 5.000. `initialAcademicYear` de 2000 a 2100; padrão: ano corrente em America/Sao_Paulo. |
| **FR-36** | `GET /api/v1/backoffice/schools?status=&q=` → escolas com assinatura (`planCode`, `status`, `teacherSeats`) e vagas usadas, por nome; `q` busca no nome e no CNPJ. |
| **FR-37** | `GET /api/v1/schools/current` (qualquer membro) e `PATCH /api/v1/schools/current` `{name?, document?}` (`SCHOOL_ADMIN`). |

### 6.2 Anos letivos (RF-SC-02)

| ID | Requisito |
|---|---|
| **FR-38** | `GET /api/v1/schools/current/academic-years` (qualquer membro), do mais recente para o mais antigo. `POST` `{year}` (`SCHOOL_ADMIN`) cria `DRAFT`; ano repetido → 409 (DO-04). |
| **FR-39** | `POST …/academic-years/{id}/activate` (`DRAFT → ACTIVE`, só sem outro `ACTIVE` na escola; senão 409) e `POST …/{id}/close` (`ACTIVE → CLOSED`), `SCHOOL_ADMIN`. `CLOSED` é final. |
| **FR-40** | Turma só é criada ou alterada em ano `DRAFT` ou `ACTIVE`. Ano `CLOSED` é só leitura (409). |

### 6.3 Turmas (RF-SC-03, RF-SC-05, RF-SC-06)

| ID | Requisito |
|---|---|
| **FR-41** | `POST /api/v1/schools/current/class-groups` (`SCHOOL_ADMIN`, `COORDINATOR`) `{academicYearId, gradeLevelId, name, shift, subjects: [{subjectId, teacherUserId?, weeklyLessons?}]}`. Ano da própria escola (senão 404); série ativa (`CurriculumClient`, senão 422); disciplinas pela `ValidateGradeAndSubjects` (inválidas → 422 com `details` por disciplina e motivo, DO-03); disciplina repetida no pedido → 422; professor com vínculo `ACTIVE` de papel `TEACHER` na escola (D-25, senão 422); `weeklyLessons` padrão = `weeklyLessonsDefault` da matriz, de 0 a 20. Turma repetida → 409 (DO-04). |
| **FR-42** | Nome de 1 a 60 caracteres; `nameKey` = nome sem espaços nas pontas, espaços internos reduzidos e minúsculo (D-26). `shift` ∈ {`MORNING`, `AFTERNOON`, `EVENING`, `FULL_TIME`}. |
| **FR-43** | `GET /api/v1/schools/current/class-groups?academicYearId=&status=` → turmas com série (`id, code, name`) e disciplinas (`subjectId, code, name, weeklyLessons, teacher {id, name}`). Padrão: ano `ACTIVE` e turmas `ACTIVE`. |
| **FR-44** | `GET /api/v1/schools/current/class-groups/{id}`. |
| **FR-45** | Visibilidade (RF-SC-06, DO-05): `SCHOOL_ADMIN` e `COORDINATOR` veem todas as turmas e disciplinas da escola; `TEACHER` vê só as turmas em que é professor de ao menos uma disciplina ativa e, nelas, **só as próprias disciplinas**. Turma fora do que o usuário vê, ou de outra escola → 404. |
| **FR-46** | `PUT /api/v1/schools/current/class-groups/{id}/subjects` (`SCHOOL_ADMIN`, `COORDINATOR`) `{subjects: [...]}` substitui o conjunto ativo, com as validações da FR-41. Disciplina retirada fica `isActive: false` (histórico, D-24); voltar com ela reativa o mesmo registro. Publica `ClassGroupSubjectsUpdated`. Turma `ARCHIVED` → 409. |
| **FR-47** | `PATCH /api/v1/schools/current/class-groups/{id}` `{name?, shift?, status?}`: nome e turno por `SCHOOL_ADMIN` ou `COORDINATOR` (unicidade da FR-41); arquivar e desarquivar só `SCHOOL_ADMIN` (PRD §2). |

### 6.4 `SchoolClient` (RF-SC-07)

| Método | Regra |
|---|---|
| `ValidateClassSubjectAccess(ctx, schoolID, classGroupID, subjectID, userID, role)` | `{GradeLevelID, AcademicYearID}`. Turma da escola, `ACTIVE`, em ano não `CLOSED`, e disciplina ativa na turma; senão `NotFound`. `TEACHER` precisa ser o professor **daquela disciplina** (senão `Forbidden`); `SCHOOL_ADMIN` e `COORDINATOR` acessam qualquer disciplina da escola. |
| `SchoolExists(ctx, schoolID)` | `bool`. Usado pelo identity (FR-33). |

### 6.5 Assinatura (RF-BI-01..RF-BI-03 adaptados)

| ID | Requisito |
|---|---|
| **FR-48** | Ao receber `SchoolCreated`, o billing cria a assinatura `ACTIVE` com `teacherSeats` e `planCode` do evento (padrão `PADRAO`), `currentPeriodStart` = criação. Idempotente (BR-37). |
| **FR-49** | `GET` e `PATCH /api/v1/backoffice/schools/{schoolId}/subscription` `{planCode?, status?, teacherSeats?, currentPeriodEnd?}` (platform admin). Publica `SubscriptionUpdated`. Escola sem assinatura → 404. |
| **FR-50** | `BillingClient`: `TeacherSeats(ctx, schoolID)` → `{Total, Status}`; `GetSubscriptions(ctx, schoolIDs)` → mapa (até 500); `CanConsumeAi(ctx, schoolID)` → assinatura `ACTIVE` (a SPEC-004 acrescenta os créditos). |

### 6.6 Vagas de professor

| ID | Requisito |
|---|---|
| **FR-51** | Ocupam vaga os vínculos `TEACHER` com status `ACTIVE` ou `INVITED` com convite pendente (não usado, não revogado, não vencido) na escola. Convite revogado ou vencido libera a vaga sem mexer no vínculo. `SUSPENDED` não ocupa. Admin e coordenador não ocupam (D-19). Reconvidar quem já ocupa vaga não pede vaga nova. |
| **FR-52** | Convidar `TEACHER` (FR-21, FR-31), reativar um `TEACHER` suspenso ou trocar alguém para `TEACHER` (FR-26, FR-32) com vagas ocupadas ≥ `teacherSeats` → 402 `PAYMENT_REQUIRED` "Limite de professores contratados atingido.". Vale para escola e backoffice. |
| **FR-53** | Reduzir `teacherSeats` abaixo do que está ocupado não suspende ninguém: só bloqueia novas entradas. |
| **FR-54** | Assinatura `SUSPENDED` ou `CANCELED`: novos convites de qualquer papel e reativações → 402. Leitura, turmas e anos letivos continuam. A IA para na SPEC-004 (`CanConsumeAi`). |
| **FR-55** | `GET /api/v1/schools/current/seats` (`SCHOOL_ADMIN`, `COORDINATOR`) → `{teacherSeats, used, available}`. |
| **FR-56** | O school-service assina `SubscriptionUpdated` e espelha em `sch_schools.status`: `ACTIVE`/`PAST_DUE` → `ACTIVE`; `SUSPENDED`/`CANCELED` → `SUSPENDED`. Nesta spec o status da escola é informativo (listagem do backoffice). |

### 6.7 Permissões

| Ação | Backoffice | `SCHOOL_ADMIN` | `COORDINATOR` | `TEACHER` |
|---|---|---|---|---|
| Criar escola, alterar assinatura | ✓ | | | |
| Ver e editar dados da escola | | ver e editar | ver | ver |
| Criar, ativar e fechar ano letivo | | ✓ | | |
| Criar turma, editar nome e turno, disciplinas e professores | | ✓ | ✓ | |
| Arquivar e desarquivar turma | | ✓ | | |
| Ver turmas | | todas | todas | as próprias |
| Ver vagas | | ✓ | ✓ | |

## 7. Critérios de aceite

| ID | Cenário | Esperado | Tipo |
|---|---|---|---|
| **AC-41** | Backoffice cria escola com admin, coordenador e 10 vagas | 201; ano corrente `ACTIVE`; 2 convites com link; assinatura `ACTIVE` com 10 vagas criada pelo `SchoolCreated` | integração |
| **AC-42** | Assinante do billing falha na criação; despachante roda de novo; evento entregue duas vezes | Escola criada com evento pendente; depois da nova rodada, assinatura criada e evento marcado; a 2ª entrega não cria outra assinatura | integração |
| **AC-43** | CNPJ com verificador errado; CNPJ repetido | 422; 409 | integração |
| **AC-44** | Ano repetido; ativar um `DRAFT` com outro `ACTIVE`; fechar o `ACTIVE` e ativar o `DRAFT`; criar turma em ano `CLOSED` | 409; 409; 200 e 200; 409 | integração |
| **AC-45** | Turma do 1º ano com Física (fora da matriz) e com Inglês inativo | 422 com `details` `NOT_IN_MATRIX` e `INACTIVE` por disciplina (DO-03) | integração |
| **AC-46** | Mesma turma (ano, série, nome com outra caixa e espaços, turno) duas vezes; disciplina repetida no pedido | 409 (DO-04); 422 | integração |
| **AC-47** | Professor sem vínculo; de outra escola; suspenso; coordenador como professor | 422 nos quatro | integração |
| **AC-48** | Professor lista turmas; pede por ID turma em que não dá aula | Só as turmas e disciplinas dele; 404 (DO-05) | integração |
| **AC-49** | Membro da escola A pede turma da escola B por ID | 404 | integração |
| **AC-50** | `PUT` tira Matemática e depois a devolve | Registro inativado e reativado (mesmo `_id`); `ClassGroupSubjectsUpdated` com as disciplinas ativas | integração |
| **AC-51** | `ValidateClassSubjectAccess`: coordenador, professor da disciplina, professor de outra disciplina da mesma turma, turma arquivada, disciplina inativa | ok; ok; `Forbidden`; `NotFound`; `NotFound` | integração |
| **AC-52** | 2 vagas: convidar 2 professores; o 3º; revogar um convite e convidar o 3º; suspender um e reativar com as vagas cheias; subir para 3 vagas | 201, 201; 402; 201; 402; reativa | integração |
| **AC-53** | Assinatura `SUSPENDED`: convidar coordenador; listar turmas; criar turma | 402; 200; 201 | integração |
| **AC-54** | Backoffice muda a assinatura para `SUSPENDED` e depois `ACTIVE` | Status da escola acompanha (FR-56) | integração |
| **AC-55** | Convite do backoffice para escola inexistente | 404 (fecha FR-33) | integração |
| **AC-56** | `TEACHER` cria turma; `COORDINATOR` arquiva turma; `COORDINATOR` abre ano letivo | 403 nos três | integração |
| **AC-57 (falsificação)** | Professor de Português da turma pede acesso a Matemática da mesma turma pelo `SchoolClient` | `Forbidden` | integração |

## 8. Requisitos não funcionais

| ID | Requisito |
|---|---|
| **NF-08** | A listagem de turmas faz um número fixo de chamadas aos outros serviços, qualquer que seja o número de turmas: no máximo 1 lote de séries, 1 de disciplinas e 1 de usuários (sem N+1). Teste conta as chamadas. |
| **NF-09** | Cobertura ≥ 80% no domínio de `school` e `billing`. |
| **NF-10** | Despachante do outbox: uma escola com evento pendente é publicada em até 30 s depois de o assinante voltar a funcionar. |

## 9. Relação com o sistema anterior (`main`)

| Ponto | Antes | Agora |
|---|---|---|
| Turma | Professor cadastrava alunos; lista de professores por disciplina | Turma da escola, sem alunos (fora do PRD v3); professor por disciplina |
| CNPJ | Validado com dígitos verificadores | Igual (mesma regra) |
| Limite por escola | Limite de professores (pacote `core`, SPEC-022) | Vagas de professor na assinatura |

## 10. Decisões e desvios do PRD

| ID | Decisão | Motivo | Status |
|---|---|---|---|
| **D-17** | Outbox embutido no documento da escola para o `SchoolCreated` (BR-36). | Sem ele, uma falha do billing na hora da criação deixa a escola sem assinatura para sempre. Sem transação (Mongo local não é réplica), gravar o evento no próprio documento é a única escrita atômica. Sem serviço de terceiros. | Aceita 2026-12-15 |
| **D-18** | Sem período de teste, sem limite de turmas, venda por vagas de professor. | Ton, 2026-12-15 | Aceita |
| **D-19** | Vaga = `TEACHER` `ACTIVE` ou `INVITED`; admin e coordenador não ocupam. | Contar convite pendente evita convidar além do contratado. | Aceita 2026-12-15 |
| **D-20** | Assinatura suspensa ou cancelada bloqueia convites e reativações; o resto segue (FR-54). | Corte suave: para o que custa dinheiro ou aumenta o uso (IA, convites, reativações), sem tirar a escola do ar nem trancar os professores fora do que já produziram. | Aceita 2026-12-15 (corte suave) |
| **D-21** | Status da escola espelha a assinatura (FR-56), só informativo nesta spec. | O PRD tem os dois status; espelhar evita que divirjam. | Aceita 2026-12-15 |
| **D-22** | identity recebe as portas de vagas e de escola depois da composição (AR-09). | Ciclo de clients entre identity e school. | Adotada |
| **D-23** | Um ano `ACTIVE` por escola; `CLOSED` é final. | O PRD não define transições. | Adotada |
| **D-24** | Disciplina retirada da turma fica inativa, não é apagada. | Planos de aula (SPEC-004) apontam para turma e disciplina. | Adotada |
| **D-25** | Só `TEACHER` ativo pode ser professor de disciplina. | Com venda por vaga, coordenador dando aula seria professor sem ocupar vaga. | Adotada |
| **D-26** | Turma única por nome sem diferenciar caixa e espaços (`nameKey`). | "6º A" e "6º a " seriam duas turmas. | Adotada |
| **D-27** | `SchoolCreated` leva `teacherSeats` e `planCode` além do PRD §5. | O billing cria a assinatura com as vagas do cadastro. | Adotada |
| **D-28** | A conferência de vagas e a gravação do convite (ou da reativação) são dois passos sem transação: pedidos simultâneos na última vaga podem passar juntos, e a escola fica acima do contratado. Aceito; não há contador atômico. Escola sem assinatura ainda (`SchoolCreated` pendente) conta como `ACTIVE` com zero vagas. | O estouro fica limitado aos pedidos simultâneos e a FR-53 já tolera escola acima do contratado; um contador por escola teria de acompanhar convite, aceite, revogação, vencimento, suspensão e troca de papel sem transação, e travaria escola com vaga livre se saísse de sincronia. | Adotada 2026-12-15 (lacuna registrada) |
