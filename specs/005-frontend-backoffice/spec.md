# SPEC-005 — App da escola e backoffice (frontend)

- **Fonte:** [prd/prd.md](../../prd/prd.md) (PRD v3.0) §2 (personas e RBAC), §6 (contratos), DO-05, DO-07; backend das
  SPEC-001..004 (contratos reais, que divergem do PRD em pontos registrados nelas); app da `main` (`d0d46d2`,
  `frontend/`), referência visual e de fluxo.
- **Requisitos do PRD cobertos:** as telas de tudo o que o backend novo oferece: autenticação e escola ativa,
  escola, anos letivos, turmas, equipe e vagas, catálogo, plano de aula com IA, créditos; backoffice de escolas,
  assinatura, equipe e carteira de IA.
- **Depende de:** SPEC-001 (catálogo), SPEC-002 (identity, tokens, convites), SPEC-003 (escola, turmas, assinatura),
  SPEC-004 (IA e créditos). Nenhuma mudança de backend é prevista; o que faltar vira correção registrada.
- **Fora de escopo:** módulos da `main` que o PRD v3 deixou para depois (letramento, quiz, banco de questões,
  avaliações, correção por QR, boletim, calendário, biblioteca, chat com IA, portal do responsável, aluno); o ciclo
  de vida do plano (versões, lixeira, favoritos, compartilhar, revisão, exportar: **SPEC-007**); a suíte de ponta a
  ponta de navegador (**SPEC-006**); "esqueci minha senha" (sem backend); ambiente publicado (§8).
- **Status:** Aprovada para implementação em 2026-12-15 (D-37..D-44 aceitas pelo Ton); a D-45 (saldo do professor) segue pendente e só bloqueia as T-08 e T-10.

---

## 1. Problema

O backend novo está completo para escola, turmas, equipe, assinatura e IA, mas não há tela nenhuma: `frontend/` e
`backoffice/` só têm o `vercel.json`. A `main` tinha um app maduro (React + Vite, 445 arquivos), mas falando com a
API antiga (`/v1`, outros contratos, outra autenticação, módulos que não existem mais). Sem frontend não há QA de
ponta a ponta nem demonstração para escola.

## 2. Perfis e o que cada um faz (PRD §2, regras do backend)

| Perfil | App | Faz |
|---|---|---|
| `TEACHER` | escola | Vê as próprias turmas e disciplinas; cria, gera com IA, edita e apaga os próprios planos; vê o próprio saldo de créditos de IA (o backend ainda só tem a carteira da escola: D-45) |
| `COORDINATOR` | escola | Tudo do professor sobre planos (vê os de todos, edita só os seus); turmas; convida professor; vê a carteira completa |
| `SCHOOL_ADMIN` | escola | Tudo do coordenador; dados da escola; anos letivos; apaga qualquer plano; vagas |
| `PLATFORM_ADMIN` | backoffice | Escolas, assinatura e cota de IA, equipe e convites de qualquer escola, carteira e créditos extras, catálogo |

Quem tem vínculo com mais de uma escola escolhe a escola ativa (SPEC-002 D-10).

## 3. Arquitetura (decisões em §10)

| ID | Regra |
|---|---|
| **AR-13** | Um projeto Vite em `frontend/` com dois builds: app da escola (`npm run build`) e backoffice (`npm run build:backoffice`, entrada `src/backoffice/main.jsx`), como na `main`. `backoffice/vercel.json` publica o segundo. Componentes, tokens e cliente da API são compartilhados. (D-38) |
| **AR-14** | Pilha da `main`: React 18, JavaScript (JSX), react-router, CSS puro por componente com os tokens de `src/styles/tokens.css` (da `main` só a paleta de cores, D-37). Nenhuma biblioteca de UI, estilo, estado ou ícone nova sem decisão do Ton. (D-37) |
| **AR-15** | Toda chamada passa por `src/api/client.js`: base `/api/v1` relativa (mesma origem), `Authorization: Bearer`, `X-School-Id` da escola ativa nas rotas `/schools/current/**` e `/ai/**`, envelope de erro da §4.1 da SPEC-001 traduzido em `ApiError {status, code, message, details, retryAfter}`. Um arquivo por domínio em `src/api/` (`auth`, `curriculum`, `schools`, `classGroups`, `members`, `plans`, `ai`, `backoffice`). |
| **AR-16** | Regra de tela que dá para testar sem DOM fica em `src/lib/*.js` com `*.test.js` ao lado (`node --test`, como na `main`). |
| **AR-17** | Mesma origem, sem CORS: em desenvolvimento o Vite encaminha `/api` para a API local; publicado, o rewrite do Vercel encaminha `/api/*` para a API. O cookie de refresh (`didax_refresh`, `Path=/api/v1/auth`, `SameSite=Lax`, `HttpOnly`) só funciona assim. (D-42) |

## 4. Regras de comportamento

| ID | Regra |
|---|---|
| **BR-54** | Sessão (SPEC-002): o token de acesso fica só em memória; ao abrir o app, ao recarregar e quando uma chamada volta 401, o cliente chama `POST /auth/refresh` (cookie) uma vez e repete a chamada; refresh recusado → tela de login com a rota de volta. Nada de token em `localStorage`. (D-40) |
| **BR-55** | Escola ativa: com um vínculo, entra direto; com vários, tela de escolha (`POST /auth/select-school`); a escolha fica em `localStorage` (só o ID) e é conferida contra os vínculos a cada login. Trocar de escola pelo menu limpa os dados em tela. (D-41) |
| **BR-56** | O menu e as ações aparecem pelo papel na escola ativa (tabela da §2), mas a permissão é sempre do backend: 403 vira o estado "sem permissão", nunca uma tela quebrada. |
| **BR-57** | Erros pela tabela da SPEC-001 §4.1, com a mensagem do backend quando ela existe: 422 marca os campos pelos `details`; 409 de versão oferece recarregar sem perder o texto digitado (copia para a área de transferência ou mantém num rascunho local); 402 de crédito mostra o saldo e, para admin e coordenador, o caminho para o extrato; 402 de assinatura explica que a escola está sem IA; 429 mostra o tempo do `Retry-After`; 502 e 503 mostram a mensagem do backend ("Seus créditos não foram debitados."). |
| **BR-58** | Toda ação de IA mostra o custo antes (tabela da D-29) e o saldo depois (`available` da resposta), sem nova chamada à carteira. |
| **BR-59** | Geração com progresso: `fetch` com `?stream=1` lendo o corpo como stream (o `EventSource` não faz POST com cabeçalho); cada `progress` marca a seção como pronta; `plan` abre o editor; `error` mostra a mensagem e o saldo intacto. Fechar a tela no meio cancela o pedido (o backend devolve a reserva). |
| **BR-60** | Toda geração e adaptação manda `Idempotency-Key` (UUID por intenção do usuário, reaproveitado em nova tentativa da mesma intenção): clique duplo ou rede instável não cobra duas vezes. |
| **BR-61** | Textos em português do Brasil, no vocabulário da escola ("turma", "habilidade BNCC", "bimestre", "créditos de IA"); nunca "workspace", "item", "token". |

## 5. Telas do app da escola

Tela equivalente da `main` entre parênteses, como referência de conteúdo e fluxo (o código é escrito do zero, D-37);
"nova" quando não havia equivalente.

| ID | Tela e rota | Conteúdo e regras | API |
|---|---|---|---|
| **FR-77** | Login `/entrar` (`LoginPage`) | E-mail ou usuário `nome.sobrenome` e senha; erro genérico de credencial; bloqueio por tentativas (429) com o tempo | `POST /auth/login` |
| **FR-78** | Aceitar convite `/convite/:token` (`InviteAcceptPage`) | Mostra escola, papel e usuário gerado; define a senha (regras da SPEC-002); entra logado. Convite usado, revogado ou vencido → estado próprio com o que fazer | `GET /auth/invites/{token}`, `POST …/accept` |
| **FR-79** | Escolher escola `/escolas` (nova) | Só com mais de um vínculo ativo; troca pelo menu do usuário | `POST /auth/select-school` |
| **FR-80** | Moldura (`AppShell`, `Sidebar`, `Topbar`) | Menu pelo papel; escola ativa e troca; usuário: trocar senha, sair; saldo de IA sempre visível (professor: disponível; admin e coord: link para o extrato) | `GET /auth/me`, `POST /auth/password`, `POST /auth/logout`, `GET /ai/wallet` |
| **FR-81** | Início `/` (`Home*Page`, reduzida) | Atalhos para gerar plano e para as turmas; planos recentes; saldo de IA. Sem os widgets da `main` que dependem de módulos fora do escopo. (D-44) | `GET /ai/lesson-plans?limit=5`, `GET /schools/current/class-groups` |
| **FR-82** | Turmas `/turmas` (`ClassesListPage`) | Professor: só as suas, com as suas disciplinas; admin e coord: todas, filtro por ano letivo, série e status | `GET /schools/current/class-groups` |
| **FR-83** | Turma `/turmas/:id` (`ClassDetailPage`, `ClassTeachers`) | Série, turno, ano; disciplinas com professor e aulas semanais; admin e coord criam e editam nome, turno e disciplinas; arquivar é só do admin (SPEC-003 AC-56); (só as da matriz da série, professor só `TEACHER` da escola); criar turma em modal com as disciplinas padrão marcadas | `GET/PATCH …/class-groups/{id}`, `PUT …/subjects`, `POST …/class-groups`, `GET /curriculum/grade-levels`, `…/{id}/subjects` |
| **FR-84** | Anos letivos `/escola/anos` (`RolloverPage`, simplificada) | Admin: lista, abre ano, ativa (um ativo), encerra | `GET/POST /schools/current/academic-years`, `…/activate`, `…/close` |
| **FR-85** | Equipe `/equipe` (`ManagementPage`, `BulkInviteModal`) | Membros com papel e status; vagas usadas/contratadas; convidar professor (admin e coord), reenviar e revogar convite, suspender, reativar e trocar entre coordenador e professor (admin; nunca o próprio vínculo nem outro admin, SPEC-002 FR-26); 402 de vagas ou de assinatura com a mensagem do backend | `GET /schools/current/members`, `PATCH …/members/{id}`, `GET/POST/DELETE …/invites`, `GET …/seats` |
| **FR-86** | Escola `/escola` (`SettingsPage`, parte) | Admin edita nome e CNPJ; mostra status da escola (espelho da assinatura) | `GET/PATCH /schools/current` |
| **FR-87** | Planos `/planos` (`PlansListPage`) | Do mais novo para o mais velho, 20 por página com "carregar mais" (cursor); filtros turma, disciplina, tipo, origem; autor (admin e coord); vazio com atalho para gerar | `GET /ai/lesson-plans` |
| **FR-88** | Novo plano com IA `/planos/novo` (`PlanSourcePicker`, `WizardModal`) | Turma e disciplina (só as do professor) → aula ou anual → do zero ou do livro → tema, habilidades BNCC (busca da FR-67, chips), duração, metodologia, idioma, objetos e objetivos; anual: bimestre/trimestre/semestre, período, aulas por semana; arquivos (livro PDF; referência PDF ou imagem; 12 MB, tipo conferido no servidor). Custo antes de confirmar. Aula: esclarecimento opcional (1 crédito, até 3 perguntas de múltipla escolha) e geração com as respostas. Progresso por seção (BR-59). Sem plano à mão (D-46) | `GET /ai/bncc-skills`, `POST /ai/lesson-plans/clarify`, `…/generate` |
| **FR-89** | Plano `/planos/:id` (`PlanEditorPage`, `AnnualPlanEditor`, `PlanEditorParts`) | Todas as seções do plano de aula (ou a divisão do anual) editáveis; salvar com `expectedVersion` (BR-57 no 409); habilidades removidas pela IA (`bnccRemoved`) avisadas; só o autor edita, o resto lê; apagar (autor, ou admin em qualquer plano) | `GET/PATCH/DELETE /ai/lesson-plans/{id}` |
| **FR-90** | Ações de IA no plano (menu do editor) | As 15 ações da `main` por seção (reescrita e inserção; no anual só reescrita, plano inteiro); instrução opcional; resumo da IA e saldo depois; 3 tentativas são invisíveis ao usuário (um débito) | `POST /ai/lesson-plans/{id}/ai/{action}` |
| **FR-91** | Adaptações (no editor) | TEA, TDAH, baixa alfabetização; só em plano de aula original; abre a adaptação criada (201) ou a existente (200, sem custo); lista das adaptações do plano | `POST/GET /ai/lesson-plans/{id}/adaptations` |
| **FR-92** | Créditos de IA `/creditos` (`AICreditsCard`, `TeacherCreditsCard`) | Admin e coord: período, cota do mês, restante, extras, reservado, extrato (50); professor só vê o disponível na moldura | `GET /ai/wallet` |

## 6. Telas do backoffice

| ID | Tela e rota | Conteúdo e regras | API |
|---|---|---|---|
| **FR-93** | Login (`LoginView`) | Mesmo login; quem não é platform admin vê "acesso restrito" | `POST /auth/login`, `GET /auth/me` |
| **FR-94** | Escolas `/` (`SchoolsPage`) | Busca sem acento, filtro por status; vagas usadas/contratadas, status e plano da assinatura, cota de IA | `GET /backoffice/schools` |
| **FR-95** | Nova escola (`NewSchoolPage`, `SchoolForm`, `InviteBox`) | Nome, CNPJ opcional, vagas, cota mensal de IA, diretor e coordenador opcionais; depois do cadastro, os links de convite para copiar e os convites que falharam (refazer pela equipe) | `POST /backoffice/schools` |
| **FR-96** | Escola: assinatura (`SchoolPage`) | Status (`ACTIVE`, `PAST_DUE`, `SUSPENDED`, `CANCELED`), vagas, cota mensal de IA; aviso de que reduzir a cota vale no mês seguinte | `GET/PATCH /backoffice/schools/{id}/subscription` |
| **FR-97** | Escola: equipe (`AddUserForm`) | Membros; convidar admin, coordenador ou professor (link para copiar); revogar convite; suspender e reativar | `GET/PATCH …/members`, `GET/POST/DELETE …/invites` |
| **FR-98** | Escola: IA (`SchoolCreditsTab`, `StatementPage`) | Carteira, extrato (100), custo do mês em US$ (e chamadas sem preço); conceder extras com motivo | `GET …/ai-wallet`, `POST …/ai-wallet/grants` |
| **FR-99** | Catálogo (nova) | Séries, disciplinas e matriz em leitura; edição (upsert) só se o Ton decidir que entra nesta spec (D-43) | `GET /curriculum/**`, `PUT /backoffice/curriculum/**` |

## 7. Critérios de aceite

| ID | Cenário | Esperado | Teste |
|---|---|---|---|
| **AC-81** | Professor entra pelo convite, define a senha e gera um plano de aula com progresso | Plano aberto no editor; saldo na moldura caiu 6 sem recarregar a página | manual + `lib` |
| **AC-82** | Recarregar a página logado; token de acesso vencido no meio do uso | Continua logado (refresh pelo cookie); a chamada que deu 401 é repetida uma vez | `lib` + manual |
| **AC-83** | Usuário com duas escolas | Escolhe uma; trocar pelo menu muda turmas, planos e saldo | manual |
| **AC-84** | Professor abre `/equipe`, `/escola` ou o plano de outro professor por URL | Estado "sem permissão" ou "não encontrado", sem tela quebrada | manual |
| **AC-85** | Gerar com saldo insuficiente; com assinatura suspensa | Mensagem de crédito com o saldo (e o caminho do extrato para admin e coord); mensagem de assinatura | manual |
| **AC-86** | Editar o plano em duas abas e salvar nas duas | A segunda recebe o aviso de versão e não perde o texto | manual |
| **AC-87** | Clique duplo em "Gerar" e rede que cai no meio | Um plano e um débito só (mesma `Idempotency-Key`); fechar no meio não cobra | manual (mock: `[mock:lento]`) |
| **AC-88** | Falhas da IA (`[mock:503]`, `[mock:invalido]`) | Mensagem do backend com "Seus créditos não foram debitados."; saldo igual | manual |
| **AC-89** | Backoffice cadastra escola com cota 600, convida e concede 100 extras | Links de convite copiáveis; extrato com o `GRANT` e o motivo; saldo da escola 700 | manual |
| **AC-90** | Todas as telas em 375, 768 e 1440 px | Sem rolagem horizontal indevida, texto cortado ou ação principal fora de alcance; tabelas no padrão móvel escolhido | manual (Playwright MCP) |
| **AC-91** | Navegação só por teclado no gerar plano e no editor | Foco visível, ordem lógica, modais fecham com Esc e devolvem o foco | manual |
| **AC-92 (falsificação)** | Esconder um item de menu do professor mas chamar a rota da API direto | O backend recusa (403/404); a tela mostra o estado de permissão | manual |

## 8. Fora desta spec, registrado

- **Ambiente publicado:** `render.yaml` ainda aponta para a API antiga (`/v1/healthz`, R2, banco legado) e o Vercel
  publica só a `main`. Publicar exige decidir o corte da `main` ou um ambiente de teste separado (API, front e um
  banco novo no Atlas, nunca o `didax` legado). Esta spec entrega o app rodando local contra a API local e o mock.
- **Teto de sessões** (SPEC-002, adiado pelo Ton): antes de publicar.

## 9. Requisitos não funcionais

| ID | Requisito |
|---|---|
| **NF-14** | Celular (375 px) é uso real para todos os perfis: ação principal visível sem rolar; tabelas largas viram lista de cards no celular (um padrão só, repetido); modais longos viram tela cheia. |
| **NF-15** | Acessibilidade: contraste WCAG AA, foco visível, rótulo em todo campo, alvos de 44 px, inputs com 16 px de fonte. |
| **NF-16** | Cor, raio, sombra, peso e fonte só pelos tokens; espaçamento em múltiplos de 4 px; nenhum hex novo no CSS. |
| **NF-17** | `npm test` (lógica em `lib/`) e `npm run lint` passam; cada tela entregue tem screenshot em 375, 768 e 1440 px conferido contra a vitrine de componentes (T-01) e contra as telas já entregues desta spec, para não nascer uma segunda linguagem visual. |
| **NF-18** | Nenhuma chamada real à Anthropic no desenvolvimento e no QA: o app roda contra `make run-jwt-mock` (SPEC-004 NF-11). |

## 10. Decisões

| ID | Decisão | Recomendação | Status |
|---|---|---|---|
| **D-37** | Portar o app da `main` ou reescrever | **Reescrever seguindo a paleta**: só as variáveis de cor do `tokens.css` da `main` vêm para o projeto; fonte, pesos, raios, sombras e medidas são tokens novos definidos na T-01 (ponto de partida: a escala do skill de design do Didax), trocáveis depois sem mexer nas telas; componentes, moldura, páginas e camada de dados são escritos do zero sobre os contratos novos. As telas da `main` ficam como referência de conteúdo e fluxo, não de código | Aceita 2026-12-15 ("só a paleta; se precisar, mudamos depois"; a recomendação era portar o visual) |
| **D-38** | Um projeto com dois builds ou dois projetos | Um projeto, dois builds (como a `main`): componentes e cliente únicos | Aceita 2026-12-15 |
| **D-39** | Rotas por papel (`/coordenador`, `/diretor`, como na `main`) ou árvore única | **Árvore única**, menu e ações pelo papel: o backend novo já recorta por papel, e um link de plano funciona para quem pode vê-lo | Aceita 2026-12-15 |
| **D-40** | Onde fica a sessão | Token de acesso em memória, refresh pelo cookie `HttpOnly` (já é o contrato da SPEC-002) | Aceita 2026-12-15 |
| **D-41** | Escola ativa com vários vínculos | Tela de escolha depois do login e troca pelo menu; só o ID em `localStorage` | Aceita 2026-12-15 |
| **D-42** | Como o front fala com a API | Mesma origem: proxy do Vite local e rewrite `/api/*` do Vercel publicado; sem CORS | Aceita 2026-12-15 |
| **D-43** | Edição do catálogo no backoffice | **Fora** (só leitura): o seed cobre o catálogo e a edição muda séries e matriz de todas as escolas; entra quando houver o caso | Aceita 2026-12-15 |
| **D-44** | Tela inicial | Reduzida ao que existe (atalhos, planos recentes, turmas, saldo); os painéis da `main` voltam com os módulos deles | Aceita 2026-12-15 |
| **D-45** | Saldo do professor. O Ton pediu que o professor veja **o saldo dele**; o backend da SPEC-004 só tem a carteira da escola (cota por professor ficou fora de escopo, e a `main` tinha: liberação pela coordenação, transferência entre professores, extra por professor, bloqueio ao esgotar). Opções: (A) cota por professor como a `main`, numa SPEC-008 de backend; (B) consumo do professor no mês, sem teto, com uma correção pequena da FR-59; (C) só o disponível da escola | **A**, numa SPEC-008 feita antes das telas de créditos (T-08 e T-10 desta spec); as outras tasks não dependem dela | Pendente |
| **D-46** | Plano escrito à mão (SPEC-004 FR-74). O Ton não quer a função: plano só nasce gerado pela IA. Efeito: sem crédito, com assinatura suspensa ou com a IA fora do ar, o professor não começa plano novo (edita os que já tem). O backend segue com o `POST /ai/lesson-plans` | **Fora do front**: sem botão nem modal de plano à mão; filtro de origem sem "Escrito à mão". Tirar a rota do backend fica para decisão do Ton | Aceita 2026-12-15 |
