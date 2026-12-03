# Mapa de lacunas: PRD de evolução × código atual

Levantamento feito em 2026-12-03, comparando [new_prd.md](../../new_prd.md) com o código da `main` (commit `a1aff32`).
As referências `caminho:linha` são relativas a `backend/internal/`, salvo indicação em contrário. Confirme cada uma ao pegar a tarefa correspondente, porque o código muda.

Legenda: **EXISTE** · **PARCIAL** · **NÃO EXISTE**

## Correção ao PRD §2 ("Estado atual")

A tabela do PRD lista 5 funcionalidades, mas o produto tem bem mais:

- planos de aula com versões e compartilhamento;
- turmas;
- ano letivo e bimestres;
- boletim com fechamento de período;
- banco de questões com códigos da BNCC;
- avaliações;
- correção, inclusive por digitalização;
- fluência leitora;
- materiais;
- busca unificada ("biblioteca");
- calendário;
- notificações no app;
- créditos de IA;
- backoffice.

**Ao refazer a §2, essa lista vira a base.**

## Riscos de produção (não estão no PRD)

| Risco | Evidência |
|---|---|
| **Digitalizações de correção e áudios de fluência se perdem a cada deploy.** O disco do Render é efêmero. | `render.yaml` (aviso no próprio arquivo) |
| **O Mongo não tem backup.** Roda no Atlas M0 e o repositório não tem nenhum script ou rotina de backup. | Não há mongodump no repositório |
| **O modo dev aceita usuário e escola por cabeçalho sempre que `ENV` não estiver definido.** Hoje a trava só vale quando `ENV=production`. | `config/config.go:134-137` |
| **O isolamento entre escolas é aplicado à mão em cada consulta.** Os testes que tentam acessar dados de outra escola cobrem quase só os planos de aula. Concessões de crédito são buscadas só por `_id`. | `adapters/mongo/credits.go:209,220,232`; testes em `app/plans/service_test.go:854`, `httpapi/server_test.go:868` |

## Fase 1: Gestão e visibilidade

| Item | Status | O que falta | Evidência |
|---|---|---|---|
| Papel Diretor | NÃO EXISTE | A interface manda cadastrar diretor como coordenador. | `domain/lessonplan/enums.go:42-45`; `frontend/src/backoffice/AddUserForm.jsx:72` |
| Turma com vários professores | NÃO EXISTE | Hoje a turma tem só um `OwnerID`. | `domain/classroom/class.go:30` |
| Turma com várias disciplinas | NÃO EXISTE | `Subject` é uma única string. | `domain/classroom/class.go:33` |
| Situação da turma | NÃO EXISTE | | `domain/classroom/class.go` |
| Alunos por turma, acesso por papel, isolamento | EXISTE | | `app/classes/service.go:113,480-486` |
| Histórico de avaliações da turma | PARCIAL | A tela lista avaliações sem filtrar pela turma. | `frontend/src/pages/ClassDetailPage.jsx:77` |
| Dashboard do professor | PARCIAL | Faltam as contagens (alunos, atividades, avaliações, corrigidas) e a média por turma. | `app/home/service.go:23-30` |
| Dashboard do coordenador | PARCIAL | O número de "professores" conta quem criou conteúdo, não usuários cadastrados. Faltam: quebra por turma e por disciplina, distribuição de notas e número de alunos. | `app/home/coordinator.go:132,153,167` |
| Dashboard do diretor | NÃO EXISTE | | |
| Filtros por período, turma e disciplina | PARCIAL | Só há filtro de turma. | `frontend/src/api/reports.js:3-8`; `app/reports/service.go:88` |
| Média ponderada da instituição | PARCIAL | O boletim pondera as notas; o relatório tira média simples. | `app/gradebook/compute.go:89`; `app/reports/service.go:146,182` |
| "Atualizado em", fórmulas documentadas | NÃO EXISTE | | |
| Critério de "aluno em atenção" configurável | NÃO EXISTE | A nota de corte 6.0 está fixa no código. | `app/reports/service.go:16` |
| Relatórios por disciplina e por professor | NÃO EXISTE | | |
| PDF de relatórios | NÃO EXISTE | O gerador `pdfdoc` já existe e é usado para planos, avaliações e materiais. | `pkg/pdfdoc` |
| Base de habilidades da BNCC | EXISTE | | `adapters/bncc/catalog.go:17-31`; `backend/data/bncc.json` |
| Questão ligada a N habilidades | EXISTE | Os códigos são texto livre, sem conferência contra o catálogo. | `domain/question/question.go:47` |
| Resultado da avaliação por habilidade | NÃO EXISTE | | |
| Filtro de questões sem habilidade | NÃO EXISTE | | `ports/questions.go:10-14` |
| Sugestão de habilidade pela IA com revisão humana | PARCIAL | A IA grava os códigos direto no banco de questões, sem passar por revisão. | `app/questions/service.go:146-153` |

## Fase 2: Diagnóstico e recuperação

**O dado de base já existe.** Cada submissão guarda a pontuação por questão (`ItemScores`), e cada questão da avaliação guarda os códigos BNCC (`AssessmentItem.SkillCodes`). Nada junta as duas coisas. Três problemas comprometem a qualidade desse dado:

1. Lançar só a nota total **apaga** a pontuação por questão (`domain/correction/correction.go:118-121`).
2. Os códigos de habilidade **podem ser editados depois que os alunos já enviaram a prova** (`domain/assessment/assessment.go:327-345`), então o histórico não fica congelado.
3. `ItemScores` é indexado pela posição da questão, não por `QuestionID`. A submissão é sobrescrita com `ReplaceOne` (`adapters/mongo/s3.go:220`).

| Item | Status | Evidência |
|---|---|---|
| Consolidação por habilidade, nível de confiança, evidência insuficiente, rastreio até a questão | NÃO EXISTE | |
| Alunos em atenção | PARCIAL | Hoje é a nota total abaixo de 6 (`app/reports/service.go:179-187`). |
| Observação pedagógica sobre o aluno | NÃO EXISTE | `domain/classroom/class.go:19-24` |
| Geração por IA com habilidade, dificuldade e quantidade | EXISTE | Não parte de um diagnóstico (`app/assessments/service.go:251-330`). |
| Direcionar atividade para alunos ou grupos | NÃO EXISTE | Só por turma (`domain/assessment/assessment.go:59`). |
| Aprovação do professor antes de publicar | EXISTE | O conteúdo nasce como rascunho (`domain/assessment/assessment.go:131,237-247`). |
| Vínculo da atividade com o diagnóstico de origem | NÃO EXISTE | Só existe `SourcePlanID`. |
| Várias tentativas, intervenção, comparação antes/depois | NÃO EXISTE | A segunda submissão é bloqueada (`app/corrections/service.go:147-155`). |

## Fase 3: Personalização institucional

| Item | Status | Evidência |
|---|---|---|
| Biblioteca de documentos da escola | NÃO EXISTE | A "biblioteca" atual é só busca nos conteúdos do professor (`app/library/service.go:44-88`). O sistema não guarda arquivos. |
| IA com documentos da escola (RAG) | NÃO EXISTE | Não há embeddings nem busca vetorial. A ferramenta `chat_lookup` só consulta a BNCC. |
| Modelos e compartilhamento | PARCIAL | Só os planos têm compartilhamento e duplicação (`domain/lessonplan/plan.go:426-500`). Materiais, avaliações e questões não têm. As questões ficam visíveis só para o dono (`adapters/mongo/s2.go:113`). |
| Regras institucionais da IA | NÃO EXISTE | As configurações são só pessoais (`domain/settings/settings.go:18-30`). |

## Fase 4: Comunicação e integrações

| Item | Status | Evidência |
|---|---|---|
| Portal dos responsáveis | NÃO EXISTE | Não há o papel nem o vínculo com o aluno. |
| Notificações | PARCIAL | São calculadas na hora da consulta e aparecem só dentro do app, sem e-mail. As preferências são dois liga/desliga (`app/notifications/service.go:64-185`). |
| Comparativos temporais | PARCIAL | Já existem ano letivo, bimestres e fechamento de período (`domain/term/term.go:35-60`), mas os relatórios não recebem período. |
| API pública, webhooks, SSO | NÃO EXISTE | Hoje só há importação de CSV pelo backoffice (`app/backoffice/import.go`). |
| Inteligência de gestão | PARCIAL (básica) | `app/reports/service.go:35-56` |

## Requisitos transversais

| Requisito | Status | Observação |
|---|---|---|
| Autenticação | EXISTE | JWT EdDSA com lista de revogação, bcrypt e convites com token guardado como hash. |
| RBAC | PARCIAL | Só os planos têm a matriz completa de permissões. Os outros módulos usam verificações genéricas espalhadas pelo código. |
| Auditoria | PARCIAL | Cobre só os operadores do backoffice e não guarda o valor anterior e o novo. |
| LGPD | PARCIAL | Existem purga e retenção. Falta exportar ou excluir os dados de um titular. |
| Observabilidade | PARCIAL | Há log em JSON. Faltam Sentry e request-id, e o `healthz` não verifica o banco. |
| Custo de IA | EXISTE | Por chamada, escola, usuário e funcionalidade (`domain/usage/call.go`). |
| Qualidade da IA (taxa de aprovação e de edição) | NÃO EXISTE | |
| IA assíncrona e fila | NÃO EXISTE | Tudo roda dentro da requisição, com SSE opcional para progresso. |
| Contrato da API | PARCIAL | `openapi.yaml` cobre 37 dos cerca de 135 caminhos. O frontend escreve as chamadas à mão, sem gerar tipos. |
| Duplicação | — | `memrepo` repete cerca de 4,2 mil linhas dos adaptadores Mongo, mas só nos testes. Também há helpers duplicados no frontend (`formatCredits`, `initials`). |
| CI | EXISTE | Testes de integração com Mongo rodam no CI. O e2e roda contra uma API simulada. |
