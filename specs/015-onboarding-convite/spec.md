# SPEC-015 — Onboarding de escolas e convite de acesso

- **Contexto:** piloto com 10 escolas (~100 alunos cada). O onboarding é feito pela
  Didax, não pela escola.
- **Escopo desta spec:** backend (Go + MongoDB), CLI do operador Didax, tela de
  convite e ajuste da tela de login (React), E2E com API mockada.
- **Status:** Approved for implementation

Cada requisito tem um ID estável. A cobertura de testes está em
[traceability.md](traceability.md) e o estado da implementação em
[tasks.md](tasks.md).

---

## 1. Problema

Até aqui o único jeito de um usuário existir era o seed de demonstração
(`SeedDemoUsers`, três usuários fixos no tenant `sch_a`). Não havia:

- entidade escola, nem como suspender uma escola;
- criação de usuário sem senha definida pelo operador;
- login sem e-mail (aluno pequeno não tem e-mail; irmãos dividem o do responsável);
- matrícula que gerasse login: `AddStudent` grava o aluno na turma, mas não cria
  `identity.User`;
- forma de o próprio usuário definir a senha.

## 2. Glossário

| Termo | Definição |
|---|---|
| **Escola** | Tenant. `ID` no formato `sch_<slug>`. |
| **Operador** | Pessoa da Didax que roda a CLI `didax-admin`. Não é um papel do app. |
| **Login** | Identificador de acesso: e-mail **ou** usuário. |
| **Usuário (username)** | Identificador sem `@`, em minúsculas, `[a-z0-9._-]`, 3–64 caracteres. |
| **Convite** | Link de uso único que leva à tela de definir senha. |
| **Pendente** | Usuário criado pela importação que ainda não definiu senha. |

## 3. Fluxo

```
Operador                                  Aluno / professor
────────                                  ─────────────────
didax-admin school create
didax-admin import (CSV) ──► usuários pending + turmas + matrícula
        │
        └──► convites.csv (nome, login, link)
                   │  (canal de entrega fora do sistema: WhatsApp, papel, e-mail)
                   ▼
             /convite#token=…  ──► define a senha ──► /login?convite=ok ──► entra
```

## 4. Requisitos

### 4.1 Escola

| ID | Requisito |
|---|---|
| **SC-01** | Escola tem `ID` (`sch_` + `[a-z0-9_-]`, até 48 caracteres), nome obrigatório (até 120), status `active` ou `suspended`, datas de criação e alteração. |
| **SC-02** | O operador cria, lista, suspende e reativa escolas pela CLI. Criar com ID já existente é conflito. |
| **SC-03** | Usuário de escola `suspended` não entra (login) nem renova sessão (refresh). No login, **só depois de a senha conferir**, a resposta é 403 `school_suspended` ("O acesso da sua escola está desativado no momento. Procure a escola."); senha errada recebe a resposta genérica. |
| **SC-04** | Tenant sem registro de escola (dados anteriores a esta spec) continua funcionando. A suspensão só vale para escola cadastrada. |
| **SC-05** | Após a suspensão, o access token já emitido continua válido até expirar (máx. 15 min). Decisão consciente: evita uma leitura no banco a cada requisição. |

### 4.2 Usuário

| ID | Requisito |
|---|---|
| **US-01** | Usuário tem e-mail **ou** usuário; pelo menos um dos dois é obrigatório. Os dois são únicos no diretório inteiro quando presentes. |
| **US-02** | O usuário não pode conter `@`; o e-mail precisa conter `@`. Assim os dois espaços nunca colidem. |
| **US-03** | Status: `pending`, `active` ou `disabled`. Registro sem status (dados antigos) é tratado como `active`. |
| **US-04** | Só `active` entra e renova sessão. Login ou senha errados (inclusive de conta inexistente ou pendente) → 401 genérico, "Login ou senha incorretos.", que não revela se a conta existe. **Senha certa** de conta `disabled` → 403 `account_disabled` ("Sua conta está desativada. Procure a escola."): quem recebe já provou ser o dono da conta. A tela de login mostra o texto de cada código, nunca "Sua sessão expirou". |
| **US-05** | Usuário criado com senha (seed, testes) nasce `active`. Usuário criado pela importação nasce `pending`, sem senha. |
| **US-06** | O operador desativa e reativa um usuário pela CLI. |
| **US-07** | Política de senha: mínimo 8 caracteres, máximo 72 bytes (limite do bcrypt), não pode ser só espaço. |

### 4.3 Login

| ID | Requisito |
|---|---|
| **LG-01** | `POST /v1/auth/login` aceita `login` (e-mail ou usuário). O campo `email` continua aceito para compatibilidade. |
| **LG-02** | Login com `@` busca por e-mail; sem `@`, por usuário. Ambos sem diferenciar maiúsculas. |
| **LG-03** | A tela de login pede "E-mail ou usuário" e mostra um aviso de sucesso ao chegar com `?convite=ok`. |
| **LG-04** | Credenciais de demonstração (preenchimento e dica) aparecem só em build de desenvolvimento. |
| **LG-05** | Seed de usuários de demonstração não roda em produção (`ENV=production`), a menos que `AUTH_SEED_DEMO=true`. |

### 4.4 Convite

| ID | Requisito |
|---|---|
| **IV-01** | Token aleatório de 32 bytes, codificado em base64url. Só o hash SHA-256 é gravado. |
| **IV-02** | Validade padrão de 14 dias, configurável na CLI. |
| **IV-03** | Uso único. O consumo é atômico: duas requisições simultâneas com o mesmo token resultam em no máximo um sucesso. |
| **IV-04** | Emitir convite novo para um usuário revoga os convites anteriores ainda não usados. |
| **IV-05** | Convite de usuário `active` funciona como redefinição de senha. Usuário `disabled` não recebe convite. |
| **IV-06** | `POST /v1/auth/invites/inspect {token}` devolve nome, login, nome da escola e expiração. Token inválido, expirado, usado ou revogado → 404 com a mesma mensagem. |
| **IV-07** | `POST /v1/auth/invites/accept {token, password}` valida a senha (US-07), consome o convite e, numa escrita condicional que recusa usuário desativado e não toca nos outros campos, grava a senha e muda o usuário para `active`. Responde 204. Senha fora da política → 422 `validation_failed`, e o convite continua válido. |
| **IV-08** | Escola suspensa ou usuário desativado → o convite é recusado como inválido (404). |
| **IV-09** | O token vai no fragmento da URL (`/convite#token=…`): o navegador não o envia ao servidor nem o grava em log de acesso. As rotas de convite usam POST pelo mesmo motivo. |
| **IV-10** | As rotas de convite têm limite de taxa por IP (120 req/min), devolvendo 429. O limite é alto porque uma sala inteira pode ativar ao mesmo tempo atrás do mesmo NAT. Atrás de proxy, `TRUSTED_PROXIES` (CIDRs) faz o IP vir do `X-Forwarded-For`; sem essa configuração, o cabeçalho é ignorado. |
| **IV-11** | A tela `/convite` mostra o nome e o **login** do usuário (o aluno precisa saber o usuário gerado), pede senha e confirmação, valida no cliente (mínimo 8, iguais) e, no sucesso, redireciona para `/login?convite=ok` com o login preenchido. |
| **IV-12** | Convite inválido mostra a mensagem "Este convite é inválido, expirou ou já foi usado. Peça um novo link à escola." e nenhum formulário. |

### 4.5 Importação

| ID | Requisito |
|---|---|
| **IM-01** | Dois arquivos CSV por escola: `turmas.csv` e `usuarios.csv` (formato na §5). |
| **IM-02** | Delimitador detectado pelo cabeçalho (`;` ou `,`), para aceitar o CSV do Excel em português. BOM UTF-8 é ignorado. Arquivo que não é UTF-8 válido é recusado com instrução para salvar como "CSV UTF-8". |
| **IM-03** | Validação total antes de gravar: se qualquer linha tiver erro, nada é gravado e o relatório lista todos os erros com o número da linha. As regras de domínio de turma e matrícula (tamanho de nome e e-mail, e-mail repetido na turma) rodam numa simulação antes da primeira escrita. CSV malformado vira erro com linha, nunca falha interna. |
| **IM-04** | `--dry-run` executa a validação e mostra o que seria feito, sem gravar nada. |
| **IM-05** | Idempotente: rodar de novo o mesmo arquivo não duplica usuário, turma nem matrícula. A chave do usuário é o login; a da turma é `(escola, código)`, com ID determinístico. |
| **IM-06** | Professor, coordenador e administrador exigem e-mail ou usuário. Aluno sem nenhum dos dois ganha usuário gerado: `<nome>.<código da primeira turma>` em minúsculas, sem acento. |
| **IM-07** | Dois alunos na mesma importação que gerariam o mesmo usuário → erro pedindo a coluna `usuario`. Usuário gerado que já existe no diretório só é reaproveitado se for da mesma escola, mesmo papel e mesmo nome; senão, erro. |
| **IM-08** | Login repetido dentro do arquivo → erro. Login que já existe em **outra** escola ou com **outro** papel → erro. |
| **IM-09** | Toda turma precisa de um professor que esteja no arquivo (papel professor ou administrador) ou já exista no diretório da mesma escola com esse papel. |
| **IM-10** | Toda turma citada por um aluno precisa estar em `turmas.csv` ou já ter sido importada antes na escola (o código vira um ID determinístico). Turma criada pelo professor na tela não tem código e não é alcançável pela importação. |
| **IM-11** | Matrícula grava nos dois lados: o aluno entra em `Class.Students` (com o mesmo ID do usuário) e a turma entra em `User.ClassIDs`. O professor dono recebe a turma em `ClassIDs`. Coluna `turmas` preenchida para professor, coordenador ou administrador só adiciona a turma em `ClassIDs` (acesso), sem matrícula. |
| **IM-12** | Usuário novo nasce `pending` e recebe convite. Usuário existente pendente **sem convite válido** também recebe (é o que torna seguro reexecutar depois de falha). Quem tem convite válido só recebe outro com `--reissue-pending`. Coluna `email`/`usuario` nova para um cadastro existente é gravada; valor diferente do cadastrado é erro. |
| **IM-13** | O arquivo de saída é aberto antes de importar (se não der para gravá-lo, nada é importado) e fica com `0600` mesmo se já existia. É removido se a validação falhar. A saída é um CSV com `linha;papel;nome;login;situacao;link_convite;expira_em`, separado por `;` e com BOM (abre direto no Excel), gravado com permissão `0600`. `expira_em` vem no fuso da máquina do operador. Os links são credenciais: a CLI avisa isso no terminal. |
| **IM-14** | A escola precisa existir antes da importação. |

### 4.6 CLI do operador

| ID | Requisito |
|---|---|
| **CL-01** | Binário `backend/cmd/didax-admin`, conecta no Mongo por `MONGO_URI` / `MONGO_DB`, sem precisar de chave de IA nem chave JWT. |
| **CL-02** | Comandos: `school create\|list\|suspend\|activate`, `import`, `invite`, `user disable\|enable`. |
| **CL-03** | `import` e `invite` exigem `--base-url` (ou `APP_BASE_URL`) para montar o link. |
| **CL-04** | `invite --login X` emite um convite novo (IV-04) e imprime o link. |
| **CL-05** | Erro de uso devolve código de saída 2; erro de execução, 1. |

## 5. Formato dos arquivos

`turmas.csv`

| coluna | obrigatória | exemplo |
|---|---|---|
| `codigo` | sim | `5A` |
| `nome` | sim | `5º ano A` |
| `serie` | não | `5º ano` |
| `disciplina` | não | `Português` |
| `professor` | sim | `marcia@escola.com.br` ou `marcia.prof` |

`usuarios.csv`

| coluna | obrigatória | exemplo |
|---|---|---|
| `papel` | sim | `professor`, `coordenador`, `administrador`, `aluno` |
| `nome` | sim | `Ana Beatriz Souza` |
| `email` | condicional (IM-06) | `ana@familia.com` |
| `usuario` | condicional (IM-06) | `ana.souza` |
| `turmas` | aluno: sim | `5A` ou `5A\|5A-MAT` (separador `\|`) |

O cabeçalho é obrigatório; a ordem das colunas é livre; colunas desconhecidas são erro.

## 6. Fora do escopo (próximas fases)

- Tela de backoffice: entregue na [SPEC-016](../016-backoffice/spec.md), em cima do mesmo serviço.
- Cota de IA por escola gravada no banco (continua global, `AI_SCHOOL_QUOTA`).
- Log de auditoria das ações do operador: entregue na SPEC-016.
- Envio do convite por e-mail ou WhatsApp. O sistema gera o link; a entrega é manual.
- Revogar sessões ativas ao redefinir senha por convite.
- Professor adicionando aluno pela tela de turma continua sem criar login (fluxo
  existente, fora desta spec).
- Remover aluno ou turma pela importação (a importação só cria e atualiza).
