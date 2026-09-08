# Didax — análise de melhorias (produto, design e segurança)

Documento gerado a partir da leitura do repositório (backend Go, frontend React, specs e PRDs). Não é um backlog de implementação: é um diagnóstico priorizado, com evidência no código atual.

**Papel da análise:** fullstack staff, olhando o produto como plataforma escolar (professor, coordenador, aluno), não só como módulo de plano de aula.

**O que já está bem feito (não repetir como “melhoria”):** arquitetura hexagonal no backend; isolamento de tenant com 404 em vez de 403 (PM-06); gabarito omitido para o aluno (`stripAnswers`); JWT recusa `alg: none` / algoritmos diferentes de HS256; limite de corpo JSON (2 MiB); timeouts HTTP; recover de pânico; HTML de exportação escapado com `html.EscapeString`; tokens de design (`tokens.css`) e `:focus-visible`.

---

## 0. Como ler este documento

| Severidade | Significado |
|---|---|
| **P0** | Bloqueia produção ou expõe dados de menores / escolas. Tratar antes de qualquer demo pública real. |
| **P1** | Risco alto ou gap de produto que impede o valor prometido no PRD. |
| **P2** | Dívida importante; não explode no primeiro dia, mas vira incidente ou abandono de uso. |
| **P3** | Polimento. Fazer depois dos itens acima. |

A seção de **segurança** vem primeiro de propósito.

---

## 1. Segurança

O Didax trata plano de aula, notas, áudio de leitura de criança, scans de prova e e-mail de aluno. No Brasil isso é dado pessoal (LGPD) e, no caso de menores, dado de criança (ECA + LGPD art. 14). O modelo atual é um **protótipo autenticável**, não um sistema de identidade.

### 1.1 P0 — Autenticação de desenvolvimento vazando para o mundo real

**O problema.** `AUTH_MODE=dev` aceita qualquer ator nos cabeçalhos `X-Didax-User`, `X-Didax-Role`, `X-Didax-Tenant` e `X-Didax-Classes`, **sem verificação**. O frontend monta esses cabeçalhos a partir da URL e de variáveis `VITE_DEV_*`. Trocar `/` por `/coordenador` ou `/aluno` troca o papel.

Isso não é só “modo local”:

- `make run` **força** `AUTH_MODE=dev`.
- `scripts/demo-tunnel.sh` sobe a API em `AUTH_MODE=dev`, o Vite em `0.0.0.0` e um túnel ngrok público.

Qualquer pessoa com a URL do túnel escolhe o papel, o tenant e o user id. Vira professor, coordenador, aluno de outra turma ou admin implícito.

**O que fazer.**

1. Impedir boot com `AUTH_MODE=dev` se `ENV=production` (ou se existir `PORT` público / `NGROK`). Fail-closed.
2. Remover o seletor de área no rodapé da sidebar (`Área do coordenador` / `Área do aluno`) da build de produção. Papel vem da sessão, não da rota.
3. Substituir `VITE_DEV_*` por login real (e-mail + IdP escolar). Até lá, o front não deve enviar identidade forjável.
4. Túnel de demo só com JWT de curta duração e tenant de sandbox, nunca com DevAuth.

### 1.2 P0 — Não existe sessão; o JWT atual não fecha o buraco

O verificador HS256 escrito à mão é correto no recorte que cobre (`alg`, HMAC, `exp`/`nbf`). Falta o sistema em volta:

| Lacuna | Risco |
|---|---|
| Sem tela de login, refresh, logout nem revogação | Token roubado vale até expirar; se `exp` vier `0`, **nunca expira** (`if claims.Exp > 0`). |
| Papel, tenant e turmas vão no token | Quem assina o token é a fonte de autorização. Sem IdP, o cliente (ou o DevAuth) escolhe `role=coordenador`. |
| Sem `iss`, `aud`, `jti`, `iat` | Token de outro ambiente / outro produto é aceito se o segredo vazar ou for reutilizado. |
| HS256 com segredo compartilhado | Um único `JWT_SECRET` comprometido autentica todos os tenants. Preferir RS256/EdDSA com chave por ambiente e rotação. |
| Front não envia `Authorization: Bearer` | Mesmo com `AUTH_MODE=jwt`, o cliente atual só manda `X-Didax-*`. JWT e UI não se encontram. |

**O que fazer.** Serviço de identidade separado (ou Cognito/Auth0/Keycloak/Google Workspace for Education). Claims mínimas: `sub`, `tenant`, `role` **emitidas pelo IdP**, não pelo browser. Access token curto (15 min) + refresh rotativo. Recusar token sem `exp`. Papel de coordenador/admin só no diretório da escola, nunca na URL.

### 1.3 P0 — Dados de menores: áudio, prova digitalizada, e-mail

**Áudio de fluência.** Tentativas gravam voz da criança em disco local (`data/fluency-audio`), permissão `0644`, sem criptografia, sem TTL, sem isolamento de tenant no filesystem além do prefixo da key. STT e pontuação em produção ainda são `FakeSTT` / `FakeAI` — o dado sensível já está persistido mesmo assim.

**Scans de prova.** Importação aceita JPEG/PNG/WebP/PDF até 12 MiB, grava em `data/correction-scans` e envia o arquivo **inteiro** para a Anthropic. `Content-Disposition: inline` no download do anexo: um PDF/HTML camuflado pode executar no navegador do professor.

**E-mail de aluno.** `GET /v1/classes/{id}` devolve a lista completa com e-mail. Aluno matriculado passa em `CanView` e recebe o roster. Colega vê e-mail dos outros.

**O que fazer.**

- Tratar voz e scan como dado especial: storage objeto (S3) com SSE, bucket privado, URL pré-assinada de curta duração, never `inline` para conteúdo não confiável (`attachment` + `X-Content-Type-Options: nosniff`).
- Validar magic bytes, não só extensão/`Content-Type` declarado (`allowedScanType` hoje aceita `.jpg` mesmo com MIME errado).
- Sanitizar a `key` do blob: rejeitar `..` e path absoluto antes do `filepath.Join`.
- Não devolver e-mail a aluno; coordenador/professor só com necessidade. Mascarar na UI.
- Contrato com o provedor de IA (DPA), opt-in da escola, e redaction de nomes antes do prompt quando possível.
- Base legal LGPD + consentimento do responsável; política de retenção (ex.: áudio 90 dias, scan até fim do ano letivo); fluxo de exclusão (direito ao esquecimento).

### 1.4 P0 — Superfície pública e demo

- Vite: `host: '0.0.0.0'` + `allowedHosts: true` aceita qualquer Host header. Combinado com ngrok, é o produto inteiro na internet, em modo dev.
- Mongo do `docker-compose.yml`: porta `27017` publicada, **sem usuário/senha**. Qualquer processo na máquina (ou na rede, se o bind vazar) lê notas e planos.
- `/docs` e `/v1/openapi.yaml` ficam fora da autenticação. Em produção isso documenta o ataque. Restringir a ambiente interno ou exigir auth.
- Nenhum header de segurança (`Content-Security-Policy`, `X-Frame-Options`/`frame-ancestors`, `X-Content-Type-Options`, `Referrer-Policy`, `Permissions-Policy`, HSTS). Clickjacking da UI autenticada e MIME sniffing estão abertos.
- Sem rate limit nas rotas de IA (`/generate`, `/ai/{action}`, correção por scan). Um tenant (ou o DevAuth) estoura a fatura da Anthropic em minutos.

**O que fazer.** TLS na borda; Mongo só em rede interna com auth + TLS; CSP restritiva no front; rate limit por `sub`+tenant nas rotas caras; desligar Swagger em produção.

### 1.5 P1 — Autorização inconsistente entre módulos

O módulo de plano de aula tem matriz de permissão explícita (`Can` / `Authorize`). Os outros módulos repetem um subconjunto, com buracos:

- Coordenador não cria plano (correto), mas a UI de turmas/avaliações ainda depende de `readOnly` no front. Qualquer cliente HTTP que ignore a UI fala direto com a API — a API precisa ser a fonte da verdade em **todos** os writes.
- `ClassIDs` no token não é revalidado contra o cadastro. Um JWT (ou header dev) com `classes` extra amplia compartilhamento PM-02.
- Aluno lista frequência e roster da turma. Frequência de colegas é dado pessoal.
- Relatórios e biblioteca filtram por owner/tenant, mas não há auditoria de quem exportou o quê.
- Chat da IA Didax guarda threads **em memória** no processo (`map` + mutex). Sem isolamento durável, sem cota, sem histórico por escola — e qualquer restart apaga; em multi-instância as conversas se misturam por azar de sticky session.

**O que fazer.** Uma única função de autorização por recurso (turma, avaliação, material, correção, fluência), testada em tabela como a de plano. Revalidar matrícula no servidor a cada request de aluno. Persistência do chat com tenant+user. Audit log append-only (quem leu nota, quem exportou, quem aprovou plano).

### 1.6 P1 — IA: injeção de prompt, vazamento e produto “fake” no caminho real

- A instrução livre do professor (`Instruction`) e o texto do aluno (respostas, scans) entram no prompt. Não há delimitação rígida do tipo “trecho do usuário nunca é instrução”.
- Correção por scan manda gabarito + imagem. Um aluno malicioso (ou um scan adulterado) pode tentar desviar o modelo — o prompt tenta se defender, mas modelo não é sandbox.
- `POST /v1/ai/threads/current/messages` **não chama Claude**. Resposta é `fakeReply` por palavra-chave. O professor acredita que está falando com a mesma IA dos planos. Risco de produto e de compliance (promessa vs. fato).
- Fluência em produção pontua com similaridade lexical fake. Notas entram em relatórios como se fossem avaliação real.

**O que fazer.** Não ligar fluência/chat em produção até STT e modelo reais existirem, com disclaimer explícito. Isolar user content em blocos citação. Logar uso de IA sem gravar PII no slog (hoje `writeError` pode ecoar mensagem de domínio). Quota por escola.

### 1.7 P2 — Higiene de API e front

- `decodeJSON` devolve `err.Error()` do decoder ao cliente (`corpo da requisição inválido: ...`). Ajuda debug, vaza detalhe interno.
- `Content-Disposition: filename="`+out.Filename+`"` em materiais/avaliações: se o nome não for slugificado como no plano, cabeçalho HTTP se quebra.
- Front abre HTML de exportação com `document.write` em `window.open`. O HTML hoje é escapado no servidor; se um dia renderizar markdown bruto, vira XSS. Preferir blob URL + sandbox.
- Avatares Unsplash no sidebar: requisição a terceiro, tracking, e não são os usuários reais.
- Fonte Manrope via Google Fonts: vazamento de IP de professor/aluno para o Google (LGPD). Self-host.
- Sem CI no repositório: `gofmt`/`vet`/testes do front não travam merge. Regressão de auth entra silenciosa.
- Sem Dockerfile da API; compose só tem Mongo. Deploy vira snowflake.

### 1.8 Checklist mínimo para um ambiente “não-dev”

- [ ] `AUTH_MODE=jwt` obrigatório; DevAuth recusado
- [ ] JWT com `exp` curto, `iss`/`aud`, papel emitido pelo IdP
- [ ] Front envia só `Authorization`, nunca `X-Didax-*`
- [ ] Mongo autenticado, sem porta pública
- [ ] Headers de segurança + CSP
- [ ] `/docs` desligado
- [ ] Rate limit nas rotas de IA
- [ ] Blobs em object storage criptografado; download `attachment`
- [ ] E-mail de aluno oculto para papel `aluno`
- [ ] Registro de tratamento LGPD (bases legais, retenção, DPA Anthropic)
- [ ] Sem ngrok / `allowedHosts: true` em build de produção

---

## 2. Produto

O PRD da Home descreve um “centro de comando inteligente”. O repositório já cobre muitos módulos (planos, turmas, avaliações, banco, materiais, correções, fluência, relatórios, biblioteca, calendário, settings). O gap não é falta de tela: é **falta de um produto fechado** em identidade, confiança pedagógica e ciclo letivo.

### 2.1 P1 — Identidade e papéis são um easter egg, não um fluxo

Não há cadastro de escola, convite de professor, matrícula de aluno, SSO, nem “entrar / sair”. O usuário “é” quem a URL diz. Consequências:

- Demo impressiona; piloto com escola real não começa.
- Coordenador e professor não são pessoas distintas: são o mesmo browser em rotas diferentes.
- Aluno não tem responsável, série, ou vínculo institucional auditável.
- Configurações (`/v1/me/settings`) existem, mas sem conta não há preferência que sobreviva a outro dispositivo.

**Melhoria.** Primeiro epic de produto pós-protótipo: Escola → usuários → turmas → matrícula. Login. Sem isso, o resto é conteúdo de demo.

### 2.2 P1 — A promessa da IA está partida em três produtos

| Superfície | O que o usuário pensa | O que o código faz |
|---|---|---|
| Gerar plano / questões / material / correção de scan | Tuco / Claude | Claude de verdade (quando `AI_PROVIDER=claude`) |
| Chat “IA Didax” (`/ia-didax`) | O mesmo assistente | Resposta determinística em memória |
| Dica do Tuco na home | Inteligência do dia | Heurística de calendário |
| Fluência | Avaliação de leitura | Fake STT + score lexical |

Isso quebra confiança na primeira semana de uso real (“a IA da home é burra; a do plano é boa”). Além disso, **IA Didax não está no menu lateral** — a rota existe, o professor não encontra.

**Melhoria.** Um único assistente, com as mesmas ações (gerar plano, explicar habilidade BNCC, montar prova) e estado persistido. Ou esconder chat/fluência até estarem no mesmo provedor. Colocar o assistente no menu e na home com CTA único.

### 2.3 P1 — Ciclo pedagógico incompleto

O que já funciona bem: rascunho → gerar com BNCC → editar → coordenador aprova → exportar; prova com gabarito omitido ao aluno; correção objetiva; lixeira 30 dias.

O que o professor ainda não consegue fechar no dia a dia:

- **Cobertura BNCC no ano:** o catálogo existe; não há “o que a turma 9º A já cobriu neste bimestre”.
- **Handoff plano → prova/material** via `sessionStorage`. Fecha o browser, perde o semente. Deveria ser recurso de servidor (já existe ideia de handoff na API).
- **Notificações** são síntese (48h de calendário + contagem de correções), sem persistência, sem marcar como lida, sem push. O badge mente a persistência.
- **Relatórios** são um summary por turma, não um acompanhamento que o coordenador use em reunião (evolução, frequência × nota, alunos em risco com critério explícito).
- **Biblioteca** busca no que o professor já criou; não é acervo da escola com curadoria.
- **Aluno:** faz prova e fluência, vê notas. Não vê plano da aula de amanhã, material publicado, nem tarefa de casa. A home do aluno é um recorte pobre da do professor.
- **Coordenador:** aprova plano e vê tenant. Não tem fila de aprovação, prazo, comentário pedagógico, nem devolutiva obrigatória. A home do coordenador não opera a escola.

**Melhoria (ordem sugerida).** (1) Fila de aprovação com comentário. (2) Handoff persistido. (3) Home do aluno = “o que tenho para hoje”. (4) Relatório de cobertura BNCC. (5) Notificações de verdade.

### 2.4 P2 — Superfície de menu vs. trabalho do professor

O sidebar do professor tem 12 itens. O PRD pedia reduzir navegação. A home tem ações rápidas, mas o menu continua um ERP.

**Melhoria.** Menu curto: Início, Turmas, Criar (plano/prova/material), Biblioteca, Calendário. Banco de questões, fluência, relatórios e correções entram pelo contexto da turma (“esta turma → correções”). Coordenador: Início (fila), Planos pendentes, Relatórios, Escola.

### 2.5 P2 — Piloto escolar: o que falta para a primeira escola pagar

- Onboarding: primeira turma, primeiro plano gerado, primeira prova aplicada, primeiro aluno enviando. O endpoint `onboarding` existe só para plano.
- Exportação PDF/Word ainda fora de escopo — no Brasil o professor precisa imprimir. O HTML+print é um paliativo; o diálogo “Salvar como PDF” não é óbvio.
- Sem Google Classroom / Microsoft Teams / diário de classe. Didax compete com o lugar onde a lista de alunos já está.
- Sem acessibilidade declarada para aluno com deficiência (prova com tempo extra, leitura em voz alta além da fluência).
- `PlaceholderPage` ainda fala que “o backend hoje cobre o módulo Plano de Aula”. Mentira de produto se o usuário cair nela.

### 2.6 P3 — Qualidade percebida

- Título HTML fixo: “Didax — Home do Professor” em todas as rotas, inclusive aluno.
- Atalho ⌘K visível no Windows.
- Busca da topbar promete “planos, avaliações, materiais” também na área do aluno.
- Contador de notificações no mock (`notificacoes: 3`) vs. API real: duas fontes de verdade.

---

## 3. Design

Há identidade visual clara (navy `#101738`, violeta `#7560dd`, Manrope, cards 20px, sidebar 232px). O problema não é “ficar bonito”: é **sistema incompleto** e **produto desktop-only** para um professor que planeja no celular no ônibus.

### 3.1 P1 — Responsivo não é um produto mobile

Aos 900px a sidebar vira 76px de ícones sem label, sem tooltip, sem drawer, sem hamburger. Em telefone isso é um mistério. Home empilha a coluna do Tuco abaixo (bom), mas turmas, editor de plano e correções não foram desenhados para polegar.

**Melhoria.** Breakpoint mobile de verdade: nav inferior (Início, Turmas, Criar, Agenda) + hamburger para o resto. Sidebar só ≥1100px. Touch targets ≥44px (já quase, nos nav-items).

### 3.2 P1 — Três produtos visuais na mesma casca

Professor, coordenador e aluno compartilham Topbar + Sidebar + os mesmos componentes de lista. O aluno não precisa de busca ⌘K nem de “Novo plano” escondido por `readOnly`. O coordenador não precisa do mesmo empty state de “crie seu primeiro plano”.

**Melhoria.** Casca por papel: densidade e linguagem diferentes. Aluno = calendário do dia + tarefas, visual mais claro, menos chrome. Coordenador = fila e números, menos “Tuco fofo”. Professor = o design atual, que já conversa com o PRD.

O rodapé “trocar para área do aluno” é um controle de desenvolvimento. Em produção parece bug (“por que eu virei aluna?”). Tirar.

### 3.3 P2 — Design system existe nos tokens e some nas páginas

`tokens.css` é o começo certo. Na prática cada tela traz o próprio CSS (`HomePage.css`, `ModulePages.css`, `ClassesPages.css`, `PlanEditorPage.css`, dezenas de arquivos). Consequências: espaçamento que não bate, botões com três alturas, empty/loading/error só consistentes onde `PanelState` foi usado.

**Melhoria.** Congelar um kit pequeno e obrigatório: `PageHeader`, `Card`, `Table/List`, `PanelState`, `Button`, `Field`, `Modal`, `Empty`. Proibir CSS de página de copiar esses padrões. Documentar em Storybook ou no próprio `ui.jsx` (já há um embrião).

### 3.4 P2 — Acessibilidade e inclusão (escola pública)

- Sem skip link para o conteúdo.
- Sem `prefers-color-scheme` / alto contraste. Professor em sala com projetor precisa de tema claro estável; professor à noite no notebook precisa de tema escuro opcional — hoje só claro.
- Corpo em 14px: apertado para leitura prolongada e para professor 50+. Subir base para 16px no conteúdo.
- `aria-label` aparece em pontos (logo, busca, voltar); listas de planos/avaliações são pouco anunciadas para leitor de tela.
- Contraste de `--text-muted` (`#59617d` em branco) passa WCAG AA no texto normal; placeholders `#8b93ab` provavelmente falham. Verificar os três tons.
- Fonte via Google: além de privacidade, FOUT na primeira pintura. Self-host + `font-display: swap`.
- Reduced motion só em alguns componentes (`ui.css`, wizard, panel). Padronizar.

### 3.5 P2 — Hierarquia da Home vs. PRD

O PRD pede um centro de comando: continuar de onde parou, o que fazer hoje, criar em poucos cliques, Tuco, turmas. A implementação chega perto (greeting, ações rápidas, recentes, eventos, dica). Atrito visual:

- Dois “cérebros” (Tuco no rail + item de menu que não existe para o chat).
- Ações rápidas e o botão da topbar competem.
- Analytics da turma na home compete com “o que fazer agora”. Números são coordenador; professor quer a próxima aula.

**Melhoria.** Home do professor em três blocos só: (1) Hoje, (2) Continuar, (3) Criar. Relatórios saem da home e entram em Turmas. Tuco é um único personagem, sempre no mesmo canto.

### 3.6 P3 — Acabamento

- Favicon é o logo completo; em 16px some. Precisa de símbolo só com o “x”.
- Título da aba não muda com a rota.
- Avatares stock quebram a credibilidade (“essa não sou eu”). Iniciais em círculo da cor da marca, até haver upload.
- Wizard de plano é o artefato visual mais cuidado do repo; o editor longo depois dele cai em densidade de formulário. Nivelar o editor ao wizard (seções colapsáveis, preview da aula).
- Exportação HTML usa stack de sistema, não Manrope — o PDF “não parece Didax”.
- Sem empty illustration consistente; alguns empty states são só texto.

---

## 4. Ordem sugerida (90 dias)

Não fazer tudo. Sequência que destrava piloto com escola real:

| Sprint | Foco | Por quê |
|---|---|---|
| **1** | Identidade JWT + matar DevAuth em qualquer deploy + headers de segurança + Mongo autenticado | Sem isso, o resto é teatro |
| **2** | Papel pela sessão; tirar switcher da UI; esconder e-mail/roster do aluno; blobs com `attachment` + nosniff | P0 de dado de menor |
| **3** | Um assistente só (ou esconder chat/fluência fake); IA Didax no menu; quota/rate limit | Confiança e custo |
| **4** | Fila de aprovação do coordenador; handoff persistido; home do aluno “hoje” | Ciclo pedagógico fechável |
| **5** | Casca mobile mínima + menu curto do professor | Uso real fora do desktop |
| **6** | LGPD (registro, retenção, DPA, exclusão) + CI + imagem Docker | Contrato com a escola |

---

## 5. Fora de escopo desta análise

Não foram executados pentest, revisão de dependências (`go.mod` / npm), nem prova de conceito de ataque. Itens como path traversal no `LocalStorage`, token sem `exp` e impersonação por header foram lidos no código; não há exploit anexado de propósito.

Specs em `specs/` e PRDs em `prd/` continuam a fonte de requisitos. Onde este documento conflita com uma spec, a spec descreve a intenção; o código descreve o risco atual.
