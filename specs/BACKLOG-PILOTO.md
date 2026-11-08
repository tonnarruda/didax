# Backlog do piloto — Didax

Origem: auditoria por papel (professor, coordenação, aluno) de 2026-11-07, feita
por leitura de código e por uso real no ambiente local. Achados confirmados na
fonte antes de entrar aqui.

Status: `[ ]` a fazer · `[~]` em andamento · `[x]` implementado e testado

Prioridade:
- **P0** bloqueia o piloto com escolas reais.
- **P1** importante; o piloto roda, mas com atrito visível.
- **P2** produto da escola brasileira que ainda não existe (inferência de PO, sem spec).

---

## P0 — bloqueia o piloto

| # | Status | Papel | Problema | Impacto | Evidência |
|---|---|---|---|---|---|
| P0-1 | [x] | Aluno | Frequência dos colegas exposta na tela e na API | Dado de menor (LGPD) | `backend/internal/app/classes/service.go:441-449`; `frontend/src/pages/ClassDetailPage.jsx` aba Frequência |
| P0-2 | [x] | Aluno | Envio de prova/leitura de fluência falha se o aluno não estiver na 1ª turma da atividade | Criança responde tudo e recebe "não encontrada" | `frontend/src/pages/StudentAssessmentPage.jsx:55`; `frontend/src/pages/FluencyTaskPage.jsx:153` |
| P0-3 | [x] | Aluno | Material publicado inacessível: só o título aparece, sem como abrir | Professor publica slides e o aluno não abre | `backend/internal/app/materials/service.go:83,94`; sem rota `/aluno/materiais/:id` |
| P0-4 | [x] | Coordenação + Professor | "Fila de aprovação" mostra qualquer rascunho; não existe "enviar para aprovação" | Coordenação não sabe o que revisar; professor não sabe quando terminou | `backend/internal/app/home/coordinator.go:107` |
| P0-5 | [x] | Coordenação | Aprovar/devolver na home falha em silêncio (ex.: plano incompleto) | Clica e nada acontece | `frontend/src/pages/HomeCoordinatorPage.jsx:137-163` |
| P0-6 | [x] | Professor | Não dá para criar plano sem IA (`createPlan` não é usado por nenhuma tela) | Com a IA fora, o professor fica parado | `frontend/src/api/lessonPlans.js:57` |
| P0-7 | [x] | Todos | Ninguém troca a própria senha; não há "esqueci a senha" | Criança esquece a senha e vira chamado para a Didax | `backend/internal/httpapi/server.go` (sem rota); `frontend/src/pages/SettingsPage.jsx` |
| P0-8 | [x] | Professor | Tuco quebra ao abrir (500 na criação concorrente da conversa) | Recurso que a home mais promove | `backend/internal/app/aichat/service.go:43-53`; `backend/internal/adapters/mongo/aichat.go:69-82` |

### Implementação dos P0 (2026-11-07)

Todos os P0 implementados e testados. Suítes ao fim: backend 46 pacotes ok
(com Mongo real), frontend 46 testes, E2E 89 testes. Fluxos P0-4/5/6/7 também
conferidos por HTTP contra a API real num banco isolado e descartado.

| # | O que foi feito | Testes |
|---|---|---|
| P0-1 | `ListAttendance` devolve ao aluno só a própria marcação; tela "Minha frequência" com resumo; aba de IA oculta para aluno | `TestStudentSeesOnlyOwnAttendance`; E2E `aluno_p0` |
| P0-2 | Aluno envia sem `class_id`; o backend escolhe a turma pela interseção | `TestStudentSubmitsMultiClass*WithoutClassID`; E2E `aluno_p0` |
| P0-3 | Aluno lê material publicado das suas turmas (`/aluno/materiais/:id`); API filtra por publicado + turma | `TestStudentReadsPublishedClassMaterial`; E2E `aluno_p0` |
| P0-4 | Novo estado "enviado para aprovação" (`submitted_at`, `POST /v1/lesson-plans/{id}/submit`); fila só mostra o enviado; devolver tira da fila; botões e selos "Aguardando aprovação"/"Devolvido" | `TestSubmitForReviewLifecycle`, `TestGetCoordinatorHomePendingApprovals`, `TestCoordinatorPendingApprovalsHTTP`; E2E `fila_aprovacao_p0` |
| P0-5 | Erro de aprovar/devolver aparece dentro do modal; sucesso vira aviso na home | E2E `fila_aprovacao_p0` (recusa simulada) |
| P0-6 | "Criar sem IA" no briefing do wizard (substitui o "Salvar rascunho", que só fechava o modal) e na tela de erro da geração | E2E `plano_sem_ia_p0` (confirma zero chamadas à IA) |
| P0-7 | `POST /v1/auth/password` (exige senha atual; erro é 422 para não derrubar a sessão; limitado por IP); cartão "Alterar senha" em Configurações para todos os papéis; "Esqueci minha senha" no login orienta a pedir novo link à escola | `password_test.go` (serviço e HTTP, com mutação); E2E `senha_p0` |
| P0-8 | `EnsureThread` relê a conversa quando a criação concorrente perde a corrida | `TestEnsureThreadSurvivesConcurrentCreation`, `TestEnsureThreadConcurrentMongo` |

**Bug encontrado na verificação real (corrigido):** o `Update` de plano no Mongo
usava `$set` com campos `omitempty`; campo zerado pelo domínio não saía do banco.
Efeitos: plano devolvido continuava na fila (P0-4); `trashed_at`/`purge_after`
ficavam após restaurar; `archived_at` após desarquivar; o último compartilhamento
removido continuava gravado. Correção: campos opcionais ausentes vão para `$unset`
(`backend/internal/adapters/mongo/repo.go`, `planUpdate`). Teste:
`TestUpdateClearsOptionalFields` (falha sem a correção). Não verificado ponta a
ponta: se o share fantasma dava acesso de fato.

### Complementos (2026-11-08)

| O que | Detalhe | Testes |
|---|---|---|
| Troca de senha encerra as outras sessões | `ChangePassword` revoga todos os refresh do usuário e devolve sessão nova ao aparelho atual (`RevokeUserRefresh`, índice `user_id`). Aceitar link reemitido também derruba as sessões antigas | `TestChangePasswordReplacesCredential`, `TestChangePasswordHTTP`, `TestReissuedInviteRevokesOpenSessions`, `TestRevokeUserRefreshMongo` (com mutação) |
| Escola reemite acesso de aluno (P2-4, parcial) | `POST /v1/school/people/{id}/access-link`: só coordenação/admin, só aluno da própria escola (outra escola = 404, professor = 403); auditado como "escola: <nome>"; a senha atual vale até o link ser usado. Ícone de link na lista de alunos da turma, com confirmação e modal próprios | `TestCoordinatorReissuesStudentAccessLink` (com mutação); E2E `link_acesso_p2` |
| Aprovar exige envio (fecha o P0-4) | A coordenação não aprovava pela fila, mas aprovava pelo editor/lista um rascunho não enviado. Agora é 409 e o botão some; o editor avisa "ainda não enviado" | `TestApproveRequiresSubmission`; E2E `fila_aprovacao_p0` |
| Spec 002 alinhada ao código | ST-02a/ST-02b (envio, devolução, aprovação), matriz de permissões (professor envia, coordenação aprova, só admin publica direto, coordenação não duplica), rotas no `api.md` | — |

Suítes ao fim: backend 46 pacotes ok (Mongo real), frontend 47, E2E 92. Fluxo
conferido por HTTP numa API real com banco isolado e descartado.

### Pendências fechadas (2026-11-08)

| O que | Detalhe | Testes |
|---|---|---|
| Access token cai na hora | Troca/redefinição de senha e desativação gravam um corte por usuário na denylist (`_id "usr:<id>"`, TTL); o middleware consulta jti e corte numa só leitura e recusa token emitido antes do corte. Vale também para desativação pela CLI | `TestChangePasswordHTTP`, `TestDisabledUserLosesAccessImmediately`, `TestUserAccessCutoffMongo` (com mutação) |
| P2-4 completo | `POST /v1/school/people` convida professor (e-mail ou usuário, mesmas regras do backoffice, auditado); link de professor pendente pela escola; professor ativo = 403. Modal "Professores" na tela de Turmas (lista com status, convite, link de quem não entrou) | `TestCoordinatorInvitesProfessor`, `TestCoordinatorReissuesStudentAccessLink` (com mutação); E2E `link_acesso_p2` |
| Conteúdo mínimo para enviar/aprovar | Título + ao menos um objetivo + ao menos uma etapa ou atividade (`Plan.ReadyForReview`). Checado no envio e de novo na aprovação (o professor pode esvaziar depois de enviar). A mensagem diz o que falta | `TestReadyForReviewMinimumContent`, `TestApproveRechecksMinimumContent`; E2E `plano_sem_ia_p0` |

Suítes ao fim: backend 46 pacotes ok (Mongo real), frontend 47, E2E 93. Conferido
por HTTP numa API real com banco isolado e descartado.

**Tolerância conhecida:** token emitido no mesmo segundo do corte continua
válido (é o que mantém a sessão nova do aparelho que trocou a senha).

**Premissa de produto (P0-4):** a coordenação continua sendo quem aprova/publica
(como o código já faz). Entra o estado "enviado para revisão": só o que o professor
enviou aparece na fila; devolver tira da fila até ele reenviar. A spec 002 §5 (que
diz que o professor publica) deve ser atualizada para refletir isso.

---

## P1 — importante

| # | Status | Papel | Problema | Evidência |
|---|---|---|---|---|
| P1-1 | [ ] | Aluno, Coordenação | Calendário sempre vazio: só lista eventos do próprio usuário; coordenação não cria eventos da escola | `backend/internal/app/calendar/service.go:42,68`; `backend/internal/adapters/mongo/s1.go:130` |
| P1-2 | [ ] | Aluno, Coordenação | Notificações sempre vazias: sem "prova nova", "nota publicada", "rascunho aguardando aprovação" | `backend/internal/app/notifications/service.go:50,58` |
| P1-3 | [ ] | Coordenação | Itens mostram ID interno em vez do nome do professor; sem visão de atividade por professor | `backend/internal/app/home/coordinator.go` (só `owner_id`) |
| P1-4 | [ ] | Coordenação | Biblioteca e busca escondem avaliações e materiais da escola | `backend/internal/app/library/service.go:66,75` |
| P1-5 | [ ] | Professor, Coordenação | Indicadores enganosos: "0.0" sem notas; "alunos em risco" conta provas; "professores ativos" conta autores | `backend/internal/app/reports/service.go`; `backend/internal/app/home/coordinator.go:100-133` |
| P1-6 | [ ] | Professor | Plano não pode ser ligado a turma (logo o aluno nunca vê o plano) nem editar disciplina/série/duração | `frontend/src/pages/PlanEditorPage.jsx`; `frontend/src/components/WizardModal.jsx` |
| P1-7 | [ ] | Professor | 10 das 17 ações de IA escondidas, inclusive "gerar prova/slides a partir do plano" (handoff inalcançável) | `frontend/src/pages/PlanEditorPage.jsx:67-76` |
| P1-8 | [ ] | Professor | Filtros "Favoritos" e "Origem" não filtram | `frontend/src/pages/PlansListPage.jsx:102-116` |
| P1-9 | [ ] | Professor | Saudação fixa "Olá, Prof. Ana!" para qualquer professor; "Continue de onde parou" descartado | `frontend/src/components/GreetingPanel.jsx:1,15`; `frontend/src/pages/HomePage.jsx:62` |
| P1-10 | [ ] | Aluno | "O que tenho para hoje" não tem data: a lista só cresce e prova já enviada continua lá | `backend/internal/app/home/student.go:129-191` |
| P1-11 | [ ] | Aluno, Coordenação | Configurações bloqueadas ("somente leitura") embora a API aceite | `frontend/src/pages/SettingsPage.jsx:12`; `frontend/src/hooks/useRole.jsx:20` |
| P1-12 | [ ] | Aluno | Detalhe da turma é a tela do professor: abas "Uso de IA"/"Frequência", 3 links mortos, status cru `published` | `frontend/src/pages/ClassDetailPage.jsx` |
| P1-13 | [ ] | Coordenação | Atalho "Gerar plano" do Tuco abre página de erro (`/coordenador/planos/novo`) | `frontend/src/pages/AIChatPage.jsx:13`; `frontend/src/main.jsx:75` |
| P1-14 | [ ] | Professor | Compartilhar exige ID interno digitado, sem validação do alvo | `frontend/src/pages/PlanEditorPage.jsx:1099-1205`; `backend/internal/domain/lessonplan/plan.go:387-412` |
| P1-15 | [ ] | Todos | Avatar de banco de imagens (Unsplash) para todo usuário — criança aparece como adulta e o IP vai a terceiro | `frontend/src/components/Sidebar.jsx:23`; `frontend/src/data/mock.js` |
| P1-16 | [ ] | Aluno | API do chat de IA aceita aluno (sem moderação, gasta a cota da escola) | `backend/internal/app/aichat/service.go` |
| P1-17 | [ ] | — | Título "Prova" em Banco de Questões; aviso do React em todas as páginas (`solid` repassado ao SVG) | `frontend/src/pages/QuestionsListPage.jsx:108`; `frontend/src/components/icons/Icons.jsx` |

---

## P2 — escola brasileira (inferência de PO, sem spec)

| # | Status | Tema | O que falta |
|---|---|---|---|
| P2-1 | [ ] | Bimestre e diário de classe | Notas e frequência consolidadas por bimestre — o que a coordenação entrega à secretaria |
| P2-2 | [ ] | Família/responsável | Responsável como pessoa (acompanhamento, contato), não só "e-mail do aluno" |
| P2-3 | [ ] | Conselho de classe | Visão por aluno com notas, frequência e devolutivas para o conselho |
| P2-4 | [x] | Gestão de pessoas pela escola | Coordenação convida professor novo e reemite link de aluno e de professor que ainda não criou senha. Redefinir senha de professor ativo fica com a Didax (decisão: evita a coordenação entrar na conta do professor). |

---

## Decisões em aberto

1. **Aluno vê a lista de colegas da turma?** Recomendação: só o nome; nunca frequência nem notas (aplicado no P0-1).
2. ~~**Spec 002 §5 × código** sobre quem publica~~ — resolvido em 2026-11-08 (spec alinhada ao código).
3. ~~**Conteúdo mínimo para aprovar**~~ — decidido em 2026-11-08: título + objetivo + etapa ou atividade.
