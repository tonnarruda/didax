# SPEC-025 — Turma da escola, aluno único e matrícula

- **Contexto:** deriva de [prd/turma-escola.md](../../prd/turma-escola.md) (v1.4, decisões do Ton em 15/12/2026), feita **sobre a `main`**.
  - **A turma já é da escola** desde a F1-02, mas o professor ainda cria turma e edita a turma em que é o único professor (meio-termo de 03/12/2026, `Class.CanEdit`).
  - **O aluno é um item embutido em cada turma** (`Class.Students`). A conta do aluno nasce na matrícula. Alunos e turmas chegam pela importação do backoffice.
  - **Esta spec:**
    - tira do professor a montagem da turma;
    - faz do aluno um registro único da escola, ligado à turma pela matrícula;
    - dá a cadastro e matrícula à administração, à direção e à coordenação;
    - cria o convite de professor pela escola;
    - exclui a importação do backoffice;
    - troca a fonte dos alunos em todos os módulos, numa entrega só (sem migração: a produção só tem escolas de teste e será limpa, decisão do Ton em 15/12/2026).
- **Escopo:**
  - permissões da turma;
  - cadastro único do aluno;
  - matrícula (matricular, transferir, encerrar);
  - acesso do aluno ligado ao cadastro;
  - convite de professor pela escola;
  - virada do ano criando matrículas;
  - troca da leitura de alunos em todos os módulos e remoção de `Class.Students`;
  - seed com turma de várias disciplinas;
  - exclusão da importação do backoffice;
  - telas.
- **Fora do escopo:**
  - **importação por planilha, na escola ou no backoffice** (v1.4);
  - **migração de dados:** a produção só tem escolas de teste; o Ton limpa o banco antes do deploy, preservando `bncc_skills` e `curr_bncc_skills`;
  - catálogo de série e disciplina;
  - ano letivo como entidade;
  - grade horária e conflito de horário;
  - co-docência, turma dividida e inscrição por disciplina;
  - data de nascimento e documentos do aluno;
  - mudanças na anonimização (F4-03);
  - novas regras de nota, chamada ou boletim.
- **Status:** **Aprovada para implementação** em 15/12/2026 (PA-01 respondida).
- **Branch:** `turma-escola`.

## 1. Princípios

1. **A matrícula é a fonte única, numa entrega só.** Sem dados reais em produção, não há espelho nem etapas: a matrícula entra, todos os módulos passam a ler dela e `Class.Students` sai na mesma entrega. O banco de produção é limpo antes do deploy.
2. **Um ID por aluno, o mesmo da conta.** O aluno é criado com um ID (`stu_…`), e a conta de acesso, quando criada, usa esse mesmo ID. Chamada, notas, fechamento, responsáveis e avaliações guardam esse ID.
3. **Quem monta a escola é a gestão.** Administração em tudo; coordenação nas turmas dela (D3); direção no cadastro e na matrícula de alunos. O professor usa.
4. **Reaproveitar antes de criar.** Já existem e serão usados:
   - a API da turma devolve `permissions` (`edit`, `enroll`, `teachers`, `status`), e as telas já escondem botões por elas;
   - o recorte da coordenação já é calculado (`CoordinatorScope`);
   - a conta e o convite do aluno já existem (`app/classes/accounts.go`);
   - o convite de pessoa já existe no backoffice (`app/backoffice/adduser.go`).

## 2. Requisitos

### 2.1 Turma (TU)

| ID | Requisito |
|---|---|
| **TU-01** | **Matriz** (`domain/access/access.go:125-130`), recurso `Class`:<br>• `professor` → `{View: Own, Manage: None, Enroll: None}`;<br>• `coordenador` → `{View: Tenant, Manage: Tenant, Enroll: Tenant}`, sempre limitado pelo `Scope` (D3);<br>• `administrador` → `Tenant` em tudo;<br>• `diretor` → `{View: Tenant, Manage: None, Enroll: Tenant}`. |
| **TU-02** | **`Class.CanEdit`** deixa de considerar "único professor". Edita quem tem `Manage` e, para a coordenação, quem tem a turma no recorte. |
| **TU-03** | **`POST /v1/classes`**:<br>• professor recebe 403;<br>• quem cria pode indicar o professor de cada disciplina (o `teacher_id` que a administração já usa);<br>• o coordenador que cria entra em `Class.Coordinators` da turma criada, sem mudar o que vê (D7, que substitui a D2). |
| **TU-04** | **`PATCH /v1/classes/{id}`**, **`PUT /v1/classes/{id}/status`** e **`POST\|PUT\|DELETE /v1/classes/{id}/teachers`**: administração em qualquer turma; coordenação no recorte. `ended` e `active` pela coordenação e pela administração; `archived` só pela administração. |
| **TU-05** | **`DELETE /v1/classes/{id}`**: só a administração, e só em turma sem nenhum dado ligado (matrícula, chamada, fechamento, nota, avaliação, material, plano, aula agendada, quiz, intervenção, observação, Letramento). Com dado ligado → 409 "Esta turma tem alunos ou registros. Arquive em vez de excluir." |
| **TU-06** | **Permissões na resposta:** o `permissions` da turma passa a refletir TU-01 a TU-05; e `GET /v1/classes` devolve `can_create` no topo, para a tela decidir o botão **Nova turma**. |
| **TU-07** | **`User.ClassIDs` do professor** deixa de ser lido. `ShareTargetClass` (`domain/lessonplan/permissions.go:163-173`) passa a conferir o vínculo na turma (`Class.HasTeacher`). |

### 2.2 Aluno (AL)

| ID | Requisito |
|---|---|
| **AL-01** | **`domain/student`**: `Student{ID, TenantID, Name, RegistrationCode, Email, Status (active\|inactive), UserID (conta, opcional), CreatedAt, UpdatedAt, CreatedBy}`.<br>• `Name`: 2 a 120 caracteres;<br>• `RegistrationCode`: opcional, até 40 caracteres;<br>• `Email`: opcional, validado como hoje. |
| **AL-02** | **Código de matrícula único na escola** quando informado, comparado sem diferença de caixa, espaços e acento (`registration_code_key`). Repetido → 409 com o aluno que já tem o código. |
| **AL-03** | **Homônimo:** criar aluno com o mesmo nome normalizado de um aluno ativo devolve 409 `possible_duplicate` com os candidatos (nome, turma atual, código). Repetir o pedido com `confirm_duplicate: true` cria. |
| **AL-04** | **Rotas:**<br>• `GET /v1/school/students?q=&status=&class_id=&year=&page=`: busca por nome, código ou e-mail, sem diferenciar acento e caixa; 50 por página; cada item traz a matrícula ativa no ano;<br>• `POST /v1/school/students`;<br>• `GET /v1/school/students/{id}`, com o histórico de matrículas;<br>• `PATCH /v1/school/students/{id}`.<br>**Quem:** administração, direção e coordenação. A coordenação vê todos os alunos da escola (para matricular quem não tem turma), mas só altera os que têm matrícula no recorte dela ou não têm matrícula. |
| **AL-05** | **Inativar** (`PATCH status=inactive`): encerra as matrículas ativas com `left_school`, suspende a conta do aluno e o tira das buscas de matrícula. Reativar não reabre matrícula. |
| **AL-06** | **Anonimização (F4-03) continua com as mesmas regras.** Ela passa a agir sobre o registro do aluno, em vez das entradas de `Class.Students`. |

### 2.3 Matrícula (MT)

| ID | Requisito |
|---|---|
| **MT-01** | **`domain/enrollment`**: `Enrollment{ID, TenantID, StudentID, ClassID, SchoolYear, Status (active\|ended), StartedAt, EndedAt, EndReason (transferred\|left_school\|year_closed\|correction), CreatedBy, EndedBy}`. `SchoolYear` vem de `Class.Year()` (`domain/classroom/year.go:28`: o ano gravado ou, sem ele, o ano de criação). |
| **MT-02** | **Uma matrícula ativa por aluno por ano letivo,** garantida no banco: índice único parcial `tenant_id + student_id + school_year`, só para `status: active`. |
| **MT-03** | **`POST /v1/classes/{id}/enrollments` `{student_ids[]}`:**<br>• resposta aluno a aluno: `enrolled`; ou `already_enrolled` com a turma atual; ou `inactive`; ou `not_found`;<br>• turma `ended` ou `archived` → 409 para o pedido inteiro;<br>• quem: administração, direção, e coordenação no recorte. |
| **MT-04** | **`POST /v1/enrollments/{id}/transfer` `{to_class_id}`:** encerra com `transferred` e abre na turma de destino, numa escrita só. Destino de outro ano → 422. Chamada, notas e avaliações já registradas ficam na turma antiga. |
| **MT-05** | **`POST /v1/enrollments/{id}/end` `{reason}`:** encerra sem apagar. Com `correction`, o aluno sai também das listas de destinatários futuros da turma. |
| **MT-06** | **`GET /v1/classes/{id}/students`:** alunos com matrícula ativa, por nome.<br>• **Gestão:** id, nome, código, e-mail e situação do acesso.<br>• **Professor da turma:** id, nome e código.<br>• **Aluno:** 404, como hoje.<br>`GET /v1/classes/{id}` deixa de mandar a lista de alunos para o professor (só a contagem). |
| **MT-07** | **Rotas antigas saem:** `POST /v1/classes/{id}/students` e `DELETE /v1/classes/{id}/students/{studentId}` são substituídas pelas de matrícula, e as telas passam a usar as novas. Saem também `resolveStudent` e `LinkStudentAccount` (`app/classes/service.go:752-800`), que existiam para ligar matrícula e conta por e-mail. |
| **MT-08** | **`Class.Students` sai** do domínio (`domain/classroom/class.go:21-44, 89`), do Mongo e do memrepo. A lista de alunos de uma turma vem só da matrícula (`ActiveStudents(classID)`), e as turmas do aluno também (`EnrolledClassIDs(studentID)`). |

### 2.4 Acesso do aluno (AA)

| ID | Requisito |
|---|---|
| **AA-01** | **Uma conta por aluno, com o ID do aluno** (D1). `Student.UserID` aponta para a conta, e o login com e-mail ou com usuário `nome.sobrenome` continua como hoje. |
| **AA-02** | **`…/students/{sid}/access` e `…/students/access`** (`httpapi/classes.go:431, 453`):<br>• só a gestão, e a coordenação no recorte;<br>• aluno com conta recebe o convite de novo, sem conta nova;<br>• o professor recebe 403. |
| **AA-03** | **Turmas do aluno logado:** saem das matrículas ativas. É a troca de `EnrolledClassIDs` (`httpapi/auth.go:193-204`, `app/classes/service.go:847-859`). |
| **AA-04** | **Aluno sem matrícula ativa** entra e vê "Você ainda não está em nenhuma turma." **Aluno inativo** não entra (conta suspensa, AL-05). |

### 2.5 Professor pela escola (PF)

| ID | Requisito |
|---|---|
| **PF-01** | **`POST /v1/school/teachers/invites` `{name, email}`**, pela administração e pela coordenação:<br>• cria o professor pendente e devolve o link de convite (uso único, como os de hoje);<br>• reaproveita a criação de usuário e o convite de `app/backoffice/adduser.go`;<br>• e-mail de alguém que já está na escola → 409. |
| **PF-02** | **Limite de professores** do contrato (`TeacherLimit`, SPEC-022 LP, SPEC-024 CT-03) vale para o convite: acima do limite → 409 "Sem vaga de professor no contrato". É a trava que já existe em `app/backoffice/teachers.go`. |
| **PF-03** | **Lista e reenvio:**<br>• `GET /v1/school/teachers` (já existe) passa a trazer os pendentes, com a situação do convite;<br>• `POST /v1/school/teachers/{id}/invite` reenvia o convite. |
| **PF-04** | O professor pendente já pode ser vinculado a uma disciplina (TU-04). Ele vê a turma quando aceitar o convite. |

### 2.6 Virada do ano (VA)

| ID | Requisito |
|---|---|
| **VA-01** | **`POST /v1/school/rollover`** (F1-18), opção `students`: em vez de copiar a lista de alunos (`domain/classroom/year.go:172-219`), cria matrículas na turma nova para os alunos marcados e encerra as da turma antiga com `year_closed`. |
| **VA-02** | Aluno desmarcado fica sem matrícula no ano novo. Aluno já matriculado no ano novo é pulado e aparece no relatório da virada. |

### 2.7 Backoffice (BO)

| ID | Requisito |
|---|---|
| **BO-01** | **Excluir a importação por planilha:**<br>• a rota `POST /v1/backoffice/schools/{id}/import` (`httpapi/backoffice.go:224`) e o handler;<br>• `app/backoffice/import.go` e `csv.go`, com os testes;<br>• a tela "Importar planilha" (`frontend/src/backoffice/SchoolPage.jsx:613-693`), com o que só ela usa no `api.js` e no `format.js`.<br>A rota passa a responder 404. |
| **BO-02** | **"Adicionar pessoa"** (`AddUserForm.jsx`, `POST /v1/backoffice/schools/{id}/users`) aceita só `administrador`, `diretor` e `coordenador`. `professor` e `aluno` → 422. Some o campo "Turmas". |
| **BO-03** | **Etapa de onboarding `estrutura`** ("Montando turmas", `app/backoffice/onboarding.go`) só passa adiante quando há turma ativa com professor **e** com pelo menos uma matrícula ativa. |
| **BO-04** | As telas do backoffice que listam alunos da escola passam a ler a matrícula. |

### 2.8 Seed e banco (SD)

| ID | Requisito |
|---|---|
| **SD-01** | **Seed com o modelo novo** (`cmd/seed-escola`, a escola demo do `identity/service.go`, `cmd/seed-letramento` e as fixtures dos testes): uma turma por "6º ano A", com **todas as disciplinas** (`Class.Teachers`), e não mais uma turma por disciplina. Os alunos são criados como `Student` e matriculados. |
| **SD-02** | **Nenhuma migração de dados.** O Ton limpa o banco de produção antes do deploy, **preservando `bncc_skills` e `curr_bncc_skills`**. As migrações de turma que rodam na subida (`owner_id` → `teachers`, F1-02) continuam, porque não fazem mal com o banco vazio. |
| **SD-03** | **Leitura em todos os módulos.** Cada módulo que lia `Class.Students`, `HasStudent`, `EnrolledClassIDs` ou `User.ClassIDs` de aluno passa a ler a matrícula. A lista exata sai da F0; os pontos já conhecidos são:<br>• login do aluno: `httpapi/auth.go:193-204`;<br>• boletim e fechamento: `app/gradebook/*`;<br>• chamada: `app/classes/service.go:898-987`;<br>• responsáveis: `app/guardians/service.go:502-510`;<br>• avaliações e materiais: `app/assessments/service.go:265-289, 524-545`, `app/materials/service.go:231-255, 511-518`;<br>• quiz ao vivo: `app/live/service.go:180`;<br>• tela inicial do aluno: `app/home/student.go:204-215`;<br>• indicadores e diagnóstico (`app/analytics`), intervenções, observações, Letramento, recuperação, anonimização (`app/privacy`), backoffice. |
| **SD-04** | **Front:** o agrupamento de turmas por nome (`frontend/src/lib/classGroups.js`, `groupStudentClasses`; `groupClasses` no backoffice), que existia por causa da turma por disciplina, sai ou vira uma lista simples. |

### 2.9 Telas (UI)

| ID | Requisito |
|---|---|
| **UI-01** | **Turmas do professor:**<br>• sem **Nova turma** (segue `can_create`);<br>• estado vazio: "A escola ainda não colocou você em nenhuma turma. Fale com a coordenação." (troca o texto de `ClassesListPage.jsx:196`). |
| **UI-02** | **Detalhe da turma, por `permissions`:** **Editar turma**, **Encerrar/Reabrir**, **Arquivar**, **Excluir**, **Adicionar alunos**, **Encerrar matrícula** (com motivo), **Transferir** e **Criar acesso**.<br>• A coordenação deixa de ser só leitura (`hooks/useRole.jsx:25`).<br>• O professor vê só a lista.<br>• Turma sem aluno, para o professor: "A coordenação ainda não matriculou os alunos desta turma." |
| **UI-03** | **"Adicionar alunos"** vira uma busca no cadastro da escola, com marcação múltipla e **Cadastrar aluno novo** (nome, código, e-mail). O aviso de homônimo pede confirmação. O aluno já matriculado no ano aparece com **Transferir para esta turma**. |
| **UI-04** | **Menu "Alunos"** para administração, direção e coordenação: busca, filtros (situação, turma, sem turma), tela do aluno com histórico de matrículas, inativar e reativar. |
| **UI-05** | **"Professores"** para administração e coordenação: lista com os pendentes, **Convidar professor** e **Reenviar convite**. |
| **UI-06** | **Virada do ano:** a opção "Alunos" passa a dizer "Rematricular os alunos marcados" (VA-01). |
| **UI-07** | **Backoffice:** some "Importar planilha"; "Adicionar pessoa" só com os papéis da gestão. |
| **UI-08** | **Aluno:** a lista "Minhas turmas" mostra a turma da matrícula com todas as disciplinas dela, sem o agrupamento antigo por nome (SD-04). |

## 3. Dados novos

| Coleção | Campos | Índices |
|---|---|---|
| `students` | `_id`, `tenant_id`, `name`, `name_key`, `registration_code`, `registration_code_key`, `email`, `status`, `user_id`, `created_by`, `created_at`, `updated_at` | `tenant_id + registration_code_key` único parcial (só com código); `tenant_id + name_key`; `tenant_id + status + name_key` |
| `enrollments` | `_id`, `tenant_id`, `student_id`, `class_id`, `school_year`, `status`, `started_at`, `ended_at`, `end_reason`, `created_by`, `ended_by` | `tenant_id + student_id + school_year` único parcial (`status: active`); `tenant_id + class_id + status`; `tenant_id + student_id` |

As duas coleções têm `tenant_id`, e o vigia da F0-04 confere cada leitura. `Class.Students` (campo `students` do documento da turma) deixa de existir.

## 4. Entrega

Uma entrega só, na branch `turma-escola`:
- permissões;
- cadastro e matrícula como fonte única;
- acesso do aluno;
- convite de professor;
- virada do ano;
- leitura em todos os módulos;
- seed;
- backoffice sem importação;
- telas.

Antes do deploy, o Ton limpa o banco de produção (SD-02).

## 5. Testes

| ID | O que prova | Tipo |
|---|---|---|
| T-01 | Professor recebe 403 em criar, editar, encerrar, arquivar, excluir turma, matricular, encerrar matrícula, criar acesso; não recebe `can_create` | HTTP |
| T-02 | Coordenação com recorte: cria (e entra como coordenadora), edita, vincula professor e matricula no recorte; fora dele, 404. Coordenação que vê a escola: cria e entra como coordenadora, sem perder a escola (D7) | HTTP |
| T-03 | Direção: cadastra, matricula, transfere e cria acesso; editar turma → 403 | HTTP |
| T-04 | Excluir turma com chamada lançada → 409; turma vazia → 204; coordenação excluindo → 403 | HTTP |
| T-05 | Aluno único: matricular em duas turmas de anos diferentes e transferir no ano não cria outro `Student` | domínio + HTTP |
| T-06 | Duas matrículas simultâneas do mesmo aluno no mesmo ano: uma passa, outra `already_enrolled` (Mongo real) | Mongo |
| T-07 | Código de matrícula repetido → 409; homônimo → 409 `possible_duplicate`, e com `confirm_duplicate` cria | HTTP |
| T-08 | Inativar encerra matrículas com `left_school` e suspende a conta; o aluno não entra | HTTP |
| T-09 | Aluno transferido entra e vê só a turma nova, com a mesma conta | HTTP |
| T-10 | Professor recebe a lista de alunos sem e-mail; `GET /v1/classes/{id}` sem a lista para ele | HTTP |
| T-11 | Convite de professor: administração e coordenação convidam; acima do limite → 409; professor pendente vinculado vê a turma ao aceitar | HTTP |
| T-12 | Virada: marcados matriculados no ano novo, matrícula antiga `year_closed`, nenhum `Student` novo | HTTP |
| T-13 | Backoffice: `POST …/import` → 404; "Adicionar pessoa" com `professor` → 422 | HTTP |
| T-14 | Nenhuma referência a `Class.Students`, `HasStudent` ou `User.ClassIDs` de aluno fica no backend nem no front (busca no código) | código |
| T-15 | Seed: a escola demo sobe com turmas de várias disciplinas, alunos matriculados uma vez por ano e professores por disciplina | Mongo |
| T-16 | Cada módulo da SD-03 com aluno matriculado, transferido e com matrícula encerrada: chamada, boletim, responsáveis, avaliação, quiz e tela do aluno mostram a turma certa | HTTP por módulo |
| **Falsificações** | Devolver `Manage: Own` ao professor derruba T-01; tirar o índice parcial derruba T-06; criar um `Student` novo na transferência derruba T-05; deixar um módulo lendo a lista antiga derruba T-14 e o T-16 dele | — |

Telas: QA no navegador (Playwright MCP) em 375, 768 e 1440 px, para professor, coordenação, direção e administração, com estados vazios e nome de 120 caracteres. Os casos ficam em `tmp/claude/SPEC-025/`.

## 6. Decisões

| ID | Decisão | Por quê |
|---|---|---|
| D1 | A conta de acesso do aluno usa o mesmo ID do cadastro. | Os módulos guardam o ID do aluno; com a conta no mesmo ID, o aluno logado é reconhecido sem tabela de ligação. É o que a `main` já fazia (`resolveStudent`). |
| D2 | ~~Coordenador sem turmas atribuídas que cria uma turma **não** vira coordenador dela.~~ **Substituída pela D7 (16/12/2026).** | Valia enquanto ter turma atribuída recortava a visão. Com a D7, quem cria passa a coordenar a turma sem perder a escola. |
| D3 | Sem espelho nem etapas: `Class.Students` sai na mesma entrega. | Sem dados reais em produção, o espelho só adiaria o problema e deixaria duas fontes. |
| D4 | Sem migração de dados (SD-02). | A produção só tem escolas de teste, e o Ton limpa o banco (15/12/2026). |
| D5 | Excluir turma só sem dados, e só pela administração. Com dados, arquiva. | Hoje a exclusão apaga a turma com o que tiver, e com a escola gerenciando, o histórico é dela. |
| D6 | A coordenação vê todos os alunos da escola, mas só altera quem tem matrícula no recorte dela ou não tem matrícula. | Sem ver todos, ela não matricula quem ainda não tem turma; sem o limite, ela mexeria em alunos de outra coordenação. |
| D7 | O que o coordenador vê é um campo próprio do usuário, `reach`: `school` (a escola inteira, padrão e valor de registro antigo) ou `classes` (só as turmas que coordena e os professores delas). Coordenar uma turma (`Class.Coordinators`) não muda mais o alcance. `PUT /v1/school/coordinators/{id}/classes` aceita `reach`; sem ele, o alcance fica. `classes` sem nenhuma turma → 422. | Antes, "nenhuma turma = escola inteira" era deduzido em cinco lugares (recorte, sessão, avisos de intervenção, D2, tela) e "associar à turma" tirava a escola do coordenador sem ele pedir. Sem migração (D4): registro sem `reach` vale escola inteira. |

## 7. Perguntas respondidas (15/12/2026)

| ID | Pergunta | Resposta do Ton |
|---|---|---|
| PA-01 | Turmas criadas uma por disciplina (importação e seed) quebram a matrícula única por ano. Juntar, matricular no grupo ou deixar a escola juntar? | **Nenhuma das três.** A produção só tem escolas de teste e será limpa; o seed passa a criar uma turma com várias disciplinas (SD-01); sem importação, nenhuma turma nova nasce no formato antigo. |

## 8. Riscos

| Risco | Efeito | Mitigação |
|---|---|---|
| Entrega única troca a leitura de muitos módulos | Aluno some de boletim, chamada ou quiz | T-14 (nenhuma leitura antiga sobra) e T-16 por módulo; QA no navegador com aluno matriculado, transferido e encerrado |
| Limpeza do banco de produção apagar o catálogo BNCC | Planos e questões sem habilidades | SD-02: preservar `bncc_skills` e `curr_bncc_skills`; conferir a contagem depois da limpeza |
| Sem importação, a escola cadastra um por vez | A escola piloto demora dias; o professor fica sem alunos | Marcação múltipla na matrícula (UI-03); medir o tempo (PRD §17); importação na escola como evolução |
| Escolas acostumadas com o professor montando a turma | Professor sem ação | Aviso na tela (UI-01); hoje só há escolas de teste |
| Coordenação sem recorte mexendo na escola toda | Mudanças fora da responsabilidade dela | A administração atribui turmas (já existe); auditoria (F0-06) |

## 9. Registro da entrega (16/12/2026)

Entregue na branch `turma-escola`. Rastreabilidade em [traceability.md](traceability.md); casos de QA e evidências no `tmp/claude/SPEC-025/` local.

**Verificado:** `go vet ./...` e `go test ./...` com o Mongo real (`MONGO_URI`); `npm test` (484), `npm run lint`, os dois builds; e2e completo (108 passam; as 9 falhas do `backoffice.spec.ts` são as mesmas da `main`, anteriores a esta entrega); QA no navegador em 375, 768 e 1440 px com administração, direção, coordenação com e sem recorte, professora, professor sem turma e aluna (TC-01 a TC-21, todos aprovados).

### Desvios

| Onde | Spec | Entregue | Por quê |
|---|---|---|---|
| D3, MT-08 | `Class.Students` sai do domínio. | `Class.Students` virou **visão de leitura**: os repositórios a montam das matrículas (ativas e encerradas com `year_closed`) e do cadastro, e o Mongo nunca a grava. A T-14 proíbe criar aluno dentro da turma fora do domínio e dos repositórios. | Dezenas de módulos leem a lista da turma (chamada, boletim, correções, Letramento, responsáveis). Trocar a fonte no repositório mudou todos de uma vez, com uma fonte só, sem reescrever cada leitura. |
| TU-01 | Tirar `Manage` do professor em `Class`. | Ações novas `Organize` (montar a turma) e `Archive` (arquivar e excluir). O professor mantém `Manage: Own`. | `Manage` também protege chamada, aula agendada e quiz ao vivo, que continuam do professor. |
| MT-06 | `GET /v1/classes/{id}` sem a lista para o professor. | O professor recebe a lista sem e-mail e sem acesso, e a rota nova `GET /v1/classes/{id}/students` (só matrícula ativa) serve a aba Alunos. | A chamada e as notas do professor leem a lista da turma. |
| AA-03 | Turmas do aluno logado: matrículas ativas. | Ativas **e** encerradas com `year_closed`. | Depois da virada, o aluno continua vendo o boletim e as atividades do ano anterior. Transferido, saída e correção não contam. |
| VA-01 | A virada encerra as matrículas antigas com `year_closed`. | A virada cria as matrículas do ano novo; as do ano antigo fecham com `year_closed` quando a administração clica em "Encerrar turmas de <ano>" (`EndOld`). | Bug achado no QA (TC-18): fechando na hora, a turma do ano em curso ficava sem alunos ativos em dezembro. O índice é por ano letivo, então as duas matrículas ativas convivem. |
| T-10, testes de outros módulos | — | Nos testes HTTP que montam turma "como professor", o atalho `asSchool` (`httpapi/server_test.go`) faz a requisição como a administração. | Esses testes provam outros módulos. As regras da SPEC-025 têm testes próprios sem o atalho (`httpapi/student_accounts_test.go` e os de `app/classes`). |

### Fora desta entrega

- Encerrar a turma pelo detalhe (F1-03) não fecha as matrículas; só a virada (`EndOld`) fecha.
- O `openapi.yaml` ganhou as rotas novas; a lista `tags:` do topo continua incompleta, como antes.
- `RelinkAttendanceStudent`, `RelinkSubmissionsStudent` e `OnStudentSession` (vínculo antigo) foram apagados como código morto.
