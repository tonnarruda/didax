# SPEC-017 — Turmas geridas pela coordenação

- **Contexto:** turmas nasciam em dois lugares que não conversavam: a importação
  do backoffice (com código, dono e alunos com login) e a tela do professor (sem
  código, com alunos sem login). No piloto isso produziria turmas duplicadas e
  alunos sem conta.
- **Decisão:** turma é cadastro da **escola**. A Didax monta no onboarding (CSV no
  backoffice, SPEC-015); durante o ano, a **coordenação** da escola gere. O
  professor usa as turmas em que é responsável.
- **Status:** Implemented

## Requisitos

| ID | Requisito |
|---|---|
| **TU-01** | Criar, editar, excluir turma e matricular/remover aluno: só **coordenador ou administrador** da escola. Professor e aluno recebem 403 "turmas são geridas pela coordenação da escola". O professor continua lendo as turmas em que é responsável e registrando frequência. |
| **TU-02** | Toda turma tem **professor responsável** (`owner_id`): professor ou administrador da mesma escola, não desativado. O responsável recebe a turma em `ClassIDs`. |
| **TU-03** | Editar nome, série, disciplina e **trocar o responsável**: a turma sai dos `ClassIDs` do antigo e entra nos do novo; o antigo deixa de vê-la. |
| **TU-04** | Excluir só **turma vazia** (409 se tiver alunos), para não sumir com matrícula por engano. |
| **TU-05** | Matricular: **aluno já cadastrado** (por `user_id`, mesma escola, papel aluno) ou **aluno novo**, que nasce com **login e convite** (mesmas regras do "Adicionar usuário" do backoffice; usuário gerado pelo nome + turma quando sem e-mail). A resposta traz o link (uma vez, `no-store`). Não existe mais aluno sem conta. Auditado como "escola: <nome da coordenadora>". |
| **TU-06** | Remover da turma tira dos dois lados (turma e `ClassIDs`); a conta do aluno continua. |
| **TU-07** | `GET /v1/school/people?role=professor|aluno` lista as pessoas da escola para os seletores (sem desativados, sem outra escola, sem hash). Só coordenação. |
| **TU-08** | Telas: professor não vê "Nova turma", "Editar turma", "Matricular aluno" nem "Remover"; vê "As turmas são criadas pela coordenação da escola" quando não tem turma. Coordenação vê o professor de cada turma, cria com responsável obrigatório e matricula em modal (já cadastrado / novo aluno com link). Confirmações em modal do app, nunca do navegador. |

## Fora do escopo
- Formulário "nova turma" no backoffice (a Didax usa a importação).
- Migrar turmas antigas criadas por professor (alunos sem conta continuam até serem removidos).
- Vários professores por turma.
