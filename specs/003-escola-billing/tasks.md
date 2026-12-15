# TASKS — SPEC-003 Escola, turmas e assinatura

Deriva de [spec.md](spec.md). Cada task cita os IDs que implementa e termina com um comando de verificação. Uma task
só vira `[x]` quando esse comando passa; `[~]` = feito, verificação pendente.

`[ ]` não feito · `[~]` feito, verificação pendente · `[x]` concluído

Integração = `make test-integration` (Mongo local na porta 27028, banco descartável por teste).

Ordem: T-01 → (T-02, T-03, T-04) → T-05 → T-06 → T-07 → T-08 → T-09 → T-10 → T-11 → T-12 → T-13 → T-14.

---

## Bloqueios

Nenhum. D-17, D-19, D-20 (corte suave) e D-21 aceitas em 2026-12-15.

## Lacunas registradas

- **Histórico da assinatura** (2026-12-15, depois da T-10): cada PATCH sobrescreve plano, status e vagas; só ficam o
  último autor e a data. Criar `bill_subscription_events` (uma linha por alteração) quando a cobrança real entrar.
- **Corrida na última vaga** (D-28): aceita, sem contador atômico.

## Fase 1 — Infraestrutura

- [x] **T-01 · Contratos de eventos.** `specs/contracts/events.md` com `SchoolCreated`, `SubscriptionUpdated` e
  `ClassGroupSubjectsUpdated` (campos, quem publica, quem assina, garantia de entrega); tipos `events.Topic[P]` em
  `services/school/api` e `services/billing/api` (AR-10).
  - **Refs:** BR-39, AR-10, D-27
  - **Verificação:** `go test ./archtest/...` e teste de forma JSON de cada payload
  - **Resultado (2026-12-15):** `specs/contracts/events.md` com os 3 eventos (campos, quem publica, quem assina,
    garantia de entrega) e as regras gerais (assinante idempotente, sem serviço de terceiros, compatibilidade de campos).
    Tipos em `services/school/api/events.go` (`SchoolCreated`, `ClassGroupSubjectsUpdated`) e
    `services/billing/api/events.go` (`SubscriptionUpdated` e os 4 status, sem `TRIALING`); os dois `api` importam só
    `shared/events` (AR-04). Testes: JSON exato de cada payload, passagem pelo bus tipado e **conferência do documento
    contra o código** (seção por evento, linha por campo, status citados). `archtest` e `make lint` verdes. Mutações
    pegas: campo renomeado só no documento; campo novo no código sem documento.

- [x] **T-02 · Outbox.** Despachante genérico em `shared/events`: lê pendentes por uma porta (`OutboxStore`), publica
  no bus, marca `publishedAt` ou registra `attempts`/`lastError`; roda no boot e a cada intervalo; para no
  desligamento.
  - **Refs:** BR-36, BR-37, NF-10, D-17
  - **Verificação:** `go test -race ./shared/events/...` com fonte falsa: falha do assinante deixa pendente; nova
    rodada entrega; entrega dupla tolerada
  - **Resultado (2026-12-15):** `go test -race` verde (`shared/events` 91,5%); suíte completa e `make lint` verdes.
    `shared/events/outbox.go`: porta `OutboxStore` (`Pending`, `MarkPublished`, `MarkFailed`; o nome `PendingSource`
    previsto acima virou `OutboxStore`) e `Dispatcher` com `RunOnce`, `Start` (roda já e a cada intervalo, padrão 30 s)
    e `Stop` (espera a rodada, idempotente). Um evento só é marcado publicado quando **todos** os assinantes tiveram
    sucesso; o bus não repete para quem já teve sucesso, então a nova rodada só alcança quem falhou; depois de reinício o
    bus esquece e todos recebem de novo, por isso o assinante é idempotente pelo banco (BR-37). Sem limite de
    tentativas: a partir da 10ª, a falha vira log de erro. Motivo da falha cortado em 500 caracteres. Um outbox quebrado
    não para os outros. Testes de `Start`/`Stop` rodaram 50 vezes sem falha. Mutações pegas: marcar publicado com
    assinante falhando; outbox quebrado parando os outros; motivo sem corte.

## Fase 2 — Domínios

- [x] **T-03 · Domínio da escola.** Escola (nome, CNPJ com verificadores, status), ano letivo e transições
  (D-23), turma (`nameKey`, turno, status), disciplinas da turma (conjunto ativo, inativação, reativação, D-24),
  visibilidade do professor (FR-45), permissões (§6.7).
  - **Refs:** FR-35, FR-38..FR-42, FR-45..FR-47, D-23, D-24, D-26
  - **Verificação:** `go test -cover ./services/school/internal/domain/...` ≥ 80%
  - **Resultado (2026-12-15):** `services/school/internal/domain` com 99,0% de cobertura; `-race`, suíte completa com
    Mongo, `make lint` e IDE verdes. `school.go`: nome 2..160, CNPJ com verificadores (regra copiada da `main`, só
    dígitos guardados, letras recusadas), cadastro com padrões (ano corrente em America/Sao_Paulo, plano `PADRAO`),
    PATCH e espelho de status da assinatura (FR-56, adiantado da T-11). `academic_year.go`: DRAFT→ACTIVE→CLOSED, um
    ACTIVE por escola, CLOSED final e só leitura para turmas (FR-40). `class_group.go`: `nameKey`, turno, PATCH,
    turma arquivada não muda disciplinas, formato das disciplinas pedidas com erro por posição
    (`subjects[2].subjectId:duplicate`) e `PlanSubjects` (retirada inativa, volta reativa o mesmo `_id`, registro sem
    mudança não é regravado). `access.go`: matriz da §6.7, FR-47 (arquivar só admin), visibilidade da FR-45 e a regra
    do `ValidateClassSubjectAccess` (§6.4, AC-51, AC-57). `MaxTeacherSeats` (5.000) e `DefaultPlanCode` ficam em
    `services/billing/api/limits.go`, para escola e billing usarem o mesmo limite. Mutações pegas (14): CNPJ sem o
    2º verificador; CNPJ com letras; ano em UTC; dois anos ACTIVE; CLOSED reabrindo; `nameKey` sensível a caixa;
    disciplina repetida; disciplina retirada apagada; reativação com ID novo; professor vendo todas as disciplinas;
    coordenador arquivando; professor acessando disciplina de outro (AC-57); turma arquivada acessível; turma
    arquivada mudando disciplinas.

- [x] **T-04 · Domínio do billing.** Assinatura, status, vagas (FR-51, FR-52, FR-53), regra de suspensão (FR-54).
  - **Refs:** FR-48..FR-54, D-19, D-20
  - **Verificação:** `go test -cover ./services/billing/internal/domain/...` ≥ 80%
  - **Resultado (2026-12-15):** `services/billing/internal/domain` com 100% de cobertura; `-race`, suíte completa com
    Mongo, `make lint` e IDE verdes. `subscription.go`: assinatura criada do `SchoolCreated` (`ACTIVE`, vagas e plano do
    evento, padrão `PADRAO`, FR-48); PATCH do backoffice (FR-49) com todos os erros juntos, qualquer status para
    qualquer outro (correção manual), fim de período depois do início ou apagado, e `changed` para não publicar
    `SubscriptionUpdated` sem mudança; reduzir vagas abaixo do ocupado é permitido (FR-53); `Blocked` (corte suave,
    FR-54) e `CanConsumeAi` (só `ACTIVE`, FR-50). `seats.go`: `Usage` (FR-55, disponível nunca negativo) e
    `CheckSeatEntry` (FR-52, FR-54): bloqueada → 402 em convite e reativação de qualquer papel; vaga de professor
    cheia → 402 com a mensagem da FR-52. O identity conta as vagas ocupadas e informa se o vínculo já ocupa uma
    (`OccupiesNow`): reconvidar um professor ainda `INVITED` não pede vaga nova. Troca de papel com assinatura
    bloqueada só é barrada pelas vagas (a FR-54 cita convites e reativações). Mutações pegas (11): limite com `>`;
    coordenador ocupando vaga; reconvite cobrando vaga; suspensa sem bloquear reativação; cancelada sem bloquear;
    disponível negativo; `PAST_DUE` usando IA; redução de vagas proibida; publicar sem mudança; `TRIALING` aceito;
    plano padrão errado.

## Fase 3 — Persistência e casos de uso

- [x] **T-05 · Stores.** `sch_*` e `bill_*` com os índices da §5; outbox gravado na mesma escrita da escola; leitura
  dos pendentes para o despachante; consultas de turmas por escola, ano, status e professor.
  - **Refs:** §5, BR-36, BR-37
  - **Verificação:** integração; `explain` da listagem de turmas do professor em `IXSCAN`
  - **Resultado (2026-12-15):** integração verde com `-race` (`school/store` 87,9%, `billing/store` 92,6%); suíte
    completa, `make lint` e IDE verdes. `school/internal/store`: escola com o outbox na mesma escrita (BR-36) e as três
    operações do `events.OutboxStore` (`Pending` mais antigos primeiro, `MarkPublished` idempotente, `MarkFailed` soma
    tentativa e motivo), testado também com o `Dispatcher` de verdade; CNPJ único (vazio não colide); busca do
    backoffice sem caixa nem acento, com regex escapada; anos com transição condicional ao status de origem; turmas por
    escola, ano, status e IDs; disciplinas gravadas do `PlanSubjects` num `BulkWrite` (reativação mantém `_id` e
    `createdAt`; `_id` de outra turma não é sobrescrito); turmas do professor só por disciplina ativa. Lookup com ID
    de outra escola ou mal formado → 404. `billing/internal/store`: `CreateIfAbsent` idempotente pelo índice único
    (10 entregas simultâneas → 1 assinatura), `BySchool`, `BySchools` (até 500, uma consulta) e `Update`. **Desvios
    do §5, registrados na spec:** índice do outbox em `outbox.pending` (o Mongo não aceita parcial com
    `$exists:false`); índice único parcial do ano `ACTIVE` (10 ativações simultâneas → 1 vence); campo
    `searchName`. `explain` sem hint: turmas do professor em `IXSCAN` `schoolId_1_teacherUserId_1`; pendentes do
    outbox em `IXSCAN` `outbox.pending_1`. Mutações pegas (12): sem índice do ano ativo; CNPJ sem unique; transição
    sem condição; turma de outra escola visível; disciplina inativa contando para o professor; publicado continuando
    pendente; regex sem escape; busca sensível a acento; reativação trocando `_id`; professor não apagado; 2ª
    entrega dando erro; fim do período não apagado.

- [x] **T-06 · Casos de uso da escola.** Criar escola com ano inicial e convites (FR-34..FR-37), anos letivos
  (FR-38..FR-40), turmas e disciplinas (FR-41..FR-47) com `CurriculumClient` e `IdentityClient`, enriquecimento em lote
  (NF-08), `SchoolClient` (§6.4).
  - **Refs:** FR-34..FR-47, NF-08, DO-03..DO-05
  - **Verificação:** integração cobrindo AC-41, AC-43..AC-51, AC-56, AC-57
  - **Resultado (2026-12-15):** `services/school/internal/app` com 90,2% de cobertura, integração com `-race` sobre
    Mongo; suíte completa, `make lint` e IDE verdes. Catálogo, identity, assinaturas e contador de vagas são falsos que
    contam chamadas (a integração real dos módulos é da T-13). Cobertos: AC-41 (lado da escola: ano corrente `ACTIVE`,
    2 convites, `SchoolCreated` publicado na hora com o contrato da BR-39; a assinatura é da T-07), AC-42 (lado da
    escola: billing fora deixa o evento pendente sem desfazer a escola; a rodada seguinte entrega), AC-43..AC-51, AC-56,
    AC-57 e NF-08 (30 turmas → 1 chamada de séries, 1 de disciplinas, 1 de usuários, nenhuma de vínculo). Decisões
    de implementação: o cadastro valida tudo o que dá antes de escrever (nome e e-mail de admin e coordenador
    obrigatórios, e-mails diferentes; o identity valida de novo com as regras completas); a escola publica o outbox na
    hora (`OutboxFlusher` = `Dispatcher.RunOnce`) e, se falhar, o despachante tenta de novo; `inviteErrors` levam
    o `Kind` do erro, e o HTTP (T-09) o traduz no código do envelope; motivos de professor recusado: `NOT_MEMBER`,
    `NOT_TEACHER`, `TEACHER_NOT_ACTIVE` (convidado também não pode); cada professor é conferido uma vez por pedido;
    listagem sem ano ativo → lista vazia; o filtro de turmas do professor é aplicado duas vezes (no banco e na
    visibilidade do domínio). Tipos públicos novos: `billingapi.Subscription` e `SubscriptionReader` (o
    `BillingClient` completo é da T-07), `schoolapi.SchoolClient` e `ClassSubjectAccess`. A porta `SeatCounter`
    (vagas usadas na listagem do backoffice) é implementada pelo identity na T-08. Mutações pegas (16): sem
    publicação imediata; convite falho desfazendo a escola; ano inicial em rascunho; coordenador com o e-mail do
    admin; matriz ignorada; coordenador e suspenso aceitos como professor; GET sem visibilidade; usuários um a um
    (N+1); PUT sem evento; PUT em turma arquivada; PATCH em ano fechado; carga padrão ignorada; ano de outra escola
    na listagem; professor repetido conferido duas vezes; filtro do professor removido no banco **e** na
    visibilidade. Removido só o filtro no banco, a visibilidade do domínio ainda segura (defesa em dobro, esperado).

- [x] **T-07 · Casos de uso do billing.** Assinante do `SchoolCreated` (FR-48), alteração pelo backoffice e
  `SubscriptionUpdated` (FR-49), `BillingClient` (FR-50).
  - **Refs:** FR-48..FR-50, BR-37
  - **Verificação:** integração cobrindo AC-42 e AC-54
  - **Resultado (2026-12-15):** `services/billing/internal/app` com 93,5% de cobertura, integração com `-race`;
    suíte completa, `make lint` e IDE verdes. **Antes da T-07, correção no cadastro da escola (T-06):** o ano letivo
    inicial passou a ser gravado antes da escola, e é apagado se a escola for recusada (CNPJ repetido). Sem transação,
    a ordem antiga deixava escola e `SchoolCreated` gravados quando o ano falhava, e a nova tentativa do backoffice
    criava uma escola duplicada (sem CNPJ, nada barrava). Testes novos: falha no ano não grava escola, evento nem
    convite, e a nova tentativa cria uma só; 409 por CNPJ não deixa ano órfão; quebras pegas: ordem antiga e ano órfão
    não apagado. Store ganhou `DeleteAcademicYear`. **T-07:** `HandleSchoolCreated` cria a assinatura com vagas e
    plano do evento (FR-48), idempotente pelo índice (BR-37); payload inválido devolve erro e o evento fica pendente.
    `UpdateSubscription` (FR-49) grava e publica `SubscriptionUpdated` só quando algo mudou; falha ao publicar vai
    para o log (BR-38). `BillingClient` em `billing/api` (FR-50): `GetSubscriptions`, `TeacherSeats` (sem
    assinatura → 404) e `CanConsumeAi` (só `ACTIVE`; sem assinatura → false). AC-42 completo com o despachante
    real: 1ª rodada falha sem criar; 2ª cria; reinício com bus novo reentrega e continua 1 assinatura; reentrega com
    vagas diferentes não muda a primeira. AC-54 (lado do billing): `SUSPENDED` e depois `ACTIVE` publicam os dois
    eventos; o espelho na escola é da T-11. Mutações pegas (6): assinante engolindo erro; PATCH sem mudança
    publicando; PATCH sem publicar; PATCH sem gravar; IA sem assinatura dando erro; IA ignorando status.

- [x] **T-08 · Vagas no identity.** Portas `SeatPolicy` e `SchoolDirectory` (AR-09); conferência de vagas no
  convite, na reativação e na troca de papel (FR-52); bloqueio por suspensão (FR-54); escola existente nas rotas do
  backoffice (fecha FR-33); `GET /schools/current/seats` (FR-55).
  - **Refs:** AR-09, FR-51..FR-55, D-22
  - **Verificação:** integração cobrindo AC-52, AC-53 e AC-55
  - **Resultado (2026-12-15):** integração com `-race` verde (identity `app` 79,9%, `store` 83,5%; billing `app`
    92,7%; school `app` 90,5%); suíte completa, `make lint` e IDE verdes. Identity: portas `SeatPolicy` e
    `SchoolDirectory` com `SetPorts` (no `Service` e no `Module`, AR-09); conferência de vagas e assinatura no convite
    (antes de qualquer escrita no vínculo), na reativação e na troca de papel; suspender não consulta o billing;
    escola existente nas operações do backoffice (convite, membros, convites, revogação, alteração: fecha a FR-33 da
    SPEC-002); `IdentityClient.UsedTeacherSeats` e `CountTeacherSeats` numa agregação para o lote. **Correção de
    regra durante a task:** revogar ou deixar vencer um convite não muda o vínculo (continua `INVITED`), então contar
    todo `INVITED` prenderia a vaga para sempre e quebraria o AC-52; a FR-51 passou a dizer explicitamente "INVITED
    com convite pendente" (já dizia "convite pendente" entre parênteses), e reconvidar só não pede vaga nova se o
    convite atual ainda está pendente. Billing: `SeatEntry` e `CheckSeatEntry` no `BillingClient`; escola sem
    assinatura ainda conta como `ACTIVE` com zero vagas (admin e coordenador entram, professor espera). School:
    `SeatUsage` (FR-55, disponível nunca negativo). **D-28 registrada:** corrida na última vaga aceita (sem contador
    atômico). AC-52 (2 vagas: 201, 201, 402; revogar libera; reativar com vagas cheias 402 sem mudar o vínculo; 3
    vagas reativa), AC-53 (suspensa: convidar coordenador 402; troca de papel só pelas vagas; billing fora → recusa)
    e AC-55 (backoffice em escola inexistente → 404 nas 5 operações; sem a porta não confere) cobertos com a regra
    do billing simulada no identity; a regra real é testada no billing, e a integração dos módulos é da T-13.
    Mutações pegas (9): `INVITED` sem convite contando (store e app); reconvite pedindo vaga; convite, reativação e
    troca de papel sem conferir; conferência depois de gravar; backoffice sem conferir escola; escola sem
    assinatura liberando professor. **Defeito anterior corrigido (SPEC-002):** `TestIntegrationAcceptConcurrent`
    falhava em 13 de 40 rodadas no commit anterior: um aceite concorrente que lia o convite antes de o vencedor
    usá-lo, e o usuário depois de a senha ser gravada, recebia 403 "entre com a sua conta" em vez de 404 "convite
    usado". Nunca houve aceite duplo; só a resposta variava. Agora o 403 só sai se o convite ainda vale; 100 de 100
    rodadas verdes.

## Fase 4 — HTTP e composição

- [x] **T-09 · HTTP da escola.** Rotas das §6.1..§6.3 e §6.6 (vagas), com permissões da §6.7.
  - **Refs:** FR-34..FR-47, FR-55, §6.7
  - **Verificação:** integração de ponta a ponta com gateway, identity e curriculum reais
  - **Resultado (2026-12-15):** `services/school/internal/httpapi` com as 14 rotas das §6.1..§6.3 e §6.6 e
    `services/school/module.go` (`Mount`, `EnsureIndexes`, `Client`, `Outbox`, `SetFlusher`). O teste de ponta a
    ponta fica em `cmd/api/school_e2e_test.go`, porque só o `cmd/` pode montar vários módulos (AR-06, que o
    `archtest` aplica também aos testes): gateway, identity com JWT, curriculum com o seed real e escola; login do
    platform admin, cadastro pelo backoffice, aceite dos convites pela API, convite de professores pelo coordenador e
    todas as rotas da escola. Cobertos pela API: AC-41 (forma da resposta), AC-43, AC-44, AC-45 (Inglês desativado
    pelo backoffice do catálogo; Física fora da matriz do 1º ano), AC-46, AC-47 (coordenador e professor de outra
    escola), AC-48, AC-49, AC-50, AC-55 (pela composição com `SetPorts`), AC-56, FR-37, FR-55 e o gateway (401 sem
    token; 422 sem `X-School-Id`; 403 em escola de que não é membro; 403 no backoffice para quem não é platform
    admin). Os mapeamentos que precisam do billing (assinatura na listagem) e os `inviteErrors` com o código do
    envelope são testados com serviço falso em `httpapi_test.go`; `httpx.Code` foi exportado para isso. Cobertura
    dos handlers pelo teste de ponta a ponta: 94,9%. Suíte completa, `make lint` e IDE verdes. Mutações pegas (9):
    `teacherSeats` opcional; coordenador ignorado; código do convite errado; assinatura nunca na listagem; criar ano
    com 200; professor sem nome; PUT sem `subjects` virando lista vazia; PATCH ignorando status; filtro de status
    ignorado (sobreviveu na 1ª rodada porque o teste só contava itens; reforçado para conferir o ID).

- [x] **T-10 · HTTP do billing.** `GET`/`PATCH /api/v1/backoffice/schools/{schoolId}/subscription`.
  - **Refs:** FR-49
  - **Verificação:** integração
  - **Resultado (2026-12-15):** `services/billing/internal/httpapi` (GET e PATCH) e `services/billing/module.go`
    (`New` assina o `SchoolCreated` no bus; `Mount`, `EnsureIndexes`, `Client`). Integração em
    `services/billing/http_test.go` com gateway, Mongo e bus reais: a assinatura nasce do `SchoolCreated` publicado;
    GET devolve `currentPeriodEnd: null` sem fim; PATCH grava autor e data, publica `SubscriptionUpdated` (AC-54,
    lado do billing) e aceita `currentPeriodEnd: null` para apagar o fim; só platform admin (403); 422 para status,
    vagas, data (tipo e anterior ao início), corpo vazio e campo desconhecido; 400 sem corpo; 404 sem assinatura e
    com ID mal formado; erro não publica evento. Cobertura de handlers e módulo: 100%. Suíte completa, `make lint`
    e IDE verdes. Mutações pegas (5): `null` sem apagar; fim sempre ausente na resposta; autor errado (o teste
    passou a conferir `updatedBy` explicitamente); data inválida ignorada; vagas ignoradas.

- [x] **T-11 · Espelho de status.** school-service assina `SubscriptionUpdated` (FR-56).
  - **Refs:** FR-56, D-21
  - **Verificação:** integração cobrindo AC-54
  - **Resultado (2026-12-15):** `services/school/internal/app/mirror.go`: assinante
    `school.mirror-subscription-status`, registrado pelo módulo quando há bus; usa a regra
    `domain.StatusForSubscription` da T-03. Status desconhecido e escola inexistente vão para o log sem erro (nada a
    espelhar); erro do banco volta ao bus (sem outbox, BR-38: a próxima alteração refaz). AC-54 de ponta a ponta em
    `cmd/api/school_e2e_test.go`, que passou a compor também o billing (portas do identity com `BillingClient` e
    `SchoolClient`, assinantes no bus, despachante do outbox): PATCH `SUSPENDED` pelo backoffice → a escola aparece
    `SUSPENDED` em `/schools/current` e na listagem filtrada; PATCH `ACTIVE` → volta. No mesmo teste, AC-53 com o
    billing real: convites (escola e backoffice) 402, listar e criar turma seguem. Com o billing na composição, as
    vagas e a assinatura na listagem saem com os valores reais (10 vagas, 2 usadas). Suíte completa, `make lint` e
    IDE verdes. Mutações pegas (4): módulo sem assinar; escola inexistente virando erro; status desconhecido virando
    erro; erro do banco engolido.

- [x] **T-12 · `cmd/api`.** Monta school e billing, liga as portas do identity (AR-09), inscreve os assinantes, inicia
  e para o despachante do outbox.
  - **Refs:** AR-09, BR-36
  - **Verificação:** integração; manual com `make run-jwt`: criar escola pelo backoffice, aceitar o convite do admin,
    criar turma, convidar professor até o limite de vagas
  - **Resultado (2026-12-15):** `cmd/api/compose.go` é a montagem única do processo (bus em memória; curriculum,
    identity, billing e escola; portas do identity com `BillingClient` e `SchoolClient`, AR-09; despachante sobre o
    outbox da escola, também ligado como publicação imediata do cadastro). `main.go` usa `compose`, cria os índices
    dos quatro módulos, monta os quatro no gateway e inicia o despachante junto com o servidor (para depois dele,
    esperando a rodada). O teste de ponta a ponta da escola passou a usar a mesma `compose`: uma ligação esquecida no
    `main` agora quebra o teste. Testes novos: o processo real publica no boot um `SchoolCreated` pendente (assinatura
    criada sem nenhum pedido HTTP), monta as rotas da escola e do billing e desliga com código 0;
    `TestIntegrationComposeIndexes` confere os índices únicos de cada módulo depois da montagem. Mutações pegas (7):
    sem portas do identity; só a porta de escola; sem publicação imediata; billing fora do gateway; billing sem
    índices (sobreviveu na 1ª rodada: nada no `cmd/api` conferia índices; o teste de índices foi criado por isso);
    despachante sem iniciar; billing sem bus. **Manual com `make run-jwt`** (banco descartável `didax_manual_t12`,
    porta 8091): login do backoffice; escola com 2 vagas → 201; assinatura `ACTIVE` com 2 vagas criada pelo
    `SchoolCreated`; admin aceita o convite pela API; admin cria turma com MAT (5) e POR (6) pela carga da matriz;
    professores 1 e 2 → 201; professor 3 → 402 "Limite de professores contratados atingido."; vagas `{2, 2, 0}`.
    Depois, as collections do banco descartável foram apagadas, menos `curr_bncc_skills` (regra de nunca apagar a
    BNCC). Suíte completa, `make lint` e IDE verdes.

## Fase 5 — Fechamento

- [x] **T-13 · E2E de ponta a ponta da escola.** Teste que percorre: backoffice cria escola → admin aceita →
  coordenador cria turma com disciplinas → convida professor → professor aceita e vê só a turma e a disciplina dele.
  - **Refs:** DO-03..DO-06
  - **Verificação:** integração
  - **Resultado (2026-12-15):** testes de API, não de navegador (o frontend é da SPEC-005): HTTP real com `net/http`
    contra a montagem real, Mongo descartável por teste, rodando com `go test`. Organização (combinada com o Ton):
    `cmd/api/compose/` é a montagem única, agora pacote exportado, usada pelo `main` e pelos testes;
    `cmd/api/e2e/` só tem testes de ponta a ponta: `harness_test.go` (sobe a API, login, convite aceito, escola
    pronta), `school_test.go` (o roteiro desta task, DO-03..DO-06, com AC-41, AC-43..AC-50, AC-55, AC-56) e
    `billing_test.go` (AC-52 completo pela API com 2 vagas: estourar, revogar, suspender, reativar, subir e reduzir
    vagas; AC-53 e AC-54 com a assinatura suspensa e reativada; AC-42 com o Mongo recusando de verdade a gravação da
    assinatura por um validador, entrega na rodada seguinte e reentrega depois de um reinício sem duplicar). Fica sob
    `cmd/` porque só o `cmd/` monta serviços (AR-06, aplicada também aos testes). `make test-e2e` roda só esta pasta;
    `make test-integration` continua rodando tudo. Conferido que o alvo sai com erro quando um teste falha. Quebras no
    código de produção pegas pelos roteiros (5): reativação sem conferir vagas; revogação sem liberar vaga; 2ª
    entrega duplicando assinatura; falha do assinante marcada como publicada; espelho de status não assinado. Suíte
    completa, `make lint` e IDE verdes.

- [x] **T-14 · Rastreabilidade.** `traceability.md` com todo ID da spec; correções de spec ao fim deste arquivo.
  - **Refs:** todos
  - **Verificação:** script que confere que todo teste citado existe e que nenhum ID ficou de fora
  - **Resultado (2026-12-15):** [traceability.md](traceability.md) com os 61 IDs da spec (AR-09..10, BR-36..39,
    FR-34..56, AC-41..57, NF-08..10, D-17..28), modelo de dados, cobertura do PRD (RF-SC-01..07, RF-BI-01..03,
    DO-03..06, FR-33 da SPEC-002 fechada), itens além da spec e lacunas. Script: nenhum ID faltando ou sobrando; 86
    testes citados, todos existentes e no pacote indicado. O script foi conferido quebrando a rastreabilidade de três
    jeitos (linha removida, teste inexistente, teste no pacote errado): os três acusados. NF-09 medida (`school`
    domínio 99,0%, `billing` domínio 100%). Status da spec atualizado; lacuna 3 da SPEC-002 marcada como fechada.
    Suíte completa com Mongo e `make lint` verdes.

## Correções de spec feitas durante a implementação

| Onde | Antes | Depois | Por quê |
|---|---|---|---|
| §5 (`sch_schools`) | Índice `{"outbox.publishedAt":1}` parcial nos pendentes | `{"outbox.pending":1}` parcial; `pending: true` só enquanto não publicado | O Mongo não aceita índice parcial com `$exists:false` (T-05) |
| §5 (`sch_academic_years`), D-23 | Um ano `ACTIVE` por escola só no código | Índice único parcial `{schoolId:1}` para `status: ACTIVE` | Dois pedidos simultâneos ativariam dois anos (T-05; 10 ativações simultâneas → 1 vence) |
| §5 (`sch_schools`), FR-36 | Busca no nome | Campo `searchName` (minúsculo, sem acento) | `$regex` não usa collation: "colegio" não achava "Colégio" (T-05) |
| FR-34 | Escola, depois ano inicial, depois convites | Ano inicial antes da escola; apagado se a escola for recusada | Sem transação, falha no ano deixava escola e `SchoolCreated` gravados, e a nova tentativa duplicava a escola (T-07) |
| FR-50 | `TeacherSeats`, `GetSubscriptions`, `CanConsumeAi` | Mais `CheckSeatEntry` no `BillingClient`; escola sem assinatura conta como `ACTIVE` com zero vagas | O identity precisa da regra do billing para convidar, reativar e trocar papel (T-08) |
| FR-51 | `TEACHER` `ACTIVE` ou `INVITED` | `INVITED` só com convite pendente (não usado, não revogado, não vencido); reconvite de quem ocupa vaga não pede vaga nova | Revogar ou vencer convite não muda o vínculo: contar todo `INVITED` prendia a vaga para sempre e quebrava o AC-52 (T-08) |
| D-28 (nova) | — | Corrida na última vaga aceita, sem contador atômico | Recomendação aceita na T-08 |
| §3 (eventos) | `PendingSource` | `events.OutboxStore` | Nome descreve as três operações (T-02) |
| T-13 | Teste novo percorrendo o fluxo da escola | `cmd/api/e2e/` com harness e roteiros; montagem em `cmd/api/compose` | O fluxo já estava coberto pela T-09; a T-13 separou a pasta e cobriu o que faltava (AC-52 pela API, AC-42 com o billing fora) |
| SPEC-002 (`AcceptInvite`) | Perdedor de aceite concorrente podia receber 403 | Sempre 404 "convite usado" | Defeito anterior: falhava 13 de 40 rodadas (T-08) |
| FR-34, FR-49, BR-39 (depois do fechamento) | Cadastro e assinatura só com vagas e plano | `aiMonthlyCredits` (cota mensal de IA negociada) no cadastro, no `SchoolCreated`, na assinatura, no PATCH e no `SubscriptionUpdated` | SPEC-004 FR-62 e D-30 (T-02 da SPEC-004) |
