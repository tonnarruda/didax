# TASKS — Quiz ao vivo

## F1 · Quiz (documento) — backend
- [x] `domain/quiz`: Quiz, Question, validação de rascunho e `ReadyToPlay` (QZ-01, QZ-02, QZ-03), conversão do banco (QZ-05), imagem (QZ-04)
- [x] `access.Quiz` na matriz (mesma regra dos conteúdos do professor)
- [x] Porta `QuizRepository`; memrepo e Mongo (`quizzes`, `quiz_images`), índice `tenant_id + owner_id + trashed + updated_at`; teste de integração com o vigia de tenant
- [x] `app/quizzes`: CRUD, duplicar, lixeira, `version` com 409, importação do banco (QZ-05), imagem só do dono (QZ-04), BNCC conferida no catálogo
- [x] Rotas `/v1/quizzes*` e `/v1/quiz-images*` + `openapi.yaml`; ligado no `main.go`

## F2 · Partida — backend
- [x] `domain/live`: máquina de estados (QZ-24), pontuação e sequência (QZ-26), modos (QZ-30–33), visões telão/jogador sem gabarito (princípio 2)
- [x] Porta `LiveRepository`; memrepo e Mongo (`live_sessions`, `live_players`, `live_answers`), índice único parcial do código (`active: true`); busca por código e por ID declaradas `CrossTenant`
- [x] `app/live`: abrir sala, entrar (conta ou anônimo, token com hash), responder idempotente, comandos, fechamento por prazo (timer) ou todos responderam, expiração (QZ-28), revelação uma vez só (QZ-24a)
- [x] Broker em processo com aviso separado telão/celular, retrato compartilhado com cache de 300 ms; SSE com `ping`, releitura 5 s/15 s, `WriteTimeout` desligado no stream, streams fechados no desligamento (QZ-27)
- [x] `POST /v1/live/join` público, credencial opcional, limites por IP+código e código errado por IP (`LIVE_JOIN_PER_MINUTE`, `LIVE_JOIN_MISSES_PER_MINUTE`); `X-Didax-Player` aceito só nas rotas do jogador
- [x] Relatório e CSV com `;`, BOM e apelido neutralizado contra fórmula (QZ-40); retenção dos anônimos em job periódico (QZ-42)
- [x] `openapi.yaml`; testes de domínio, serviço (inclui 50 respostas concorrentes com `-race`), HTTP (inclui SSE ponta a ponta) e Mongo

## F3 · IA
- [x] `usage.FeatureQuiz` (5) e `usage.FeatureQuizEdit` (3) na tabela de créditos (CR-01); tabela gravada no banco herda os pesos novos; nomes no app e no backoffice
- [x] Porta `QuizAI`; prompts `quiz.md` e `quiz-editar.md`; Claude com stream eager, PDF/imagem de apoio e nova tentativa; `Fake` determinístico (QZ-06, QZ-07)
- [x] `POST /v1/quizzes/generate` (JSON ou multipart, `?stream=1`) e `POST /v1/quizzes/{id}/ai-edit` (proposta sem gravar); cobrança e devolução testadas
- [ ] Rodar os dois prompts contra o modelo real (amostra de 5 temas × 3 anos) e revisar a qualidade das perguntas

## F4 · Front
- [ ] API (`api/quizzes.js`, `api/live.js`) e cliente de stream com cabeçalho do jogador
- [ ] Aba Quizzes em Avaliações + "Novo quiz" (QZ-10, QZ-06)
- [ ] Editor com autosave, visão do aluno, exportar, painel de IA (QZ-03, QZ-07, QZ-08, QZ-09)
- [ ] Configurar partida (QZ-20, QZ-30–33)
- [ ] Telão: lobby com QR, pergunta, revelação, placar, pódio (QZ-21, QZ-24)
- [ ] Celular do aluno, rota pública `/jogar/{código}` (QZ-22, QZ-25)
- [ ] Relatório e histórico (QZ-40)

## F5 · Verificação
- [ ] Testes de domínio por ID; teste de que a visão do jogador nunca contém `correct` antes do `reveal`
- [ ] E2E: professor abre sala, 3 alunos (2 anônimos, 1 com conta) entram pelo link do QR, jogam os 4 modos
- [ ] Navegador: telão em 1366 px, celular em 320 e 375 px, sem rolagem horizontal; carga de 200 jogadores numa partida
