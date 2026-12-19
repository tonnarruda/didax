# DIDAX — Backoffice: inventário técnico e matriz de funcionalidades

**ID:** DIDAX-BACKOFFICE-002
**Data:** 18/12/2026
**Base:** [DIDAX-BACKOFFICE-001](DIDAX-BACKOFFICE-001.md), Fase 0 — Diagnóstico técnico
**Status:** em implementação

---

# 1. Situação encontrada

| Item | Antes | Agora |
|---|---|---|
| Frontend | JSX dentro de `frontend/src/backoffice` (≈15,7 mil linhas), build do app principal com `--mode backoffice` | Aplicação independente em `backoffice/` (React, TypeScript, Vite), sem código compartilhado com o produto |
| Autenticação | Conta de operador (`operators`), token próprio (audiência `didax-backoffice`), 30 min renovável, teto de 12 h, limite de tentativas no login | Igual (decisão 3). O token de escola continua recusado em todas as rotas |
| Autorização | Qualquer operador acessava tudo | Perfis aplicados **no backend**, rota a rota (§3.7) |
| Administradores | Só pela CLI `didax-admin`, sem perfil | Pela tela (Super Admin) e pela CLI, com perfil |
| Auditoria | Operador, ação, escola, alvo, detalhe | Mais **origem (IP)** e **resultado**; tentativas negadas também são registradas |
| Busca de usuários | Só por escola | Busca global paginada por nome, e-mail, escola, papel e situação |
| Catálogo de IA | Não exposto | Somente leitura: provedores, modelos, preços e modelo por funcionalidade |

# 2. Perfis e permissões (backend)

Fonte: `backend/internal/domain/operator/roles.go`. A tela só esconde menus; quem bloqueia é o middleware `operatorCan` (`backend/internal/httpapi/backoffice.go`), que responde 403 e grava `acesso.negado` na auditoria.

| Área (permissão) | Super Admin | Operacional | Financeiro |
|---|:-:|:-:|:-:|
| Dashboard (`dashboard`) | ✓ | ✓ | ✓ |
| Escolas, usuários, atividade (`operacao`) | ✓ | ✓ | |
| Contratos, mensalidades, propostas, planos e preços (`comercial`) | ✓ | | ✓ |
| Consumo e custos de IA, uso justo, aportes (`financeiro`) | ✓ | | ✓ |
| Configuração de IA: pesos, calibração, catálogo (`ia_config`) | ✓ | | |
| Saúde, erros, qualidade da IA (`suporte`) | ✓ | ✓ | |
| Administradores e auditoria (`administracao`) | ✓ | | |

Regras:
- Conta criada antes dos perfis (sem `role` no banco) vale como Super Admin, que era o acesso que já tinha. Para gravar de forma explícita: `didax-admin operator role --email … --role …`.
- Trocar o perfil vale na próxima requisição: o perfil é lido do cadastro a cada chamada, não do token.
- O sistema recusa desativar a própria conta e recusa remover ou rebaixar o último Super Admin ativo.

# 3. Inventário de APIs

Todas sob `/v1/backoffice`, exigindo token de operador.

## 3.1. Reutilizadas (já existiam)

| Grupo | Rotas | Permissão |
|---|---|---|
| Sessão | `POST auth/login`, `auth/refresh`, `auth/logout`, `GET auth/me` | — (`auth/me` agora devolve `role` e `permissions`) |
| Painel | `GET dashboard` | dashboard |
| Escolas | `GET/POST schools`, `GET/PATCH schools/{id}`, `POST …/suspend`, `…/activate`, `GET …/classes`, `…/history`, módulos, limite de professores, letramento | operacao |
| Usuários da escola | `GET/POST schools/{id}/users`, `POST users/{id}/invite`, `…/disable`, `…/enable` | operacao |
| Contrato e mensalidades | `GET/PUT/POST schools/{id}/contract` (com `?preview=1`), `…/end`, `…/renew`, pagamentos e estornos, descontos e estornos, `GET billing`, `GET …/credits/statement.csv` | comercial |
| Propostas e tabela de preços | `GET/PUT proposals/prices`, CRUD de `proposals`, situação, duplicar, PDF, aplicar | comercial |
| Créditos e custos de IA | `GET credits`, `credits/consumption`, `ai/spend`, aportes, conferência de saldo, créditos e extrato da escola | financeiro |
| Uso justo | `GET fair-use`, `fair-use.csv`, `PUT fair-use/threshold` | financeiro |
| Configuração de IA | `GET/POST credits/weights`, `GET credits/calibration` | ia_config |
| Suporte | `GET ops/summary`, `ops/events`, `ai-quality` | suporte |
| Auditoria | `GET audit` (agora com filtros `operator_id` e `action`) | administracao |

## 3.2. Criadas

| Rota | Permissão | Para quê |
|---|---|---|
| `GET operators` | administracao | Lista de administradores com perfil, situação e último acesso |
| `POST operators` | administracao | Cadastra administrador. A senha temporária volta uma única vez e não entra em log nem na auditoria |
| `PATCH operators/{id}/role` | administracao | Troca o perfil |
| `POST operators/{id}/disable` / `enable` | administracao | Desativa ou reativa, com efeito imediato |
| `GET users` | operacao | Busca global paginada (`q`, `school_id`, `role`, `status`, `page`, `page_size`), sem hash de senha |
| `GET fx-rates` / `POST fx-rates` | financeiro | Cadastro de câmbio (§3.6): cotação com início de vigência, histórico e auditoria (`cambio.cadastrar`) |
| `GET ai/catalog` | ia_config | Provedores (integrado ou só previsto, credencial configurada sim/não), tabela de preços por modelo com origem e data, modelo de cada funcionalidade |

## 3.3. Não criadas, de propósito

| Item do documento | Por que não | O que a tela mostra |
|---|---|---|
| Cadastro editável de provedores, modelos e preços versionados (§3.5) | Os preços estão no código (`backend/internal/domain/usage/pricing.go`) e o custo de cada chamada é gravado na hora. Levar a tabela para o banco muda o cálculo de custo de toda chamada de IA, que é a refatoração da DIDAX-RF-001. O §13 proíbe reescrever o backend nesta reconstrução | Catálogo somente leitura, com a origem e o aviso de que depende da RF-001 |
| Credenciais de provedor pela tela (§3.5) | A chave fica no secret do servidor (Render). Gravar chave no banco exigiria cofre e rotação, que não existem | Só o nome da variável e se está preenchida. O valor nunca sai da API |
| Regras da spec "Financeiro e Custos v1.1" | O documento não está no repositório | O que as APIs atuais de custo e receita já dão. A margem aparece sempre como **estimada** e nunca como lucro |

# 4. Decisões tomadas na implementação

0. **Câmbio editável, nada fixo no código** (pedido de 18/12/2026). O cadastro `fx_rates` é a fonte única:
   - cada cotação vale a partir do seu início de vigência e nunca é editada nem apagada;
   - a vigência não pode começar no passado;
   - o custo de IA em reais converte **cada dia** pela cotação em vigor naquele dia, então um mês já fechado não muda quando entra uma cotação nova;
   - a tabela de preços e as propostas novas usam a cotação vigente, e o campo de câmbio da tabela deixa de ser editável;
   - contrato já fechado guarda a cotação da época;
   - na primeira subida, o cadastro nasce com a cotação que estava na tabela de preços, vigente a partir daquele dia. Os dias anteriores continuam convertidos como antes (câmbio do contrato ou da tabela), para o passado não mudar.

1. **Build e deploy.** O app novo gera `backoffice/build`. A troca do deploy (`backoffice/vercel.json`) e a remoção do `frontend/src/backoffice` fazem parte da substituição (decisão 1). Para voltar atrás (§8, Fase 7), basta reverter o commit da troca.
2. **Dashboard para todos os perfis.** Os blocos financeiros só aparecem com a permissão `financeiro`, e os técnicos só com `suporte`.
3. **Paginação.** A busca de usuários pagina no servidor. As outras listagens (escolas, contratos, auditoria) ainda devolvem tudo de uma vez e paginam na tela. Isso basta no volume atual; paginar no servidor entra quando o volume pedir.
4. **Auditoria de acesso negado.** Toda tentativa barrada pelo perfil vira um registro `acesso.negado` com resultado `negado`, rota e IP (§9, fluxo 9).

# 5. Estado por módulo (18/12/2026)

| Módulo | Telas | Depende de API que não existe |
|---|---|---|
| Dashboard | Indicadores comercial, operação, financeiro e tecnologia, por perfil; data de atualização; links para os módulos | Filtro por período; escolas em piloto; novas escolas no período; professores e estudantes ativos separados |
| Escolas | Lista com busca e filtros; cadastro; detalhe com as 6 abas (dados gerais, usuários, contrato, consumo de IA, financeiro, histórico) | — |
| Usuários | Busca global paginada; detalhe; ativar e desativar; atividade da plataforma | Histórico por usuário; feed de eventos recentes |
| Comercial | Contratos (lista, detalhe, edição com prévia e vigência, renovação, encerramento, pagamentos, descontos, estornos); tabela de preços; propostas | Planos como cadastro próprio; CSV da lista de contratos |
| Inteligência Artificial | Provedores, modelos, preços e modelo por funcionalidade (só leitura); pesos de crédito e calibração (editáveis) | Edição de provedores, modelos e preços versionados (DIDAX-RF-001) |
| Financeiro e Custos | Visão geral; câmbio (cadastro com histórico); consumo; custos por funcionalidade; custos por escola com CSV e uso justo; rentabilidade (margem estimada, nunca "lucro") | Outros custos variáveis; série histórica de custo de IA |
| Administração | Administradores; matriz de permissões; auditoria com filtros e CSV; configurações (limite de uso justo) | Outras configurações gerais |
| Suporte | Saúde dos serviços; erros agrupados com ocorrências (dados sensíveis mascarados); integrações; falhas de IA | Busca por código de requisição; verificação ativa das integrações; lista de operações sem contabilização |

Telas que dependem de API inexistente mostram um aviso explicando o que falta. Nenhuma tela inventa dado.

**Verificação:**
- `go test ./...` e `go vet` limpos.
- Backoffice: `tsc` limpo, 84 testes, build ok.
- App das escolas: build ok, 440 testes.
- Rodada no navegador contra a API local com os três perfis:
  - as 26 telas carregam para o Super Admin;
  - Operacional e Financeiro veem só o próprio menu e recebem 403 da API fora dele;
  - o painel do Operacional chega sem valores financeiros.

# 6. Ambiente local

- API: `make run` no `backend/` com `MONGO_URI` local e a IA apontada para o mock (`go run ./cmd/mock-anthropic`; `ANTHROPIC_BASE_URL=http://127.0.0.1:9100`).
- Backoffice: `cd backoffice && npm install && npm run dev` → http://127.0.0.1:5174 (proxy `/v1` para a API na 8080; outra porta via `VITE_API_TARGET`). O backoffice antigo (`frontend/src/backoffice`, `backoffice.html`, build `--mode backoffice`) foi removido; o deploy (`backoffice/vercel.json`) passou a publicar o app novo.
- Testes: `npm test` e `npm run typecheck` no `backoffice/`; `go test ./...` no `backend/`.
