# SPEC-024 — Backoffice: contrato, onboarding e créditos por professor

- **Contexto:** reestruturação do backoffice pedida pelo Ton a partir de
  [prd/backoffice.md](../../prd/backoffice.md) (v1.2, decisões P-01..P-09 de 15/12/2026), feita **sobre a
  `main`**. O backoffice da `main` já cobre a maior parte do PRD: cadastro de escola, pessoas, importação,
  convites, histórico e auditoria (SPEC-016); franquia, pacotes, extrato com PDF, liberação e transferência por
  professor, custo real em US$, uso justo e saldo na Anthropic (SPEC-018); propostas comerciais com PDF; limite
  de professores e módulos por escola (SPEC-022). Esta spec fecha o que falta: **contrato** (não existe como
  entidade), **franquia derivada do contrato** (200 créditos por professor por mês), **liberação automática**
  ao professor, **etapa do onboarding** e **painel de atenção** da operação.
- **Escopo:** contrato da escola a partir da proposta aceita; **billing** (cobranças por período do contrato, marcadas como pagas à mão, e situação financeira calculada); franquia = créditos
  por professor × professores contratados; liberação padrão automática e regra do professor que entra no meio
  do mês; saldo do professor que sai volta ao saldo a liberar; etapa do onboarding calculada; painel de atenção;
  exportação CSV do extrato; confirmação de que não há plano de aula manual.
- **Fora do escopo:** gateway de pagamento, boleto, Pix e nota fiscal; autocadastro de escola; envio de e-mail;
  papéis entre operadores e MFA (pendentes da SPEC-016); módulos novos (SPEC-022); mudança da unidade
  "crédito" (P-01); mudança no que a suspensão bloqueia (seção 6, D5).
- **Status:** Aprovada para implementação em 15/12/2026 (PA-01..PA-03 respondidas). Branch `backoffice-contrato`.
- **Substituído em parte pela [SPEC-026](../026-contrato-mensalidades/spec.md) (16/12/2026):** BL-01, BL-03, BL-04, BL-05 e CT-07 deixam de valer; "cobrança" vira "mensalidade" na interface.

## 1. Princípios

1. **Reaproveitar antes de criar.** O contrato nasce da proposta comercial que já existe (`domain/proposal`);
   as telas de créditos da escola (`AICreditsCard`, `TeacherCreditsCard`) e do backoffice (`SchoolCreditsTab`,
   extrato) continuam; esta spec muda regras e acrescenta campos, não reescreve telas que já atendem.
2. **O contrato manda nos números.** Vagas de professor, franquia mensal e módulos vêm do contrato vigente.
   Mudar à mão no backoffice continua possível, mas fica registrado como exceção ao contrato.
3. **Cobrança fora do sistema.** O backoffice registra o que foi vendido e se a escola está em dia; não emite
   cobrança.
4. **Sem esforço para a escola no piloto.** Professor ativo recebe créditos sem a coordenação precisar agir;
   a coordenação só mexe para dar mais a um e menos a outro.
5. **Nenhuma cobrança automática.** Passar da franquia nunca gera custo para a escola; só o operador libera
   pacote, com motivo.

## 2. Requisitos

### 2.1 Contrato (CT)

| ID | Requisito |
|---|---|
| **CT-01** | **Contrato** da escola: `proposal_id` (proposta de origem), `teachers` (vagas de professor), `credits_per_teacher` (padrão **200**, P-03), `modules` (nível vendido e Letramento), `price` e `price_mode` (`por_professor` \| `valor_fechado`, por `mes` \| `ano`), `starts_on`, `ends_on`, `notes`. Uma escola tem no máximo um contrato **vigente**; os anteriores ficam no histórico. |
| **CT-02** | **Criar contrato a partir da proposta:** na proposta com status `aceita`, ação "Aplicar a uma escola" (escola existente ou nova, ver ON-01). Copia os termos da proposta para o contrato; a proposta guarda a escola vinculada e não pode ser aplicada duas vezes. Proposta em outro status não aplica (409). |
| **CT-03** | **Efeitos do contrato na escola**, numa escrita só, com auditoria: `TeacherLimit = teachers`; `CreditsMonthly = teachers × credits_per_teacher` (CP-01); `Modules` = módulos do contrato. Hoje esses três campos são editados soltos na aba Contrato (SPEC-022); passam a ser derivados. |
| **CT-04** | **Exceção manual:** o operador ainda pode mudar `TeacherLimit`, `CreditsMonthly` e módulos pelas telas que já existem; a aba Contrato mostra "diferente do contrato" campo a campo. A mudança já fica na auditoria (BO-06); não se pede motivo à parte. |
| **CT-05** | **Editar o contrato vigente** (vagas, valor, vigência, observação) gera nova versão com autor e data; os efeitos de CT-03 valem conforme CP-02. Reduzir vagas abaixo dos professores ativos é permitido com aviso: bloqueia novos convites e reativações de professor (trava atual do `TeacherLimit`), sem desligar ninguém. |
| **CT-06** | **Situação financeira** calculada pelas cobranças (BL): `em_dia` (nenhuma cobrança vencida em aberto), `em_atraso` (alguma vencida e não paga), `sem_contrato`. `em_atraso` não bloqueia nada; aparece na lista de escolas e no painel (PO-01). Suspender continua sendo a ação existente (`suspend`/`activate`), decisão do operador. |
| **CT-07** | **Vigência:** contrato com `ends_on` passado aparece como "vencido"; nada é bloqueado automaticamente. Contratos que vencem em até 30 dias aparecem no painel. |
| **CT-08** | Escola sem contrato funciona como hoje (campos soltos); a aba mostra "sem contrato". Nenhuma escola existente precisa de migração. |

### 2.1b Billing (BL)

| ID | Requisito |
|---|---|
| **BL-01** | **Cobranças do contrato:** uma por mês de vigência, do mês de `starts_on` até o mês corrente (e nunca depois de `ends_on`), com valor = mensal do contrato (proposta `por_professor` ou `valor_fechado` por mês). Contrato `valor_fechado` por **ano**: uma cobrança a cada 12 meses, no valor anual. Geradas na leitura, idempotentes por contrato e período: nada fica para um job. |
| **BL-02** | **Vencimento:** dia `billing_day` (1 a 28, padrão 10) do mês da cobrança. |
| **BL-03** | **Pagar:** o operador marca a cobrança como paga, com data do pagamento e observação opcional (ex.: "boleto 123"); pode desfazer. Tudo na auditoria. |
| **BL-04** | **Situação da cobrança:** `paga`, `em_aberto` (antes do vencimento), `vencida` (depois do vencimento e não paga). |
| **BL-05** | **Editar o contrato** muda o valor só das cobranças ainda não geradas; as já geradas ficam como estão (o que foi cobrado não muda). |
| **BL-06** | **Visão de billing** no backoffice: na escola, a lista de cobranças com situação e ação de pagar; no painel, total a receber no mês, total recebido e total vencido. |
| **BL-07** | Sem gateway, boleto, Pix ou nota fiscal: a cobrança é emitida fora do sistema; o backoffice só registra. |

### 2.2 Créditos por professor (CP)

| ID | Requisito |
|---|---|
| **CP-01** | **Franquia do contrato:** `CreditsMonthly = teachers × credits_per_teacher` (12 vagas × 200 = 2.400). Mantém CR-03/CR-04: a franquia é da escola, renova no mês civil de Brasília e não acumula. |
| **CP-02** | **Quando vale a mudança:** aumento da franquia vale no mês corrente; redução vale no mês seguinte (P-04). Hoje CR-04 aplica as duas no mês corrente; esta spec muda a redução. Para o mês corrente, o operador usa pacote (CR-05). |
| **CP-03** | **Liberação padrão automática (P-09; muda CR-18, revista em 09/12/2026).** Todo professor ativo sem liberação definida pela coordenação recebe `credits_per_teacher` do contrato (sem contrato: 0, como hoje, e entra "aguardando"). A coordenação continua podendo mudar a liberação de cada um (CR-18) e transferir no mês (CR-19); a liberação feita por ela prevalece sobre o padrão. |
| **CP-04** | **Professor que entra no meio do mês** (aceita o convite ou é reativado) recebe, no momento da ativação, `min(credits_per_teacher, saldo a liberar livre)`, onde saldo livre = saldo a liberar (CR-18) − soma liberada aos ativos. Sem cálculo proporcional aos dias. Convidado que não aceitou não recebe. |
| **CP-05** | **Abaixo do padrão:** professor com liberação menor que o padrão do contrato aparece marcado no cartão de créditos da coordenação e da administração ("50 de 200 do padrão"), que pode completar transferindo de outro professor (CR-19) ou pedindo pacote ao Didax. |
| **CP-06** | **Professor desativado:** a liberação dele deixa de contar na soma liberada (o que não gastou volta ao saldo livre do mês). O uso já feito continua no extrato. |
| **CP-07** | Quem distribui: coordenação e administração (P-08; já é a regra de CR-18/CR-19). Professor vê só o próprio saldo (CR-12). |
| **CP-08** | A unidade mostrada continua "créditos" (P-01). |

### 2.3 Onboarding (ON)

| ID | Requisito |
|---|---|
| **ON-01** | **Nova escola a partir da proposta aceita:** a ação CT-02 com "escola nova" abre o cadastro de escola (BO-11) já com o contrato, e o primeiro usuário é a direção (BO-16), com link de convite copiável ao final. Meta: escola no ar em até 15 minutos. |
| **ON-02** | **Etapa do onboarding** calculada, nunca digitada: `aguardando_direcao` (nenhum admin ou coordenação aceitou convite) → `estrutura` (sem turma com disciplina e professor) → `aguardando_ia` (nenhum plano gerado com IA) → `em_uso`. Mostrada na lista de escolas e no topo da ficha, com há quantos dias está parada. |
| **ON-03** | A lista de escolas ganha filtros por etapa do onboarding, situação financeira (CT-06) e contrato (vigente, vencido, sem contrato). |

### 2.4 Extrato e custo (EX)

| ID | Requisito |
|---|---|
| **EX-01** | **Extrato em CSV** no backoffice (`/escolas/:id/extrato`), com os mesmos filtros e linhas da tela; separador `;`, UTF-8 com BOM. O PDF (CR-13) continua. |
| **EX-02** | **Resumo do mês** no topo do extrato: total usado, por professor (top 5) e por ação. Se o consumo por escola (CR-20) já traz isso, reaproveitar. |
| **EX-03** | **Margem da IA por escola no mês:** custo real (`ai_calls`, US$) convertido pelo câmbio do contrato contra o valor mensal do contrato (`price` normalizado para mês). Mostrado na aba IA da escola e no painel. |

### 2.5 Painel da operação (PO)

| ID | Requisito |
|---|---|
| **PO-01** | O painel `/inicio` ganha a lista "Precisa de atenção": onboarding parado há mais de 7 dias (ON-02); escola com mais de 80% da franquia usada antes do dia 20; contrato vencido ou vencendo em 30 dias (CT-07); situação `em_atraso` (CT-06); escola com margem de IA negativa no mês (EX-03). Cada item leva à ficha da escola. |

### 2.6 Plano de aula (PL)

| ID | Requisito |
|---|---|
| **PL-01** | **Não existe plano de aula manual** (P-06): todo plano nasce da IA. Os tipos que existem continuam (por aula; anual com divisão em bimestre, trimestre ou semestre; sequência). Se a `main` tiver criação de plano em branco ou rota de plano sem IA, sai. |

## 3. Dados novos

| Coleção / campo | Conteúdo |
|---|---|
| `contracts` | `_id (ctr_…), school_id, proposal_id, version, status (vigente\|substituido), teachers, credits_per_teacher, modules, price, price_mode, period (mes\|ano), fx_brl_usd, starts_on, ends_on, notes, created_by, created_at`. Índice `{school_id:1, status:1}` único parcial em `vigente`. |
| `proposals.school_id` | Escola em que a proposta foi aplicada (CT-02). |
| `contract_charges` | `_id (contrato + período), school_id, contract_id, period (AAAA-MM), amount_cents, due_on, paid_on, paid_note, paid_by, created_at` (BL-01..BL-03). |
| `proposals.contract_id` | Contrato criado pela proposta: impede aplicar duas vezes (CT-02). |
| `schools.teacher_credits` | Liberação padrão por professor, vinda do contrato (CP-03). Campo novo de propósito: o antigo `credits_per_teacher` da escola segue ignorado (CR-03). |
| `schools.credits_monthly_next`, `schools.credits_next_period` | Redução de franquia agendada para o mês seguinte (CP-02). |
| Liberação por professor | Sem campo novo: o padrão só preenche quem não tem liberação, então a da coordenação nunca é sobrescrita (CP-03). |
| Etapa do onboarding | Calculada na leitura; nada gravado. |

## 4. Fluxo

1. Operação cria a proposta, envia e marca como `aceita` (já existe).
2. Na proposta aceita: "Aplicar a uma escola" → escola nova (ON-01) ou existente (CT-02).
3. Contrato vigente grava vagas, franquia (200 × vagas) e módulos na escola (CT-03).
4. Direção aceita o convite; professores entram e cada um recebe 200 automaticamente (CP-03, CP-04).
5. Coordenação ajusta liberações e transfere se quiser (CR-18, CR-19).
6. Passou da franquia: a IA para (modo `ativo`) até o mês virar ou o operador liberar pacote (CR-05, CR-08).
7. Fim do mês: operação confere o painel (PO-01), o extrato (EX-01, EX-02) e a margem (EX-03).

## 5. Testes

| ID | Cenário | Esperado |
|---|---|---|
| **T-01** | Aplicar proposta aceita de 12 professores × 200 a uma escola nova | Escola com `TeacherLimit` 12, `CreditsMonthly` 2.400, módulos da proposta; contrato vigente v1; proposta com `school_id`; link de convite da direção |
| **T-02** | Aplicar a mesma proposta de novo; aplicar proposta `enviada` | 409 nos dois casos |
| **T-03** | Editar contrato de 12 para 10 vagas no meio do mês | Franquia continua 2.400 no mês; 2.000 no mês seguinte; convites de professor recusados enquanto ativos > 10 |
| **T-04** | Editar contrato de 10 para 12 vagas | Franquia sobe no mês corrente |
| **T-05** | Escola com contrato; 11 professores ativos; o 12º aceita no dia 20 | O 12º começa com 200 sem ação da coordenação |
| **T-06** | Professor com 150 gastos é desativado; substituto aceita o convite | Substituto recebe `min(200, saldo livre)`; aviso de "começou com menos" no cartão da coordenação |
| **T-07** | Coordenação libera 300 a um professor; mês vira | Ele continua com 300 (liberação da coordenação prevalece sobre o padrão) |
| **T-08** | Operador muda `CreditsMonthly` à mão | Aba Contrato mostra "diferente do contrato" na franquia |
| **T-09** | Contrato com `starts_on` há 2 meses e `billing_day` 10, nenhuma paga | 3 cobranças; as 2 antigas `vencida`; escola `em_atraso` na lista e no painel; nada bloqueia no app |
| **T-09b** | Marcar as vencidas como pagas | Escola `em_dia`; desfazer volta a `em_atraso`; auditoria registra |
| **T-09c** | Contrato `valor_fechado` anual | Uma cobrança no valor anual por ciclo de 12 meses |
| **T-10** | Etapa do onboarding em cada passo (direção aceita, turma criada, primeiro plano) | Etapa avança sozinha |
| **T-11** | CSV do extrato com filtro de mês e de pessoa | Mesmas linhas da tela; abre no Excel com acentos (BOM, `;`); com `pessoa`, só os usos dela |
| **T-12** | Sem token, token inválido ou token válido de usuário da escola chama rotas de contrato, cobrança, extrato CSV, financeiro ou aplicar proposta | 401 (guard `operatorOnly`) |

## 6. Decisões

| ID | Decisão | Origem |
|---|---|---|
| **D1** | Contrato nasce da proposta aceita, não de um cadastro novo | Custo: a proposta já tem os termos (`domain/proposal`) |
| **D2** | 200 créditos por professor por mês | P-03, P-07 |
| **D3** | Liberação padrão automática; muda CR-18 (revista em 09/12/2026, que tinha tirado a divisão automática) | P-09 |
| **D4** | Redução de franquia vale no mês seguinte; muda CR-04 | P-04 |
| **D5** | Suspensão continua como na `main` (bloqueia login e refresh). O PRD propunha corte suave (só convites e IA), que exigiria mexer em autenticação | Custo; ver 7, PA-02 |
| **D6** | Pacotes continuam valendo 12 meses (CR-05). O PRD propunha validade até o fim do mês | Custo: já implementado |
| **D7** | Sem plano manual | P-06 |

## 7. Perguntas respondidas (15/12/2026)

| ID | Resposta do Ton |
|---|---|
| **PA-01** | Sim: propostas novas nascem com `credits_per_teacher` = 200. |
| **PA-02** | Mantém: suspensão continua bloqueando login e refresh (D5). |
| **PA-03** | Não há escola com contrato em produção, só escolas de teste: nenhuma migração (CT-08 vale só para escolas de teste). |

## 8. Riscos

| Risco | Mitigação |
|---|---|
| Liberação automática (D3) reintroduz o problema que levou à revisão de 09/12 (franquia distribuída sem controle) | O padrão só preenche quem não tem liberação da coordenação, e a soma continua limitada ao saldo a liberar (CR-18) |
| Contrato e campos soltos divergirem | CT-04 marca a divergência com motivo; painel e aba mostram |
| Cobrança fora do sistema esquecida | `em_atraso` e contratos vencendo no painel (PO-01) |
| Câmbio do contrato desatualizado distorce a margem | Margem é indicador, não cobrança; câmbio editável no contrato |

## 9. Registro da entrega (15/12/2026)

Branch `backoffice-contrato`, a partir da `main` @ d0d46d2. QA no navegador (Playwright MCP) contra a API local com IA simulada; casos e evidências fora do repositório (`tmp/`, ignorado pelo git).

**Defeitos achados no QA e corrigidos (com teste ou nova verificação):**

| Achado | Correção |
|---|---|
| Ajuste manual da franquia não cancelava a redução agendada pelo contrato | `SetSchoolCredits` cancela e audita; `TestManualChangeCancelsScheduledReduction` |
| Primeira cobrança podia vencer antes do início do contrato (nascia vencida) | Vencimento antes do início passa a ser a data de início; `TestFirstChargeNotOverdueOnStartDay` |
| Divergência mostrava "contrato 2000" sem separador de milhar | `divergenceValue` em `contracts.js`, com teste |
| Valores em reais e "em dd/mm/aaaa" quebravam no meio em 375 e 768 px; pílula "Paga" solta no cartão | `.bo-ct__nowrap`, `.bo-ct__state` e espaço não separável; verificado em 375/768/1440 |

**Desvios do texto da spec:**

- `openapi.yaml` não descreve as rotas do backoffice (nenhuma, não só as novas): as rotas novas ficam documentadas na seção 3 e em `httpapi/backoffice_contracts.go`.

**Feito depois da primeira rodada (15/12/2026):**

- EX-03: a aba IA da escola mostra o valor do contrato no mês, o custo de IA (US$ convertido pelo câmbio do contrato) e a margem, em vermelho quando negativa (`GET /v1/backoffice/schools/{id}/credits` traz `margin`; null sem contrato).
- PL-01: saiu a rota `POST /v1/lesson-plans` (plano sem IA), com handler, DTO e entrada no `openapi.yaml`, e o `createPlan` do front. Os testes que criavam plano pela rota passaram a gravar pelo serviço; os E2E não usavam a rota. `plans.Service.Create` continua só para seeds e testes.

- Extrato (EX-01, EX-02): movimentações agrupadas por dia (dia da semana, usos e total do dia), pessoa em coluna própria (embaixo da funcionalidade no celular), filtro "Pessoa" que fica na URL e vale para a tela e para o CSV (`?pessoa=<id>`; o PDF traz sempre o mês inteiro), e créditos devolvidos por falha da IA no resumo. O PDF também sai agrupado por dia.

- Atalho "Cadastrar contrato" (aba Contrato da escola sem contrato), para cliente que fechou fora do sistema: `POST /v1/backoffice/schools/{id}/contract` com os termos, o início e o vencimento. O servidor grava por trás uma proposta já aceita, marcada `direct` (sem PDF enviado), com o cliente copiado do cadastro, e a aplica pelo mesmo caminho do CT-02. D1 continua valendo: todo contrato tem proposta de origem. Erro de data ou de valor não deixa proposta órfã (o contrato é conferido antes de gravar). A proposta de origem avisa que foi registrada direto na escola.

- Gastos de IA reformulados (pedido do Ton, 15/12/2026): a aba "Consumo" da página IA virou "Gastos", tudo em reais. `GET /v1/backoffice/ai/spend?period=AAAA-MM&school=<id>` devolve o mês aberto por funcionalidade, modelo e tokens (entrada, cache lido e gravado, saída, e quanto o cache poupou), escola (contra o valor do contrato) ou pessoa (com a escola escolhida), dia, e falhas e estornos (custo das chamadas que falharam e usos devolvidos). Cada linha é convertida pelo câmbio do contrato da escola (sem contrato, o da tabela de preços), então os totais são a soma das linhas. Mês e escola ficam na URL (`?mes=`, `?escola=`); CSV com os mesmos recortes. A rota antiga `/credits/consumption` continua só para a previsão do saldo na Anthropic. O gráfico "Gasto por dia" mostra uma coluna por dia do mês (dias futuros vazios), a média por dia tracejada e o valor só no maior dia; cada coluna dá dia, valor e chamadas no ponteiro e no teclado, e os mesmos números ficam numa tabela recolhida.

**Pendente:**

- ON-01: onboarding cronometrado (meta ≤ 15 min) não foi feito.
- E2E: fora desta entrega, por pedido.

