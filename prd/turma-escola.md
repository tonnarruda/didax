# PRD — Turma da escola, com aluno único e matrícula

## 1. Identificação

| Campo | Valor |
|---|---|
| Documento | PRD — Turma da escola, com aluno único e matrícula |
| Versão | 1.5 (2026-12-15) |
| Autor | Product Owner Didax, com o Ton |
| Sistema alvo | **`main`** (produção). A `reestruturacao-didax` entra só como referência de modelo; não será alterada. |
| Domínio | DIDAX Gestão (organização acadêmica), com efeito em DIDAX Core |
| Status | **Pronto para virar spec (v1.3).** Todas as decisões tomadas (§18.1 e §18.2). |

Legenda:
- **CONFIRMADO:** decidido pelo Ton.
- **PROPOSTA:** recomendação deste PRD, ainda não aprovada.
- **PENDENTE:** decisão necessária.
- **DEPRECATED:** regra atual da `main` que sai.

Histórico de versões:
- **1.0:** escrita sobre o modelo da reestruturação.
- **1.1:**
  - reescrita para a `main`, com os papéis reais, o login do aluno mantido e um plano de mudança módulo a módulo;
  - regra "um professor por disciplina" explicada por turma (RN-06);
  - aluno cursa todas as disciplinas da turma dele (RN-24).
- **1.2:**
  - coordenação só nas turmas dela (D3);
  - direção cadastra e matricula aluno;
  - aluno sem data de nascimento e com código opcional;
  - a importação por planilha sai do backoffice (na 1.4, sai também da escola);
  - convite de professor pela escola;
  - anonimização segue como está.
- **1.3:**
  - convite de professor pela escola confirmado;
  - coordenação importa só alunos, nas turmas dela.
- **1.4:** **sem importação por planilha.** A importação do backoffice é excluída, e a escola não ganha importação nesta fase (Ton, 2026-12-15). Turmas, professores e alunos são cadastrados pela tela.
- **1.5:** sem migração de dados. A produção só tem escolas de teste, e o Ton limpa o banco antes do deploy (preservando o catálogo BNCC). A troca para a matrícula vira uma entrega só, e o seed passa a criar uma turma com várias disciplinas. Spec: [specs/025-turma-aluno-escola](../specs/025-turma-aluno-escola/spec.md).

## 2. Contexto e problema

### 2.1 Como é hoje na `main`

A turma já tem escola (`Class.TenantID`) e professores por disciplina (`Class.Teachers`) desde a F1-02. Mesmo assim, ela ainda se comporta como "turma do professor", e o aluno é um item da turma, não da escola.

| # | Situação atual | Evidência |
|---|---|---|
| 1 | **O professor cria turma** e vira o primeiro professor dela. | `backend/internal/app/classes/service.go:84-122`<br>Permissão do professor: `Class{View: Own, Manage: Own, Enroll: Own}` em `backend/internal/domain/access/access.go:125-130`<br>Tela: "Nova turma" e "Criar a primeira turma" em `frontend/src/pages/ClassesListPage.jsx:126-129, 199-203` |
| 2 | **O professor edita a turma em que é o único professor:** renomeia, troca série e disciplina, encerra, arquiva, exclui, adiciona e remove alunos e cria o acesso do aluno. É o meio-termo da F1-02 parte 3, de 2026-12-03. | `Class.CanEdit` em `backend/internal/domain/classroom/class.go:399-420`<br>Rotas `PATCH`, `DELETE` e `PUT …/status` de `/v1/classes/{id}` |
| 3 | **O aluno está embutido na turma** (`Class.Students`). Duas turmas significam dois registros do mesmo aluno. | `class.go:21-27, 89`<br>A virada do ano copia o aluno com o mesmo ID (`domain/classroom/year.go:172-219`) |
| 4 | **A coordenação matricula, mas não remove aluno nem edita turma.** | `service.go:711-751, 862-886`<br>`readOnly` para coordenação em `frontend/src/hooks/useRole.jsx:25` |
| 5 | **A conta do aluno nasce na matrícula** e fica pendente até ele aceitar o convite. A turma do aluno logado é lida da turma a cada pedido. | `backend/internal/app/classes/accounts.go:60-80`<br>`backend/internal/httpapi/auth.go:193-204` |
| 6 | **O backoffice importa turmas, professores e alunos por planilha.** | `backend/internal/app/backoffice/import.go:197-243`<br>Tela "Importar planilha" em `frontend/src/backoffice/SchoolPage.jsx:613-693` |
| 7 | **`User.ClassIDs` não acompanha a turma**, e o código reconhece isso. Ele só vale para o compartilhamento de plano com turma (`ShareTargetClass`). | `backend/internal/app/backoffice/views.go:146-152`<br>`backend/internal/domain/lessonplan/permissions.go:163-173` |
| 8 | **Coordenador vê só as turmas sob responsabilidade dele (D3)**, e a escola toda quando não tem nenhuma atribuída. | `service.go:155-179`<br>`auth.go:206-213` |
| 9 | **Série e disciplina são texto livre.** | `class.go:46-53, 453-467` |

### 2.2 O problema

- **O professor monta a estrutura que é da escola.** Com isso, a escola não controla quem está em cada turma, e o cadastro de menores fica espalhado entre professores (LGPD).
- **O aluno duplicado por turma** quebra o histórico: o mesmo aluno em duas turmas, ou de um ano para o outro, são registros diferentes para nota, chamada e diagnóstico.
- **A coordenação**, responsável pedagógica pela turma, não consegue editá-la nem tirar um aluno.
- **O backoffice da Didax ainda carrega alunos**, o que põe a Didax no caminho de toda matrícula.

## 3. Objetivo

1. A turma passa a ser montada e mantida só pela gestão da escola. O professor usa a turma, não a monta.
2. **O aluno passa a ser um registro único da escola.** Ele é ligado a uma turma por ano letivo pela **matrícula**, e cursa todas as disciplinas dessa turma.
3. Só a **administração**, a **direção** e a **coordenação** cadastram e matriculam alunos. O backoffice deixa de fazer isso, e a importação por planilha do backoffice é excluída.
4. **Ajustar os papéis.** O login do aluno continua como é hoje.

## 4. Justificativa de negócio

- **Base de tudo o que é pedagógico.** Nota, chamada, boletim, diagnóstico e relatório por aluno dependem de um aluno com registro único e histórico contínuo (objetivos 3, 4 e 5).
- **Responsabilidade certa.** A matrícula é ato da secretaria ou da coordenação. Concentrar o cadastro de menores na gestão reduz o risco LGPD.
- **Menos trabalho para o professor** (objetivo 2): ele recebe a turma pronta.
- **Menos operação da Didax:** sai do backoffice a carga de alunos de cada escola.

## 5. Personas e papéis da `main`

| Persona | Papel na `main` | Envolvimento |
|---|---|---|
| Secretaria ou administração da escola | `administrador` | Cria e edita turmas; vincula professores e coordenadores; cadastra e matricula alunos; faz a virada do ano |
| Coordenação pedagógica | `coordenador` | Cria e edita as turmas sob sua responsabilidade; vincula professores nelas; cadastra e matricula alunos |
| Direção | `diretor` | Vê a escola toda; atribui coordenadores às turmas, como hoje; **cadastra e matricula alunos**. Não altera turma |
| Professor | `professor` | Vê as turmas e disciplinas dele e os alunos delas; faz chamada, notas e avaliações da disciplina dele. Não altera turma nem aluno |
| Aluno | `aluno` | Entra no sistema como hoje; vê as turmas da matrícula dele |
| Equipe Didax | operador do backoffice | Cadastra a escola e convida a gestão (administração, direção e coordenação). **Não** cadastra aluno nem professor. A importação por planilha deixa de existir |

## 6. Escopo

1. **Retirar do professor** criar, editar, encerrar, arquivar e excluir turma, e mexer em aluno e em acesso de aluno.
2. **Dar à coordenação** criar e editar turma (no recorte dela), vincular professores e mexer em alunos.
3. **Cadastro único do aluno na escola:**
   - criar, editar, inativar e reativar;
   - buscar e listar;
   - histórico de matrículas.
4. **Matrícula:**
   - matricular um ou vários alunos;
   - transferir de turma no mesmo ano;
   - encerrar a matrícula com motivo.
5. **Acesso do aluno:**
   - a conta passa a ser do aluno, não da turma;
   - criada e reenviada pela gestão.
6. **A importação por planilha do backoffice é excluída** (rota, tela e código). A escola não ganha importação nesta fase.
7. **Convite de professor pela escola** (CONFIRMADO): hoje só o backoffice cria professor.
8. **Virada do ano:** a rematrícula passa a criar matrículas, não a copiar alunos (F1-18 adaptada).
9. **Seed com o modelo novo** (uma turma com várias disciplinas). Sem migração: a produção é limpa (§14.3).
10. **Troca, módulo a módulo,** da leitura de `Class.Students` pela matrícula (§14.2).
11. **Retirada do aluno e da importação do backoffice.**

## 7. Fora de escopo

- **Importação por planilha** (turmas, professores ou alunos), na escola ou no backoffice. A do backoffice é excluída; uma importação na escola fica para depois (Ton, 2026-12-15).
- **Catálogo de séries e disciplinas.** Continuam texto livre, como hoje. O catálogo da reestruturação fica como evolução.
- **Ano letivo como entidade** (rascunho, ativo, fechado). Continua o ano numérico da turma com a virada da F1-18.
- **Grade horária** (dia, horário e professor de cada aula) e a trava de conflito de horário (Ton, 2026-12-15).
- **Mais de um professor na mesma disciplina da mesma turma** (co-docência, auxiliar, AEE), **turma dividida em grupos** e **inscrição avulsa em disciplina de outra turma** (eletiva, inglês por nível, dependência). Não são o caso hoje (Ton, 2026-12-15).
- **Novas regras de nota, chamada, boletim e avaliação.** Esses módulos só trocam a fonte dos alunos (§14.2); o comportamento deles não muda.
- **Documentos e dados civis do aluno** (CPF, RG, endereço, filiação) e **data de nascimento**, pelo princípio de dados mínimos (Ton, 2026-12-15: "não precisa nascimento ainda").
- **Mudanças na anonimização a pedido (F4-03).** Ela continua funcionando como hoje, sobre o aluno único (Ton, 2026-12-15).
- **Limite de alunos por turma ou escola.** O aluno não ocupa vaga de professor nem consome créditos.

## 8. Regras de negócio

### 8.1 Turma

| ID | Regra | Estado |
|---|---|---|
| RN-01 | A turma pertence à escola. Nunca pertence a um professor. | CONFIRMADO |
| RN-02 | **Quem cria a turma e edita nome, série, horário e disciplinas:**<br>• a **administração**, em qualquer turma;<br>• a **coordenação**, nas turmas sob sua responsabilidade.<br>A coordenadora que cria a turma passa a ser coordenadora dela. | CONFIRMADO (Ton, 2026-12-15: coordenação só nas turmas dela, D3) |
| RN-03 | **O professor não cria, não edita, não encerra, não arquiva e não exclui turma.** A regra de meio-termo de 2026-12-03 (professor edita a turma em que é o único professor) sai. | CONFIRMADO; `Class.CanEdit` por "único professor" passa a DEPRECATED |
| RN-04 | **Vincular, trocar e tirar o professor de uma disciplina:** administração em qualquer turma; coordenação nas turmas dela. O professor precisa estar ativo e ser da escola, como hoje. | PROPOSTA (hoje só a administração faz) |
| RN-05 | **Encerrar e reabrir turma:** administração e coordenação. **Arquivar, desarquivar e excluir:** só a administração. Só se exclui turma sem nenhuma matrícula, chamada, nota ou avaliação ligada; nos outros casos, arquiva-se. | PROPOSTA (hoje a exclusão apaga a turma com o que tiver) |
| RN-06 | **A regra "um professor por disciplina" vale por turma.**<br>• Exemplo: 5º A tarde e 5º B tarde com Matemática no mesmo dia e horário são duas disciplinas de turma, cada uma com o seu professor.<br>• O sistema não confere horário (ver §7). | CONFIRMADO (Ton, 2026-12-15; F1-02 decisão 3) |
| RN-07 | O professor da turma é quem tem disciplina nela. O vínculo é sempre lido da turma, nunca de lista guardada no usuário (`User.ClassIDs`). | PROPOSTA |

### 8.2 Aluno

| ID | Regra | Estado |
|---|---|---|
| RN-10 | **O aluno é um registro único da escola**, independente de turma. Matricular, transferir ou passar de ano nunca cria outro registro. | CONFIRMADO (Ton, 2026-12-15) |
| RN-11 | Só a **administração**, a **direção** e a **coordenação** cadastram, editam, inativam e reativam aluno. | CONFIRMADO (Ton, 2026-12-15) |
| RN-12 | O backoffice não cadastra, não importa e não edita aluno. **A importação por planilha do backoffice é excluída:** turmas e professores também passam a ser cadastrados pela escola, pela tela. | CONFIRMADO (Ton, 2026-12-15) |
| RN-13 | **Campos do aluno:**<br>• nome completo (obrigatório, 2 a 120 caracteres);<br>• código de matrícula da escola (**opcional**, até 40 caracteres, **único na escola** quando informado);<br>• e-mail (opcional; serve como login, como hoje).<br>Sem data de nascimento nesta fase. | CONFIRMADO (Ton, 2026-12-15) |
| RN-14 | **Homônimos são permitidos.** Mesmo nome (sem diferença de caixa e acento) de um aluno ativo já cadastrado gera um aviso com o nome, a turma e o código do outro aluno, e a gestão confirma. Sem data de nascimento, o código de matrícula é o que separa homônimos. | PROPOSTA |
| RN-15 | **O aluno não é apagado.** Quem saiu da escola fica **inativo**: as matrículas ativas são encerradas com "saiu da escola", o acesso dele é suspenso e o histórico fica. A anonimização a pedido continua como é hoje (F4-03). | PROPOSTA |

### 8.2.1 Professor (consequência da RN-12)

| ID | Regra | Estado |
|---|---|---|
| RN-16 | **A escola traz os seus professores.** Sem a importação do backoffice, a administração e a coordenação convidam professor pelo app. O backoffice continua convidando só a gestão (administração, direção e coordenação). Hoje só o backoffice cria professor (`httpapi/backoffice.go:221-225`). | CONFIRMADO (Ton, 2026-12-15) |
| RN-17 | **Convite de professor:**<br>• quem convida: administração e coordenação;<br>• link de uso único, entregue fora do sistema, como os convites de hoje;<br>• o professor ocupa vaga do contrato, e o limite de professores (SPEC-022) vale igual. | CONFIRMADO (Ton, 2026-12-15) |

### 8.3 Matrícula

| ID | Regra | Estado |
|---|---|---|
| RN-20 | A matrícula liga um aluno a uma turma. O ano letivo da matrícula é o ano da turma (`Class.SchoolYear`). | PROPOSTA |
| RN-21 | Um aluno tem **no máximo uma matrícula ativa por ano letivo**. | PROPOSTA |
| RN-22 | Só a **administração**, a **direção** e a **coordenação** matriculam, transferem e encerram matrícula. A coordenação faz isso nas turmas dela (D3); administração e direção, em qualquer turma. | CONFIRMADO (Ton, 2026-12-15) |
| RN-23 | **Situação da turma:**<br>• só se matricula em turma **ativa**;<br>• turma **encerrada** ou **arquivada** mantém as matrículas como histórico, só para leitura, como já acontece com chamada e alunos (F1-03). | PROPOSTA |
| RN-24 | O aluno matriculado cursa **todas as disciplinas da turma**. Não há inscrição por disciplina. | CONFIRMADO (Ton, 2026-12-15) |
| RN-25 | **Transferir** de turma no mesmo ano encerra a matrícula atual ("transferido") e abre a nova numa operação só. Notas, chamada e avaliações já registradas continuam na turma antiga. | PROPOSTA |
| RN-26 | **Encerrar matrícula** pede um motivo e nunca apaga o registro. Motivos:<br>• transferido de turma;<br>• saiu da escola;<br>• fim do ano letivo;<br>• correção (matriculado por engano). | PROPOSTA |
| RN-27 | **Virada do ano** (F1-18): a turma nova recebe **matrículas** dos alunos marcados. A matrícula da turma antiga é encerrada com "fim do ano letivo". | PROPOSTA |

### 8.4 Acesso do aluno

| ID | Regra | Estado |
|---|---|---|
| RN-30 | O aluno continua entrando no sistema, como hoje. | CONFIRMADO (Ton, 2026-12-15: manter o login do aluno) |
| RN-31 | **Uma conta por aluno, ligada ao cadastro dele**, não à turma. Trocar de turma ou de ano não cria conta nova; as turmas que ele vê saem das matrículas ativas. | PROPOSTA |
| RN-32 | Criar acesso, reenviar convite e suspender acesso: administração, direção e coordenação. O professor deixa de fazer. | CONFIRMADO (decorre da RN-11) |
| RN-33 | Aluno inativo não entra. Aluno sem matrícula ativa entra, mas vê só o aviso "Você ainda não está em nenhuma turma." | PROPOSTA |

### 8.5 Visibilidade

| ID | Regra | Estado |
|---|---|---|
| RN-40 | **Cadastro de alunos:** administração, direção e coordenação veem todos. A coordenação precisa ver todos para conseguir matricular quem ainda não tem turma. | PROPOSTA |
| RN-41 | **Turmas:** a coordenação vê e gerencia as do recorte dela (D3). Sem nenhuma turma atribuída, vê e gerencia a escola toda, como hoje. | CONFIRMADO (Ton, 2026-12-15) |
| RN-42 | O professor vê só os alunos com matrícula ativa nas turmas em que tem disciplina, com nome e código de matrícula. Não vê e-mail nem histórico. | PROPOSTA |
| RN-43 | Aluno, turma ou matrícula de outra escola, ou fora do recorte do usuário, responde 404, como hoje. | CONFIRMADO |

## 9. Fluxos principais

### 9.1 Montar o ano (gestão da escola)

1. A gestão convida os professores (RN-16) e cria as turmas, com série, horário, disciplinas e professores.
2. A administração atribui os coordenadores às turmas ("Coordenação das turmas", como hoje).
3. A gestão cadastra e matricula os alunos pela tela (§9.2). A busca aceita marcar vários alunos de uma vez.
4. A gestão cria o acesso dos alunos ("Criar acesso para todos", que hoje está na turma).
5. O professor entra e encontra as turmas, as disciplinas e os alunos prontos.

### 9.2 Matricular aluno

1. Na turma, a gestão clica em **Adicionar alunos**.
2. A busca mostra os alunos da escola sem matrícula ativa no ano. A gestão marca um ou vários.
3. Se o aluno não existe, **Cadastrar aluno novo** abre o formulário curto e matricula na hora.
4. Se o aluno marcado já tem matrícula ativa noutra turma no mesmo ano, o sistema oferece **Transferir para esta turma** (RN-25).

### 9.3 Virada do ano

A tela "Virada do ano" da F1-18 continua.

1. Na seção "Levar para as turmas novas", a opção "Alunos" passa a **rematricular** em vez de copiar.
2. A gestão pode desmarcar alunos (repetência, saída). Quem é desmarcado fica sem matrícula no ano novo.

### 9.4 Professor

1. "Turmas" mostra as turmas e disciplinas dele, sem **Nova turma**.
2. Na turma, ele vê a lista de alunos, sem **Adicionar alunos**, **Remover**, **Criar acesso**, **Editar turma** nem **Encerrar turma**.
3. Turma sem aluno: "A coordenação ainda não matriculou os alunos desta turma."
4. Professor sem turma: "A escola ainda não colocou você em nenhuma turma. Fale com a coordenação." Essa mensagem substitui "ou você cria a primeira agora" (`ClassesListPage.jsx:196`).

## 10. Requisitos funcionais

As rotas seguem o padrão da `main` (`/v1/...`, escola pelo usuário logado).

| ID | Requisito |
|---|---|
| RF-01 | **Permissões da turma** (`domain/access`):<br>• `professor`: `Class{View: Own, Manage: None, Enroll: None}`;<br>• `coordenador`: `Manage` e `Enroll` no recorte;<br>• `administrador`: escola toda;<br>• `diretor`: só `View`.<br>`Class.CanEdit` deixa de considerar "único professor". |
| RF-02 | `POST /v1/classes` aceita só administração e coordenação; o professor recebe 403. Quem cria indica o professor de cada disciplina (opcional), como a administração já faz hoje. Coordenadora que cria entra em `Class.Coordinators`. |
| RF-03 | `PATCH /v1/classes/{id}`, `PUT /v1/classes/{id}/status` e `POST\|PUT\|DELETE /v1/classes/{id}/teachers` seguem a RN-02 a RN-05. `DELETE /v1/classes/{id}` só para a administração e só em turma sem dados ligados; senão 409 com "Arquive a turma". |
| RF-04 | **Aluno da escola:**<br>• `GET /v1/school/students?q=&status=&class_id=&year=` lista e busca, sem diferenciar acento e caixa, por nome, código ou e-mail; paginada; traz a matrícula ativa no ano;<br>• `POST /v1/school/students` cria;<br>• `GET\|PATCH /v1/school/students/{id}` lê (com o histórico de matrículas) e altera, inclusive `status`.<br>Código repetido → 409. Possível duplicado sem confirmação → 409 com os candidatos. |
| RF-05 | **Matrícula:**<br>• `POST /v1/classes/{id}/enrollments` `{student_ids[]}` responde aluno a aluno (matriculado, ou recusado com motivo; já matriculado noutra turma do ano vem com a turma);<br>• `POST /v1/enrollments/{id}/transfer` `{to_class_id}`;<br>• `POST /v1/enrollments/{id}/end` `{reason}`.<br>`POST /v1/classes/{id}/students`, a rota atual, continua funcionando durante a transição: cadastra ou acha o aluno e cria a matrícula. |
| RF-06 | `GET /v1/classes/{id}/students` (hoje os alunos vêm dentro da turma) lista os alunos com matrícula ativa. A gestão recebe todos os campos; o professor, só nome e código (RN-42). |
| RF-07 | **Acesso:** as rotas atuais `…/students/{sid}/access` e `…/students/access` passam a criar a conta do **aluno** (uma só, RN-31) e só aceitam a gestão. Aluno que já tem conta recebe o convite de novo, sem conta nova. |
| RF-08 | **Exclusão da importação do backoffice:** saem a rota `POST /v1/backoffice/schools/{id}/import`, a lógica de `app/backoffice/import.go` e `csv.go` e a tela "Importar planilha" (`frontend/src/backoffice/SchoolPage.jsx:613-693`). A rota antiga responde 404. |
| RF-09 | **Virada do ano** (`POST /v1/school/rollover`): a opção de alunos cria matrículas na turma nova e encerra as da antiga (RN-27). |
| RF-10 | **Aluno logado:** as turmas dele saem das matrículas ativas (hoje `EnrolledClassIDs` lê `Class.Students`, `auth.go:193-204`). |
| RF-11 | **Auditoria (F0-06):** cadastro, edição, inativação, matrícula, transferência, encerramento e acesso de aluno, e convite de professor entram no histórico, no grupo "Turmas e coordenação". |
| RF-12 | **Backoffice:**<br>• sai a "Importar planilha" (RF-08);<br>• o "Adicionar pessoa" fica só com administração, direção e coordenação; saem professor e aluno;<br>• a etapa de onboarding "Montando turmas" passa a exigir turma com professor **e** com aluno matriculado. |
| RF-14 | **Convite de professor pela escola:** `POST /v1/school/teachers/invites` `{name, email}`, pela administração e pela coordenação. Cria o professor pendente e devolve o link do convite. Professor que já existe na escola volta como 409. Vale o limite de professores do contrato. |
| RF-13 | **Telas da escola:**<br>• menu **Alunos** para administração, direção e coordenação: cadastro e busca;<br>• **Convidar professor** para administração e coordenação;<br>• na turma, **Adicionar alunos**, **Remover/transferir**, **Criar acesso**, **Editar turma** e **Encerrar** seguem as `permissions` que a API já devolve;<br>• **Nova turma** some para o professor;<br>• a coordenação deixa de ser só leitura na turma (`useRole.jsx:25`). |

## 11. Requisitos não funcionais

| ID | Requisito |
|---|---|
| RNF-02 | Listar os alunos de uma turma, ou uma página de 50 alunos, responde em até 500 ms (p95), sem consulta por aluno. |
| RNF-03 | **Índices:**<br>• único em `tenant_id + registration_code_key`, parcial, só com código;<br>• único em `tenant_id + student_id + school_year`, parcial, só para matrícula ativa (garante a RN-21 com pedidos simultâneos);<br>• `tenant_id + class_id + status`.<br>As coleções novas têm `tenant_id`, e o vigia da F0-04 confere cada leitura. |
| RNF-06 | **LGPD:**<br>• só os campos da RN-13;<br>• o professor não recebe o e-mail do aluno. |

## 12. Permissões e acessos (papéis ajustados)

### 12.1 O que muda em cada papel

| Papel | Hoje na `main` | Depois |
|---|---|---|
| `professor` | Cria turma; edita, encerra, arquiva e exclui a turma em que é o único professor; adiciona e remove aluno; cria acesso do aluno | Só vê as turmas e disciplinas dele e os alunos delas (nome e código). Continua com chamada, notas e avaliações da disciplina dele |
| `coordenador` | Vê o recorte (D3); matricula; não edita turma nem remove aluno | Nas turmas dela: cria e edita turma, vincula professores, encerra e reabre. Cadastra, matricula, transfere e inativa aluno; cria acesso do aluno; convida professor |
| `administrador` | Gerencia tudo; cria turma indicando professor; faz a virada | Igual, mais: cadastro único de alunos, convite de professor e exclusão restrita (RN-05) |
| `diretor` | Vê a escola; atribui coordenadores | Igual, mais: cadastra, matricula, transfere e inativa aluno e cria acesso do aluno. Não edita turma |
| `aluno` | Entra; vê as turmas em que está | Igual; as turmas saem das matrículas ativas |
| Operador do backoffice | Importa turmas, professores e alunos; adiciona pessoa de qualquer papel | Convida só a gestão (administração, direção, coordenação). Sem importação; não mexe em professor nem aluno |

### 12.2 Matriz

| Ação | Backoffice | administrador | coordenador | diretor | professor | aluno |
|---|---|---|---|---|---|---|
| Criar turma; editar nome, série, horário e disciplinas | | todas | recorte | | | |
| Vincular e trocar professor da disciplina | | todas | recorte | | | |
| Convidar professor | | ✓ | ✓ | | | |
| Encerrar e reabrir turma | | todas | recorte | | | |
| Arquivar, desarquivar e excluir turma | | ✓ | | | | |
| Atribuir coordenador à turma | | ✓ | | ✓ | | |
| Ver turmas | | todas | recorte | todas | as próprias | as matriculadas |
| Cadastrar, editar, inativar e reativar aluno | | ✓ | ✓ | ✓ | | |
| Matricular, transferir e encerrar matrícula | | ✓ | recorte | ✓ | | |
| Criar, reenviar e suspender acesso de aluno | | ✓ | recorte | ✓ | | |
| Ver cadastro de alunos | | todos | todos | todos | das próprias turmas (nome e código) | o próprio |
| Virada do ano | | ✓ | | | | |
| Convidar a gestão (administração, direção, coordenação) | ✓ | | | | | |

### 12.3 Garantia

Toda escola precisa de um administrador ou coordenador ativo. Senão ninguém monta turma nem matricula. O backoffice já cadastra a gestão na criação da escola. A etapa de onboarding "Aguardando a direção" só avança quando um deles aceita o convite, e isso já existe.

## 13. Estados e exceções

| Situação | Comportamento |
|---|---|
| Professor chama a API para criar ou editar turma, ou mexer em aluno ou acesso | 403 |
| Professor abre turma em que não tem disciplina | 404, como hoje |
| Coordenador com recorte mexe em turma fora dele | 404 |
| Turma sem alunos | Professor: aviso da §9.4. Gestão: **Adicionar alunos** |
| Professor sem turma | Aviso da §9.4, sem ação de criar |
| Matricular aluno já matriculado no ano | Recusa com a turma atual e opção **Transferir** |
| Matricular em turma encerrada ou arquivada | 409 com o motivo |
| Excluir turma com dados | 409 "Esta turma tem alunos ou registros. Arquive em vez de excluir." |
| Aluno inativo | Fora da busca de matrícula; filtro "Inativos"; não entra no sistema |
| Aluno sem matrícula ativa que entra | "Você ainda não está em nenhuma turma." |
| Código de matrícula repetido | 409 indicando o aluno que já tem o código |
| Homônimo ativo ao cadastrar | Aviso com turma e código do outro aluno; a gestão confirma ou cancela |
| Operador do backoffice procura a importação | A tela não existe mais; a rota antiga responde 404 |
| Nome com 120 caracteres | Quebra em duas linhas, sem corte, em 375 px e 1440 px |

## 14. Integrações e dependências

### 14.1 Matriz de impacto

| Área | Impacto | Grau |
|---|---|---|
| Modelo de dados | Coleções novas de aluno e matrícula; `Class.Students` sai | Alto |
| Permissões (`domain/access`) | Professor perde `Manage` e `Enroll`; coordenador ganha `Manage` no recorte | Alto |
| Login do aluno | Turmas pela matrícula; conta por aluno | Médio |
| Módulos que leem alunos da turma | Trocam a fonte (§14.2) | Alto |
| Telas da escola | Menu Alunos, botões por permissão, mensagens do professor, coordenação editando | Alto |
| Backoffice | Sai a importação inteira; o "Adicionar pessoa" fica só com a gestão; etapa de onboarding ajustada | Médio |
| Implantação de escola nova | A carga inicial passa a ser da escola, pela tela (convite de professor, turmas, alunos); a Didax orienta, não executa | Alto |
| Custos de IA | Nenhum | — |
| Testes | Os testes que hoje garantem o meio-termo mudam de expectativa:<br>• `class_admin_test.go`, `class_teachers_test.go`, `class_status_test.go`, `class_subjects_test.go` e `coordinator_scope_test.go`, em `backend/internal/httpapi`;<br>• `backend/internal/app/classes/service_test.go`;<br>• `backend/internal/domain/access/access_test.go`. | Médio |
| Operação da escola | A gestão monta tudo antes de o professor usar, um cadastro por vez | Alto |

### 14.2 Entrega

Uma entrega só (decisão do Ton, 2026-12-15: a produção só tem escolas de teste).

- A matrícula entra como fonte única, e todos os módulos que liam a lista de alunos da turma passam a ler dela: login do aluno, boletim, chamada, responsáveis, avaliações, materiais, quiz ao vivo, tela do aluno, indicadores, intervenções, observações, Letramento, recuperação, anonimização e backoffice.
- A lista de alunos embutida na turma (`Class.Students`) sai na mesma entrega.
- O seed passa a criar uma turma com várias disciplinas, e não uma turma por disciplina.
- A lista de pontos de leitura, com arquivo e linha, está na spec (SD-03).

### 14.3 Dados de produção

**Não há migração.** O Ton limpa o banco de produção antes do deploy, preservando `bncc_skills` e `curr_bncc_skills`; a escola demo volta pelo seed.

## 15. Critérios de aceite

1. Professor não vê **Nova turma**, **Editar turma**, **Encerrar**, **Excluir**, **Adicionar alunos**, **Remover aluno** nem **Criar acesso**. Pela API, essas ações respondem 403.
2. Coordenação cria turma, vincula professor, encerra turma, cadastra aluno, matricula, transfere e cria acesso nas turmas dela. Fora do recorte, recebe 404. A direção cadastra, matricula e transfere em qualquer turma, mas não edita turma (403).
3. Administração faz tudo em qualquer turma. Só ela arquiva e exclui. A exclusão de turma com dados responde 409.
4. O backoffice não tem mais "Importar planilha" (a rota antiga responde 404), e o "Adicionar pessoa" só oferece administração, direção e coordenação.
4.1. A administração e a coordenação convidam professor pelo app, e o professor convidado aparece para vincular nas turmas.
5. O mesmo aluno matriculado em turmas de anos diferentes, ou transferido no ano, tem um único registro e um histórico com todas as matrículas.
6. Um aluno não tem duas matrículas ativas no mesmo ano. Dois pedidos simultâneos resultam em uma matrícula e uma recusa.
7. O aluno vê no sistema as turmas das matrículas ativas. Depois de transferido, vê só a turma nova, sem criar conta nova.
8. O professor vê os alunos das turmas dele com nome e código, sem e-mail.
9. Matricular vários alunos de uma vez responde aluno a aluno; um aluno recusado não impede os outros.
10. A virada do ano rematricula os marcados e encerra as matrículas do ano anterior, sem criar aluno novo.
11. Com o seed, o aluno matriculado entra e vê a turma dele com todas as disciplinas. Boletim, chamada, responsáveis, avaliações e quiz mostram os alunos da matrícula, inclusive depois de transferir e de encerrar matrícula.
12. Toda ação de aluno, matrícula e acesso aparece no histórico de alterações.
13. **Falsificações:**
    - devolver ao professor o `Manage` da turma faz o teste do critério 1 falhar;
    - remover o índice único parcial faz o teste do critério 6 falhar;
    - criar um aluno novo na transferência faz o teste do critério 5 falhar.

## 16. Cenários de validação

| # | Cenário | Perfil | Resultado esperado |
|---|---|---|---|
| V-01 | Criar turma pela tela e por `POST /v1/classes` | Professor | Sem botão; 403 |
| V-02 | Criar 6º A no próprio recorte, convidar e vincular professor de Matemática, matricular 30 alunos | Coordenação | Turma criada, coordenadora vinculada, professor pendente vinculado, 30 matrículas |
| V-03 | Editar turma fora do recorte | Coordenação | 404 |
| V-04 | Matricular no 6º B um aluno do 6º A | Coordenação | Recusa com opção Transferir; após transferir, um registro e duas matrículas no histórico |
| V-05 | Aluno transferido entra no sistema | Aluno | Vê só o 6º B; mesmo login |
| V-06 | Professor de Matemática do 6º A abre a lista de alunos | Professor | Nome e código; sem e-mail |
| V-07 | Excluir turma com chamada lançada | Administração | 409, com a orientação de arquivar |
| V-08 | Operador do backoffice procura a importação | Backoffice | Não existe; a rota antiga responde 404 |
| V-08c | Direção cadastra e matricula um aluno; tenta renomear a turma | Direção | Aluno matriculado; renomear responde 403 |
| V-09 | Virada 6º A 2026 → 7º A 2027, desmarcando 2 | Administração | 28 matrículas em 2027; 2 sem matrícula; um registro por aluno |
| V-10 | Seed da escola demo | Sistema | Turmas com várias disciplinas, cada aluno com uma matrícula ativa no ano |
| V-12 | Telas em 375 px e 1440 px: lista de 200 alunos, nome de 120 caracteres, turma sem aluno, professor sem turma | Gestão e professor | Sem corte nem rolagem lateral; mensagem certa para cada perfil |

## 17. Métricas de sucesso

| Métrica | Meta (PROPOSTA) |
|---|---|
| Turmas criadas por professor depois do deploy | 0 |
| Homônimos ativos confirmados por engano (mesma pessoa em dois registros) | 0 |
| Tempo para a escola piloto (~1.000 alunos) ficar com todos matriculados, sem importação | Até 5 dias úteis (medir; se passar disso, a importação na escola sobe de prioridade) |
| Pedidos à Didax para cadastrar professor ou aluno | 0 |
| Professores com turma e sem aluno 15 dias após o início do ano | Menos de 5% |

## 18. Riscos e pendências

### 18.1 Decisões tomadas (Ton, 2026-12-15)

| Tema | Decisão |
|---|---|
| Login do aluno | Entra nesta fase, como hoje (RN-30) |
| Data de nascimento | Fora por enquanto (RN-13) |
| Código de matrícula | Opcional por enquanto (RN-13) |
| Importação por planilha | **Fora desta fase.** A do backoffice é excluída; a escola não ganha importação (v1.4) |
| Backoffice importar turmas e professores | Não: a importação do backoffice é excluída (RN-12, RF-08) |
| Coordenação | Só nas turmas dela (D3, RN-02, RN-41) |
| Direção | Cadastra e matricula aluno (RN-11, RN-22) |
| Anonimização a pedido | Fica como está (F4-03) |

### 18.2 Pendências

Nenhuma. As duas que restavam foram decididas pelo Ton em 2026-12-15:

| Tema | Decisão |
|---|---|
| Convite de professor pela escola | Entra nesta fase, pela administração e pela coordenação (RN-16, RN-17, RF-14) |
| Importação pela coordenação | Sem efeito: não há importação nesta fase (v1.4) |

### 18.3 Riscos

| Risco | Efeito | Mitigação |
|---|---|---|
| Professores que hoje montam a própria turma ficam sem ação | Queda de uso se a gestão não montar a escola | Avisar as escolas antes do deploy; mensagem clara ao professor (§9.4); onboarding "Montando turmas" para a Didax acompanhar |
| A troca da fonte dos alunos (§14.2) atinge muitos módulos, numa entrega só | Aluno some de boletim, chamada ou quiz | Teste de que nenhuma leitura antiga sobra e teste por módulo com aluno matriculado, transferido e encerrado (spec T-14, T-16) |
| Limpeza do banco de produção apagar o catálogo BNCC | Planos e questões sem habilidades | Preservar `bncc_skills` e `curr_bncc_skills`; conferir a contagem depois |
| Coordenação sem turmas atribuídas gerencia a escola toda | Mais gente mexendo na estrutura do que o desejado | A administração atribui as turmas (já existe); auditoria (RF-11) |
| Dados de menores com mais pessoas da gestão | Exposição LGPD | Campos mínimos, sem nascimento; professor sem e-mail; auditoria |
| **Sem importação, a carga inicial é um cadastro por vez** | Escola grande (a piloto tem ~1.000 alunos) leva dias para cadastrar e matricular; o professor fica sem alunos nesse tempo | Matricular vários alunos de uma vez na busca (§9.2); importação na escola como evolução; a Didax acompanha pela etapa "Montando turmas" |
| Exclusão de turma, hoje livre, passa a ser recusada | Atrito com quem usava excluir para corrigir | Arquivar resolve; a exclusão fica para turma vazia criada por engano |

## Anexo — referência da reestruturação

A `reestruturacao-didax` (SPEC-003) foi usada só como modelo e não será alterada. Dela vieram:

- **Mantido aqui:**
  - turma da escola, gerenciada só pela gestão;
  - professor vê só as próprias turmas;
  - arquivar só pela administração;
  - turma não excluída quando tem dados.
- **Não adotado aqui:**
  - catálogo de série e disciplina;
  - ano letivo como entidade;
  - turno;
  - ausência de alunos (aqui o aluno fica, com registro único e matrícula).
