# TASKS — Turma da escola, aluno único e matrícula

Deriva de [spec.md](spec.md).

- **Ordem:** F0 → F1 → F2 → F3 → F4 → F5 → F6 → F7 → F8. Uma entrega só, sem migração (SD-02).
- **Testes de IA:** só com o provedor simulado.
- **Antes do deploy:** o Ton limpa o banco de produção, preservando `bncc_skills` e `curr_bncc_skills`.

## F0 · Conferência do que existe (antes de codar)
- [x] Listar todo código que **lê** `Class.Students`, `HasStudent`, `EnrolledClassIDs` ou `User.ClassIDs` de aluno, no backend e no front, com arquivo e linha. A lista vira o checklist da F6 (SD-03).
- [x] Listar todo código que **escreve** `Class.Students`: `Enroll`, `RemoveStudent`, `LinkStudentAccount`, `Promote` da virada, importação, anonimização e seeds.
- [x] Listar os seeds e as fixtures que criam uma turma por disciplina: `cmd/seed-escola`, `cmd/seed-letramento`, a escola demo de `app/identity/service.go` e os testes.
- [x] Confirmar a trava de `TeacherLimit` e o fluxo de convite em `app/backoffice/adduser.go` e `teachers.go`, para reaproveitar no PF-01.

## F1 · Permissões da turma (TU)
- [x] Matriz de `Class` (TU-01) e `Class.CanEdit` sem "único professor" (TU-02).
- [x] `POST /v1/classes`: professor recebe 403; coordenador entra em `Coordinators` só se já tem turmas atribuídas (TU-03, D2).
- [x] Editar, situação e vínculos de professor pela coordenação no recorte; arquivar só pela administração (TU-04).
- [x] Excluir só pela administração e só sem dados ligados; conferir cada coleção da lista da F0 (TU-05).
- [x] `permissions` da turma e `can_create` na lista (TU-06).
- [x] `ShareTargetClass` lendo o vínculo da turma (TU-07).
- [x] Atualizar os testes que garantiam o meio-termo:
  - em `httpapi/`: `class_admin_test.go`, `class_teachers_test.go`, `class_status_test.go`, `class_subjects_test.go`, `coordinator_scope_test.go`;
  - `app/classes/service_test.go` e `domain/access/access_test.go`.
- [x] Testes T-01, T-02, T-03 (parte de turma), T-04.

## F2 · Aluno e matrícula (AL, MT)
- [x] `domain/student` com validação, `name_key` e `registration_code_key` (AL-01, AL-02).
- [x] `domain/enrollment` com motivos de encerramento (MT-01).
- [x] Portas, memrepo e Mongo (`students`, `enrollments`), com os índices da seção 3 e o vigia da F0-04.
- [x] Serviço de alunos:
  - criar, com homônimo e confirmação (AL-03);
  - buscar, ler e alterar (AL-04);
  - inativar, encerrando matrículas e suspendendo a conta (AL-05);
  - recorte da coordenação (D6).
- [x] Serviço de matrícula: matricular em lote, transferir e encerrar (MT-03 a MT-05); `ActiveStudents(classID)` e `EnrolledClassIDs(studentID)` (MT-08).
- [x] `GET /v1/classes/{id}/students` por papel; `GET /v1/classes/{id}` sem a lista para o professor (MT-06).
- [x] Rotas de matrícula no lugar das rotas antigas de aluno; as telas passam a usar as novas (MT-07).
- [x] Auditoria (F0-06): aluno, matrícula e acesso no grupo "Turmas e coordenação".
- [x] Testes T-05, T-06 (Mongo real), T-07, T-08, T-10.

## F3 · Acesso do aluno (AA)
- [x] `Student.UserID`. A conta é criada com o ID do aluno (AA-01, D1).
- [x] Rotas de acesso só para a gestão, sem conta nova para quem já tem (AA-02).
- [x] Aluno sem matrícula: aviso. Aluno inativo: não entra (AA-04).
- [x] Teste T-09 (fica completo na F6, quando o login lê a matrícula).

## F4 · Professor pela escola (PF)
- [x] `POST /v1/school/teachers/invites`, reaproveitando `adduser.go`, com a trava de `TeacherLimit` (PF-01, PF-02).
- [x] Pendentes em `GET /v1/school/teachers`; reenvio do convite (PF-03).
- [x] Vincular professor pendente a uma disciplina (PF-04).
- [x] Teste T-11.

## F5 · Virada do ano (VA)
- [x] A opção `students` da virada passa a criar matrículas e encerrar as antigas com `year_closed` (VA-01, VA-02). **Desvio:** as antigas fecham no "Encerrar turmas do ano", não na virada (bug achado no QA, spec §9).
- [x] Teste T-12.

## F6 · Leitura pela matrícula em todos os módulos (SD-03)
Cada item com o seu T-16: aluno matriculado, transferido e com matrícula encerrada.
- [x] Login do aluno (`EnrolledClassIDs`) e tela inicial do aluno.
- [x] Chamada.
- [x] Boletim e fechamento.
- [x] Avaliações e materiais (destinatários e visão do aluno).
- [x] Quiz ao vivo.
- [x] Responsáveis.
- [x] Indicadores, diagnóstico, intervenções, observações, Letramento e recuperação.
- [x] Anonimização (AL-06).
- [x] Backoffice (BO-04).
- [x] Demais pontos levantados na F0.
- [x] Tirar `Class.Students` do domínio, do Mongo e do memrepo; tirar `resolveStudent`, `LinkStudentAccount` e o uso de `User.ClassIDs` para aluno (MT-07, MT-08). **Desvio:** `Class.Students` ficou como visão de leitura montada pelas matrículas (spec §9).
- [x] Teste T-14: nenhuma referência antiga sobra.

## F7 · Seed (SD-01, SD-04)
- [x] Seeds e fixtures com uma turma por "6º ano A", com todas as disciplinas, e alunos como `Student` matriculados.
- [x] Tirar o agrupamento por nome (`groupStudentClasses`, `groupClasses`) do front e do backoffice.
- [x] Teste T-15.

## F8 · Backoffice e telas (BO, UI)
- [x] Excluir a importação: rota, handler, `import.go`, `csv.go`, testes e a tela "Importar planilha" (BO-01).
- [x] "Adicionar pessoa" só com os papéis da gestão, sem o campo "Turmas" (BO-02).
- [x] Etapa `estrutura` do onboarding exige matrícula ativa (BO-03).
- [x] Telas da escola UI-01 a UI-06 e UI-08, chamando a skill `product-design`.
- [x] Tela do backoffice UI-07.
- [x] Teste T-13.
- [x] `npm test`, `npm run lint`, os dois builds; nada de hex novo nem estilo inline com px.
- [x] QA no navegador (Playwright MCP) em 375, 768 e 1440 px:
  - perfis: professor, coordenação com e sem recorte, direção e administração;
  - estados: vazio, nome de 120 caracteres, turma sem aluno, professor sem turma;
  - casos detalhados em `tmp/claude/SPEC-025/` e um PNG anotado por caso.

## F9 · Registro
- [x] `traceability.md`: cada requisito → código → teste.
- [x] Seção "Registro da entrega" na spec, com desvios e pendências.
- [x] Atualizar na `specs/019-evolucao-prd/tasks.md` a regra de meio-termo da F1-02 parte 3, como substituída por esta spec.

## Situação (16/12/2026)
Tudo entregue na branch `turma-escola`. Desvios e verificação no [registro da entrega](spec.md#9-registro-da-entrega-16122026); rastreabilidade em [traceability.md](traceability.md).
