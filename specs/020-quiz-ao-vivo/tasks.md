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
- [x] API (`api/quizzes.js`, `api/live.js`) e stream com reconexão (1 s, 2 s, 4 s… até 10 s) e cabeçalho do jogador; rotas de IA na lista de idempotência
- [x] Aba Quizzes em Avaliações + "Novo quiz" com IA (progresso por pergunta, arquivo de apoio, custo) ou do zero (QZ-10, QZ-06)
- [x] Editor: autosave com versão (409 → "alterado em outra aba"), lista, alternativas, tipos, tempo, imagem, banco de questões, visão do aluno, partidas, imprimir, painel "Pedir à IA" com antes/depois (QZ-03 a QZ-09)
- [x] Configurar partida (QZ-20, QZ-30–33)
- [x] Telão `/telao/{id}`: lobby com código e QR, remover/mover jogador, pergunta com contador, revelação com distribuição, placar, pódio (QZ-21, QZ-23, QZ-24)
- [x] Celular `/jogar/{código}` (público): apelido ou conta de aluno, pergunta, resultado da rodada, pódio; login volta ao `/jogar` (QZ-22, QZ-25)
- [x] Relatório com CSV e histórico de partidas (QZ-40)
- [x] Navegador (mock de IA): gerar, autosave, pedir à IA, abrir sala, 2 celulares anônimos, revelação automática, placar, encerrar, pódio, relatório; editor e celular em 375 px sem rolagem horizontal

## F5 · Verificação
- [x] QA no navegador (IA mockada) com casos detalhados e evidência anotada por caso: Times com placar pela média, aluna com conta e anônimo recusado, imagem no editor/telão/celular, importação do banco, PDF, reconexão com queda da API, remoção de jogador, duas abas, combos da professora, tela de partida
- [x] Defeitos achados e corrigidos na rodada: login não voltava à página de origem (aluno do QR caía em `/aluno`); imagem empurrava a alternativa D para fora da tela do celular; concordância "1 ficaram"
- [x] Decisões de produto aplicadas: Disciplina e Ano/série com as turmas da professora; partida só Clássico e Times, sem turma; PDF baixa direto (sem página de impressão)
- [x] Carga: 200 jogadores do mesmo IP contra a API local (entrada p95 80 ms, revelação nos 200 em 271 ms, sem pontuação dupla); limite de entrada por IP e código subiu de 60 para 300/min
- [x] E2E mock-first `e2e/spec/quiz_ao_vivo.spec.ts` (4 cenários: autosave com versão, PDF, tela de partida e telão, aluno pelo link do QR)
- [ ] Rodar os prompts de IA contra o modelo real (F3)
- [ ] Medir a carga no Atlas M0 e o stream atrás do rewrite da Vercel (deploy de teste)
