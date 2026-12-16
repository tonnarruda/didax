# SPEC-026 — Contrato: mensalidades, pagamentos e ajustes

- **Contexto:** deriva de [prd/contrato-reformulacao.md](../../prd/contrato-reformulacao.md) (aprovado pelo Ton em
  16/12/2026), feita **sobre a `main`**. Reformula o billing da
  [SPEC-024](../024-backoffice-contrato/spec.md).
  - Hoje uma cobrança por mês nasce **só até o mês corrente**, gerada na leitura (`DueCharges`,
    `backend/internal/domain/contract/contract.go:304`; `ensureCharges`,
    `backend/internal/app/backoffice/contracts.go:264`).
  - Pagar é só data + observação, sempre pelo valor inteiro (`SetChargePaid`, `contracts.go:292`).
  - Por isso não há onde registrar pagamento adiantado, parcial, de vários meses ou desconto, e a tela não
    explica que as mensalidades aparecem sozinhas.
- **Escopo:**
  - cronograma inteiro de mensalidades na criação do contrato;
  - pagamento com valor, que quita uma ou várias mensalidades;
  - ajuste (desconto/isenção) com motivo;
  - estorno de pagamento e de ajuste;
  - edição do contrato com "vale a partir de";
  - encerramento antecipado e renovação manual;
  - aviso de atraso no sininho da direção e da administração, com o WhatsApp do Didax;
  - validade padrão da proposta em 5 dias;
  - telas do backoffice (aba Contrato, Financeiro, painel) com o termo "mensalidade".
- **Fora do escopo:** gateway, boleto, Pix, nota fiscal, conciliação bancária; juros e multa; multa de rescisão;
  cobrança variável por professor ativo; renovação automática; bloqueio por atraso; crédito a favor da escola;
  e-mail ou WhatsApp enviado pelo sistema; papéis entre operadores (SPEC-016); qualquer mudança em créditos de IA
  (CP-* da SPEC-024).
- **Continua valendo da SPEC-024:** CT-01..CT-04, CT-06, CT-08, CP-*, ON-*, EX-*, PO-01, PL-01, D1..D7.
- **Deixa de valer da SPEC-024 (DEPRECATED):** BL-01, BL-03, BL-04, BL-05, CT-07 (substituído por RV) e o termo
  "cobrança" na interface.
- **Status:** **Implementada** em 16/12/2026 (branch `contrato-mensalidades`, sem commit). PA-01 (número do WhatsApp) fica para o deploy. Registro da entrega na seção 9.
- **Branch:** `contrato-mensalidades`.

## 1. Princípios

1. **O saldo é calculado, nunca gravado.** O que a mensalidade deve sai de valor contratado − ajustes −
   pagamentos alocados. Pagamento e ajuste são movimentos que só se criam e se estornam; nada é editado por cima.
2. **Uma gravação por ação, travada pela versão do caixa do contrato.** Um pagamento é um documento só (com as
   alocações dentro); a gravação confere a `ledger_version` do contrato e falha com 409 se outro operador mexeu.
   Isso evita transação de várias coleções e saldo negativo.
3. **Mensalidade não some.** Cancelar marca a mensalidade; ela fica no histórico.
4. **O contrato continua mandando nos números da escola** (CT-03). Esta spec só mexe em dinheiro, prazo e aviso.
5. **Sem job.** Tudo que depende da data (situação, atraso, aviso) é calculado na leitura, como hoje.

## 2. Requisitos

### 2.1 Mensalidades (MS)

| ID | Requisito | PRD |
|---|---|---|
| **MS-01** | **Cronograma inteiro:** criar o contrato (aplicar proposta, "Cadastrar contrato", renovar) grava **todas** as mensalidades da vigência: uma por mês, do mês de `starts_on` ao mês de `ends_on`. Vencimento no `billing_day` do mês; a primeira nunca vence antes de `starts_on` (regra atual). | RN-02 |
| **MS-02** | **Vigência = meses da proposta** (`Terms.Months`, 1 a 60, padrão 12). No "Cadastrar contrato" e na renovação, o operador informa os meses (padrão 12). | RN-03 |
| **MS-03** | **Valor fixo:** `por_professor` = vagas × preço; `valor_fechado` mensal = valor fechado. Não depende de professores ativos. | RN-01 |
| **MS-04** | **Anual à vista:** `valor_fechado` por ano gera uma mensalidade por ciclo de 12 meses, no valor anual, com vencimento no primeiro mês do ciclo. | RN-04 |
| **MS-05** | **Situação** (calculada no dia, fuso de Brasília): `cancelada` se cancelada; `paga` se saldo 0 e há pagamento; `isenta` se saldo 0 só por ajuste; `vencida` se saldo > 0 e `due_on` < hoje; `a_vencer` nos demais. **Parcial** = há pagamento e saldo > 0 (indicador, não situação). | RN-11 |
| **MS-06** | **Situação da escola** (CT-06 mantido): `em_atraso` se alguma mensalidade está `vencida`; `em_dia` caso contrário; `sem_contrato` sem contrato vigente. `a_vencer` nunca conta. | RN-12 |
| **MS-07** | **Rede de segurança para contratos antigos:** na leitura, se faltar alguma mensalidade da vigência (contrato criado pela regra da SPEC-024), ela é criada (idempotente pelo ID `contrato:AAAA-MM`). Nada é alterado nas que existem. | SD-02 |

### 2.2 Pagamento (PG)

| ID | Requisito | PRD |
|---|---|---|
| **PG-01** | **Registrar pagamento:** data (não depois de hoje), valor em centavos (> 0), observação opcional (até 200 caracteres) e a lista de mensalidades que ele quita (ao menos uma, todas da mesma escola, nenhuma `cancelada`). | RN-05, RN-07 |
| **PG-02** | **Distribuição:** o valor é alocado da mensalidade de período mais antigo para a mais nova entre as escolhidas, até zerar o saldo de cada uma. O pagamento guarda as alocações (`charge_id`, centavos). | RN-05 |
| **PG-03** | **Teto:** valor acima da soma dos saldos das escolhidas é recusado (422 `amount_exceeds_balance`, com o máximo aceito). | RN-09 |
| **PG-04** | **Parcial:** sobra saldo na última mensalidade alocada; ela segue `a_vencer`/`vencida` com o indicador parcial. | RN-06 |
| **PG-05** | **Prévia:** `POST …/payments/preview` devolve a distribuição e o saldo final de cada mensalidade, sem gravar. A tela mostra antes de confirmar. | RF-04 |
| **PG-06** | **Estorno:** o operador estorna um pagamento inteiro (marca `reversed_at`, `reversed_by`); as alocações deixam de contar. Pagamento estornado não volta. | RN-10 |
| **PG-07** | Tudo na auditoria: `mensalidade.pagamento` e `mensalidade.pagamento_estorno`, com valor, data e meses. | RF-13 |

### 2.3 Ajuste (AJ)

| ID | Requisito | PRD |
|---|---|---|
| **AJ-01** | **Ajustar valor:** numa mensalidade, valor em centavos (> 0) e motivo obrigatório (até 200 caracteres). Reduz o devido. | RN-08 |
| **AJ-02** | **Teto:** ajuste maior que o saldo da mensalidade é recusado (422 `adjustment_exceeds_balance`). Isenção = ajuste do saldo inteiro. | RN-08 |
| **AJ-03** | **Estorno** do ajuste, como PG-06. Se o estorno deixar a mensalidade com pagamento maior que o devido, é recusado (409 `would_overpay`): estorne o pagamento antes. | RN-10 |
| **AJ-04** | Auditoria `mensalidade.ajuste` e `mensalidade.ajuste_estorno`, com motivo. | RF-13 |

### 2.4 Edição do contrato (ED)

| ID | Requisito | PRD |
|---|---|---|
| **ED-01** | Editar vagas, preço ou dia de vencimento pede **"vale a partir de"** (mês `AAAA-MM`, de o mês corrente até o último da vigência; padrão: mês seguinte). | RN-13 |
| **ED-02** | Recalcula valor e vencimento **só** das mensalidades a partir desse mês **sem pagamento nem ajuste ativos** e não canceladas. As demais ficam e são marcadas com a versão do contrato que as gerou (`contract_version` < atual → "valor do contrato anterior"). | RN-13 |
| **ED-03** | **Prévia** da edição: quantas mensalidades serão recalculadas e quais ficam com o valor anterior. | RF-07 |
| **ED-04** | **Mudar o fim (`ends_on`):** estender cria as mensalidades dos meses novos (MS-01); encurtar segue o encerramento (EN-02, EN-03). | SD-04 |
| **ED-05** | Efeitos em vagas, franquia e módulos seguem CT-03/CP-02 (sem mudança). Nova versão do contrato (CT-05), auditoria `contrato.editar`. | CT-05 |

### 2.5 Encerramento (EN)

| ID | Requisito | PRD |
|---|---|---|
| **EN-01** | **Encerrar contrato:** data (do início do contrato até o fim) e motivo obrigatório. | RN-14 |
| **EN-02** | Mensalidades de período **depois** do mês da data viram `cancelada` (`cancelled_at`, `cancel_reason`). A do mês da data e as anteriores continuam devidas, integrais. | RN-14 |
| **EN-03** | **Bloqueio:** se alguma mensalidade a cancelar tem pagamento ou ajuste ativo, 409 `charges_with_movement` com a lista; o operador estorna antes. | RN-15 |
| **EN-04** | O contrato vai para `encerrado` (`ended_on`, `end_reason`); a escola fica `sem_contrato`. Vagas, franquia e módulos ficam como estão (campos soltos, CT-08). Suspender continua manual. | RN-16 |
| **EN-05** | Auditoria `contrato.encerrar`. | RF-13 |

### 2.6 Renovação (RV)

| ID | Requisito | PRD |
|---|---|---|
| **RV-01** | Contrato `vigente` vencido ou que vence em até 30 dias mostra **"Renovar"** (substitui CT-07 como ação; o aviso no painel continua). | RN-17 |
| **RV-02** | A renovação abre os termos atuais para edição (vagas, preço, créditos por professor, dia de vencimento, meses — padrão 12), com início no dia seguinte ao `ends_on` atual. | RN-17 |
| **RV-03** | Confirmar cria um **contrato novo** (novo ID raiz, versão 1, `renewed_from` = ID anterior) `vigente`, com o cronograma inteiro (MS-01). O anterior vai para `renovado`; as mensalidades dele continuam devidas. | RN-17, SD-05 |
| **RV-04** | Efeitos na escola (CT-03) valem na confirmação, pela regra de CP-02 (aumento já; redução no mês seguinte). | SD-05 |
| **RV-05** | Auditoria `contrato.renovar`. | RF-13 |

### 2.7 Aviso de atraso (AV)

| ID | Requisito | PRD |
|---|---|---|
| **AV-01** | Aviso **sintetizado** no sininho (como `creditsAlert`, `backend/internal/app/notifications/service.go:288`) quando a escola tem mensalidade `vencida` há **5 dias ou mais** (`due_on` + 5 ≤ hoje). | RN-18, RN-19 |
| **AV-02** | Recebe: **direção e administração** da escola. Coordenação, professor, aluno e responsável nunca. Novo recurso de acesso `SchoolBilling` (Read: diretor e administrador, `Tenant`; demais `None`); hoje `AICredits` não chega à direção. | RN-18 |
| **AV-03** | Do **núcleo**: o `Kind` novo (`billing_overdue`) não entra em `kindModules`; escola sem módulo pago recebe. | RN-19 |
| **AV-04** | ID `billing-overdue-<id da mensalidade vencida mais antiga>`: marcar como lido some até um novo episódio de atraso (outra mensalidade passa a ser a mais antiga). Escola `em_dia` → aviso deixa de existir. | RN-18 |
| **AV-05** | Texto: título "Mensalidade do Didax em atraso"; corpo "Há uma mensalidade vencida desde dd/mm. Se já foi paga, desconsidere. Dúvidas: fale com o Didax pelo WhatsApp." Sem valor. | RN-19b |
| **AV-06** | Link `https://wa.me/<número>` do Didax, vindo da configuração `DIDAX_WHATSAPP` (só dígitos, com DDI). Sem a variável: corpo termina em "Dúvidas: fale com o Didax." e sem link. | RN-19c |
| **AV-07** | O sininho abre link externo (`http…`) em nova aba (`target=_blank`, `rel=noopener`), sem o prefixo de papel. Hoje ele só navega dentro do app (`frontend/src/components/Topbar.jsx:125`). | RN-19c |
| **AV-08** | A situação lida pelo aviso não expõe valores: o serviço de notificações recebe só "data de vencimento da mais antiga vencida ou nada". | RN-18 |

### 2.8 Proposta (PR)

| ID | Requisito | PRD |
|---|---|---|
| **PR-01** | Proposta nova nasce com validade de **5 dias** (`DefaultValidity` 15 → 5, `backend/internal/domain/proposal/proposal.go:53`). Propostas existentes mantêm a data gravada. O operador continua podendo mudar. | RN-21 |

### 2.9 Telas do backoffice (TL)

| ID | Requisito | PRD |
|---|---|---|
| **TL-01** | "Cobrança(s)" → "Mensalidade(s)" em toda a interface do backoffice. | DEPRECATED BL |
| **TL-02** | **Aba Contrato:** resumo (Contratado no período, Recebido, A receber, Vencido); frase "As mensalidades do contrato já estão todas aqui. Quando a escola pagar, registre o pagamento."; cronograma com mês, vencimento, devido, recebido, saldo, situação e "parcial"; mês corrente destacado; "valor do contrato anterior" quando aplicável. | RF-02, RF-03 |
| **TL-03** | **Registrar pagamento** (botão no topo e na linha): data (hoje), valor (já com o saldo da linha), observação, mensalidades (a da linha marcada; demais com saldo selecionáveis), prévia (PG-05) antes de confirmar. | RF-04 |
| **TL-04** | **Ajustar valor** na linha; **histórico da mensalidade** com pagamentos e ajustes (data, valor, autor, observação/motivo) e **Estornar** com confirmação. | RF-05, RF-06 |
| **TL-05** | **Editar contrato** ganha "vale a partir de" e a prévia (ED-03). **Encerrar contrato** e **Renovar** com confirmação que lista o efeito. | RF-07..RF-09 |
| **TL-06** | **Financeiro:** filtros situação (`vencida`, `a_vencer`, `paga`, `isenta`, parcial) e mês; totais do mês (a receber, recebido, vencido); registrar pagamento na linha. | RF-10 |
| **TL-07** | **Painel `/inicio`:** a receber no mês, recebido no mês, vencido e **previsto nos próximos 3 meses**. | RF-11 |
| **TL-08** | 375px sem rolagem horizontal (padrão `bo__table--cards`); situação com texto, não só cor. | RNF |

## 3. Dados

| Coleção / campo | Conteúdo |
|---|---|
| `contract_charges` (muda) | `_id (contrato:AAAA-MM), school_id, contract_id, contract_version, period, amount_cents, due_on, cancelled_at, cancel_reason, created_at`. **Saem** `paid_on`, `paid_note`, `paid_by`. |
| `contract_payments` (nova) | `_id (pay_…), school_id, contract_id, paid_on, amount_cents, note, allocations [{charge_id, cents}], created_by, created_at, reversed_at, reversed_by`. Índice `{school_id:1, contract_id:1}`. |
| `contract_adjustments` (nova) | `_id (adj_…), school_id, contract_id, charge_id, amount_cents, reason, created_by, created_at, reversed_at, reversed_by`. Índice `{charge_id:1}`. |
| `contracts.ledger_version` (novo) | Inteiro que sobe a cada pagamento, ajuste, estorno, encerramento ou edição que mexe em mensalidade; a gravação é condicional a ele (409 se mudou). |
| `contracts.status` (muda) | `vigente \| substituido \| encerrado \| renovado`. Índice único parcial em `vigente` mantido. |
| `contracts.ended_on`, `end_reason`, `renewed_from` (novos) | EN-04, RV-03. |
| Config `DIDAX_WHATSAPP` | Número do Didax (AV-06). |

Sem migração: produção só com escolas de teste (registro de 15/12/2026; **reconfirmar antes do deploy**, tarefa
F0). Pagamentos marcados pela regra antiga (`paid_on`) em escolas de teste são descartados com a limpeza do banco.

## 4. Rotas (backoffice, todas `operatorOnly`)

| Método e caminho | Uso |
|---|---|
| `GET /v1/backoffice/schools/{id}/contract` | Igual, com mensalidades no formato novo (devido, ajustado, recebido, saldo, situação, parcial, `previous_version`), pagamentos e ajustes, e `ledger_version`. |
| `POST /v1/backoffice/schools/{id}/payments/preview` | PG-05. |
| `POST /v1/backoffice/schools/{id}/payments` | PG-01..PG-04, com `ledger_version`. |
| `POST /v1/backoffice/schools/{id}/payments/{paymentId}/reverse` | PG-06. |
| `POST /v1/backoffice/schools/{id}/charges/{chargeId}/adjustments` | AJ-01, AJ-02. |
| `POST /v1/backoffice/schools/{id}/adjustments/{adjId}/reverse` | AJ-03. |
| `PUT /v1/backoffice/schools/{id}/contract` | Igual + `effective_from` (ED-01); `?preview=1` devolve ED-03 sem gravar. |
| `POST /v1/backoffice/schools/{id}/contract/end` | EN-01..EN-04. |
| `POST /v1/backoffice/schools/{id}/contract/renew` | RV-02..RV-04. |
| `GET /v1/backoffice/billing` | Formato novo, filtros de TL-06. |
| **Saem** `PUT/DELETE /charges/{chargeId}/paid` | Substituídas por pagamento e estorno. |

## 5. Testes

| ID | Cenário | Esperado |
|---|---|---|
| **T-01** | Aplicar proposta de 12 meses, 10 vagas × R$ 240, início 15/02, dia 10 | 12 mensalidades de R$ 2.400; fev vence 15/02; demais dia 10 |
| **T-02** | Proposta de 24 meses; contrato anual à vista de 24 meses | 24 mensalidades; anual: 2 mensalidades no valor anual |
| **T-03** | Pagar o valor exato de fevereiro vencida | Fevereiro `paga`; escola `em_dia` |
| **T-04** | Pagar R$ 1.000 de fevereiro depois do vencimento | `vencida`, parcial, saldo R$ 1.400; escola `em_atraso` |
| **T-05** | Pagar R$ 7.200 marcando abr, fev, mar (fora de ordem) | Alocação fev → mar → abr; três `paga` |
| **T-06** | Pagar R$ 7.201 nas mesmas três | 422 com máximo R$ 7.200 |
| **T-07** | Pagar mês futuro | `paga` antes do vencimento |
| **T-08** | Pagamento com data de amanhã; valor 0; mensalidade cancelada; mensalidade de outra escola | 422 / 422 / 422 / 404 |
| **T-09** | Isenção de fevereiro com motivo; sem motivo; maior que o saldo | `isenta` / 422 / 422 |
| **T-10** | Estornar pagamento | Saldo e situação voltam; auditoria |
| **T-11** | Fev com ajuste R$ 400 e pagamento R$ 2.000; estornar o ajuste | 409 `would_overpay` |
| **T-12** | Editar preço em maio, vale a partir de junho; junho pago; julho sem movimento | Junho mantém valor e `previous_version`; julho em diante recalculado |
| **T-13** | Estender `ends_on` em 3 meses; encurtar em 2 com um dos meses pago adiantado | 3 mensalidades novas / 409 com o mês |
| **T-14** | Encerrar em 10/09 sem movimento futuro | out em diante `cancelada`; set devida; contrato `encerrado`; escola `sem_contrato`; vagas e franquia iguais |
| **T-15** | Renovar contrato vencendo | Contrato novo `vigente` começando no dia seguinte, cronograma inteiro; anterior `renovado` com mensalidades devidas |
| **T-16** | Dois pagamentos concorrentes na mesma mensalidade (Mongo real) | Um grava; o outro 409; saldo nunca negativo |
| **T-17** | Mensalidade vencida há 4 e há 5 dias; diretor, administrador, coordenador, professor | Só 5+ dias, só diretor e administrador |
| **T-18** | Escola sem módulo pago em atraso | Diretor recebe o aviso |
| **T-19** | Ler o aviso; nova mensalidade vira a mais antiga vencida; pagar tudo | Some ao ler; volta com ID novo; deixa de existir |
| **T-20** | Com e sem `DIDAX_WHATSAPP` | Link `wa.me` / texto sem link |
| **T-21** | Clicar no aviso no sininho | Abre o WhatsApp em nova aba; avisos internos continuam navegando no app |
| **T-22** | Proposta nova | `valid_until` = hoje + 5 |
| **T-23** | Contrato criado pela regra antiga (só meses passados) | Na leitura, ganha as mensalidades que faltam; as existentes não mudam |
| **T-24** | Usuário da escola chama qualquer rota da seção 4 | 401 |
| **T-25** | **Falsificação:** nenhum caminho (pagar, ajustar, estornar, editar, encerrar, em qualquer ordem) deixa saldo < 0, mensalidade `paga` com saldo > 0, ou `vencida` com saldo 0 | Propriedade verificada em teste com sequências aleatórias de operações |

## 6. Decisões da spec

| ID | Decisão | Por quê |
|---|---|---|
| **SD-01** | Saldo calculado a partir de movimentos imutáveis, com trava por `ledger_version` | Um pagamento cobre várias mensalidades; gravar contadores em cada uma exigiria transação entre documentos |
| **SD-02** | Rede de segurança MS-07 em vez de migração | Contratos de teste já gravados ganham os meses que faltam sem script; custo baixo e idempotente |
| **SD-03** | Estorno é do pagamento inteiro, não de parte | Simples de auditar; para corrigir valor, estorna e registra de novo |
| **SD-04** | Mudar `ends_on` reaproveita MS-01 (estender) e EN-02/EN-03 (encurtar) | Uma regra só para meses que entram e saem |
| **SD-05** | Renovação é contrato novo com efeito imediato pela regra CP-02 | Evita contrato "agendado" com efeitos futuros na escola, que exigiria job |
| **SD-06** | Aviso com permissão própria (`SchoolBilling`) | Dar `AICredits` à direção mudaria quem vê o aviso de créditos |

## 7. Perguntas abertas

| ID | Pergunta | Proposta |
|---|---|---|
| **PA-01** | O número do WhatsApp do Didax (DDI + DDD + número) para `DIDAX_WHATSAPP`. Não bloqueia a implementação (AV-06 cobre a falta). | Informar no deploy |

## 8. Riscos

| Risco | Mitigação |
|---|---|
| Parcial e ajuste sem caso real viram complexidade sem uso | Escopo mínimo; revisar após 3 meses de piloto (PRD §18) |
| Edição com muitas mensalidades com movimento deixa valores mistos | Marcação "valor do contrato anterior" e prévia (ED-03) |
| Aviso à direção cria atrito no piloto | Isenção tira do atraso; só após 5 dias; sem valor |
| Escola real entrou em produção depois de 15/12 | Tarefa F0: conferir antes de qualquer código; se entrou, escrever migração antes do deploy |

## 9. Registro da entrega (16/12/2026)

Verificado: `go vet ./...`, `go test ./...` (memrepo), testes de Mongo real (`MONGO_URI` do `make mongo-up`), `npm test` (498), `npm run lint`, os dois builds, e QA no navegador (Playwright MCP) contra a API local com Mongo, banco descartável `didax_qa026`, IA apontada para endereço morto. Plano, casos detalhados e evidências fora do repositório (`tmp/claude/SPEC-026/`, ignorado pelo git).

**Desvios do texto da spec (decididos na implementação):**

| Ponto | Spec dizia | Ficou | Por quê |
|---|---|---|---|
| Dados (§3) | `contract_payments`, `contract_adjustments` e `contracts.ledger_version` | Uma coleção `contract_ledger` (pagamento, ajuste, estorno e marco), com `(school_id, seq)` único | Um índice único já barra dois operadores sem transação; um pagamento pode quitar meses de dois contratos (o renovado e o novo), por isso o livro é da escola, não do contrato |
| Rotas (§4) | 422 com códigos `amount_exceeds_balance`… | 422 `validation_failed` com `field`/`reason` (`amount_cents`/`exceeds_balance`) e o máximo na mensagem; conflitos de lançamento são 409 `version_conflict` | Padrão de erro que o app já usa |
| AJ-03 | Estornar ajuste pode dar 409 `would_overpay` | Sem esse 409 | Estornar ajuste só aumenta o devido: nunca deixa saldo negativo (a propriedade T-25 confirma) |
| MS-06 | `sem_contrato` sem contrato vigente | Mensalidade vencida põe a escola **em atraso** mesmo sem contrato vigente (encerrado ou renovado com dívida) | Senão a dívida de um contrato encerrado sumiria da lista e do painel |
| EN-01 | Data do início ao fim | Data do início **até hoje**; fim no futuro é "Editar contrato → Fim da vigência" (ED-04) | Achado do QA (TC-09): encerrar com data futura deixava a escola sem contrato já hoje |
| ED-02 | Marca "valor do contrato anterior" por `contract_version` | Campo `price_kept` na mensalidade mantida | Achado do QA (TC-06): a regra por valor marcava também os meses anteriores ao "vale a partir de" |
| TL-06 | Busca por escola | Filtro por escola (lista), no lugar da busca por nome | Pedido do Ton em 16/12/2026, durante o QA |

**Defeitos achados e corrigidos:**

| Achado | Correção |
|---|---|
| Já na `main`: contrato de 12 meses que começa no meio do mês gerava 13 mensalidades (uma por mês do calendário tocado) | Número de mensalidades = meses de vigência (`termMonths`); `TestScheduleWholeTerm`, `TestScheduleAnnualAndLong` |
| Já na `main`: coleções do contrato fora da lista de exceções do vigia de escola (`tenantguard.go`) | `school_contracts`, `contract_charges` e `contract_ledger` entram em `globalCollections`, com o motivo |
| Editar contrato de valor combinado não tinha campo de valor | Campo "Valor por mês (R$)" (`contractEdit`, `fixedMonthly`) |
| TC-06: marca "valor do contrato anterior" em meses não mantidos; seletor "vale a partir de" ia além da última mensalidade | `price_kept`; seletor até a última mensalidade (`lastPeriodOf`) |
| TC-07: "R$ 32.400 de R$ 4.200 devidos" no total do mês | Texto separa o que entrou das mensalidades do mês |
| TC-09: "Esta escola ainda não tem contrato" depois de encerrar; menu "•••" vazio em mensalidade cancelada; encerrar com data futura | Texto "não tem contrato vigente" com o encerramento; menu só com ação; data até hoje |
| TC-11: em 768 px a tabela de 7 colunas cortava o botão da linha | Cartões até 900 px nas duas tabelas de mensalidades (`.bo-ct__cards-md`) |
| Regressão do próprio trabalho: sino devolvia `items: null` sem aviso | Lista nunca nula; `TestQuotaAlertsForCoordination` |

**Pendente:**

- PA-01: número do WhatsApp em `DIDAX_WHATSAPP` no deploy.
- Botões do backoffice têm 40 px de altura (padrão `.btn` do app inteiro), abaixo dos 44 px de alvo de toque. Não mexi: muda o app todo.
- Os totais do Financeiro não seguem os filtros (são sempre de todas as escolas).
- E2E: fora desta entrega.
