# TASKS — Quiz ao vivo

## F1 · Quiz (documento) — backend
- [x] `domain/quiz`: Quiz, Question, validação de rascunho e `ReadyToPlay` (QZ-01, QZ-02, QZ-03), conversão do banco (QZ-05), imagem (QZ-04)
- [x] `access.Quiz` na matriz (mesma regra dos conteúdos do professor)
- [x] Porta `QuizRepository`; memrepo e Mongo (`quizzes`, `quiz_images`), índice `tenant_id + owner_id + trashed + updated_at`; teste de integração com o vigia de tenant
- [x] `app/quizzes`: CRUD, duplicar, lixeira, `version` com 409, importação do banco (QZ-05), imagem só do dono (QZ-04), BNCC conferida no catálogo
- [x] Rotas `/v1/quizzes*` e `/v1/quiz-images*` + `openapi.yaml`; ligado no `main.go`

## F2 · Partida — backend
- [ ] `domain/live`: máquina de estados (QZ-24), pontuação e sequência (QZ-26), modos (QZ-30–33), visões telão/jogador sem gabarito (princípio 2)
- [ ] Porta `LiveRepository`; memrepo e Mongo (`live_sessions`, `live_players`, `live_answers`), índice único parcial do código
- [ ] `app/live`: abrir sala, entrar (conta ou anônimo, token com hash), responder idempotente, comandos, fechamento por prazo ou todos responderam, expiração (QZ-28)
- [ ] Broker em processo + fallback de 5 s; rota SSE com `ping` (QZ-27)
- [ ] `POST /v1/live/join` público com `limitByIP` (QZ-22); `X-Didax-Player` aceito só nas rotas `/v1/live/*`
- [ ] Relatório e CSV (QZ-40); retenção dos anônimos (QZ-42)

## F3 · IA
- [ ] `usage.FeatureQuiz` (5) e `usage.FeatureQuizEdit` (3) na tabela de créditos (CR-01)
- [ ] Porta e adaptadores (Claude e mock) de geração e edição (QZ-06, QZ-07); SSE de progresso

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
