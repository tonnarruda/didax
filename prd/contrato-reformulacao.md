# PRD — Reformulação do contrato e das mensalidades (backoffice)

## 1. Identificação

| Campo | Valor |
|---|---|
| Documento | PRD de reformulação do contrato |
| Substitui em parte | SPEC-024 (`specs/024-backoffice-contrato/`), blocos **BL** (billing) e **CT-05/CT-07** |
| Mantém | CT-01..CT-04, CT-06, CT-08, CP-*, ON-*, EX-*, PO-01, PL-01 da SPEC-024 |
| Domínio | Backoffice do Didax (operação interna) + aviso no app da escola |
| Autor / decisor | Ton |
| Data | 16/12/2026 |
| Status | Aprovado em 16/12/2026 (falta só o número do WhatsApp, RN-19c) |

Legenda de status das regras: **CONFIRMADO** (decidido pelo Ton em 16/12/2026), **PROPOSTA** (recomendação
ainda não aprovada), **PENDENTE** (falta decisão), **DEPRECATED** (regra da SPEC-024 que deixa de valer).

## 2. Contexto e problema

A SPEC-024 (entregue em 15/12/2026) criou o contrato da escola a partir da proposta aceita e uma lista de
cobranças. Hoje:

- O sistema cria **uma cobrança por mês**, mas só **até o mês corrente** (`DueCharges`,
  `backend/internal/domain/contract/contract.go:304`). Os meses futuros não existem até chegarem.
- A cobrança só tem dois estados de pagamento: **paga** (com data e observação) ou **não paga**. O valor é fixo
  (`SetChargePaid`, `backend/internal/app/backoffice/contracts.go:292`).
- Editar o contrato só muda cobranças **ainda não geradas** (BL-05).

Problemas apontados pelo Ton:

1. **O fluxo não se explica.** Quem olha a tela não entende que as mensalidades aparecem sozinhas nem o que o
   operador faz em cada uma. A primeira cobrança parece "vir da proposta" e as demais parecem precisar ser
   lançadas.
2. **O recebimento pode não bater com o modelo.** Pagamento de vários meses de uma vez, adiantado, parcial ou
   com desconto não tem onde ser registrado; vira texto na observação.

**Fato importante:** nenhuma escola real pagou ainda (produção só tem escolas de teste, conforme registro de
15/12/2026). Os casos de recebimento acima são **previstos, não observados**. Por isso o escopo fica no mínimo
que cobre esses casos sem cálculo financeiro (sem juros, multa ou gateway).

## 3. Objetivo

Permitir que o operador do Didax veja, para cada escola, **quanto foi contratado, quanto entrou e quanto falta**
mês a mês durante toda a vigência, registrando qualquer recebimento real (integral, parcial, de vários meses,
adiantado, com desconto) **sem precisar de observação para explicar o número**.

## 4. Justificativa de negócio

- O Didax vai cobrar fora do sistema (CONFIRMADO). O backoffice é a **única** fonte de verdade de quem está em
  dia; se o registro não fecha, a operação perde dinheiro sem perceber.
- Pilotos com 1 a 3 escolas pequenas negociam condições especiais (meses grátis, desconto). Sem ajuste formal,
  a escola aparece "em atraso" injustamente e o painel perde credibilidade.
- Ver o ano inteiro dá previsão de receita para a sociedade (quanto entra em cada mês).

## 5. Personas envolvidas

| Persona | Papel nesta funcionalidade |
|---|---|
| Operador do Didax (backoffice) | Cria, edita, renova e encerra contrato; registra pagamentos e ajustes; acompanha atraso. Hoje é o Ton. |
| Direção / administração da escola | Vê aviso de mensalidade em atraso dentro do app. Não vê valores nem a lista de mensalidades. |
| Coordenação, professor, aluno | Não são afetados. Nunca veem aviso financeiro. |

## 6. Escopo

1. Cronograma de mensalidades gerado **inteiro** na criação do contrato.
2. Registro de **pagamento com valor**, que pode quitar uma ou várias mensalidades, inclusive futuras.
3. Mensalidade **parcialmente paga** fica em aberto com o saldo.
4. **Ajuste** (desconto ou isenção) com motivo.
5. Edição do contrato recalcula **só mensalidades futuras sem movimento**, a partir de um mês escolhido.
6. **Encerramento antecipado** cancela as mensalidades futuras.
7. **Renovação manual** a partir de contrato vencido ou vencendo.
8. **Aviso de atraso** à direção no app da escola após 5 dias.
9. Redesenho da aba Contrato e da página Financeiro para explicar o fluxo.

## 7. Fora de escopo

- Gateway de pagamento, boleto, Pix, nota fiscal e conciliação bancária automática (CONFIRMADO: cobrança fora).
- Juros e multa por atraso (CONFIRMADO: não entra na primeira versão).
- Multa de rescisão (CONFIRMADO: cancelamento só derruba as futuras).
- Cobrança variável por professor ativo ou por excedente de professores (CONFIRMADO: valor fixo pelas vagas).
- Renovação automática (CONFIRMADO: manual).
- Bloqueio automático de acesso ou de IA por atraso (CONFIRMADO: só alerta e aviso).
- Crédito a favor da escola (pagamento acima do devido) — ver RN-09.
- Envio de e-mail ou WhatsApp de cobrança.
- Qualquer mudança em créditos de IA (CP-* da SPEC-024 continua igual).

## 8. Regras de negócio

| ID | Regra | Status |
|---|---|---|
| RN-01 | **Valor da mensalidade é fixo pelo contrato:** `por_professor` = vagas × preço por professor; `valor_fechado` mensal = valor fechado. Não depende de quantos professores estão ativos no mês. | CONFIRMADO |
| RN-02 | **Cronograma inteiro na criação:** ao criar o contrato (pela proposta ou pelo atalho "Cadastrar contrato"), o sistema gera todas as mensalidades da vigência de uma vez, uma por mês, com vencimento no `billing_day` (1 a 28, padrão 10). A primeira não vence antes do início do contrato (regra atual mantida). | CONFIRMADO |
| RN-03 | **Vigência = meses da proposta** (campo `Months`, padrão 12, de 1 a 60) a partir do início. No atalho "Cadastrar contrato" e na renovação, o operador informa os meses (padrão 12). É o comportamento atual (`FromProposal`). | CONFIRMADO |
| RN-04 | **Anual à vista é exceção:** contrato `valor_fechado` por ano gera **uma** mensalidade por ciclo de 12 meses, no valor anual, vencendo no `billing_day` do primeiro mês do ciclo. | CONFIRMADO |
| RN-05 | **Pagamento:** o operador registra um pagamento com **data, valor recebido (R$) e observação opcional**, e escolhe as mensalidades que ele quita. O valor é distribuído da mensalidade **mais antiga para a mais nova** entre as escolhidas. | CONFIRMADO (aprovado em 16/12/2026) |
| RN-06 | **Pagamento parcial:** se o valor não quita a mensalidade, ela fica com **saldo em aberto** e continua contando para atraso depois do vencimento. Fica "paga" só quando o saldo chega a zero. | CONFIRMADO |
| RN-07 | **Pagamento adiantado:** mensalidade futura pode receber pagamento; ela fica "paga" antes do vencimento. | CONFIRMADO |
| RN-08 | **Ajuste:** o operador lança um ajuste numa mensalidade com **valor (R$) e motivo obrigatório** (ex.: "piloto: 1º mês grátis"). Isenção = ajuste do valor total. O ajuste reduz o devido; nunca o deixa negativo. | CONFIRMADO (aprovado em 16/12/2026) |
| RN-09 | **Pagamento acima do devido não é aceito:** o valor não pode passar da soma dos saldos das mensalidades escolhidas. Se a escola pagou a mais, o operador escolhe mais mensalidades (adiantado) ou registra o excedente na observação. | CONFIRMADO (aprovado em 16/12/2026) |
| RN-10 | **Desfazer:** pagamento e ajuste podem ser estornados pelo operador; o saldo volta. Tudo vai para a auditoria com autor e data. | CONFIRMADO (regra atual de desfazer, estendida) |
| RN-11 | **Situação da mensalidade** (calculada, nunca digitada): `a_vencer` (saldo > 0, antes do vencimento); `vencida` (saldo > 0, depois do vencimento); `paga` (saldo = 0 com algum pagamento); `isenta` (saldo = 0 só por ajuste); `cancelada` (RN-14). Indicador complementar **parcial** quando há pagamento e saldo > 0. | CONFIRMADO (aprovado em 16/12/2026) |
| RN-12 | **Situação financeira da escola** (CT-06 mantido): `em_atraso` se alguma mensalidade está `vencida`; senão `em_dia`; `sem_contrato` sem contrato vigente. Mensalidades futuras (`a_vencer`) nunca põem a escola em atraso. | CONFIRMADO |
| RN-13 | **Editar o contrato** (vagas, preço, dia de vencimento): o operador escolhe o **mês a partir do qual vale** (padrão: mês seguinte). O sistema recalcula o valor e o vencimento só das mensalidades a partir desse mês **sem pagamento nem ajuste**. As que têm movimento ficam como estão e aparecem marcadas "valor do contrato anterior". Gera nova versão do contrato (CT-05). Efeitos em créditos e vagas seguem CP-02. | CONFIRMADO (aprovado em 16/12/2026) |
| RN-14 | **Encerrar antes do fim:** o operador informa a data de encerramento e o motivo. Mensalidades de meses **depois** do mês de encerramento viram `cancelada` (ficam no histórico, sem valor devido). A do mês do encerramento e as anteriores continuam devidas, integrais, sem pró-rata. | CONFIRMADO (aprovado em 16/12/2026) |
| RN-15 | **Mensalidade cancelada com pagamento adiantado:** se uma mensalidade futura já tinha pagamento, o encerramento é bloqueado até o operador estornar ou realocar esse pagamento. | CONFIRMADO (aprovado em 16/12/2026) |
| RN-16 | **Contrato encerrado** deixa a escola `sem_contrato`; vagas, franquia e módulos ficam como estavam (campos soltos, como CT-08). Suspender continua decisão manual do operador. | CONFIRMADO (aprovado em 16/12/2026) |
| RN-17 | **Renovação manual:** contrato vencido ou vencendo em até 30 dias mostra a ação "Renovar", que abre os termos atuais para edição, com início no dia seguinte ao fim do contrato atual. Confirmar gera um **novo contrato** com novo cronograma (RN-02); o anterior fica no histórico. Nada renova sozinho. | CONFIRMADO (aprovado em 16/12/2026) |
| RN-18 | **Aviso de atraso no app:** quando alguma mensalidade está `vencida` há **5 dias ou mais**, direção e administração da escola veem um aviso no app. O aviso não mostra valores; some quando a escola volta a ficar `em_dia`. Coordenação, professor e aluno nunca veem. Nada é bloqueado. | CONFIRMADO |
| RN-19 | **O aviso vai no sininho** (notificações do app), não em banner. É um aviso **calculado na abertura do sino**, como o de créditos de IA (`creditsAlert`, `backend/internal/app/notifications/service.go:288`): existe enquanto houver mensalidade vencida há 5+ dias e some sozinho quando a escola fica `em_dia`, sem job. É do **núcleo** (não entra em `kindModules`): escola sem nenhum módulo pago também recebe. | CONFIRMADO (aprovado em 16/12/2026) |
| RN-19b | **Texto do aviso:** título "Mensalidade do Didax em atraso"; corpo "Há uma mensalidade vencida desde dd/mm. Se já foi paga, desconsidere. Dúvidas: fale com o Didax pelo WhatsApp." Sem valor. O aviso abre a conversa no WhatsApp do Didax (RN-19c), não uma tela do app (a escola não tem tela financeira). | CONFIRMADO (aprovado em 16/12/2026) |
| RN-19c | **Contato do aviso: WhatsApp do Didax**, como link `https://wa.me/<número>`. O número vem de configuração do servidor (variável de ambiente), não fica no código, para trocar sem deploy de código. Sem número configurado, o aviso sai sem o link e com "Dúvidas: fale com o Didax." | CONFIRMADO (WhatsApp); PENDENTE (número) |
| RN-21 | **Validade da proposta:** proposta nova vale **5 dias** a partir da criação (hoje 15, `DefaultValidity`, `backend/internal/domain/proposal/proposal.go:53`). O operador continua podendo mudar a data na proposta. | CONFIRMADO |
| RN-20 | Mensalidade e pagamento sempre em centavos de real; nenhuma conversão de câmbio aqui (câmbio só na margem de IA, EX-03). | CONFIRMADO (regra atual) |

**DEPRECATED (SPEC-024):**

- **BL-01** "uma cobrança por mês, do início até o mês corrente, gerada na leitura" → substituída por RN-02.
- **BL-03** "pagar = data + observação, valor integral" → substituída por RN-05..RN-10.
- **BL-04** situações `paga | em_aberto | vencida` → substituída por RN-11 (`em_aberto` vira `a_vencer`).
- **BL-05** "editar muda só cobranças ainda não geradas" → substituída por RN-13.
- O termo **"cobrança"** na interface passa a ser **"mensalidade"**: o Didax não emite cobrança (BL-07), e
  "cobrança" fazia parecer que o sistema cobrava.

## 9. Fluxos principais

**F1 — Contrato novo**

1. Operador aplica a proposta aceita (ou usa "Cadastrar contrato").
2. Sistema cria o contrato e **todas as mensalidades** da vigência.
3. Aba Contrato mostra o resumo (contratado no período, recebido, a receber, vencido) e o cronograma.

**F2 — Receber uma mensalidade**

1. Escola paga fora do sistema.
2. Operador clica em **"Registrar pagamento"** (na linha da mensalidade ou no topo do cronograma).
3. Informa data, valor e observação; a mensalidade da linha já vem marcada; pode marcar outras.
4. Sistema mostra, antes de confirmar, como o valor será distribuído e o saldo que sobra em cada mensalidade.
5. Confirma: mensalidades atualizam a situação; a escola sai de `em_atraso` se for o caso.

**F3 — Desconto ou isenção**

1. Operador abre a mensalidade e clica em **"Ajustar valor"**.
2. Informa valor do ajuste e motivo; confirma.
3. Mensalidade mostra valor contratado, ajuste e valor devido.

**F4 — Mudança de termos no meio da vigência**

1. Operador edita o contrato e escolhe "vale a partir de" (mês).
2. Sistema mostra quantas mensalidades serão recalculadas e quais ficam com o valor anterior (as que têm
   movimento).
3. Confirma: nova versão; mensalidades recalculadas.

**F5 — Encerramento antecipado**

1. Operador clica em **"Encerrar contrato"**, informa data e motivo.
2. Sistema lista as mensalidades que serão canceladas; bloqueia se alguma tem pagamento (RN-15).
3. Confirma: futuras `cancelada`; escola `sem_contrato`.

**F6 — Renovação**

1. Painel mostra contrato vencendo; operador abre a escola e clica em **"Renovar"**.
2. Ajusta termos se preciso; confirma. Novo contrato e novo cronograma.

**F7 — Atraso**

1. Mensalidade passa do vencimento sem quitar: escola `em_atraso` no backoffice (lista, painel, Financeiro).
2. No 5º dia de atraso, direção/administração passam a ver o aviso no app.
3. Pagamento registrado → aviso some.

## 10. Requisitos funcionais

| ID | Requisito |
|---|---|
| RF-01 | Gerar o cronograma completo (RN-02, RN-04) ao criar contrato por qualquer caminho (aplicar proposta, cadastrar direto, renovar). |
| RF-02 | Aba Contrato da escola: bloco de resumo com **Contratado no período**, **Recebido**, **A receber** e **Vencido**, e o cronograma com mês, vencimento, valor devido, recebido, saldo e situação. Mês corrente destacado. |
| RF-03 | Texto curto no topo do cronograma explicando o fluxo: "As mensalidades do contrato já estão todas aqui. Quando a escola pagar, registre o pagamento." |
| RF-04 | Ação "Registrar pagamento" (RN-05..RN-07, RN-09) com prévia da distribuição antes de confirmar. |
| RF-05 | Ação "Ajustar valor" (RN-08) com motivo obrigatório. |
| RF-06 | Histórico da mensalidade: pagamentos e ajustes com data, valor, autor e observação/motivo; cada um com "Estornar" (RN-10). |
| RF-07 | Edição do contrato com "vale a partir de" e prévia do impacto (RN-13). |
| RF-08 | Ação "Encerrar contrato" (RN-14..RN-16). |
| RF-09 | Ação "Renovar" (RN-17) em contrato vencido ou vencendo em 30 dias. |
| RF-10 | Página Financeiro (todas as escolas): filtros por situação (`vencida`, `a_vencer`, `paga`, parcial) e por mês; totais do mês (a receber, recebido, vencido); "Registrar pagamento" disponível na linha. |
| RF-11 | Painel `/inicio`: total a receber no mês, recebido no mês e vencido (como BL-06), mais "previsto nos próximos 3 meses". |
| RF-12 | Aviso de atraso no sininho da direção/administração (RN-18, RN-19, RN-19b), calculado na leitura das notificações. |
| RF-14 | Proposta nova nasce com validade de 5 dias (RN-21). |
| RF-13 | Auditoria de toda criação, edição, pagamento, ajuste, estorno, encerramento e renovação (regra atual BO-06). |

## 11. Requisitos não funcionais

- **Consistência:** registrar pagamento é atômico (todas as mensalidades atualizam ou nenhuma); dois operadores
  pagando a mesma mensalidade ao mesmo tempo não geram saldo negativo (checagem de versão, como `base` já
  usado no contrato).
- **Dinheiro em centavos inteiros**, sem ponto flutuante (regra atual).
- **Celular:** cronograma no padrão de tabela em cartões (`bo__table--cards`) já usado no backoffice; 375px
  sem rolagem horizontal.
- **Desempenho:** contrato de até 60 meses (limite atual `proposal.MaxMonths`) abre a aba em menos de 1 s.
- **Acessibilidade:** situação da mensalidade nunca só por cor (texto + cor).

## 12. Permissões e acessos

| Ação | Operador | Direção / admin | Coordenação | Professor / aluno |
|---|---|---|---|---|
| Ver contrato e mensalidades | Sim | Não | Não | Não |
| Registrar pagamento, ajuste, estorno | Sim | Não | Não | Não |
| Editar, encerrar, renovar contrato | Sim | Não | Não | Não |
| Ver aviso de atraso | — | Sim | Não | Não |

Rotas do backoffice continuam sob `operatorOnly` (401 para usuário da escola). A rota que informa o aviso ao app
devolve só "há atraso há X dias: sim/não", sem valores.

Papéis entre operadores (quem pode dar desconto) seguem pendentes da SPEC-016: hoje qualquer operador pode tudo.

## 13. Estados e exceções

| Situação | Comportamento |
|---|---|
| Escola sem contrato | Aba mostra "sem contrato" e os dois caminhos: aplicar proposta ou cadastrar direto. Sem aviso no app. |
| Contrato vencido sem renovação | Mensalidades anteriores continuam devidas; nenhuma nova é gerada; painel mostra "vencido". |
| Pagamento com valor zero ou negativo | Recusado: "Informe o valor recebido." |
| Pagamento acima do devido | Recusado com o valor máximo aceito (RN-09). |
| Pagamento com data futura | Recusado: "A data do pagamento não pode ser depois de hoje." |
| Ajuste maior que o devido | Recusado: "O ajuste não pode passar de R$ X." |
| Ajuste sem motivo | Recusado: campo obrigatório. |
| Mensalidade cancelada | Não aceita pagamento nem ajuste. |
| Editar contrato sem mensalidade futura livre | Edição salva; aviso "nenhuma mensalidade foi recalculada". |
| Encerrar com pagamento adiantado em mês cancelado | Bloqueado com a lista das mensalidades a estornar (RN-15). |
| Conflito de versão (outro operador mexeu) | 409 com "Alguém alterou este contrato. Recarregue." (padrão atual) |

## 14. Integrações e dependências

| Ponto | Impacto |
|---|---|
| `domain/contract` (`DueCharges`, `Charge`, `Status`, `Finance`) | Gera o cronograma inteiro; `Charge` ganha devido, recebido, ajustado e cancelada; status novo (RN-11). |
| `contract_charges` (Mongo) | Troca `paid_on/paid_note/paid_by` por movimentos (pagamentos e ajustes). Nova coleção de pagamentos, porque um pagamento quita várias mensalidades. |
| `app/backoffice/contracts.go` (`ensureCharges`, `SetChargePaid`, `ClearChargePaid`, `UpdateContract`, `Billing`) | Geração deixa de ser "na leitura" e passa a ser "na criação"; pagar/desfazer viram pagamento/ajuste/estorno; edição recalcula futuras. |
| Rotas `PUT/DELETE /charges/{id}/paid` | Substituídas por rotas de pagamento e ajuste. |
| `ContractPanel.jsx`, `BillingPage.jsx`, `HomePage.jsx` (backoffice) | Redesenho (RF-02..RF-11). |
| Notificações (`app/notifications`) | Novo aviso calculado de atraso para direção/administração (RF-12), no mesmo molde do `creditsAlert`; novo `Kind` do núcleo. Precisa ler a situação financeira da escola (hoje só o backoffice lê `contract_charges`). |
| Proposta: validade | `DefaultValidity` 15 → 5 dias (RN-21). Propostas já criadas mantêm a data gravada. |
| Créditos (CP-*), módulos, vagas | Sem mudança: o contrato continua mandando neles como hoje. |
| Proposta (`domain/proposal`) | Só a validade padrão (RN-21); a vigência já vem dos meses da proposta (RN-03). |

**Dados existentes:** em 15/12/2026 produção só tinha escolas de teste (sem migração). **Confirmar antes do
deploy** que nenhuma escola real entrou desde então. Se entrou: converter `paid_on` em um pagamento do valor
integral e gerar as mensalidades futuras que faltam.

## 15. Critérios de aceite

1. Ao aplicar uma proposta de 12 meses, a aba Contrato mostra 12 mensalidades, do mês de início ao 12º mês,
   cada uma com vencimento e valor = vagas × preço.
2. Contrato anual à vista de 12 meses mostra 1 mensalidade no valor anual.
3. Registrar um pagamento do valor exato de uma mensalidade a deixa `paga`; a escola em atraso só por ela volta
   a `em_dia`.
4. Registrar metade do valor deixa a mensalidade `a_vencer` (antes do vencimento) ou `vencida` (depois), com
   indicador **parcial** e saldo igual à outra metade.
5. Um pagamento do valor de 3 mensalidades, com as 3 marcadas, deixa as 3 `paga`, inclusive se forem meses
   futuros.
6. Um pagamento maior que a soma das mensalidades marcadas é recusado com o valor máximo aceito.
7. Ajuste do valor total com motivo deixa a mensalidade `isenta`; sem motivo, é recusado.
8. Estornar um pagamento devolve o saldo e a situação anterior; a auditoria registra autor e data.
9. Editar o preço com "vale a partir de" março recalcula só as mensalidades de março em diante sem movimento;
   uma de abril já paga continua com o valor antigo e aparece marcada "valor do contrato anterior".
10. Encerrar o contrato em junho cancela de julho em diante; junho e anteriores continuam devidas; a escola fica
    `sem_contrato`.
11. Encerrar com pagamento adiantado em agosto é bloqueado, listando agosto.
12. "Renovar" num contrato vencendo cria um novo contrato começando no dia seguinte ao fim e com novo cronograma;
    o anterior fica no histórico.
13. Com mensalidade vencida há 5 dias, a direção vê o aviso **no sininho**; a coordenação e o professor não veem;
    no 4º dia ninguém vê.
14. Após o pagamento que zera o atraso, o aviso some do sininho na próxima abertura.
14b. Escola sem nenhum módulo pago também recebe o aviso.
14c. Proposta criada hoje nasce com validade de hoje + 5 dias.
15. Usuário da escola chamando qualquer rota de mensalidade, pagamento ou ajuste recebe 401.
16. Mensalidades futuras `a_vencer` não colocam a escola em atraso nem aparecem como "vencido" no painel.
17. **Falsificação:** um pagamento com valor diferente do devido **nunca** deixa a mensalidade `paga` com saldo
    maior que zero, e uma mensalidade com saldo zero **nunca** aparece `vencida`.

## 16. Cenários de validação

| ID | Cenário | Esperado |
|---|---|---|
| V-01 | Contrato 10 vagas × R$ 240, início 15/02, `billing_day` 10 | 12 mensalidades de R$ 2.400; fevereiro vence 15/02, as demais dia 10 |
| V-02 | Escola paga R$ 7.200 em 05/03 marcando fev, mar, abr | Três `paga`; escola `em_dia` |
| V-03 | Escola paga R$ 1.000 de fevereiro em 20/02 | Fevereiro `vencida`, parcial, saldo R$ 1.400; escola `em_atraso` |
| V-04 | Piloto: isenção de fevereiro, motivo "1º mês grátis" | Fevereiro `isenta`; total contratado inalterado, devido −R$ 2.400 |
| V-05 | Em maio, contrato sobe para 12 vagas, vale a partir de junho; junho já pago | Junho mantém R$ 2.400 com marcação; julho em diante R$ 2.880 |
| V-06 | Encerrar em 10/09 com outubro pago adiantado | Bloqueado; após estornar outubro, out–jan `cancelada` |
| V-07 | Fevereiro vencida desde 10/02 | Aviso para a direção a partir de 15/02; não em 14/02 |
| V-08 | Coordenador da escola em atraso | Nenhum aviso |
| V-09 | Dois operadores registram pagamento da mesma mensalidade ao mesmo tempo | Um passa, o outro recebe 409; saldo nunca negativo |
| V-10 | Tela em 375px com 12 mensalidades e valores de 6 dígitos | Sem texto cortado nem rolagem horizontal |

## 17. Métricas de sucesso

| Métrica | Meta | Como medir |
|---|---|---|
| Recebimentos registrados sem precisar de observação para explicar valor | ≥ 90% nos 3 primeiros meses de piloto | Auditoria: pagamentos com observação contendo valor/parcela vs. total |
| Divergência entre "recebido" no backoffice e extrato bancário no fechamento do mês | R$ 0 | Conferência mensal do Ton |
| Tempo para registrar um pagamento | < 1 min | Observação no piloto |
| Escolas em atraso há mais de 30 dias sem ação do operador | 0 | Painel |

## 18. Riscos e pendências

| Tipo | Item | Mitigação / próximo passo |
|---|---|---|
| Risco | Construir parcial e ajuste sem caso real: pode sobrar complexidade que ninguém usa | Escopo mínimo (sem juros, multa, crédito a favor); revisar após 3 meses de piloto |
| Risco | Aviso à direção cria atrito com escola piloto em período de negociação | Isenção (RN-08) tira a mensalidade do atraso; aviso só a partir de 5 dias |
| Risco | Edição de contrato com muitas mensalidades com movimento deixa valores mistos difíceis de ler | Marcação "valor do contrato anterior" e prévia antes de confirmar |
| Risco | Escola real entrou em produção depois de 15/12 | Conferir antes do deploy; conversão descrita na seção 14 |
| PENDENTE | RN-19c: número do WhatsApp do Didax para a configuração (não está no repositório) | Ton informa no deploy |
| PENDENTE | Papéis entre operadores (quem pode dar desconto) | Fica com a SPEC-016 |
