# DIDAX — Backoffice 2.0: decisões e andamento

**ID:** DIDAX-BACKOFFICE-003
**Data:** 21/12/2026
**Base:** [DIDAX-BACKOFFICE2.0](DIDAX-BACKOFFICE2.0.md) (PRD), [DIDAX-BACKOFFICE-002](DIDAX-BACKOFFICE-002-inventario.md) (inventário anterior)
**Branch:** `backoffice-2-0`

---

# 1. Decisões do Ton (21/12/2026)

| # | Pergunta | Decisão |
|---|---|---|
| T-1 | O que descartar | **Front novo, backend aproveitado.** `backoffice/` é refeito na navegação e nas telas do 2.0. No backend fica o que o motor de IA lê (`ai_routes`, `model_prices`, `fx_rates`) e o que já serve; o que falta é criado. |
| T-2 | Onde vive a Organização | **Só no backoffice.** Entidade comercial acima da escola. O app da escola não muda; a escola continua sendo o tenant. |
| T-3 | Créditos por professor | ~~Mantidos por ora.~~ **Revogado em 21/12/2026:** créditos retirados; cobrança por aluno e Letramento por pacote de correções. Ver [DIDAX-COM-002](DIDAX-COM-002-implementacao-cobranca-por-aluno.md). |
| T-4 | Execução | Por fases, sem parar; decisões registradas aqui; teste no final. |

# 2. Decisões de implementação (lacunas do PRD)

| # | Decisão | Por quê |
|---|---|---|
| D-01 | Do front antigo ficam só o cliente HTTP (`services/`), a sessão (`auth/`) e os hooks. Layout, navegação, componentes e módulos são novos. | A sessão e o cliente já passaram por QA (renovação, 401, 403). Não é tela. |
| D-02 | Permissões passam a ser **área + nível** (`organizacoes.ler`, `organizacoes.editar`…), conforme a matriz §3.2. O middleware `operatorCan` continua o mesmo. | Matriz do PRD distingue consulta de CRUD. |
| D-03 | Novo perfil **Admin Técnico** (`tecnico`). | §3.1. |
| D-04 | "Configurações globais: Técnico restrito" = edita só as chaves da categoria **técnica**; as gerais e comerciais ficam com o Super Admin. | §3.2 não define "restrito". |
| D-05 | Câmbio (`fx_rates`) fica em **financeiro.editar**; rotas e preços de modelo em **ia_provedores.editar**. | Câmbio converte custo em reais (finanças); modelo é técnico. |
| D-06 | Monitoramento: Super Admin, Operacional e Técnico consultam; Financeiro não. Analytics: todos consultam. | O PRD não põe as duas áreas na matriz. |
| D-07 | Organização: coleção `organizations`; o vínculo escola → organização fica em `organization_links` (um vínculo vigente por escola, histórico preservado). Na subida, toda escola sem vínculo ganha uma organização com o nome dela (status Active se a escola está ativa, Suspended se suspensa). | T-2; RF-002 regra 2 (toda escola pertence a uma organização). |
| D-08 | Transferência de escola entre organizações é uma operação própria: encerra o vínculo anterior (`ended_at`) e cria o novo; auditada. | RF-003. |
| D-09 | Suspender a organização suspende as escolas ativas dela (o bloqueio de acesso já existe por escola). Reativar reativa só as que a suspensão da organização suspendeu. Cancelar suspende as escolas e não apaga nada. | RF-002 regras 3 e 4. |
| D-10 | Contrato continua **por escola** (SPEC-024/026: versões, mensalidades, livro). A organização mostra os contratos das suas escolas. Os status do PRD são calculados: `vigente`→Active, `vigente` com fim passado→Expired, `encerrado`→Canceled, `substituido`/`renovado`→histórico; Draft/Pending = propostas em rascunho/enviadas. | Refazer o contrato quebraria mensalidades e créditos (T-3). |
| D-11 | Planos comerciais: coleção nova `commercial_plans`, versionada (mudar preço cria versão; contrato já feito não muda — RF-005 regra 8). O contrato passa a guardar `plan_id` e `licensed_students` (opcionais). | RF-005. |
| D-12 | Licenciamento: alunos licenciados (contrato) × cadastrados × ativos (com conta ativa); alerta quando cadastrados > licenciados. Sem bloqueio (a política comercial ainda não definiu). | RF-005 "configurável e definido pela política comercial". |
| D-13 | Financeiro: a "cobrança" do PRD é a mensalidade existente (`charges`) + livro (`entries`). Status: Pending, Paid, Overdue, Canceled; Refunded = pagamento estornado. MRR = soma da mensalidade dos contratos vigentes não vencidos; ARR = MRR×12; ticket médio = MRR / organizações pagantes; churn de receita do mês = MRR dos contratos encerrados no mês ÷ MRR do início do mês. | RF-006. Processamento automático fora do escopo. |
| D-14 | Consumo de IA: usa os totais diários existentes (`ai_usage`: escola, usuário, dia, funcionalidade, provedor, modelo, tokens, custo, erros). As visões por organização, escola, professor e provedor saem dele. O registro por chamada (`ai_call_log`) continua como está. | RF-007 já atendido no grão diário; não duplicar telemetria (LGPD). |
| D-15 | Política de uso de IA: coleção `ai_usage_policies` com limites mensais por **plano**, **funcionalidade** e **organização** (chamadas e/ou custo) e percentual de alerta. Nesta versão a política **alerta** (dashboard e tela de consumo); não bloqueia. Desligar funcionalidade continua sendo o módulo da escola. | Bloqueio no motor é mudança de produto; os créditos (T-3) já limitam. |
| D-16 | Health Score: calculado sob demanda com os pesos de `bo_settings` (padrão 35/30/20/15). Professores ativos = % dos professores com conta ativa que usaram IA nos últimos 30 dias; frequência = dias com uso em 30 ÷ 20 (teto 100); diversidade = funcionalidades distintas ÷ 6; evolução = uso 30 dias × 30 dias anteriores (igual = 50, dobro = 100, zero = 0). Escola com menos de 30 dias de cadastro fica "Em implantação", sem nota. Dimensão sem base (sem professor) sai e o peso é redistribuído. | RF-008. |
| D-17 | Suporte: coleção `support_tickets` com histórico (status, prioridade, responsável, observações internas) dentro do chamado. | RF-009. |
| D-18 | Monitoramento usa o que já existe (`ops/summary`, `ops/events`, `ai-quality`). Sem ferramenta externa por enquanto. | RF-010; nada de observabilidade externa ligado. |
| D-19 | Auditoria: além de operador e ação, filtro por período e recurso; detalhe passa a trazer antes → depois quando a ação altera campos. A coleção continua só de inclusão. | RF-011. |
| D-20 | Configurações globais e feature flags em `bo_settings` (chave, valor, categoria, versão). Flag por organização = lista de organizações liberadas. Nesta versão os flags são cadastro: o app da escola não lê nenhum (T-2). | RF-012. |
| D-21 | Exportação CSV feita no front a partir da listagem já filtrada e permitida; o backend não devolve nada que o perfil não possa consultar. | RNF-005, §9. |
| D-23 | Os cadastros novos (organizações, vínculos, planos, termos do contrato, chamados, configurações, flags, limites de IA) usam um repositório genérico (`ports.RecordStore`; Mongo `bo_<tipo>`, memória para testes). Leitura inteira e filtro no serviço. | São coleções de dezenas a centenas de registros, só do backoffice; evita um port + dois adapters por entidade. |
| D-24 | "Avaliações criadas", "questões geradas", "planos criados", "redações corrigidas" e "atividades adaptadas" do analytics contam as **operações de IA com sucesso** de cada funcionalidade no período, não os documentos salvos. | É o dado que já existe por escola e dia; contar documentos exigiria ler as coleções pedagógicas de todas as escolas. |
| D-25 | Margem estimada do dashboard = MRR − custo de IA dos últimos 30 dias, em reais. | RF-001 "receita menos custos considerados"; hoje o único custo variável medido é a IA. |
| D-26 | O dashboard fica 60 s em cache por combinação de filtros; alterar limite de IA ou configuração limpa o cache. | RF-001 "não consultar de forma indiscriminada a cada abertura". |
| D-27 | Os termos 2.0 do contrato (plano, versão do plano, alunos licenciados, desconto, condições) ficam em `contract_terms`, um por escola, com histórico. O valor cobrado continua sendo o da mensalidade da SPEC-024; o do plano aparece como referência. | D-10 e T-3: não mexer no contrato e nas mensalidades existentes. |
| D-22 | O PRD está cortado na §9 (relatórios). Relatórios implementados: organizações, escolas, usuários, contratos, cobranças, consumo de IA, auditoria. | Arquivo termina na linha 967. |

# 3. Andamento

## Fase 1 — Base
- [x] Matriz de permissões (área + nível) e perfil Técnico; rotas remapeadas; testes
- [x] Organizações: domínio, repositório (Mongo + memória), serviço, API, backfill
- [x] Transferência de escola; escolas listam a organização

## Fase 2 — Comercial e financeiro
- [x] Planos comerciais versionados (`/plans`; seed Core e Gestão do COM-001)
- [x] Termos com plano e alunos licenciados; licenciamento (`/contracts`, `/schools/{id}/terms`)
- [x] Indicadores financeiros (`/finance/overview`); cobranças continuam em `/billing`

## Fase 3 — IA
- [x] Visões de consumo (`/ai/consumption`)
- [x] Política de uso, limites e alertas (`/ai/policies`)

## Fase 4 — Analytics
- [x] Indicadores gerais e por escola (`/analytics`)
- [x] Health Score configurável com fatores

## Fase 5 — Suporte, monitoramento, auditoria, configurações
- [x] Chamados (`/tickets`)
- [x] Auditoria com período e recurso (`/audit?resource=&from=&to=&target=`)
- [x] Configurações globais e feature flags (`/settings`, `/feature-flags`)
- [x] Dashboard 2.0 (`/overview`)

## Fase 6 — Front novo
- [ ] Layout, navegação (§4), componentes
- [ ] Telas de todos os módulos
- [ ] Exportação CSV

## Fase 7 — Verificação
- [ ] `go test ./...`, `npm test`, `npm run build`
- [ ] QA no navegador
