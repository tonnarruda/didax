# TASKS — SPEC-002 Identity e autenticação

Deriva de [spec.md](spec.md). Cada task cita os IDs que implementa e termina com um comando de verificação. Uma task
só vira `[x]` quando esse comando passa; `[~]` = feito, verificação pendente.

`[ ]` não feito · `[~]` feito, verificação pendente · `[x]` concluído

Integração = `make test-integration` (Mongo local na porta 27028, banco descartável por teste).

Ordem: T-01 → T-02 → (T-03, T-04) → T-05 → T-06 → T-07 → T-08 → T-09 → T-10 → T-11 → T-12.

---

## Bloqueios

Nenhum. D-09..D-16 aceitas e perguntas da §11 respondidas em 2026-12-15.

## Fase 1 — Infraestrutura

- [x] **T-01 · `errs.RateLimited` e `Retry-After`.** Novo `Kind` → 429 `RATE_LIMITED`; `httpx.WriteError` escreve
  `Retry-After` quando o erro trouxer o prazo. Atualizar a tabela da §4.1 da SPEC-001.
  - **Refs:** BR-23
  - **Verificação:** `go test ./shared/errs/... ./shared/httpx/...` com o caso 429 na tabela
  - **Resultado (2026-12-15):** `go test -race` verde (`errs` 100%, `httpx` 97,2%); suíte completa com Mongo e `make lint`
    verdes. `errs.Error` ganhou `RetryAfter`; `NewRateLimited(msg, prazo)`; `httpx` envia `Retry-After` em segundos
    inteiros, **arredondado para cima e com mínimo de 1** (o cliente nunca tenta antes do fim do bloqueio), e só em erro
    de cliente (um 500 nunca anuncia prazo). Linha 429 acrescentada à tabela da §4.1 da SPEC-001. Mutações pegas:
    arredondamento para baixo; `RateLimited` fora da tabela.

- [x] **T-02 · Configuração.** `AUTH_MODE=jwt|dev`, chave Ed25519 por `JWT_PRIVATE_KEY` ou `JWT_PRIVATE_KEY_FILE` (as duas
  juntas → erro), `JWT_ISSUER`, `JWT_AUDIENCE`, `ACCESS_TOKEN_TTL`, `REFRESH_TOKEN_TTL`, `INVITE_TTL`, `BCRYPT_COST`
  (10 a 14), `APP_BASE_URL` (obrigatória em produção). `make run` gera a chave local em `../data/` se faltar (já
  ignorado pelo `.gitignore`). `.env.example` atualizado.
  - **Refs:** §4.3, BR-10, AC-35
  - **Verificação:** `go test ./config/...` com um caso por variável inválida e AC-35
  - **Resultado (2026-12-15):** `go test -race` verde (`config` 98,8%); suíte completa com Mongo e `make lint` verdes.
    `config.Auth` com chave, emissor, público, validades, custo do bcrypt e `APP_BASE_URL`. Chave: PEM PKCS#8 Ed25519 por
    `JWT_PRIVATE_KEY` (aceita `\n` literal, comum em painéis de variáveis) ou `JWT_PRIVATE_KEY_FILE`; as duas juntas, PEM
    sem BEGIN/END, PKCS#8 corrompido, chave ECDSA ou arquivo ausente → erro, **sem citar o conteúdo da chave** (teste
    confere). Limites: access 1m..1h, sessão e convite 1h..720h, bcrypt 10..14. `APP_BASE_URL`: obrigatória e https em
    produção, sem query nem fragmento, barra final removida. **AC-35** de ponta a ponta no `cmd/api` (sem chave, chave
    inválida, sem `APP_BASE_URL` → código 2 antes de conectar). **Trava provisória:** com `AUTH_MODE=jwt` válido, a API
    recusa subir com "SPEC-002 T-11" em vez de cair no autenticador por cabeçalhos; sai na T-11. `make jwt-key` gera
    `../data/jwt-ed25519.pem` (0600, fora do git) só se faltar; `make run` depende dele. Chave real gerada e aceita pelo
    `config`. Mutações pegas: chave não Ed25519 aceita; produção sem `APP_BASE_URL`.

## Fase 2 — Domínio e tokens

- [x] **T-03 · Domínio.** Usuário (FR-07..FR-10), geração do nome de usuário `nome.sobrenome` com partículas, títulos,
  acentos e sufixo de homônimo (FR-29), papéis de escola, vínculo e suas transições (`INVITED → ACTIVE`,
  `ACTIVE ↔ SUSPENDED`), convite (válido = não usado, não revogado, não expirado), regras do FR-26 (não alterar a si
  nem `SCHOOL_ADMIN`), máscara de e-mail para log (BR-34).
  - **Refs:** FR-07..FR-10, FR-22, FR-26, FR-29, BR-34, D-15
  - **Verificação:** `go test -cover ./services/identity/internal/domain/...` ≥ 80%
  - **Resultado (2026-12-15):** `go test -race` verde, cobertura 99,3%; `archtest` e `make lint` verdes. Arquivos:
    `user.go` (e-mail, nome, senha, login por e-mail ou usuário, máscara de e-mail), `username.go` (geração
    `nome.sobrenome` com as mesmas partículas, títulos, acentos e sufixos da `main`), `membership.go` (status e
    transições, `CanInvite` da D-16, visibilidade de convites, `CanChangeMember` do FR-26/FR-32, `PlanInvite` do FR-22),
    `session.go` (convite utilizável, veredito do refresh, bloqueio). AC-38 coberto no domínio (`ana.lima`,
    `ana.lima2`, `maria.silva`, `celia`, `li01`, `li02`). **Regras fixadas:** (1) refresh rotacionado reusado há menos
    de 10 s → 401 sem revogar (corrida de abas); 10 s ou mais → revoga todas as sessões; (2) a 10ª falha bloqueia por
    15 min e zera o contador; (3) senha conta o limite de 72 em bytes (o do bcrypt), o mínimo de 8 em caracteres, e
    não pode ser igual ao e-mail nem ao usuário. Mutações pegas: admin e coordenador convidando qualquer papel; janela
    de reuso incluindo os 10 s exatos; bloqueio sem zerar o contador; partícula no fim virando sobrenome. **Uma
    mutação sobreviveu:** sem a checagem de "próprio vínculo", o admin alterando a si continuava recusado pela regra
    de vínculo de admin (hoje uma cobre a outra). A checagem ficou (está no FR-26 e protege se as regras mudarem) e o
    teste passou a conferir qual regra recusou; refeita, a mutação é pega.

- [x] **T-04 · Tokens.** `internal/token`: assinar e verificar JWT EdDSA (BR-31), tolerância de 30 s, recusa de
  qualquer `alg` que não seja `EdDSA`; gerar token opaco e o SHA-256 (BR-32); hash e comparação bcrypt com custo
  configurável e comparação fictícia para usuário inexistente (FR-12).
  - **Refs:** BR-31, BR-32, FR-09, FR-12, D-14, AC-24, AC-40
  - **Verificação:** `go test -cover ./services/identity/internal/token/...` ≥ 80%, cobrindo AC-24 e AC-40
  - **Resultado (2026-12-15):** `go test -race` verde, cobertura 95,9%; `archtest` e `make lint` verdes. `jwt.go`: o
    verificador só aceita o cabeçalho exato `{"alg":"EdDSA","typ":"JWT"}` (barra `none`, `HS256`, `crit`, `kid`,
    reordenação), base64url estrito sem padding, assinatura de 64 bytes, claims conhecidos (desconhecido → recusa),
    `aud` como texto (lista → recusa), `exp` depois do `iat`, tolerância de 30 s; toda recusa tem a mesma mensagem.
    `secret.go`: tokens opacos de 256 bits em base64url (43 caracteres), só o SHA-256 no banco; bcrypt com o custo da
    configuração; usuário sem senha passa pela comparação fictícia, que usa o mesmo custo (FR-12, AC-21). AC-24 e
    AC-40 cobertos montando tokens à mão (HS256 com a chave pública, assinatura de outra chave, `sub` e `adm` trocados
    mantendo a assinatura). `golang.org/x/crypto` virou dependência direta (já vinha do driver, v0.55). Mutações
    pegas: cabeçalho não conferido; assinatura não conferida; `aud` não conferido; tolerância de 1 h.
  - **Correção (2026-12-15, durante a T-05):** o caso "base64 comum (+ e /)" do `TestMalformedTokens` era instável: trocava
    `-` por `+` no token, e quando a assinatura sorteada não tinha `-` o token ficava intacto e o teste falhava. Falha do
    teste, não do verificador. Trocado por um `+` posto direto na assinatura; passou 300 execuções seguidas.

## Fase 3 — Persistência e casos de uso

- [x] **T-05 · Store Mongo.** As 4 collections `id_*` e índices da §5 (inclusive o TTL de `id_sessions` e o único de
  `username`); busca do primeiro nome de usuário livre (FR-29); contador de
  falhas e bloqueio atômicos (`findOneAndUpdate`); rotação de sessão; vínculo por `(userId, schoolId)`.
  - **Refs:** §5, FR-19, FR-14, NF-06
  - **Verificação:** integração; `explain` da consulta de vínculo em `IXSCAN`
  - **Resultado (2026-12-15):** com Mongo, `go test -race` verde, cobertura 83,4%; sem Mongo, os 12 testes aparecem como
    `SKIP`; suíte completa e `make lint` verdes. Índices da §5, inclusive o TTL de `id_sessions` e os únicos de `email`
    e `username`. Operações atômicas sem transação (o Mongo local não é réplica): falha de login e bloqueio num único
    update com pipeline (`$cond`); rotação de sessão, aceite de convite, definição de senha no aceite e mudança de vínculo
    por compare-and-swap. Testes de concorrência: 15 falhas simultâneas → um bloqueio e 5 falhas depois; 8 rotações
    simultâneas → 1 vence; 10 aceites simultâneos → 1 define a senha. **NF-06:** `explain` confirma `IXSCAN` em
    `userId_1_schoolId_1` na conferência da escola ativa, que usa `hint` e só traz papel e status. Mutações pegas:
    bloqueio sem zerar o contador; rotação sem compare-and-swap; aceite sobrescrevendo senha; convite usado duas vezes;
    vínculo suspenso dando acesso.

- [x] **T-06 · Casos de uso de sessão.** Login por e-mail ou nome de usuário (FR-11), refresh com rotação e janela de 10 s, reuso → revoga todas, logout,
  `me`, `select-school`, troca de senha, bloqueio por tentativas.
  - **Refs:** FR-11..FR-20, FR-30, BR-35
  - **Verificação:** integração cobrindo AC-20..AC-23, AC-32 e AC-37, com relógio de teste
  - **Resultado (2026-12-15):** com Mongo, `go test -race` verde, cobertura 81,9%; suíte completa e `make lint` verdes.
    `internal/app`: `Login`, `Refresh`, `Logout`, `Me`, `SelectSchool`, `ChangePassword` e `Authenticate`. **Decisão:**
    `Authenticate` relê o usuário pelo `_id` a cada request, o que cobre FR-10 (desativado perde acesso na hora) e
    BR-35 (flag de platform admin vale na hora) numa leitura só, em vez de reler só no backoffice. Mensagens: 401
    "Login ou senha incorretos." para login inexistente, senha errada, conta sem senha e login fora do formato; 403
    "Sua conta está desativada. Procure a escola." só com a senha certa; 429 com `Retry-After`. Troca de senha: senha
    atual errada conta para o bloqueio; mantém a sessão do cookie e revoga as outras. Testes: AC-20, AC-21 (resposta
    **e tempo**: com bcrypt de custo 10, login inexistente não pode ser 3× mais rápido que senha errada; passou 10
    vezes seguidas), AC-22 (somando tentativas por e-mail e por usuário), AC-23 (corrida de abas não revoga; reuso
    depois de 10 s derruba inclusive a sessão mais nova), AC-32, AC-37, BR-35 e AC-34 nos casos de uso (logs sem senha,
    token ou e-mail completo; e-mail mascarado). Mutações pegas: login inexistente sem comparação fictícia (só o teste
    de tempo pega); corrida de abas tratada como ataque; token de desativado aceito; troca de senha derrubando a
    própria sessão.

- [x] **T-07 · Casos de uso de convites e membros.** Convidar (FR-21, FR-22), ver e aceitar convite (FR-23, FR-24),
  listar e alterar membros (FR-25, FR-26), escopo da escola (FR-27); as mesmas operações pelo backoffice, com
  `SCHOOL_ADMIN` e `COORDINATOR` (FR-31..FR-33).
  - **Refs:** FR-21..FR-27, FR-29..FR-33, D-11, D-16
  - **Verificação:** integração cobrindo AC-28..AC-31, AC-38 e AC-39
  - **Resultado (2026-12-15):** com Mongo, `go test -race` verde, cobertura do pacote `app` 81,7%; suíte completa e
    `make lint` verdes. `members.go`: `Invite`, `PreviewInvite`, `AcceptInvite`, `ListMembers`, `ListInvites`,
    `RevokeInvite`, `ChangeMember`. **Ordem do aceite:** valida a senha e calcula o hash antes de tocar o banco (senha
    fraca → 422 e o convite continua valendo), reivindica o convite com o compare-and-swap e só então grava a senha,
    ativa o vínculo e abre a sessão; 10 aceites simultâneos → 1 vence. **Regras fixadas:** convite para conta desativada
    → 409; convite para e-mail já cadastrado reaproveita o usuário (não muda a senha nem o nome); novo convite para quem
    está `INVITED` revoga o anterior e pode trocar o papel; revogar convite deixa o vínculo `INVITED`; quem já tem
    senha aceita só logado na própria conta e não recebe sessão nova; convite fora do recorte do ator ou de outra escola
    → 404; aceite pode corrigir o nome digitado por quem convidou. AC-28, AC-29, AC-30, AC-31, AC-38 e AC-39 cobertos
    nos casos de uso (o AC-39 com "admin de escola usando a rota do backoffice" fica para a T-09/T-10, que é do
    gateway). Mutações pegas: permissão de convite ignorada; revogar convite de outra escola; aceite de quem tem senha
    sem estar logado; convite anterior continuando a valer; aceite sem reivindicar o convite.

- [x] **T-08 · `IdentityClient` e módulo.** `api/client.go` (só stdlib e shared, AR-04); `module.go` com `Client()`,
  `Authenticator()` e `MembershipVerifier()` (AR-07).
  - **Refs:** RF-ID-05, §6.6, AR-07, AR-08, D-11
  - **Verificação:** `go test ./archtest/...` e integração do client
  - **Resultado (2026-12-15):** com Mongo, `go test -race` verde, cobertura do módulo 95,2%; `archtest`, suíte
    completa e `make lint` verdes. `api/client.go` importa só `context` e `time` (AR-04): `VerifyMembership`,
    `GetUsersByIDs` e `InviteMember` (regras do backoffice, D-11). `module.go` recebe uma `identity.Config` própria (o
    serviço não depende do pacote `config`; o `cmd/api` traduz na T-11) e entrega ao gateway o `BearerAuthenticator`
    (porta `gateway.Authenticator`, conferida em tempo de compilação) e o `Memberships` (porta da escola ativa, que o
    gateway ganha na T-09). **Sem chave configurada** (modo `dev`), o módulo gera uma chave efêmera e avisa no log; em
    produção a configuração exige a chave (T-02). Mutações pegas: client convidando sem as regras do backoffice;
    esquema do cabeçalho não conferido. **Esta sobreviveu na primeira versão do teste**, que usava "Basic" com um valor
    que nem é JWT e era recusado pela verificação do token; o teste passou a mandar um token **válido** com esquema
    `Basic` e `Token`, e a mutação refeita foi pega.

## Fase 4 — Gateway e HTTP

- [x] **T-09 · Gateway.** Rotas públicas da BR-25, porta `MembershipVerifier`, exigência de escola ativa (BR-26..BR-28),
  dispensa no modo `dev` (BR-30), conferência de `isPlatformAdmin` no banco no backoffice (BR-35). Testes da SPEC-001
  continuam verdes.
  - **Refs:** BR-24..BR-30, BR-35, AC-25..AC-27, AC-36
  - **Verificação:** `go test ./gateway/...` e integração
  - **Resultado (2026-12-15):** `go test -race` verde (gateway 98,5%); testes da SPEC-001 inalterados e verdes; suíte
    completa com Mongo e `make lint` verdes. **Rotas públicas sem lista fixa no gateway:** o `Router` ganhou
    `HandlePublic`, cada módulo declara as suas, e o gateway pergunta ao roteador se a rota casada é pública
    (`PublicRoutes()` expõe a lista para o teste da BR-25 na T-10). Em rota pública a credencial é opcional: válida
    identifica o usuário (necessário no aceite de quem já tem senha, FR-24), ausente ou inválida segue anônima. **Escola
    ativa:** com verificador, `X-School-Id` obrigatório em `/schools/current/**` e `/ai/**`, conferido em qualquer rota
    em que vier, e **escola e papel trazidos pelo autenticador são descartados** (só vale o vínculo conferido); sem
    verificador (modo dev), valem `X-Dev-School-Id`/`X-Dev-Role` (BR-30). AC-25, AC-26, AC-27 e AC-36 testados de ponta
    a ponta com o gateway real sobre o módulo identity real (tokens e vínculos no Mongo). BR-35 já vinha do
    `Authenticate` da T-06. Mutações pegas: papel do autenticador aceito sem conferir; rota pública exigindo credencial
    (até o healthz caiu); escola não exigida; `X-School-Id` nunca conferido.

- [x] **T-10 · HTTP do identity.** `/api/v1/auth/*`, `/api/v1/schools/current/{members,invites}`,
  `/api/v1/backoffice/schools/{schoolId}/{members,invites}`, cookie da BR-33,
  respostas de erro uniformes do FR-12 e do FR-23, sem segredo nos logs (BR-34).
  - **Refs:** FR-11..FR-27, BR-33, BR-34, AC-34
  - **Verificação:** unidade (serviço falso) e integração com o módulo montado
  - **Resultado (2026-12-15):** com Mongo, `go test -race` verde (módulo identity 90,9%); suíte completa e `make lint`
    verdes. 18 rotas: 6 públicas (BR-25, lista exata testada), 3 autenticadas, 5 da escola e 5 do backoffice. Os testes
    HTTP rodam num `httptest.Server` com cliente de cookies, de ponta a ponta. **Vazamento encontrado e corrigido antes
    de existir:** o token de convite vai no caminho e três logs (acesso, pânico, erro 500) gravavam `r.URL.Path`; agora
    gravam a rota casada (`httpx.LogRoute`), e em 404 o caminho vai com trechos de 32+ caracteres trocados por
    `{redacted}` (BR-34 estendida na spec; o campo `path` do log de acesso virou `route`). **Defeito de API encontrado por
    um teste instável:** `expiresIn` era calculado com o relógio real e oscilava entre 899 e 900; passou a ser a validade
    configurada (FR-11 ajustado); o teste passou 30 vezes seguidas. Testes: AC-20 com os atributos do cookie (BR-33, com
    e sem `Secure`), fluxo de sessão (me, refresh, troca de senha mantendo a sessão, logout limpando o cookie), AC-22 com
    `Retry-After`, convites e membros pela API (inclusive AC-39: admin de escola no backoffice → 403), AC-29 pela
    credencial opcional da rota pública e AC-34 com os logs de todo o fluxo (senhas, tokens de acesso, refresh e
    convite, e-mails). Mutações pegas: log de acesso com o caminho real; 404 sem esconder o token; cookie sem
    `HttpOnly`; aceite de convite exigindo login.

## Fase 5 — Composição e fechamento

- [x] **T-11 · `cmd/api`.** Monta o identity e passa `Authenticator`/`MembershipVerifier` ao gateway; `AUTH_MODE=jwt`;
  flag `-create-platform-admin` (FR-28).
  - **Refs:** FR-28, AC-33, AC-35, NF-05
  - **Verificação:** integração; manual com `make run` em `AUTH_MODE=jwt`: criar platform admin, fazer login, chamar
    `/auth/me`, renovar pelo cookie, sair; medir NF-05 (300 logins)
  - **Resultado (2026-12-15):** `go test -race` verde (`cmd/api` 73,3% com Mongo); suíte completa e `make lint` verdes.
    O `cmd/api` monta o identity com a `identity.Config` traduzida de `config.Auth` (cookie `Secure` em produção), cria os
    índices dos dois módulos e escolhe a autenticação: `jwt` → `BearerAuthenticator` + verificador de escola; `dev` →
    cabeçalhos `X-Dev-*`. **A trava provisória da T-02 saiu.** `-create-platform-admin` (`-email`, `-name`, `-password-env`,
    `-reset-password`): senha só pelo ambiente; sem a variável ou com senha fraca → código 2 e nada criado. `make run-jwt`
    novo. Testes: AC-33 (cria, depois só confirma; sem senha nem e-mail completo na saída), API em modo `jwt` com login
    real (Bearer no catálogo, `X-Dev-*` recusado, escola sem vínculo → 403) e `EnsurePlatformAdmin` (senha só muda com
    reset; usuário comum vira admin sem perder a senha). Mutações pegas: jwt sem verificador de escola; jwt caindo no
    autenticador por cabeçalhos; senha trocada sem `-reset-password`; admin criado sem senha no ambiente.
    **Verificação manual** (Mongo local, banco `didax`): `ops.didax` criado com `PASSWORD_BACKOFFICE` (lida do `.env` da
    raiz sem ser impressa); `make run-jwt` → 25 rotas, 6 públicas; login 200 com cookie `HttpOnly; SameSite=Lax;
    Path=/api/v1/auth; Max-Age=604799` e `expiresIn` 900; `me` e catálogo (17) com Bearer; `X-Dev-User-Id` → 401; refresh
    200; logout 204; refresh depois 401; log sem a senha, o token ou o e-mail; hash `$2a$12$`. **NF-05:** 300 logins com
    bcrypt 12, todos 200, p50 190 ms, **p95 202 ms** (limite 500 ms). **Lacuna encontrada:** cada login cria uma sessão e
    não há limite por usuário (o teste deixou 302); expiram em 7 dias pelo TTL, mas quem tem a senha pode criar milhares.

- [x] **T-12 · Rastreabilidade.** `traceability.md` com todo ID da spec; correções de spec ao fim deste arquivo.
  - **Refs:** todos
  - **Verificação:** script que confere que todo teste citado existe e que nenhum ID ficou de fora
  - **Resultado (2026-12-15):** [traceability.md](traceability.md) com todos os IDs da spec (AR-07..08, BR-23..35,
    FR-07..33, AC-20..40, NF-05..07, D-09..16), cobertura do PRD e lacunas. Script: os testes citados existem e nenhum ID
    ficou de fora. NF-07 medida (`domain` 99,3%, `token` 95,9%). Suíte completa com Mongo e `make lint` verdes.

## Correções de spec feitas durante a implementação

| Onde | Antes | Depois | Por quê |
|---|---|---|---|
| D-15, FR-11, FR-29, FR-30 | Login só por e-mail | E-mail **ou** usuário `nome.sobrenome`, gerado como na `main` | Pedido do Ton |
| D-11, D-16, FR-21, FR-31..FR-33 | `SCHOOL_ADMIN` convida coordenador e professor; `GrantMembership` no client | Backoffice convida admin, coordenador e professor; escola (admin e coordenador) convida só professor; só `InviteMember` | Decisões do Ton |
| FR-10 | Conta desativada → 401 genérico | 403 "Sua conta está desativada" só com a senha certa | Comportamento da `main` |
| FR-11 | `expiresIn` sem definição | Validade configurada (`ACCESS_TOKEN_TTL`) | Calculado pelo relógio, oscilava entre 899 e 900 |
| BR-34 | Só "não logar segredos" | Logs registram a rota casada; em 404, trechos de 32+ caracteres viram `{redacted}`; campo `path` → `route` | O token de convite vai no caminho e iria para três logs |
| FR-14 | Só o reuso fora da janela | Reuso dentro de 10 s → 401 sem revogar (corrida de abas) | Regra que faltava |
| FR-19 | Bloqueio por 15 min | A 10ª falha bloqueia e zera o contador | Regra que faltava |
| BR-25 | Lista fixa de rotas públicas | `Router.HandlePublic`: cada módulo declara as suas; credencial opcional em rota pública | A lista nunca descola das rotas; o aceite de quem tem senha precisa da credencial opcional |
| §4.3 | `JWT_PRIVATE_KEY` só com `jwt` | No modo dev sem chave, o módulo gera uma efêmera | Login local sem configurar chave |
