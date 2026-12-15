# SPEC-002 — Identity e autenticação

- **Fonte:** [prd/prd.md](../../prd/prd.md) (PRD v3.0)
- **Requisitos do PRD cobertos:** RF-ID-01..RF-ID-05, RF-GW-01 (completa a parte que a SPEC-001 deixou), RF-GW-02, DO-05 (lado da identidade)
- **Depende de:** SPEC-001 (shared, gateway, config, cmd/api)
- **Escopo:** `backend/services/identity`, mudanças em `backend/gateway`, `backend/shared/errs`, `backend/shared/httpx`, `backend/config`, `backend/cmd/api`
- **Fora de escopo:** escolas, anos letivos e turmas (SPEC-003); recuperação de senha por e-mail; login de aluno; frontend (SPEC-005)
- **Stack:** a da SPEC-001, mais `golang.org/x/crypto/bcrypt`. JWT EdDSA escrito com `crypto/ed25519` da biblioteca padrão, sem biblioteca de JWT.
- **Status:** Implementada em 2026-12-15 (T-01..T-12). Rastreabilidade em [traceability.md](traceability.md). D-09..D-16 aceitas; perguntas da §11 respondidas.

Cada requisito tem um ID estável, como na SPEC-001. A rastreabilidade fica em `traceability.md`, gerado na última task.

---

## 1. O que muda em relação à SPEC-001

A SPEC-001 deixou o gateway com uma porta `Authenticator` e só a implementação por cabeçalhos `X-Dev-*`. Esta spec:

1. cria o `identity-service` (usuários, vínculos com escolas, sessões e convites);
2. troca a autenticação por token assinado (`AUTH_MODE=jwt`), mantendo `dev` só para `local`/`test` (BR-10);
3. faz o gateway exigir e conferir a **escola ativa** nas rotas que dependem dela (RF-GW-02);
4. cria o comando que gera o primeiro administrador da plataforma.

## 2. Glossário

| Termo | Definição |
|---|---|
| **Usuário** | Registro de `id_users`. Entra com o e-mail **ou** com o nome de usuário (`nome.sobrenome`). Um usuário pode estar em várias escolas. |
| **Nome de usuário** | Identificador de login no formato `nome.sobrenome`, gerado a partir do nome (FR-29). Único no sistema inteiro. |
| **Vínculo** | Registro de `id_memberships`: o usuário X tem o papel Y na escola Z, com status `INVITED`, `ACTIVE` ou `SUSPENDED`. |
| **Platform admin** | Usuário com `isPlatformAdmin: true`. Papel global do backoffice; **não** é papel de escola. |
| **Access token** | JWT EdDSA de vida curta, enviado em `Authorization: Bearer`. Diz quem é o usuário, não em qual escola ele está. |
| **Sessão** | Registro de `id_sessions` ligado a um refresh token opaco, que troca por um novo access token. |
| **Escola ativa** | Escola enviada no cabeçalho `X-School-Id` e conferida a cada request contra um vínculo `ACTIVE`. |
| **Convite** | Registro de `id_invites` com um token de uso único que ativa um vínculo `INVITED`. |

## 3. Arquitetura

```
backend/services/identity/
  module.go                      package identity: New(db, clock, cfg) *Module; Mount; Client(); Authenticator()
  api/client.go                  IdentityClient + DTOs (só stdlib e shared, AR-04)
  internal/domain/               usuário, vínculo, papéis, convite, sessão, regras de senha e e-mail
  internal/store/                Mongo (só id_*)
  internal/token/                assinatura e verificação JWT EdDSA, geração e hash de tokens opacos
  internal/app/                  casos de uso: login, refresh, logout, convites, membros, senha
  internal/httpapi/              rotas /api/v1/auth/* e /api/v1/schools/current/{members,invites}
```

| ID | Regra |
|---|---|
| **AR-07** | O gateway continua sem importar serviços (AR-03). O `identity` entrega ao `cmd/api` duas implementações das portas do gateway: `gateway.Authenticator` (token) e `gateway.MembershipVerifier` (escola ativa). |
| **AR-08** | Outros serviços só falam com o identity pelo `IdentityClient` (AR-01). Nenhum serviço lê `id_*`. |

## 4. Mudanças na infraestrutura da SPEC-001

### 4.1 Erros

| ID | Mudança |
|---|---|
| **BR-23** | Novo `errs.RateLimited` → HTTP 429, código `RATE_LIMITED`. A resposta leva `Retry-After` em segundos quando o erro informar o prazo. Entra na tabela da §4.1 da SPEC-001. |

### 4.2 Gateway: autenticação por token e escola ativa

```go
// Porta nova: o gateway pergunta, o identity responde.
type MembershipVerifier interface {
    ActiveRole(ctx context.Context, userID, schoolID string) (reqctx.Role, error) // errs.Forbidden se não houver vínculo ACTIVE
}
```

| ID | Regra |
|---|---|
| **BR-24** | Com `AUTH_MODE=jwt`, toda rota exceto as públicas (BR-25) exige `Authorization: Bearer <access token>` válido. Token ausente, mal formado, com assinatura errada, expirado, com `iss`/`aud` errados ou de usuário inativo → 401. |
| **BR-25** | Rotas públicas: `GET /api/v1/healthz`, `POST /api/v1/auth/login`, `POST /api/v1/auth/refresh`, `POST /api/v1/auth/logout`, `GET /api/v1/auth/invites/{token}` e `POST /api/v1/auth/invites/{token}/accept`. Substitui a BR-11 da SPEC-001, que só tinha o healthz. |
| **BR-26** (RF-GW-02) | Rotas `/api/v1/schools/current/**` e `/api/v1/ai/**` exigem `X-School-Id`. Ausente → 422 (`details: schoolId required`). Mal formado → 422. Sem vínculo `ACTIVE` do usuário com a escola → 403. Com vínculo, o gateway grava `ActiveSchoolID` e `Role` no `RequestContext`. |
| **BR-27** | Em qualquer outra rota, `X-School-Id`, se vier, é conferido do mesmo jeito (403 sem vínculo). Sem o cabeçalho, `ActiveSchoolID` e `Role` ficam vazios. |
| **BR-28** | Platform admin **não** tem acesso automático a escolas: sem vínculo, recebe 403 em `/schools/current/**` como qualquer usuário. O acesso global dele é só pelo `/api/v1/backoffice/**` (BR-12). |
| **BR-29** | O vínculo é conferido a cada request, não guardado no token. Suspender um vínculo vale no request seguinte, sem esperar o token expirar. |
| **BR-30** | `AUTH_MODE=dev` continua existindo só para `ENV=local|test` (BR-10). Nele, `X-Dev-Role` e `X-Dev-School-Id` dispensam a conferência da BR-26 (testes de outros serviços sem identity). |

### 4.3 Configuração (§6 da SPEC-001)

| Variável | Padrão | Uso |
|---|---|---|
| `AUTH_MODE` | `dev` | `dev` \| `jwt`. Com `ENV=production`, só `jwt` (BR-10). |
| `JWT_PRIVATE_KEY` | — | PEM PKCS#8 Ed25519 (`openssl genpkey -algorithm Ed25519`). Obrigatória com `jwt`, ou `JWT_PRIVATE_KEY_FILE`. |
| `JWT_PRIVATE_KEY_FILE` | — | Caminho do PEM. As duas juntas → erro de configuração. |
| `JWT_ISSUER` / `JWT_AUDIENCE` | `didax` / `didax-api` | Claims `iss` e `aud`. |
| `ACCESS_TOKEN_TTL` | `15m` | Validade do access token. |
| `REFRESH_TOKEN_TTL` | `168h` | Validade da sessão (7 dias). |
| `INVITE_TTL` | `336h` | Validade do convite (14 dias). |
| `BCRYPT_COST` | `12` | Custo do bcrypt (10 a 14). |
| `APP_BASE_URL` | — | Base dos links de convite (`{APP_BASE_URL}/convite/{token}`). Obrigatória e `https` com `ENV=production`. |

Local: `make jwt-key` gera `../data/jwt-ed25519.pem` (permissão 600, ignorado pelo git) se ainda não existir; `make run` o usa. O PEM pode vir com `\n` literal no lugar das quebras de linha.

## 5. Modelo de dados

| Collection | Campos | Índices |
|---|---|---|
| `id_users` | `_id, name, email, username, passwordHash (vazio até definir senha), isPlatformAdmin, isActive, failedLogins, lockedUntil, passwordChangedAt, lastLoginAt, createdAt, updatedAt` | `{email:1}` unique; `{username:1}` unique |
| `id_memberships` | `_id, userId, schoolId, role, status, invitedAt, invitedBy, activatedAt, suspendedAt, updatedAt` | `{userId:1, schoolId:1}` unique; `{schoolId:1, status:1, role:1}` |
| `id_sessions` | `_id, userId, tokenHash, createdAt, expiresAt, rotatedAt, revokedAt, replacedBy, userAgent` | `{tokenHash:1}` unique; `{userId:1}`; `{expiresAt:1}` TTL (o Mongo apaga sessões vencidas) |
| `id_invites` | `_id, schoolId, userId, membershipId, role, tokenHash, createdBy, createdAt, expiresAt, usedAt, revokedAt` | `{tokenHash:1}` unique; `{schoolId:1, createdAt:-1}`; `{membershipId:1}` |

Diferença em relação ao PRD §4: `id_sessions` e `id_invites` não estão no PRD (D-09).

## 6. Requisitos funcionais

### 6.1 Usuários e senhas (RF-ID-01)

| ID | Requisito |
|---|---|
| **FR-07** | E-mail normalizado (sem espaços nas pontas, minúsculas), com `@`, até 254 caracteres; único no sistema. |
| **FR-08** | Nome sem espaços nas pontas, de 2 a 120 caracteres. |
| **FR-09** | Senha de 8 a 72 bytes (limite do bcrypt); não pode ser igual ao e-mail. Guardada só como hash bcrypt. |
| **FR-10** | Usuário com `isActive: false` não faz login, não renova sessão e tem os access tokens recusados (BR-24). No login, **com a senha certa**, recebe 403 "Sua conta está desativada. Procure a escola." (quem vê já provou ser o dono da conta; como no sistema anterior). Com a senha errada, o 401 genérico do FR-12. |
| **FR-29** | Todo usuário ganha um nome de usuário na criação (convite, `GrantMembership`, `-create-platform-admin`), gerado do nome como no sistema anterior: primeiro nome + `.` + último sobrenome, minúsculo e sem acento; partículas (`da`, `de`, `do`, `das`, `dos`, `e`) e títulos abreviados (`Prof.`, `Dr.`, `Dra.`…) não contam. Ex.: "Ana Beatriz Souza Lima" → `ana.lima`; "Maria da Silva" → `maria.silva`; "Célia" → `celia`. Homônimo ganha sufixo numérico: `ana.silva2`, `ana.silva3`. Base com menos de 3 caracteres leva sufixo de dois dígitos (`li01`). Formato final: `[a-z0-9.]`, de 3 a 64 caracteres, nunca com `@`. |
| **FR-30** | O nome de usuário aparece na resposta do login, no `/auth/me` e na tela do convite (FR-23), para a pessoa saber o seu (pode ter sufixo). Não é editável nesta spec. |

### 6.2 Login, sessão e escola (RF-ID-03)

| ID | Requisito |
|---|---|
| **FR-11** | `POST /api/v1/auth/login` `{login, password}` → 200 `{token, expiresIn, user, memberships}`, com `expiresIn` = `ACCESS_TOKEN_TTL` em segundos. `login` com `@` busca pelo e-mail; sem `@`, pelo nome de usuário; os dois sem diferenciar maiúsculas. Resposta com `memberships` só dos vínculos `ACTIVE` (`{schoolId, role}`), e grava o refresh token no cookie (BR-33). |
| **FR-12** | Login (e-mail ou usuário) inexistente, senha errada ou usuário sem senha definida → 401 com a **mesma** mensagem ("Login ou senha incorretos.") e tempo de resposta equivalente (comparação bcrypt contra um hash fictício quando o usuário não existe). |
| **FR-13** | `POST /api/v1/auth/refresh` (cookie) → novo access token e novo refresh token; o anterior deixa de valer (rotação). |
| **FR-14** | Reuso de um refresh token já rotacionado, fora de uma janela de 10 segundos (requests paralelos do mesmo navegador), revoga **todas** as sessões do usuário e responde 401. |
| **FR-15** | `POST /api/v1/auth/logout` revoga a sessão do cookie e apaga o cookie. Sem cookie, 204 do mesmo jeito. |
| **FR-16** | `POST /api/v1/auth/select-school` `{schoolId}` → 200 `{schoolId, role}` se houver vínculo `ACTIVE`; senão 403. Não emite token novo: a escola vai no `X-School-Id` (D-10). |
| **FR-17** | `GET /api/v1/auth/me` → `{user, memberships}` do usuário do token. |
| **FR-18** | `POST /api/v1/auth/password` `{currentPassword, newPassword}` troca a senha, grava `passwordChangedAt` e revoga as outras sessões do usuário. |

### 6.3 Bloqueio por tentativas

| ID | Requisito |
|---|---|
| **FR-19** | 10 falhas seguidas de senha no mesmo usuário, somando as tentativas por e-mail e por nome de usuário, bloqueiam o login dele por 15 minutos: 429 `RATE_LIMITED` com `Retry-After`. Contagem guardada no usuário (sobrevive a reinício, ao contrário do sistema anterior). Login certo zera a contagem. |
| **FR-20** | Durante o bloqueio, nem a senha certa entra. O bloqueio não revela se a conta existe: login inexistente nunca bloqueia, e a resposta de senha errada é a mesma do FR-12. |

### 6.4 Convites e membros (RF-ID-02, RF-ID-04)

| ID | Requisito |
|---|---|
| **FR-21** | `POST /api/v1/schools/current/invites` `{email, name, role}`, por `SCHOOL_ADMIN` ou `COORDINATOR`, com `role` = `TEACHER` (D-16). Cria o usuário se o e-mail não existir (sem senha, com nome de usuário gerado), cria ou reaproveita o vínculo como `INVITED` e emite um convite. Resposta 201 `{inviteId, link, expiresAt, membership}`. O link é entregue fora do sistema (WhatsApp, e-mail, papel), como no sistema anterior. Outro papel → 403. |
| **FR-22** | Convidar quem já tem vínculo `ACTIVE` na escola → 409. Convidar de novo quem está `INVITED` revoga o convite anterior e emite outro. Vínculo `SUSPENDED` → 409 (reativar é pelo FR-26). |
| **FR-23** | `GET /api/v1/auth/invites/{token}` (público) → `{schoolId, role, email, username, name, needsPassword, expiresAt}`. Convite inexistente, expirado, usado ou revogado → 404 com a mesma mensagem. |
| **FR-24** | `POST /api/v1/auth/invites/{token}/accept`. Se o usuário ainda não tem senha: body `{password, name?}` define a senha, ativa o vínculo, marca o convite como usado e já devolve a resposta de login (FR-11). Se o usuário já tem senha: exige `Authorization: Bearer` do **mesmo** usuário (senão 403) e só ativa o vínculo. |
| **FR-25** | `GET /api/v1/schools/current/members` (`SCHOOL_ADMIN` e `COORDINATOR`) → vínculos da escola com nome, e-mail e nome de usuário, filtrável por `role` e `status`. `GET /api/v1/schools/current/invites` → convites pendentes: o `SCHOOL_ADMIN` vê todos; o `COORDINATOR`, só os de `TEACHER`. `DELETE /api/v1/schools/current/invites/{inviteId}` revoga, com o mesmo recorte (convite fora do recorte → 404). |
| **FR-26** | `PATCH /api/v1/schools/current/members/{userId}` `{role?, status?}` (`SCHOOL_ADMIN`): troca entre `COORDINATOR` e `TEACHER`, suspende (`SUSPENDED`) ou reativa (`ACTIVE`). Não altera o próprio vínculo nem vínculos `SCHOOL_ADMIN` (403). |
| **FR-27** | As rotas `/schools/current/**` desta seção usam a escola do `X-School-Id` (BR-26). Membro ou convite de outra escola → 404, nunca 403 (DO-05: não revelar que existe). |

### 6.5 Backoffice: membros das escolas

A escola é cadastrada pelo backoffice (SPEC-003). O platform admin cadastra o `SCHOOL_ADMIN` e o `COORDINATOR` de cada
escola por convite, e também pode convidar professores; por isso consegue repor um admin que saiu.

| ID | Requisito |
|---|---|
| **FR-31** | `POST /api/v1/backoffice/schools/{schoolId}/invites` `{email, name, role}`, só platform admin (BR-12), `role` ∈ {`SCHOOL_ADMIN`, `COORDINATOR`, `TEACHER`}. Mesmo comportamento do FR-21 e do FR-22 (cria usuário se preciso, gera o nome de usuário, emite o link). Papel desconhecido → 422. |
| **FR-32** | `GET /api/v1/backoffice/schools/{schoolId}/members` e `/invites`, `DELETE /api/v1/backoffice/schools/{schoolId}/invites/{inviteId}` e `PATCH /api/v1/backoffice/schools/{schoolId}/members/{userId}` `{role?, status?}`. O `PATCH` do backoffice pode alterar vínculos `SCHOOL_ADMIN` (suspender, reativar, trocar entre os três papéis), o que o FR-26 não permite ao admin da escola. |
| **FR-33** | Nesta spec o identity não confere se a escola existe: `schoolId` só precisa ser um ID bem formado. A SPEC-003 passa a recusar escola inexistente nessas rotas. |

### 6.6 Administrador da plataforma

| ID | Requisito |
|---|---|
| **FR-28** | `go run ./cmd/api -create-platform-admin -email <e-mail> -name <nome>` cria o usuário com `isPlatformAdmin: true` ou liga a flag num usuário existente. A senha vem só de uma variável de ambiente (padrão `PASSWORD_BACKOFFICE`, trocável por `-password-env`), nunca de argumento de linha de comando. Senha existente só é trocada com `-reset-password`. Nada é impresso além de "criado" ou "atualizado". |

### 6.7 `IdentityClient` (RF-ID-05)

| Método | Regra |
|---|---|
| `VerifyMembership(ctx, userID, schoolID)` | `Membership{Role, Status}`; sem vínculo → `errs.NotFound`. |
| `GetUsersByIDs(ctx, ids)` | `map[id]User{ID, Name, Email, Username, IsActive}`; até 500 IDs; sem `passwordHash`. |
| `InviteMember(ctx, schoolID, email, name, role, invitedBy)` | O mesmo do FR-31 (`SCHOOL_ADMIN`, `COORDINATOR` ou `TEACHER`). Para a SPEC-003, se o cadastro da escola no backoffice já trouxer o admin e o coordenador num único envio. |

### 6.8 Tokens e segredos

| ID | Regra |
|---|---|
| **BR-31** | Access token: JWT com cabeçalho `{"alg":"EdDSA","typ":"JWT"}` e claims `sub` (userId), `adm` (isPlatformAdmin), `iss`, `aud`, `iat`, `exp`, `jti`. Só `EdDSA` é aceito: `alg` diferente (inclusive `none`) → 401. Tolerância de relógio de 30 segundos. |
| **BR-32** | Refresh token e token de convite: 32 bytes aleatórios (`crypto/rand`) em base64url. No banco, só o SHA-256 do token. |
| **BR-33** | Cookie de refresh: `didax_refresh`, `HttpOnly`, `SameSite=Lax`, `Path=/api/v1/auth`, `Secure` em `ENV=production`, `Max-Age` = `REFRESH_TOKEN_TTL`. |
| **BR-34** | Senha, hash, token (access, refresh ou convite) e corpo de request do `/auth/**` nunca entram em log. E-mail só entra mascarado (`t***@escola.com`). Como o token de convite vai no caminho (`/auth/invites/{token}`), os logs de acesso, de pânico e de erro 500 registram a **rota casada** (`GET /api/v1/auth/invites/{token}`), nunca o caminho real; em rota não casada (404), o caminho vai com todo trecho de 32 caracteres ou mais trocado por `{redacted}`. Muda o campo `path` do log de acesso da SPEC-001 para `route`. |
| **BR-35** | `isPlatformAdmin` do token é conferido contra o banco a cada request do backoffice: tirar a flag vale no request seguinte. |

## 7. Critérios de aceite

| ID | Cenário | Esperado | Tipo |
|---|---|---|---|
| **AC-20** | Login com senha certa | 200, token válido, cookie com os atributos da BR-33, só vínculos `ACTIVE` na resposta | integração |
| **AC-21** | Login com e-mail inexistente e com senha errada | Mesma resposta 401 nos dois; a de e-mail inexistente passa por uma comparação bcrypt | integração |
| **AC-22** | 10 senhas erradas seguidas e a 11ª tentativa com a senha certa | 11ª → 429 com `Retry-After`; depois de 15 min (relógio de teste), a senha certa entra e a contagem zera | integração |
| **AC-23** | Refresh duas vezes com o mesmo token, a 2ª depois de 10 s | 1ª → 200 com cookie novo; 2ª → 401 e todas as sessões do usuário revogadas | integração |
| **AC-24** | Token com `alg: none`, `alg: HS256`, assinatura de outra chave, expirado, `aud` errado | 401 em todos | unidade |
| **AC-25** | Request a `/api/v1/schools/current/members` sem `X-School-Id`; com escola sem vínculo; com vínculo `SUSPENDED`; com vínculo `ACTIVE` | 422; 403; 403; 200 | integração |
| **AC-26** | Platform admin sem vínculo em `/schools/current/members` | 403 (BR-28) | integração |
| **AC-27** | Suspender um professor e repetir o request dele com o mesmo token | 403 no request seguinte (BR-29) | integração |
| **AC-28** | Convite completo para e-mail novo: criar, ver (`GET`), aceitar com senha | Vínculo `ACTIVE`, convite usado, resposta de login; o mesmo token de novo → 404 | integração |
| **AC-29** | Convite para quem já tem senha (de outra escola): aceitar sem token; com token de outro usuário; com o token dele | 403; 403; 200 e vínculo `ACTIVE` | integração |
| **AC-30** | `COORDINATOR` convida `TEACHER`; `SCHOOL_ADMIN` convida `TEACHER`; `COORDINATOR` tenta convidar `COORDINATOR`; `SCHOOL_ADMIN` tenta convidar `COORDINATOR`; `TEACHER` tenta convidar; `TEACHER` tenta listar membros; `COORDINATOR` tenta revogar convite de outro papel; `SCHOOL_ADMIN` tenta alterar a si mesmo | 201; 201; 403; 403; 403; 403; 404; 403 | integração |
| **AC-31** | `SCHOOL_ADMIN` da escola A lê ou altera membro da escola B passando o `userId` | 404 (FR-27) | integração |
| **AC-32** | Usuário com `isActive: false`: login com a senha certa; com a senha errada; token emitido antes de desativar | 403 com a mensagem do FR-10; 401 genérico; 401 | integração |
| **AC-33** | `-create-platform-admin` duas vezes com a mesma senha no ambiente | 1ª cria, 2ª só confirma; senha nunca aparece na saída nem nos logs; sem a variável → erro e nada criado | integração |
| **AC-34** | Logs de login, refresh, convite e troca de senha | Nenhum contém senha, hash, token ou e-mail completo (BR-34) | integração |
| **AC-35** | Boot com `ENV=production`, `AUTH_MODE=jwt` sem chave; com chave inválida; com `APP_BASE_URL` ausente | Processo sai com código 2 e mensagem citando a variável | unidade |
| **AC-36** | Tirar `isPlatformAdmin` de um usuário e repetir um request de backoffice com o token antigo | 403 (BR-35) | integração |
| **AC-37** | Login de `ana.lima` pelo usuário, pelo usuário em maiúsculas (`Ana.Lima`) e pelo e-mail em maiúsculas | 200 nos três, mesmo `user.id` e `username` na resposta | integração |
| **AC-38** | Convidar "Ana Beatriz Souza Lima", "Ana Lima" (outra escola), "Maria da Silva", "Prof. Célia" e "Li" | `ana.lima`, `ana.lima2`, `maria.silva`, `celia`, `li01`; o preview do convite mostra o usuário gerado | integração |
| **AC-39** | Platform admin convida um `SCHOOL_ADMIN`, um `COORDINATOR` e um `TEACHER` para uma escola; tenta convidar com papel `STUDENT`; um `SCHOOL_ADMIN` tenta usar a rota do backoffice; o platform admin suspende o `SCHOOL_ADMIN` | 201, 201, 201; 422; 403; 200, e o admin suspenso recebe 403 em `/schools/current/**` | integração |
| **AC-40 (falsificação)** | Token válido com o `sub` trocado à mão (assinatura original mantida) | 401 | unidade |

## 8. Requisitos não funcionais

| ID | Requisito |
|---|---|
| **NF-05** | Login com senha certa em até 500 ms p95 local com `BCRYPT_COST=12` (o custo do bcrypt domina). Medido como a NF-03. |
| **NF-06** | A conferência da escola ativa (BR-26) é uma consulta por índice (`{userId, schoolId}`), sem `COLLSCAN`. |
| **NF-07** | Cobertura ≥ 80% em `services/identity/internal/domain` e `internal/token`. |

## 9. Relação com o sistema anterior (`main`, `d0d46d2`)

| Ponto | Antes | Agora |
|---|---|---|
| Senha | bcrypt custo 10 | bcrypt custo 12 (configurável) |
| Access token | JWT EdDSA, 15 min | Igual |
| Refresh | 7 dias, cookie `HttpOnly`/`Lax` em `/v1/auth`, rotação com janela de 10 s | Igual, em `/api/v1/auth`; reuso fora da janela revoga todas as sessões |
| Bloqueio | 10 erros / 15 min **em memória** (zerava a cada deploy) | 10 erros / 15 min **no banco** |
| Convite | Link de uso único, 14 dias, entrega fora do sistema | Igual, ligado a um vínculo com papel |
| Login | E-mail **ou** usuário `nome.sobrenome` | Igual (pedido do Ton em 2026-12-15), com as mesmas regras de geração do usuário |
| Conta desativada com a senha certa | 403 "Sua conta está desativada. Procure a escola." | Igual |
| Backoffice | Operadores numa collection própria | `isPlatformAdmin` no próprio usuário (PRD §2) |

## 10. Decisões e desvios do PRD

| ID | Decisão | Motivo | Status |
|---|---|---|---|
| **D-09** | Collections `id_sessions` e `id_invites` além das do PRD. | Sem sessão, o PRD só permite token de vida longa (não dá para revogar) ou login a cada 15 minutos. Sem convite registrado, não há link de uso único nem revogação. | Aceita 2026-12-15 |
| **D-10** | `select-school` não emite token: a escola vai no cabeçalho `X-School-Id` e o vínculo é conferido a cada request. | Suspensão vale no request seguinte (BR-29); trocar de escola não exige novo token. Custo: uma consulta indexada por request. | Aceita 2026-12-15 |
| **D-11** | A escola é cadastrada só pelo backoffice, que cadastra o `SCHOOL_ADMIN` e o `COORDINATOR` por convite (FR-31, FR-32). `InviteMember` no `IdentityClient`, além dos 2 métodos do PRD; sem `GrantMembership`. O PRD §6 diz que `POST /api/v1/schools` dá o papel "ao criador": como quem cria é o platform admin, isso mistura os escopos (D-13) e fica substituído pelo convite. | Decisão do Ton em 2026-12-15 | Aceita 2026-12-15 |
| **D-12** | Bloqueio por tentativas guardado no usuário. | O sistema anterior zerava o contador a cada deploy. | Adotada |
| **D-13** | Platform admin sem acesso automático às escolas (BR-28). | O PRD separa os escopos (§2: backoffice global; papéis de escola por vínculo). Evita que um token de backoffice vazado abra os dados das escolas. | Adotada |
| **D-16** | Convites: o backoffice convida `SCHOOL_ADMIN`, `COORDINATOR` e `TEACHER` (FR-31); dentro da escola, `SCHOOL_ADMIN` e `COORDINATOR` convidam só `TEACHER` (FR-21). Desvio do PRD (RF-ID-04), em que o `SCHOOL_ADMIN` também convidava `COORDINATOR`: agora coordenador só vem do backoffice. | Decisão do Ton em 2026-12-15 | Aceita 2026-12-15 |
| **D-15** | Login por e-mail **ou** nome de usuário `nome.sobrenome` (FR-11, FR-29, FR-30), além do e-mail do PRD (RF-ID-01, RF-ID-03). | Pedido do Ton em 2026-12-15; mesmo comportamento do sistema anterior. | Aceita 2026-12-15 |
| **D-14** | JWT escrito à mão com `crypto/ed25519`, sem biblioteca. | Só `EdDSA`, só os claims da BR-31; menos superfície que uma biblioteca genérica (ataques de troca de `alg`). O sistema anterior fazia o mesmo. | Adotada |

## 11. Perguntas respondidas

| # | Pergunta | Resposta (2026-12-15) |
|---|---|---|
| 1 | "Esqueci minha senha": o PRD não prevê e não há serviço de e-mail. | **Fora desta spec.** Fica para uma spec futura (proposta: link de redefinição gerado pelo backoffice ou pela escola, no modelo do convite). |
| 2 | Escola sem `SCHOOL_ADMIN` se o único admin sair. | **Resolvida pela D-11:** o backoffice convida um novo admin (FR-31) e suspende o antigo (FR-32). |
| 3 | Quem convida dentro da escola. | **D-16:** `SCHOOL_ADMIN` e `COORDINATOR` convidam `TEACHER`; admin e coordenador só pelo backoffice. |
