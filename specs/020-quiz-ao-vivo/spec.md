# SPEC-020 — Quiz ao vivo

- **Contexto:** competição em sala: o professor projeta a partida, os alunos entram pelo
  celular lendo um QR Code (ou digitando o código) e respondem contra o relógio, com placar e
  pódio. Referência funcional: ferramenta equivalente de um concorrente, observada em
  07/12/2026 (criação por IA ou do zero, editor, quatro modos de partida, turma vinculada,
  anônimos). **Copiamos o comportamento, não a interface nem os textos:** telas, cores e
  frases seguem o design system do Didax (`tokens.css`, `ui.jsx`).
- **Escopo:** quiz (documento editável), geração por IA, edição por IA, partida ao vivo com
  quatro modos, entrada por QR/código com ou sem conta, placar, pódio, relatório da partida e
  exportação.
- **Status:** Em implementação — pronto: F1 (quiz enquanto documento), F2 (partida), F3 (IA) e
  F4 (front: aba Quizzes, editor, configuração, telão, celular, relatório, impressão). Falta: F5
  (E2E versionado, os modos Times e Sobrevivência e o aluno com conta verificados no
  navegador, carga de 200 jogadores). Os prompts ainda não foram rodados contra o modelo real.
- **Decisão de produto (07/12/2026, durante a F5):** a tela "Como vai ser a partida?" oferece só
  **Clássico** e **Times**, e sem turma vinculada. Sem pontos (QZ-32), Sobrevivência (QZ-33) e a
  turma (QZ-20, QZ-22) continuam no backend e testados, mas não se abrem mais pela tela. Sem turma,
  "Aceitar jogadores sem conta" desligado aceita qualquer aluno da escola com conta.
  Também na F5: no "Novo quiz", Disciplina e Ano/série são listas com as turmas da professora.
- **Só Clássico e menos cliques (07/12/2026):** o quiz é só o modo **Clássico**. Não há mais tela
  "Como vai ser a partida?": **Jogar** (na lista ou no editor) abre a sala direto no telão,
  aceitando jogadores sem conta, e o professor liga ou desliga isso no lobby (comando
  `anonymous`, só antes de começar). A revelação já mostra o top 5, então um clique em
  **Próxima pergunta** avança (antes eram "Ver placar" e depois "Próxima"). Espaço, Enter, → e
  PageDown fazem a ação principal do telão (passador de slides). O pódio não tem mais "Fechar a
  sala": a sala já libera o código ao chegar nele. Quiz de 10 perguntas: de ~24 cliques para 12
  (ou 1 clique e o resto no passador). Times, Sem pontos, Sobrevivência e o estado `leaderboard`
  seguem aceitos no backend (partidas antigas e testes), sem caminho pela tela.
- **Lugar no menu (07/12/2026):** o quiz mora em **Materiais**, aba **Quiz**. A direção não tem
  Materiais no menu, então não vê a lista (os links diretos do quiz e do relatório seguem valendo).
- **Quiz na lista de Materiais (07/12/2026):** os quizzes aparecem também na aba **Materiais**, junto
  com os outros materiais e ordenados pela última alteração, com o tipo "Quiz", Jogar e lixeira. O filtro
  de tipo ganha "Quiz"; quiz incompleto conta como Rascunho; Publicado e Arquivado não trazem quiz. A aba
  **Quiz** continua (busca, lixeira e restauração).
- **Nome na tela (07/12/2026):** **Quiz**, em todo lugar (aba, títulos, modal "Novo quiz", créditos,
  backoffice). Nada de "Quizzes ao vivo" ou "quiz ao vivo" nas telas.
- **Decisões do produto (07/12/2026):** escopo = paridade completa com a referência; entrada
  por QR Code; tempo real por SSE com estado no Mongo (sem WebSocket: o rewrite da Vercel não
  repassa upgrade).

## 1. Princípios

1. **O servidor é o relógio.** Início da pergunta, prazo e instante da resposta são do
   servidor. O celular do aluno nunca informa tempo nem correção.
2. **O gabarito não sai antes da hora.** O aluno recebe enunciado e alternativas sem a
   correta; a correta só aparece no evento de revelação.
3. **Reconectar não perde nada.** Todo evento SSE traz o estado completo da visão de quem
   escuta (`snapshot`). Queda de rede, troca de aba ou reinício da API só custam um reconnect.
4. **Jogador anônimo não enxerga a escola.** O token de jogador abre só a própria partida:
   nenhuma rota autenticada aceita esse token, e nada da escola além do título do quiz chega
   a ele.
5. **Gerar com IA cobra; jogar não cobra.** Só geração e edição por IA debitam créditos
   (SPEC-018).

## 2. Requisitos

### Quiz (documento)

| ID | Requisito |
|---|---|
| **QZ-01** | **Quiz** (`domain/quiz`): `title` (1–120), `subject`, `grade`, `questions` (1–50 para jogar; 0 permitido no rascunho), `owner_id`, `created_at`, `updated_at`. Dono = professor que criou. Coordenação e administração leem os da escola (mesmo escopo de `access.Questions`). Aluno não lê quiz. |
| **QZ-02** | **Pergunta do quiz:** `type` ∈ `quiz` (2–4 alternativas, **exatamente uma** correta), `true_false` (duas alternativas fixas "Verdadeiro"/"Falso", uma correta), `poll` (enquete, 2–4 alternativas, nenhuma correta, nunca pontua). `prompt` 1–300 caracteres; alternativa 1–120; `time_limit` ∈ {5, 10, 20, 30, 60, 90} s, padrão 20; `image_id` opcional; `skill_codes` opcionais (BNCC). |
| **QZ-03** | **Rascunho × pronto para jogar:** o rascunho aceita o que o editor salva enquanto o professor digita (enunciado ou alternativa vazios, pergunta sem correta marcada), mas nunca estrutura impossível (5 alternativas, tempo fora da lista, correta fora do intervalo, ID de pergunta repetido): isso é 422. O quiz responde `ready` e `problems` (pergunta, campo, motivo); abrir sala exige `ready`. **Editor:** criar do zero (nasce com 1 pergunta-modelo), editar título, adicionar, duplicar, remover (não remove a última), reordenar, trocar tipo (de `quiz` para `true_false` descarta as alternativas; o editor confirma antes), marcar a correta, tempo por pergunta e "aplicar o tempo a todas". Salvamento automático com `PATCH` (debounce de 800 ms) e controle de concorrência por `version` (409 se outra aba salvou antes). |
| **QZ-04** | **Imagem da pergunta:** PNG, JPEG ou WebP até 1 MB, gravada no Mongo (`quiz_images`), não no disco (o disco do Render é efêmero). Servida por `GET /v1/quiz-images/{id}` ao dono e, durante a partida, pelo token do jogador. |
| **QZ-05** | **Importar do banco de questões:** o professor escolhe questões do banco (`QuestionBankPicker`). `mcq` vira `quiz` (até 4 alternativas; mais de 4 é recusada com aviso), `true_false` vira `true_false`, `open` não entra. Copia `skill_codes`. A cópia é independente: editar o quiz não muda o banco. |
| **QZ-06** | **Gerar com IA:** tema (obrigatório, até 200), ano/série (obrigatório), dificuldade (fácil, médio, difícil; padrão médio), quantidade (5, 8, 10, 15, 20; padrão 10), contexto (opcional, até 1.000), idioma (padrão pt-BR), arquivos de apoio (opcional; mesmos formatos e limite da geração de avaliação). Gera perguntas `quiz` com 4 alternativas e `skill_codes` (conferidos no catálogo; o que a IA inventar sai), e **grava** o quiz, que volta pronto para jogar (pergunta incompleta = `ai_invalid_output`). A correta vem como posição; saída fora do formato tem uma nova tentativa que diz o que veio errado. Funcionalidade `quiz` com peso **5** créditos (CR-01); devolução pela regra CR-07. Progresso por SSE (`?stream=1`), como a geração de avaliação. **Busca na web: fora do escopo** (o provedor atual não está ligado a busca; ver seção 6). |
| **QZ-07** | **Editar com IA:** caixa "peça uma mudança" no editor, com sugestões prontas (mais perguntas sobre o tema, deixar mais difícil, transformar a última em verdadeiro ou falso). A IA devolve o quiz inteiro como **proposta, sem gravar** (`proposal` + `base_version`); o editor mostra o antes/depois e grava com `PATCH` ao confirmar. A IA não cria ID nem imagem: ID desconhecido vira pergunta nova, imagem que o quiz não tinha sai. Tempo fora da lista vira 20 s. Funcionalidade `quiz_editar`, peso **3**. |
| **QZ-08** | **Visão do aluno:** pré-visualização no editor, com a tela do celular para a pergunta selecionada, sem abrir partida. |
| **QZ-09** | **Baixar PDF:** o botão **Baixar PDF** do editor baixa o arquivo direto (`GET /v1/quizzes/{id}/export.pdf`), no padrão dos PDFs do Didax e com o mesmo gerador da prova (`pdfdoc`): título, disciplina e ano, linha de nome e data, perguntas com as alternativas A), B)…, a enquete marcada como tal e, em página nova, o gabarito. Decidido em 07/12/2026, durante a F5, no lugar da página de impressão da F4. DOCX fora do escopo. |
| **QZ-10** | **Lista de quizzes** no módulo de **Materiais**, aba **Quiz** (`/materiais?aba=quiz`; decisão de 07/12/2026 — na F4 ficava em Avaliações), com busca por título, data da última partida e ações abrir, duplicar, jogar, excluir (lixeira, mesmo padrão das demais listas). |

### Partida

| ID | Requisito |
|---|---|
| **QZ-20** | **Abrir sala:** o dono escolhe o modo (QZ-30) e, opcionalmente, uma turma dele; e liga ou desliga **anônimos** (padrão: ligado sem turma, desligado com turma). Gera uma `session` com **código de 6 dígitos** único entre as partidas abertas, uma cópia congelada das perguntas (editar o quiz depois não muda a partida) e o estado `lobby`. Uma partida aberta por quiz; abrir de novo devolve a existente. |
| **QZ-21** | **QR Code:** o lobby mostra o código grande e um QR Code com `https://<app>/jogar/<código>`, gerado no navegador. O link abre a tela do aluno já com o código. |
| **QZ-22** | **Entrar:** `POST /v1/live/join` com `code` e `nickname` (2–20 caracteres, sem duplicar na partida, ignorando caixa e acento). **Com conta de aluno** (Bearer válido, papel `aluno`): o jogador fica ligado ao aluno e o apelido padrão é o primeiro nome; com turma vinculada, só alunos dela entram (403 aos demais). **Sem conta:** só se a partida aceita anônimos; recebe um **token de jogador** (128 bits aleatórios, guardado como hash SHA-256) válido só para essa partida. Entrada fechada fora do `lobby`, exceto reentrada do mesmo jogador com o token ou a conta. Limite: 200 jogadores por partida; tentativas de entrada limitadas por IP **e** código (padrão **300/min**, `LIVE_JOIN_PER_MINUTE`; era 60 até a F5, o que barraria 140 de 200 alunos atrás do NAT da escola), para não barrar uma turma atrás do mesmo NAT; código errado conta por IP (20/min), contra varredura de códigos. |
| **QZ-23** | **Moderação:** o professor remove um jogador no lobby ou durante a partida; o token dele deixa de valer e o apelido não pode ser reutilizado na partida. |
| **QZ-24** | **Ciclo da partida (só o dono comanda; `close` fecha o pódio):** `lobby` → `question` (pergunta *n* aberta, prazo = início + `time_limit`) → `reveal` (correta, distribuição, pontos da rodada) → `leaderboard` (top 5, exceto modo sem pontos) → próxima pergunta ou `podium` → `finished`. A pergunta fecha no prazo **ou** quando todos os jogadores ativos responderam, o que vier primeiro. O professor pode pular a contagem ("revelar agora"), pausar entre perguntas e encerrar a qualquer momento (vai para `podium`). |
| **QZ-24a** | **Revelação uma vez só:** a troca para `reveal` é gravada com a versão conferida **antes** dos pontos; só quem vence a corrida grava os pontos. O professor clicando "revelar" junto com o timer, ou a última resposta, nunca pontua em dobro. Se a API cair entre as duas gravações, os pontos daquela rodada se perdem (registrado em log). |
| **QZ-25** | **Responder:** `POST /v1/live/sessions/{id}/answers` com `question_index` e `choice`. Uma resposta por jogador por pergunta; a primeira vale (repetir devolve a já gravada). Resposta depois do prazo + **1 s de tolerância de rede** é recusada (409 `question_closed`). O instante da resposta é o do servidor. |
| **QZ-26** | **Pontuação (modos com pontos):** correta = `round(1000 × (1 − 0,5 × t/T))`, onde *t* = tempo da resposta e *T* = `time_limit` (mínimo 500 pontos para quem acerta no prazo); errada ou sem resposta = 0. **Sequência:** o 3º acerto seguido ganha +100, o 4º +200, e assim por diante até +500 por pergunta. Enquete não pontua nem quebra sequência. Desempate no placar: menor soma de tempos dos acertos, depois ordem de entrada. |
| **QZ-27** | **Tempo real:** `GET /v1/live/sessions/{id}/stream` (SSE). Um evento `snapshot` quando a visão de quem escuta muda, e `ping` a cada 15 s. Resposta recebida e jogador entrando avisam **só o telão**; mudança de etapa avisa todos (sem isso, 200 celulares releriam a partida a cada resposta). A visão do **telão** (dono) traz pergunta, correta só a partir do `reveal`, contagem de respostas, jogadores e placar. A visão do **jogador** traz a pergunta sem a correta, se ele já respondeu, e, no `reveal`, se acertou, os pontos e a posição dele. A difusão é feita por um *broker* em processo; como fallback, o telão relê a cada 5 s e o celular a cada 15 s (cobre perda de evento e mais de uma instância). Os streams que acordam juntos compartilham um retrato da partida (cache de 300 ms, invalidado a cada escrita). O telão também confere o prazo a cada releitura, o que cobre o timer perdido num reinício da API. No desligamento, a API fecha os streams antes do `Shutdown` e o cliente reconecta. |
| **QZ-28** | **Expiração:** partida sem comando do professor por **2 h** é encerrada automaticamente; o código volta a ficar livre. Partida `finished` não aceita entrada nem resposta. |

### Modos

| ID | Requisito |
|---|---|
| **QZ-30** | **Clássico:** cada um por si, pontos de QZ-26, pódio dos 3 primeiros. |
| **QZ-31** | **Times:** o professor escolhe de 2 a 6 times; o jogador é distribuído ao entrar (o time com menos gente; empate, o primeiro), e o professor pode mover jogadores no lobby. Pontuação do time por pergunta = **média** dos pontos dos membros ativos (quem não respondeu conta 0). Placar e pódio de times, com o destaque (maior pontuação) de cada time. Times recebem nomes e cores fixos do Didax. |
| **QZ-32** | **Sem pontos:** nenhum placar nem pódio; no `reveal`, só a distribuição das respostas. No fim, o professor vê o acerto por pergunta; o aluno vê só quantas acertou. |
| **QZ-33** | **Sobrevivência:** errou ou não respondeu, está eliminado e passa a assistir (recebe as perguntas, não responde). Enquete não elimina. Se todos forem eliminados na mesma pergunta, ninguém sai nessa rodada. A partida termina quando sobra 1 jogador ou acabam as perguntas; o pódio ordena pela pergunta em que saiu e, no empate, pelos pontos de QZ-26. |

### Resultado

| ID | Requisito |
|---|---|
| **QZ-40** | **Relatório da partida:** para o dono, depois do `finished`: modo, data, jogadores, acerto por pergunta, distribuição das alternativas, e por jogador os acertos, pontos e tempo médio. Exporta CSV (`;`, BOM). Lista das partidas de cada quiz em "Histórico". |
| **QZ-41** | **Alunos com conta:** com turma vinculada, as respostas dos jogadores ligados a alunos ficam gravadas por aluno e por `skill_code`. **Não entram no Diagnóstico nem no boletim nesta spec** (ver seção 6). |
| **QZ-42** | **Retenção:** jogadores anônimos (apelido e respostas) são apagados 30 dias depois do `finished`; o relatório passa a mostrar "Jogador 1, 2…". Partidas de alunos seguem a política de privacidade de dados do aluno (exclusão a pedido apaga as respostas do aluno). |

## 3. Dados novos

| Coleção | Conteúdo |
|---|---|
| `quizzes` | `_id`, `tenant_id`, `owner_id`, `title`, `subject`, `grade`, `questions[]` {`id`, `type`, `prompt`, `choices[]`, `correct` (índice ou −1), `time_limit`, `image_id`, `skill_codes[]`}, `version`, `deleted_at`, datas. Índice `tenant_id + owner_id + updated_at`. |
| `quiz_images` | `_id`, `tenant_id`, `owner_id`, `content_type`, `data` (binário ≤ 1 MB), `created_at`. |
| `live_sessions` | `_id`, `tenant_id`, `quiz_id`, `owner_id`, `code`, `mode`, `teams`, `class_id`, `allow_anonymous`, `questions[]` (cópia), `state`, `current`, `question_started_at`, `deadline`, `version` (incrementa a cada mudança), `last_command_at`, datas. Índice único parcial `code` onde `state ≠ finished`; índice `tenant_id + quiz_id`. |
| `live_players` | `_id`, `session_id`, `tenant_id`, `nickname`, `nickname_key` (normalizado), `student_id` (vazio = anônimo), `token_hash`, `team`, `status` (`active`, `eliminated`, `kicked`), `eliminated_at`, `score`, `streak`, `joined_at`. Índice único `session_id + nickname_key`. |
| `live_answers` | `_id` = `session_id|question_index|player_id` (idempotência de QZ-25), `choice`, `correct`, `elapsed_ms`, `points`, `at`. |

## 4. API

| Método e rota | Quem | Nota |
|---|---|---|
| `POST /v1/quizzes` · `GET /v1/quizzes` (`q`, `trashed`) · `GET/PATCH/DELETE /v1/quizzes/{id}` · `POST /v1/quizzes/{id}/restore` · `POST /v1/quizzes/{id}/duplicate` | professor (dono); leitura também coordenação, direção e administração | QZ-01, QZ-03, QZ-10. `DELETE` move para a lixeira e devolve o quiz |
| `POST /v1/quizzes/generate` | professor | QZ-06; `limitAI(quiz)`; `?stream=1` |
| `POST /v1/quizzes/{id}/ai-edit` | dono | QZ-07; `limitAI(quiz_editar)`; não grava |
| `POST /v1/quizzes/{id}/import-questions` | dono | QZ-05 |
| `POST /v1/quiz-images` · `GET /v1/quiz-images/{id}` | dono / jogador | QZ-04 |
| `GET /v1/quizzes/{id}/export.pdf` | quem lê o quiz | QZ-09; download direto |
| `POST /v1/quizzes/{id}/sessions` | dono | QZ-20 |
| `POST /v1/live/sessions/{id}/commands` | dono | `start`, `next`, `reveal`, `end`, `kick`, `move` (QZ-23, QZ-24, QZ-31) |
| `GET /v1/live/sessions/{id}/stream` | dono ou jogador | QZ-27 |
| `POST /v1/live/join` | público (com ou sem Bearer) | QZ-22; `limitByIP` |
| `POST /v1/live/sessions/{id}/answers` | jogador | QZ-25 |
| `GET /v1/live/sessions/{id}/report` · `.csv` | dono | QZ-40 |
| `GET /v1/quizzes/{id}/sessions` | dono | histórico (QZ-40) |

O token de jogador vai no cabeçalho `X-Didax-Player` (nunca em cookie nem na URL do stream:
o stream do jogador usa `fetch` com cabeçalho, como `stream.js`, e não `EventSource`).

## 5. Telas

1. **Avaliações → aba Quizzes** (QZ-10) e botão "Novo quiz" com duas opções: gerar com IA
   (formulário de QZ-06 com custo de crédito ao lado do botão, CR-12) ou começar do zero.
2. **Editor** (`/quizzes/{id}`): título, salvo/salvando, lista de perguntas à esquerda,
   pergunta no centro, painel de propriedades (tipo, alternativas, correta, tempo, duplicar,
   remover), barra com visão do aluno, histórico, exportar e **Jogar**; painel lateral de
   edição por IA. 375 px: lista vira carrossel, propriedades viram folha inferior.
3. **Configurar partida** (`/quizzes/{id}/jogar`): quatro cartões de modo, turma, anônimos,
   número de times (modo Times), "Abrir sala".
4. **Telão do professor** (`/live/{sessionId}`), pensado para projetor (texto grande, alto
   contraste): lobby com QR, código e jogadores entrando; pergunta com contador regressivo e
   respostas recebidas; revelação com distribuição; placar; pódio. Tela cheia opcional.
5. **Celular do aluno** (`/jogar` e `/jogar/{código}`), rota pública fora do `AppShell`:
   código → apelido (ou "entrar com minha conta") → espera → alternativas em botões grandes
   (cor + forma + letra, nunca só cor) → "resposta enviada" → acertou/errou com pontos e
   posição → pódio. Funciona em 320 px.

Acessibilidade: alternativa identificada por letra e forma além da cor; contador com
`aria-live` educado (fala a cada 5 s e nos 3 finais); telão com fundo escuro e texto branco
(projetor desbota tela clara). Paleta das alternativas própria do Didax (violeta, verde-água,
âmbar, rosa; triângulo, círculo, quadrado, estrela), não a da referência.

Detalhes da F4: o ID da pergunta nova nasce no cliente (`qq_c…`), para o salvamento automático
não trocar o ID de uma pergunta em voo; imagens viram `data:` URL (a CSP do app aceita `data:`,
não `blob:`); o token do jogador fica no `sessionStorage` da aba (recarregar volta à partida);
o QR Code é gerado no navegador pela biblioteca `qrcode` (MIT).

## 6. Fora do escopo (decidido)

- **Busca na web na geração:** o provedor de IA do Didax não tem ferramenta de busca ligada.
- **Respostas do quiz no Diagnóstico e no boletim:** o Diagnóstico lê só correções
  (`ports.SkillFactReader`). Somar acerto de jogo cronometrado ao desempenho por habilidade
  mudaria um indicador que a coordenação já usa; fica para decisão de produto à parte, com os
  dados de QZ-41 já gravados.
- **Adicionar aluno à turma pela partida:** turmas são da gestão escolar; entrar numa partida
  não matricula ninguém.
- **Histórico de versões do quiz:** "Histórico" mostra as partidas jogadas, não as edições.
- **Partida assíncrona (lição de casa):** só ao vivo.

## 7. Riscos

- **Render free dorme após 15 min:** a primeira requisição leva cerca de 1 min. O telão chama
  `/v1/healthz` ao abrir o editor para acordar a API antes da aula. Não resolve se o professor
  abrir a sala de surpresa.
- **Carga (F5, 07/12/2026, API local + Mongo local):** 200 jogadores do mesmo IP: entrada p95 80 ms;
  pergunta chega aos 200 celulares em ≤ 9 ms; 200 respostas simultâneas p95 262 ms, revelação
  automática nos 200 em 271 ms, pontuação sem duplicidade. Cada resposta ainda relê jogadores e
  respostas para saber se todos responderam (≈ 2 × 200 documentos por resposta): no Atlas M0 a
  latência sobe e não foi medida.
- **Uma instância só:** o broker em processo atende o plano atual; com mais de uma instância,
  o fallback de 5 s mantém a correção, mas com atraso. Escalar exige change streams ou Redis.
- **Rede da escola:** muitos celulares num NAT só. Por isso o limite de entrada é por IP
  **e** código (QZ-22); só o código errado conta por IP.
- **Código de 6 dígitos é adivinhável** (10⁶): com anônimos ligados, quem acertar o código
  entra. Mitigação: limite de código errado por IP, expiração (QZ-28) e remoção pelo professor
  (QZ-23). Turma vinculada sem anônimos fecha a partida a quem não é da turma.
