# SPEC-018 — Créditos de IA por escola

- **Contexto:** a escola paga por professor por mês, e a IA vem incluída como uma
  franquia de créditos da escola. Acabou a franquia, o operador do backoffice libera
  pacotes extras. A escola vê créditos, nunca dólar nem token. Base comercial: proposta
  "Cobrança do uso de IA por escola" (nov/2026). Base técnica: contador de chamadas e
  custo real por escola, usuário, dia, funcionalidade e modelo (`ai_calls`, SPEC-016
  BO-15) e a marca de funcionalidade no contexto (`usage.WithOrigin`), já implementados.
- **Escopo:** tabela de pesos, franquia mensal, pacotes, débito e devolução nas rotas
  de IA, bloqueio ao esgotar, aviso de 80%, liberação no backoffice, saldo da Anthropic,
  relatório de calibração e fechamento do chat do Tuco para alunos.
- **Status:** Em implementação — pronto: F1 (domínio, extrato, franquia, pacotes, serviço) e
  F2 (cobrança nas rotas, devolução, 402, chat fechado ao aluno, `GET /v1/ai/credits`, aviso
  no sino), F3 (backoffice: configuração, liberação, ajuste, extrato, aportes, calibração) e
  F4 (cartão da coordenação, aviso e botões de IA travados no app). Falta: E2E versionado,
  backup do extrato e os 30 dias de sombra antes de ligar o modo ativo. Decisões da F0 tomadas
  em 28/11/2026 (seção 6). Nenhuma escola em produção: não há migração de saldo.

## 1. Princípios

1. **Crédito é unidade do Didax, não da Anthropic.** O peso de cada ação é fixo para a
   escola; trocar de modelo ou de preço muda o peso numa nova versão da tabela, nunca o
   contrato. Cada débito grava a versão da tabela que usou.
2. **Uma ação, um débito.** Cobra-se a ação que o professor pediu, não as chamadas ao
   modelo que ela gerou. Correção por foto é a exceção explícita: uma ação por arquivo.
3. **Sem conteúdo, sem cobrança.** Se o professor não recebeu o que pediu (timeout,
   recusa, limite do provedor, saída inválida), o crédito volta. O custo continua em
   `ai_calls`: o Didax vê o prejuízo, a escola não paga por ele.
4. **O extrato é a verdade.** Todo débito, devolução e liberação é uma linha imutável
   com chave de idempotência. Saldos são derivados e conferíveis contra o extrato.
5. **Bloquear a IA não bloqueia o produto.** Só as rotas de IA consultam o saldo.
6. **Medir antes de cobrar.** Cada escola tem modo `sombra` (debita e registra, nunca
   bloqueia) e `ativo`. Escola nova nasce em `sombra`.

## 2. Requisitos

| ID | Requisito |
|---|---|
| **CR-01** | **Tabela de pesos** (`domain/credits`), versionada no código (`WeightsVersion`, ex.: `2026-11-v1`). Créditos por funcionalidade: `plano_perguntas` 1 · `plano_gerar` 8 (inclui `/complete`) · `plano_revisar` 4 (adaptação TEA/TDAH e `ai/{action}`) · `plano_anual` 5 · `plano_sequencia` 5 · `prova` 3 · `material` 5 (inclui slides pelo handoff) · `questoes` 5 · `feedback` 5 · `correcao_scan` 2 por arquivo (era 5 até `2026-11-v2`) · `correcao_aberta` 3 por submissão ("Corrigir pelo gabarito" com discursiva respondida; só objetivas ou discursivas em branco não cobram, desde `2026-11-v2`) · `chat` 5 por mensagem. 1 crédito = US$ 0,02 de custo de referência. Funcionalidade sem peso na tabela é erro de programação: um teste percorre todas as rotas de IA registradas e falha se alguma não tiver peso (`desconhecida` não tem peso e não é aceita). |
| **CR-02** | **Período** = mês civil no horário de Brasília (`AAAA-MM`), virando às 00:00 BRT do dia 1 (03:00 UTC), mesmo critério de `usage.Day`. |
| **CR-03** | **Configuração da escola:** `credits_monthly` (franquia mensal contratada pela escola, de 0 a 1.000.000; padrão **0**: escola sem franquia até o backoffice informar) e `credits_mode` (`sombra` \| `ativo`, padrão `sombra`). Editável só pelo operador do backoffice, com auditoria. O antigo `credits_per_teacher` é ignorado. |
| **CR-04** | **Franquia do mês** = `credits_monthly` da escola, independente de quantos professores estão ativos. A coordenação reparte a franquia entre os professores liberando créditos a cada um (CR-18). A escola é a única fonte do valor: a cada consulta ou débito o período do mês recebe a franquia atual (`$set`), preservando `used`. Por isso salvar a configuração é uma escrita só, no documento da escola, e **vale já no mês corrente**, para cima ou para baixo (abaixo do já gasto, o que sobra é zero). A franquia que sobra não passa para o mês seguinte. **Revisto pela [SPEC-024](../024-backoffice-contrato/spec.md) D4 (15/12/2026):** com contrato, aumento vale no mês corrente e redução fica agendada para o mês seguinte (`credits_monthly_next` + `credits_next_period`); ajuste manual do operador cancela a redução agendada. |
| **CR-05** | **Pacotes (créditos extras):** liberados pelo operador, valem 12 meses a partir da liberação e só são gastos depois da franquia do mês, o que vence primeiro antes. Tamanhos de catálogo: P 500, M 1.500, G 5.000; o operador também pode informar quantidade livre. Pacote vencido deixa de contar no saldo e não é gasto. |
| **CR-06** | **Débito na rota.** `limitAI`, `limitAIChat`, o handoff de slides e a importação de correções reservam o peso da ação **antes** de chamar a IA, depois da checagem de papel e do limite por usuário. A ação só passa se uma origem cobrir o custo inteiro (revisto em 03/12/2026, D6): franquia do mês, se a sobra cobre a ação; senão, o pacote válido que vence primeiro com saldo para a ação inteira; senão, o próximo. A ação nunca é dividida entre duas origens. Sem origem que cubra → CR-08 (modo `ativo`) ou débito registrado como `excedente` (modo `sombra`). O débito é atômico: 50 requisições concorrentes não ultrapassam a franquia. |
| **CR-07** | **Devolução.** A reserva viaja no contexto da requisição. **Qualquer resposta de erro** numa requisição cobrada (`writeError`, e `sseError`, que passa por ele) devolve o que falta devolver da reserva, à mesma origem: erro de IA (`ai_unavailable`, `ai_invalid_output`), validação, conflito ou recurso não encontrado. Pelo princípio 3, o professor que não recebeu conteúdo não paga, seja qual for o motivo. A devolução é idempotente (chave derivada da chave do débito): repetir não devolve em dobro. Correção por foto: reserva `5 × arquivos` e devolve 5 por arquivo listado em `errors` da resposta. Pânico no handler (500 do `recoverPanic`) não devolve: o custo fica no extrato para conciliação. |
| **CR-08** | **Bloqueio (modo `ativo`).** Sem saldo nenhum, a rota responde **402** com código `ai_quota_exhausted` e a mensagem "A cota de IA da escola acabou este mês. Fale com a coordenação." Com saldo menor que o custo da ação (03/12/2026), responde **402** `ai_credits_insufficient` com o custo e o saldo: "Esta ação custa 8 créditos e você tem 1 crédito disponível. Fale com a coordenação."; o disponível é o maior valor que uma origem sozinha cobre (franquia, um pacote ou a sobra do teto do professor), e os botões de IA não são desativados, porque uma ação mais barata ainda cabe. Nada é chamado na Anthropic. As demais rotas seguem normais. O limite por usuário (60/min) continua como proteção contra abuso; o limite por escola de 200/h vira disjuntor com teto configurável (`AI_SCHOOL_QUOTA`, padrão sobe para 1.000/h) para não bloquear a semana de provas com créditos sobrando. |
| **CR-09** | **Aviso de 80% e 100%.** Para coordenação e administração, o sino (SPEC-014) mostra um aviso sintetizado a partir do saldo: "80% da franquia usados" quando o consumo do mês chega a 80%, e "franquia do mês esgotada" quando chega a 100% (substitui o de 80%). O ID leva o período e o limite (`ai-credits-80-2026-11`), então cada aviso aparece uma vez por mês e marcar como lido vale até a virada. Professor e aluno não recebem. Franquia zero não avisa. A lista "acima de 80%" do backoffice vem na F3. |
| **CR-10** | **Liberação no backoffice.** O operador libera créditos para uma escola informando pacote (P/M/G) ou quantidade (1–100.000), motivo (`pacote_vendido`, `cortesia`, `piloto`, `compensacao`) e observação opcional. Gera linha `grant` no extrato e entrada de auditoria `credits_grant` (escola, quantidade, motivo, quem, quando). Liberação não se desfaz: correção é uma nova linha `ajuste` negativa com motivo, também auditada, que nunca deixa o pacote negativo. |
| **CR-11** | **Saldo da escola no app.** `GET /v1/ai/credits`: coordenação e administração recebem franquia, usado, disponível, pacotes (saldo e validade), modo e consumo do mês por funcionalidade, em créditos; e `by_teacher` com **todos** os professores ativos (inclusive os que não usaram a IA) e os desativados que usaram no mês ou no anterior, cada um com o consumo do mês, o do mês anterior e o detalhe por funcionalidade. O uso de coordenação, administração e usuários removidos vem em `staff`, separado dos professores. Professor recebe só `blocked` (bool) e o disponível da escola. Aluno: 403. Nenhum valor em dinheiro na resposta. |
| **CR-12** | **Tela da escola.** Coordenação vê o saldo do mês em Configurações (cartão "Créditos de IA": barra de uso, pacotes, consumo por professor). Com `blocked`, os botões de IA do app ficam desativados com a mensagem de CR-08, e o erro 402 vindo de uma ação em curso mostra a mesma mensagem, não o erro genérico. **Professor (28/11/2026):** vê sempre, na barra do topo, um indicador só informativo (não clicável) com os créditos que restam no mês; em Configurações, o cartão "Seus créditos de IA" (total = cota ou limite + extra, usado, restante e a tabela "Quanto custa cada ação"); e, ao lado de cada botão de IA, o custo da ação em texto informativo, sem cara de botão. Os valores vêm de `credits_per_action` e `my_base`/`my_extra`/`my_used`/`my_remaining` de `GET /v1/ai/credits`. |
| **CR-13** | **Backoffice — escola.** Na página da escola, aba "Créditos de IA" (rota `/backoffice/escolas/{id}/creditos`): configuração (CR-03), franquia e uso do período, pacotes com saldo e validade, acesso ao **extrato de uso** e o botão "Liberar créditos" (CR-10) com confirmação pelo `Confirm.jsx`. O extrato (rota `/backoffice/escolas/{id}/extrato?mes=AAAA-MM`, API `GET /v1/backoffice/schools/{id}/credits/statement?period=AAAA-MM`) é o documento mensal que o Didax envia à escola: cabeçalho com o cadastro, resumo (franquia, usado por origem, sobra da franquia, pacotes do mês), uso por pessoa e por funcionalidade e as movimentações, com os usos da mesma pessoa, funcionalidade e dia agrupados e as devoluções descontadas. Nomes do cadastro em qualquer mês; só créditos, nunca dinheiro; a observação do operador não aparece. "Baixar PDF" baixa o arquivo gerado no servidor (`GET .../credits/statement/pdf?period=AAAA-MM`, pacote `pdfdoc`, como o PDF do plano de aula), com o mesmo conteúdo da prévia e o logo do Didax. Meses desde o cadastro da escola, até 24. *(Revisto em 10/12/2026; antes era a lista paginada das últimas 200 linhas.)* |
| **CR-14** | **Backoffice — saldo da Anthropic.** Na página "Créditos de IA" do menu do backoffice, o operador registra aportes à mão (valor em US$ de 1 a 100.000, observação; auditado). A página mostra: **comprado** (soma dos aportes), **gasto** (soma de `cost_micro_usd` de `ai_calls` desde o primeiro aporte), **disponível** = comprado − gasto, e **comprometido não gasto** = (franquias do mês + pacotes válidos − créditos já debitados) × US$ 0,02. Alerta em vermelho quando disponível < comprometido não gasto. A Anthropic não tem API de saldo; não há sincronização automática. |
| **CR-15** | **Relatório de calibração** no backoffice: por funcionalidade e mês, créditos debitados (líquidos de devolução), custo real somado de `ai_calls` e **US$ efetivo por crédito**. Destaca em âmbar a funcionalidade cujo custo por crédito passa de US$ 0,02 (peso baixo, prejuízo) e em cinza a que fica abaixo de US$ 0,01 (peso alto, assento caro). É a base da revisão mensal dos pesos. |
| **CR-16** | **Chat do Tuco fechado para aluno.** `POST /v1/ai/threads/current/messages` e `GET /v1/ai/threads/current/messages` respondem 403 para o papel `aluno`. O limitador próprio dos alunos (`studentLimiter`) sai. A dica diária (`GET /v1/ai/tip`) não chama a IA e segue como está. |
| **CR-17** | **Apagar dados de crédito não é possível pela API.** Não há rota de exclusão de extrato, período ou pacote. |
| **CR-18** | **Liberação de créditos por professor (revisto em 09/12/2026; antes, cota automática).** A coordenação ou administração **libera** quanto cada professor ativo recebe por mês, um a um ou **em lote** (até 500 de uma vez, tudo ou nada). O valor é **fixo e renova todo mês** até a coordenação mudar; não há mais divisão automática, limite menor nem crédito extra mensal. **Saldo a liberar** = `credits_monthly` + saldo dos pacotes válidos (os pacotes entram no mesmo saldo). A soma liberada aos professores ativos não passa do saldo a liberar; se já passa (a franquia caiu ou um pacote venceu), só se aceita reduzir. Professor novo entra **aguardando** (sem crédito) até ser liberado; zero é uma liberação válida. **Migração**: na primeira leitura depois da mudança, cada professor que dividia a franquia recebe a cota automática de hoje (ou o limite menor, se tinha) como liberação, e quem estava aguardando continua sem; o crédito extra já dado vale até o fim do mês em que foi dado, gasto só dos pacotes. Teto do mês = max(liberação + transferências, 0) + extra antigo. No modo `ativo` o teto bloqueia; no modo `sombra` (piloto) a liberação só registra. Coordenação e administração não têm teto. A reserva soma o uso do professor num contador atômico antes da franquia e só passa se a ação inteira couber no teto (D6); gasta a franquia enquanto houver e depois os pacotes. Teto atingido: **402 `ai_teacher_limit_reached`**; sobra menor que o custo: **402 `ai_credits_insufficient`** (CR-08). Gravação condicionada à revisão lida (`alloc_rev`): duas liberações simultâneas não passam juntas do saldo (a perdedora recebe **409**). Rota: `PUT /v1/ai/credits/allocations` (`items: [{user_id, credits}]`); professor e aluno recebem 403. A resposta da coordenação traz `pool`, `allocated`, `active_teachers`, `packages_available` e, por professor, `cap` (liberação), `cap_source` (`liberado`/`aguardando`), `moved`, `extra` e `cap_reached`. **Revisto pela [SPEC-024](../024-backoffice-contrato/spec.md) D3 (15/12/2026):** escola com contrato tem liberação padrão (`teacher_credits`, 200 por professor): professor ativo sem liberação da coordenação recebe `min(padrão, saldo livre)` sozinho (gravada com autor `padrao_contrato`; `cap_source` continua `liberado`), inclusive quem entra no meio do mês; a liberação da coordenação prevalece. Escola com padrão não passa pela migração acima. |
| **CR-19** | **Transferência entre professores no mês (01/12/2026; revisto em 09/12/2026).** A coordenação ou administração passa créditos que um professor ativo não vai usar para outro professor ativo, **só no mês corrente**: o teto de quem envia cai e o de quem recebe sobe na mesma quantidade. A franquia da escola, o extrato e a liberação mensal (CR-18) não mudam; no mês seguinte a transferência deixa de valer (para mudar todo mês, altera-se a liberação). Só se transfere o que quem envia **ainda não gastou** (liberação + transferências − uso do mês); o extra antigo não se transfere. Gravação num único update condicionado ao saldo lido de quem envia: duas transferências simultâneas não passam da sobra (a perdedora recebe **409**). Rota: `POST /v1/ai/credits/transfers` (`from`, `to`, `credits`); professor e aluno recebem 403. A resposta da coordenação traz `moved` por professor (+ recebeu, − enviou); a do professor, `my_moved`. Não há "desfazer": transfere-se de volta. Histórico: `GET /v1/ai/credits/transfers` devolve as últimas 200 transferências, a mais recente primeiro, com os nomes (só coordenação e administração). |
| **CR-20** | **Backoffice — consumo por escola (02/12/2026).** Aba padrão de "Créditos de IA" (`GET /v1/backoffice/credits/consumption?period=AAAA-MM`, mês corrente sem parâmetro; só os últimos 12 meses, fora disso 422). Por escola no mês: franquia e uso da franquia (mês fechado: lidos de `ai_credit_periods` daquele mês; mês corrente: sincronizados como o saldo), créditos cobrados de qualquer origem líquidos de devolução (com a parte de pacotes e a de excedente), custo real somado de `ai_calls`, **US$ efetivo por crédito** com a mesma leitura de CR-15 (prejuízo > US$ 0,02, folga < US$ 0,01, custo sem crédito) e a funcionalidade de maior custo. Topo: saldo da Anthropic (CR-14), gasto e créditos do mês, e previsão de esgotamento = disponível ÷ (gasto dos últimos 7 dias ÷ 7), sempre no ritmo de hoje, qualquer que seja o mês escolhido. Distribuição do gasto por escola (as 3 maiores + "Outras"), busca, filtro por modo, exportação CSV (`;`, BOM) e aviso das escolas com 80% ou mais da franquia no mês corrente. O modo exibido é sempre o de hoje. |
| **CR-21** | **Pesos editáveis pelo backoffice (02/12/2026).** Muda CR-01: a tabela do código (`WeightsVersion`) passa a ser só a **padrão**, válida enquanto nenhuma versão for gravada. Na aba "Calibração de Pesos" o operador vê, por funcionalidade e período (1, 3, 6 ou 12 meses), peso atual, chamadas, créditos, custo real, US$ por crédito, diagnóstico (CR-15) e o **peso sugerido** = ⌈peso × custo por crédito ÷ US$ 0,02⌉ (sem crédito cobrado: ⌈custo por chamada ÷ US$ 0,02⌉; sem uso: o atual), de 1 a 100. A sugestão supõe o período inteiro cobrado com o peso de hoje. Editar simula a margem (1 − custo por crédito ÷ US$ 0,02) por linha e no total; nada é gravado sem "Salvar novos pesos". Gravar (`POST /v1/backoffice/credits/weights` com `base_version`, a tabela completa e motivo obrigatório) cria a versão `AAAA-MM-vN` em `ai_credit_weights`, só inclusão, auditada como `creditos.pesos` com cada peso que mudou. Se outra versão foi gravada depois da `base_version`, responde **409** e não grava. Vale na hora na instância que gravou e em até 30 s nas outras (cache), para todas as escolas e em `credits_per_action` do professor. Cada débito e devolução grava a versão que usou; a devolução por arquivo usa o peso da reserva, não o vigente. `GET /v1/backoffice/credits/weights` devolve a vigente e o histórico (a do código por último). |

## 3. Dados novos

| Coleção / campo | Conteúdo |
|---|---|
| `schools.credits_monthly`, `schools.credits_mode` | configuração da escola (CR-03) |
| `ai_credit_periods` | `_id: tenant\|AAAA-MM`; `allowance` (cópia da franquia atual da escola, regravada a cada sincronização), `used`, `created_at` (CR-04) |
| `ai_credit_grants` | `tenant_id`, `credits`, `remaining`, `expires_at`, `reason`, `note`, `operator_id`, `created_at`; índice `tenant_id + expires_at` (CR-05, CR-10) |
| `ai_credit_ledger` | só inclusão. `_id` = chave de idempotência; `tenant_id`, `user_id`, `period`, `kind` (`debit`, `refund`, `grant`, `adjust`, `overage`), `feature`, `credits`, `source` (`allowance` \| `grant:<id>`), `weights_version`, `at`; índices `tenant_id + at` e `period + feature` (princípio 4) |
| `anthropic_topups` | `amount_micro_usd`, `at`, `note`, `operator_id` (CR-14) |
| `ai_teacher_caps` | `_id: tenant`; `allocations` {usuário: créditos por mês} e `alloc_rev` (CR-18), `transfers` {AAAA-MM: {usuário: saldo}} e `transfer_log` [{period, from, to, credits, by, at}] (CR-19), `updated_by`, `updated_at`. Da regra antiga, lidos só na migração: `caps`, `members`, `extras` |
| `ai_credit_user_periods` | `_id: tenant\|AAAA-MM\|usuário`; `used` (contador do teto, CR-18) |
| `operator.Action*` | `credits_grant`, `credits_adjust`, `credits_config`, `anthropic_topup` |

Débito atômico: `UpdateOne` condicional no período (`used < allowance`) com `$inc`;
no pacote, `remaining >= peso` com `$inc` negativo. Sem transação multi-documento.
A linha do extrato é gravada depois do `$inc`; se a gravação falhar, o `$inc` é
desfeito e a rota responde 503 (nunca chama a IA sem extrato).

## 4. Fluxo de uma ação

1. Rota de IA → papel (`CanCreate`) → limite por usuário → `credits.Reserve(tenant, user, feature, n)`.
2. Sem saldo e modo `ativo` → 402. Modo `sombra` → registra `overage` e segue.
3. Reserva entra no contexto → handler → serviço → Anthropic (`ai_calls` registra o custo real).
4. Qualquer erro em `writeError`/`sseError` → `credits.Refund(reserva)`.
5. O aviso de 80%/100% não é disparado no débito: o sino da coordenação o calcula a partir do saldo (CR-09).

## 5. Fora do escopo

- Emissão de fatura, boleto, nota fiscal ou cobrança automática: a fatura é manual; o
  backoffice só registra o pacote vendido.
- Compra de pacote pela própria escola (autoatendimento).
- "Pagar o que exceder" (pós-pago): só pacotes nesta versão.
- Acúmulo da franquia para o mês seguinte.
- Preço do assento e câmbio: decisão comercial, fora do código. Os pesos ficam em US$.
- Limite de tamanho da conversa do Tuco (risco listado, tratar depois da calibração).
- Edição dos pesos pelo backoffice: mudar peso é deploy com nova `WeightsVersion`.

## 6. Decisões

| # | Decisão | Por quê |
|---|---|---|
| D1 | Aluno perde o acesso ao chat do Tuco (CR-16). | A franquia é dimensionada por professor; o app já não mostra o Tuco ao aluno, só a API aceitava. |
| D2 | Toda falha sem conteúdo devolve o crédito (CR-07), não só saída inválida. | A escola não paga pelo que não recebeu; o custo segue visível em `ai_calls`. |
| D3 | Perguntas antes do plano = 1 crédito; gerar plano = 8 (antes: 0 + 9). | Perguntas grátis viram chamadas ilimitadas sem gerar plano. Custo medido das perguntas (~US$ 0,006) cabe em 1 crédito; o fluxo completo continua em 9. |
| D4 | Sem migração de dados. Escola nova nasce em `sombra` com franquia **0**; o backoffice informa a franquia contratada (revisto em 28/11/2026: antes eram 100 por professor, o que fazia aparecer franquia que ninguém liberou). | Franquia é contrato da escola, não padrão do sistema. O primeiro piloto mede o uso real antes de ligar o bloqueio. |
| D5 | Professor = papel `professor` ativo; entra soma na hora, sai não desconta no mês. | Desconto no meio do mês puniria a escola por desativar um usuário. |
| D6 | A ação só passa se o saldo cobrir o custo inteiro (revisto em 03/12/2026; antes, excesso de até uma ação). | O usuário com 1 crédito não recebe um plano de 8. Sem transação multi-documento, a ação sai inteira de uma origem: sobras de origens diferentes não se somam, e crédito menor que a ação mais barata fica sem uso no mês. |
| D7 | A coordenação libera os créditos de cada professor, um a um ou em lote, com valor fixo que renova todo mês; a soma não passa da franquia mais pacotes (CR-18, revisto em 09/12/2026; antes a franquia era dividida igualmente, com limite menor e extra dos pacotes). | A divisão automática mudava a cota de todos quando entrava ou saía professor e não refletia quem usa mais; a escola prefere decidir quanto cada professor recebe. Os pacotes entram no mesmo saldo para haver um só número a gerir. |

## 7. Riscos

- **Banco sem backup** (Atlas M0): o extrato vira dado financeiro. Antes de ligar
  qualquer escola em `ativo`, ter backup ou exportação periódica do extrato.
- **Pesos sem medição:** as ações a 5 créditos não foram medidas; CR-15 existe para
  corrigir isso nos primeiros 30 dias de `sombra`.
- **Limitador em memória:** o limite por usuário e o disjuntor por escola valem por
  processo. Com mais de uma instância no Render, os limites se multiplicam; o crédito
  não, porque está no banco.
