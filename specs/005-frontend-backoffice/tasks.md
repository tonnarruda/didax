# Tasks — SPEC-005 App da escola e backoffice

Spec: [spec.md](spec.md). D-37..D-44 aceitas em 2026-12-15 (D-37: reescrever seguindo a paleta). A D-45
(saldo do professor) está pendente e só bloqueia as T-08 e T-10.

Fluxo de cada task (o mesmo das specs anteriores, adaptado ao front): implementar → `npm test` e `npm run lint` →
abrir cada tela com o app rodando contra `make run-jwt-mock` (API local, mock da Anthropic) → screenshots em 375, 768 e
1440 px comparados com a vitrine (T-01) e com as telas já entregues → registrar o Resultado aqui → pedir para commitar.

Ordem: T-01 → T-02 → T-03 → (T-04, T-05) → T-06 → T-07 → T-08 → T-09 → T-10 → T-11 → T-12 → T-13.

---

## Lacunas registradas

- **Vínculos sem o nome da escola** (2026-12-15, T-02): o login e o `/auth/me` devolvem só `schoolId` e `role`. A
  escolha de escola busca o nome com um `GET /schools/current` por vínculo (quase sempre 1 ou 2). Se virar custo, o
  identity pode devolver o nome no vínculo (correção na SPEC-002).
- **Convite sem o nome da escola** (2026-12-15, T-03): a prévia pública do convite (SPEC-002 FR-23) traz o
  `schoolId`, mas não o nome; a rota é pública, então a tela não consegue buscá-lo. A FR-78 pedia "mostra escola,
  papel e usuário": a tela mostra o papel e o usuário. Correção sugerida: `schoolName` na prévia do convite.

## Bloqueios

- D-45 (saldo do professor) pendente: pode exigir uma SPEC-008 de backend antes da T-08 e da T-10.

## Fase 1 — Base

- [x] **T-01 · Projeto e design system.** Vite + React 18 em `frontend/`, dois builds (escola e backoffice), proxy
  `/api` para a API local, ESLint e `node --test` como na `main`. Da `main` só vem a paleta de cores do `tokens.css`.
  Escritos do zero: os demais tokens (fonte, pesos, escala de tipografia, raios, sombras, espaçamento em múltiplos de
  4 px, medidas do layout; ponto de partida na escala do skill de design), `global.css` (base sobre os tokens) e os componentes
  base (botão, campo, seleção, modal com foco preso e Esc, aviso, selo de status, chip, menu, abas, carregando,
  vazio, erro, confirmação, paginação por "carregar mais"), ícones em SVG próprio. Vitrine local (`/_ui`, só em
  desenvolvimento) com cada componente em todos os estados.
  - **Refs:** AR-13, AR-14, AR-16, AR-17, NF-15, NF-16, D-37, D-38, D-42
  - **Verificação:** `npm run build` e `npm run build:backoffice`; `npm test`, `npm run lint`; vitrine em 375, 768 e
    1440 px, só teclado, contraste AA dos pares de cor usados; nenhum hex fora de `tokens.css`
  - **Resultado (2026-12-15):** `frontend/` com Vite 5 + React 18 + react-router 7; `npm run build` gera a escola
    em `frontend/dist`, `npm run build:backoffice` gera o backoffice em `backoffice/dist` (como `index.html`); dev em
    `127.0.0.1:5173` (backoffice em `backoffice.localhost:5173`), proxy `/api` → `127.0.0.1:8090`, CSP no build.
    `npm run lint` (zero aviso) e `npm test` (23 testes) verdes. **Tokens:** a paleta da `main` sem mudança de valor;
    novos tipografia (Manrope, escala 12 a 24), espaçamento `--s-1..--s-16` (múltiplos de 4), raios, sombras, medidas.
    **Tokens de cor novos, para o Ton conferir:** `--success-fg/-bg`, `--warning-fg`, `--danger-bg` (e apelidos de
    `--info-*`, `--focus-ring`, `--overlay`): a paleta da `main` não tinha texto legível sobre fundo de aviso
    (`--positive` e `--tile-amber-fg` ficam abaixo de 3:1 no branco; um teste registra isso). `lib/contrast.test.js` lê
    o `tokens.css` e confere o AA (4,5:1) de 15 pares texto/fundo usados e 3:1 do anel de foco. **Borda dos campos em
    `--text-muted`, não no `--border-input` da `main`:** este tem ~1,2:1 e campo precisa de 3:1 (WCAG 1.4.11).
    Componentes do zero em `src/components/ui/`: `Button` (primário, secundário, fantasma, perigo, carregando, só
    ícone com `aria-label` obrigatório), `Field` (rótulo, ajuda e erro ligados por aria; input de 16 px) e `Checkbox`,
    `Modal` (foco no 1º campo, Tab preso nas duas pontas, Esc fecha, foco volta a quem abriu, fundo sem rolagem, tela
    cheia no celular com a ação principal embaixo, `dismissable` desligado durante operação) e `Confirm`, `Banner`
    (alerta para atenção e erro, status para o resto), `Badge`, `Chip` (X acessível), `Menu` (padrão menu button:
    setas, Home/End, pula desabilitado, Esc devolve o foco), `Tabs` (roving), `Spinner`, `PanelState` (carregando,
    vazio, erro, sem permissão) e `LoadMore`; ícones em SVG próprio. Lógica de foco em `lib/focus.js` (testada).
    Vitrine `/_ui` só no dev (fora dos dois builds, conferido no bundle). **Verificação no navegador** (Playwright
    MCP): 1440, 768 e 375 px sem rolagem horizontal; texto longo quebra, chip longo corta com reticências; teclado
    conferido no modal (16 checagens: foco, Tab preso, Esc, retorno do foco, bloqueio da rolagem, confirmação ocupada
    não fecha), no menu e nas abas; console sem erro depois do favicon. Corrigido na verificação: ícone `···` quase
    invisível (traço mais grosso) e `style` inline com px no `Spinner` (virou classe de tamanho). Alvos menores que
    44 px só no mouse: botão pequeno e X do chip crescem em `pointer: coarse`; a caixa de seleção tem a linha inteira
    clicável. Da `main` vieram só a paleta e os ícones do navegador (`favicon-32.png`, `apple-touch-icon.png`).
    Capturas em `tmp/claude/SPEC-005/` (fora do git).

- [x] **T-02 · Cliente da API e sessão.** `api/client.js` (base relativa, `Authorization`, `X-School-Id`, `ApiError`,
  refresh único em 401 com repetição), `api/auth.js`, hook de sessão, escola ativa, `lib/errors.js` com a tradução
  da BR-57.
  - **Refs:** AR-15, BR-54, BR-55, BR-57, D-40, D-41
  - **Verificação:** `lib` com testes do refresh (um só para chamadas simultâneas), da escolha da escola e da tabela de
    erros; manual: recarregar logado, token vencido
  - **Resultado (2026-12-15):** `npm test` (45 testes), `npm run lint` e os dois builds verdes. `api/client.js`: base
    `/api/v1` relativa, `Authorization` do token em memória, `X-School-Id` da escola ativa só em `/schools/current/**`
    e `/ai/**` (um `X-School-Id` explícito vence), JSON e `FormData` (sem `Content-Type`, o navegador põe o boundary),
    204, `ApiError {status, code, message, details, retryAfter}`, sem rede e cancelado com códigos próprios. **401 →
    um refresh compartilhado entre chamadas simultâneas** (a SPEC-002 FR-14 revoga todas as sessões se um refresh
    token for reusado; teste com 3 chamadas ao mesmo tempo e um refresh só) → repete a chamada uma vez; refresh
    recusado → `onSessionExpired`; rotas da própria sessão nunca disparam refresh. `api/auth.js` com login, refresh,
    sair, `me`, escolher escola, trocar senha, prévia e aceite de convite. `lib/session.js` (escola salva só se ainda
    for vínculo; um vínculo entra direto; rota de volta só interna) e `lib/errors.js` (BR-57: os três 402 do backend,
    créditos, assinatura e vagas, distinguidos pela mensagem real; 409 de versão; 422 por campo com os motivos do
    backend; 429 com o tempo; 502/503 com a mensagem do backend). `app/session.jsx`: provedor da escola e do
    backoffice, token só em ref, **um refresh só na abertura mesmo com o efeito duplicado do modo estrito**. Mutações
    pegas (13). **Verificação no navegador** contra a API local (`run-jwt` num banco separado `didax_qa_t02`, token de
    60 s), com a página de diagnóstico `/_sessao` (só no dev, fora dos builds): abertura sem cookie → um refresh (401) e
    anônimo; login da coordenadora com duas escolas → "escolhendo", com os dois nomes; carteira sem escola → 422 do
    gateway; escolha da Escola Sul → papel e carteira certos; token estragado → 401, refresh pelo cookie através do
    proxy do Vite, chamada repetida 200; recarregar → um refresh, sessão e escola de volta; token vencido de verdade
    (60 s + 30 s de tolerância da SPEC-002 BR-31) → refresh e repetição; sessão encerrada no servidor → anônimo com
    "sessão expirada"; nenhum token em `localStorage`/`sessionStorage`, cookie invisível ao JavaScript. Corrigido na
    verificação: os nomes das escolas eram buscados de novo a cada refresh (o array de vínculos chega novo); agora só
    quando o conjunto de escolas muda.

- [x] **T-03 · Entrada.** Login, aceitar convite, escolher escola, trocar senha, sair (app e backoffice).
  - **Refs:** FR-77, FR-78, FR-79, FR-93, AC-82, AC-83
  - **Verificação:** manual com convites reais emitidos pela API local; estados de convite usado, revogado e vencido
  - **Resultado (2026-12-15):** `npm test` (51 testes), `npm run lint` e os dois builds verdes. Telas: entrar
    (escola e backoffice), aceitar convite, escolher escola, trocar senha (modal), sair; guarda de sessão com rota de
    volta só interna, guarda do backoffice (só platform admin) e o caso "nenhuma escola" (equipe Didax no app da
    escola ou vínculos suspensos). Início provisório até a T-04. `lib/password.js` com a FR-09 da SPEC-002 em bytes,
    como o bcrypt (testado com "ç"). **Convite em dois caminhos:** pessoa nova define nome e senha e entra; quem já
    tem conta entra (ou já está logado) e só ativa o vínculo (SPEC-002 FR-24), com a sessão relendo os vínculos
    (`reloadMe`) e escolhendo a escola do convite; logado com outra conta, a tela manda sair. **Verificação no
    navegador** contra a API local (`didax_qa_t02`, usuários com a senha de fixture `Senha-QA-t02`): entrar em rota
    protegida guarda a volta (`/planos?filtro=1`); senha errada → mensagem do backend, login mantido e senha
    apagada; coordenadora de duas escolas entra direto na escola salva e troca pela tela de escolha (375 px); troca
    de senha com a atual errada → 422 marcando o campo; convite de pessoa nova → senha → início como professora;
    mesmo convite de novo → "não vale mais"; convite de quem já tem conta aberto com outra pessoa logada → aviso;
    depois de sair, entra e aceita → início na Escola Sul como coordenação; backoffice em
    `backoffice.localhost:5173`: coordenadora barrada, platform admin entra; bloqueio por tentativas (10 erros) →
    429 com o tempo, nem a senha certa entra (SPEC-002 FR-19, FR-20). Console sem erro de JavaScript (só respostas
    HTTP esperadas). **Corrigido na verificação:** o modal de senha não marcava o campo do 422 e o motivo
    `incorrect` não tinha texto; a tela de entrar repetia "tente de novo" no bloqueio; o nome da escola só era
    buscado com 2+ vínculos (a moldura da T-04 precisa dele sempre); "convidado como coordenação" virou "convidado
    para a coordenação da escola"; texto quebrado no início provisório do backoffice. Capturas em
    `tmp/claude/SPEC-005/T03-*` (fora do git).

## Fase 2 — App da escola

- [x] **T-04 · Moldura e início.** Moldura (menu lateral, barra superior, troca de escola), escrita do zero; menu pelo papel; saldo de IA na moldura;
  tela inicial reduzida.
  - **Refs:** FR-80, FR-81, BR-56, NF-14, D-39, D-44
  - **Verificação:** os três papéis em 375, 768 e 1440 px
  - **Resultado (2026-12-15):** `npm test` (57 testes), `npm run lint` e os dois builds verdes; nenhum hex fora de
    `tokens.css`, nenhum `style` inline. Moldura escrita do zero (`components/shell/`): menu lateral pelo papel
    (`lib/nav.js`: professor 3 itens; coordenação 5; direção 6 com "Escola"), fixo a partir de 900 px e gaveta abaixo
    (foco entra ao abrir; Esc e o fundo fecham e devolvem o foco ao ☰; escolher um item leva o foco ao conteúdo);
    barra superior com a escola ativa (menu de troca com 2+ vínculos), saldo de IA (link para o extrato só para
    coordenação e direção) e menu do usuário (trocar senha, sair); link "pular para o conteúdo"; a página fica sob a
    chave da escola, então trocar de escola remonta a tela e o saldo. `app/wallet.jsx`: saldo carregado uma vez por
    escola, com `setAvailable` para as ações de IA (BR-58). Início (FR-81, D-44): saudação, "Gerar plano com IA",
    planos recentes (com o autor para coordenação e direção), turmas ativas (só as do professor, com as disciplinas
    dele), cartão de créditos; carregando, vazio e erro com "tentar de novo" em cada bloco. Rotas do menu ainda sem
    tela mostram "em construção" com a task; rota inexistente → "Página não encontrada" dentro da moldura.
    `ButtonLink` e ícone depois do texto (`iconEnd`) nos menus suspensos. Mutações pegas (8; a de "carteira completa
    para quem não é professor" sobreviveu na 1ª rodada e virou teste com papéis desconhecidos). **Verificação no
    navegador** (`didax_qa_t02` com turmas e planos semeados, um gerado pelo mock): professora em 1440 e 375 px;
    diretora/coordenadora de duas escolas em 1440 e 768 px, com troca de escola pela barra (menu, saldo e listas da
    escola nova); gaveta por teclado; 404. **Corrigido na verificação:** cartões vazando da tela em 375 px (coluna
    do grid alargada pelos títulos com reticências; `minmax(0, …)`); seta dos menus antes do texto; foco que não
    entrava na gaveta (o `visibility` em transição bloqueava o `focus()`); foco perdido ao fechar a gaveta. Saldo
    do professor continua sendo o da escola até a D-45.

- [x] **T-05 · Escola, anos letivos e equipe.** Dados da escola, anos letivos, membros, convites e vagas.
  - **Refs:** FR-84, FR-85, FR-86, AC-84
  - **Verificação:** manual por papel; 402 de vagas e de assinatura suspensa
  - **Resultado (2026-12-15):** `npm test` (66 testes), `npm run lint` e os dois builds verdes. Equipe (`/equipe`):
    vagas no cabeçalho, abas de membros e de convites pendentes, convidar professor com o link na hora (campo de
    copiar, validade, "convidar outro"), "gerar novo link" (o anterior deixa de valer, SPEC-002 FR-22) e cancelar
    convite; só a direção suspende, reativa e troca entre coordenação e professor (`lib/team.js`: nunca o próprio
    vínculo nem outra direção), com confirmação quando suspende ou ocupa vaga. Escola (`/escola`, `/escola/anos`):
    dados com CNPJ formatado enquanto digita e conferido antes de enviar (`lib/cnpj.js`, mesma regra do backend),
    leitura para quem não é direção; anos letivos com abrir (ano sugerido), tornar ativo e encerrar (definitivo).
    **Padrão de tabela no celular** (`DataTable`, NF-14): cada linha vira um cartão com os rótulos; ação à direita.
    `useResource` compartilhado (com `enabled`: papel sem acesso não dispara pedido que o backend recusaria).
    **Verificação no navegador** em `localhost:5174` contra uma API de QA (`didax_qa_t02`), sem tocar o ambiente do
    Ton em `127.0.0.1:5173` (cookie é por host, não por porta): diretora convida, gera novo link, suspende (vagas 3→2 de
    5), tenta reativar com as vagas lotadas → 402 "Limite de professores contratados atingido." com orientação; tabela
    em cartões a 375 px sem rolagem horizontal; CNPJ inválido barrado antes de enviar, válido salvo, nome novo
    refletido na barra superior; abrir 2027 e ativá-lo com 2026 ativo → 409 do backend; coordenadora sem ações em
    membros, convites só de professor, `/escola` em leitura; professora em `/equipe` → "Sem permissão" sem nenhum
    pedido à API. Mutações pegas (10; três sobreviveram na 1ª rodada e viraram teste: CNPJ `000…0`, verificador 0,
    link `http://`). **Corrigido na verificação:** link de convite relativo quando o backend não tem `APP_BASE_URL`
    (o front completa com a origem; em produção a variável é obrigatória); aviso de ação mecânico; nome da escola na
    barra não acompanhava a edição; mensagens do backend em minúscula ("a escola já tem…") agora começam com
    maiúscula; nome da escola na barra encostando no saldo a 375 px e seta do menu encolhendo; ação do cartão à
    esquerda; professora disparando 3 pedidos recusados.

- [x] **T-06 · Turmas.** Lista, detalhe, criar, editar, arquivar, disciplinas e professores.
  - **Refs:** FR-82, FR-83
  - **Verificação:** professor vê só as suas; 422 de matriz e de professor marcando os campos; 409 de turma repetida
  - **Resultado (2026-12-15):** `npm test` (72 testes), `npm run lint` e os dois builds verdes; nenhum hex fora de
    `tokens.css` nem `style` inline. Turmas (`/turmas`): direção e coordenação filtram por ano letivo (padrão: o
    ativo) e situação (ativas/arquivadas) e criam turma; professor vê só as suas, com só as disciplinas dele.
    Detalhe (`/turmas/:id`): série, turno, disciplinas com professor e aulas; "Editar disciplinas" como ação
    principal, menu com editar nome e turno e arquivar/reativar (só a direção, SPEC-003 AC-56); turma arquivada só
    para consulta; 404 → "Turma não encontrada" sem dizer se existe. Criar (`ClassFormModal`): ano (em preparação ou
    ativo), série, nome, turno e as disciplinas da matriz com as obrigatórias marcadas; `SubjectsEditor` compartilhado
    com a edição (professor só entre os ativos da escola, aulas de 0 a 20 conferidas antes de enviar).
    `lib/classes.js`: seleção inicial, corpo enviado só com o que muda, erros do 422 levados à disciplina pelo índice
    do corpo enviado. Mutações pegas (10; o limite de 20 aulas sobreviveu na 1ª rodada e virou teste). **Verificação
    no navegador** (`localhost:5174`, `didax_qa_t02`): diretora em 1440 px cria "6º A" repetida → 409 no topo do
    modal; 25 aulas barradas na linha; cria "6º C" com a Dani em Matemática e cai no detalhe; arquiva (selo, aviso
    de somente consulta) e reativa; edita disciplinas a 375 px (modal em tela cheia) com professor inexistente
    injetado → 422 na linha de Arte; coordenadora a 768 px edita nome e turno e não vê "Arquivar"; professora a 375
    px vê só "6º C — Bilíngue" com Matemática, detalhe sem ações, e a "6º A" dá "Turma não encontrada". Console só
    com os erros de rede provocados (401 após sair, 404, 422). **Corrigido na verificação:** os seletores de
    professor tinham todos o nome "Professor" para leitor de tela (agora "Professor de Arte"…, e o erro ligado ao
    campo); seta nativa no seletor de professor, diferente dos outros; ano ativo sem "(ativo)" no modal; selo
    "Arquivada" esticado à altura do botão; título "Turma arquivada." repetido em dois avisos; aviso "Turma
    criada." voltava ao recarregar; seta "←" lida no link de voltar. **Fica como está por decisão do Ton:**
    disciplinas em lista no modal (abas foram consideradas e descartadas).

- [ ] **T-07 · Planos: lista, editor e plano à mão.** Lista com filtros e cursor; editor do plano de aula e do anual;
  salvar com versão; apagar; plano à mão.
  - **Refs:** FR-87, FR-89, BR-57, AC-86
  - **Verificação:** duas abas (409 sem perder texto); autor × leitor × admin

- [ ] **T-08 · Gerar com IA.** Assistente completo (aula e anual, livro e referência, habilidades BNCC), custo antes,
  esclarecimento, geração com progresso por stream, `Idempotency-Key`.
  - **Refs:** FR-88, BR-58, BR-59, BR-60, AC-81, AC-85, AC-87, AC-88
  - **Verificação:** `lib` com o leitor do stream (eventos cortados no meio do pacote) e a chave por intenção; manual
    com os marcadores do mock (`[mock:lento]`, `[mock:503]`, `[mock:invalido]`); o log do mock prova que nada saiu

- [ ] **T-09 · Ações de IA e adaptações.** Menu por seção, instrução, resumo; adaptações e lista.
  - **Refs:** FR-90, FR-91
  - **Verificação:** anual só com reescrita; adaptação existente abre sem custo

- [ ] **T-10 · Créditos.** Tela de créditos (admin e coord) e estados de saldo baixo e zerado.
  - **Refs:** FR-92, BR-58
  - **Verificação:** extrato bate com as ações feitas nas T-08 e T-09

## Fase 3 — Backoffice

- [ ] **T-11 · Escolas e nova escola.** Lista, busca, filtros; cadastro com links de convite e convites que falharam.
  - **Refs:** FR-94, FR-95, AC-89
  - **Verificação:** manual; CNPJ inválido e repetido

- [ ] **T-12 · Escola no backoffice.** Assinatura, equipe e IA (carteira, extrato, custo em US$, extras); catálogo
  em leitura.
  - **Refs:** FR-96, FR-97, FR-98, FR-99, D-43, AC-89
  - **Verificação:** suspender a assinatura e ver o efeito no app da escola (IA e convites bloqueados)

## Fase 4 — Fechamento

- [ ] **T-13 · Revisão de tela e rastreabilidade.** Passada de AC-90, AC-91 e AC-92 em todas as telas; `traceability.md`.
  - **Refs:** todos
  - **Verificação:** `make check-traceability`; screenshots das três larguras por tela
