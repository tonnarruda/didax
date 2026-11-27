# Cobrança do uso de IA por escola

Proposta de como a escola paga pela IA do Didax. Não trata de implementação.

## Resumo

- A escola paga **por professor por mês** (assento), e a IA vem **incluída como uma franquia de créditos**.
- A franquia é da escola, não do professor: professores × créditos por professor, somados num saldo único.
- Quando a franquia acaba, a escola compra **pacotes de créditos extras**.
- A escola nunca vê dólar nem token. Ela vê créditos.

## Por que créditos, e não o custo real

- **A fatura fica previsível.** "R$ X por professor" cabe no orçamento da escola. "US$ 0,085 por plano" não.
- **Trocar de modelo não muda o preço.** O custo por chamada muda quando o modelo ou o preço da Anthropic muda (só em 26/11 o modelo foi trocado duas vezes). Com créditos, a mudança fica do lado do Didax: ajusta-se o peso da ação, não o contrato.
- **O professor não deixa de usar a IA.** Com cobrança por consumo, ele evita usar, e a IA é o motivo de ele usar o produto.
- **Protege o caixa.** O crédito da Anthropic é pré-pago e compartilhado entre as escolas. Sem franquia, uma escola pode gastar o saldo de todas.

## Premissas

- **Câmbio padrão: R$ 6,00 por dólar.**
- **Custo por chamada:** valores de referência definidos em 27/11/2026, que servem de base para toda a conta abaixo. A coluna "Medido" mostra o que se observou com a IA real em 26/11, com uma chamada de cada tipo.

| Ação | Valor de referência | Em reais | Medido em 26/11 |
|---|---|---|---|
| Gerar plano de aula | US$ 0,085 | R$ 0,51 | US$ 0,061 |
| Perguntas antes de gerar o plano | US$ 0,080 | R$ 0,48 | ~US$ 0,006 (estimado) |
| Gerar avaliação | US$ 0,056 | R$ 0,34 | US$ 0,036 |
| Revisar ou adaptar plano | US$ 0,080 | R$ 0,48 | ~US$ 0,017 |
| Demais ações: plano anual, correção por foto, material, banco de questões, sequência de aulas, feedback, mensagem ao Tuco | US$ 0,097 | R$ 0,58 | não medido |

Os valores de referência estão acima do medido, o que dá folga. Nas perguntas e na revisão, a folga é grande (13 e 4,7 vezes): se o valor real ficar perto do medido, há espaço para baixar os créditos dessas ações.

## Tabela de créditos

**1 crédito = US$ 0,02 de custo de IA (R$ 0,12).** O peso de cada ação é o custo de referência ÷ US$ 0,02, arredondado para cima.

| Ação | Custo de referência | Créditos |
|---|---|---|
| Gerar plano de aula (inclui as perguntas antes) | US$ 0,165 | 9 |
| Gerar avaliação | US$ 0,056 | 3 |
| Revisar, ajustar ou adaptar plano (TEA, TDAH…) | US$ 0,080 | 4 |
| Plano anual | US$ 0,097 | 5 |
| Correção de prova por foto | US$ 0,097 por prova | 5 por prova |
| Gerar material ou slides | US$ 0,097 | 5 |
| Gerar questões (banco) | US$ 0,097 | 5 |
| Gerar aulas da unidade (sequência) | US$ 0,097 | 5 |
| Feedback para aluno | US$ 0,097 | 5 |
| Mensagem ao Tuco | US$ 0,097 por mensagem | 5 por mensagem |

Revisar os pesos todo mês com o custo real do painel de gasto do backoffice.

## Franquia por professor

Um professor que usa a IA toda semana gasta, por mês, mais ou menos:

| Uso | Créditos |
|---|---|
| 12 planos de aula | 12 × 9 = 108 |
| 12 revisões ou adaptações | 12 × 4 = 48 |
| 4 avaliações | 4 × 3 = 12 |
| 8 mensagens ao Tuco | 8 × 5 = 40 |
| 1 material e 1 sequência de aulas | 2 × 5 = 10 |
| **Total de um professor muito ativo** | **218 créditos ≈ US$ 4,36 (~R$ 26)** |

Proposta: **franquia de 100 créditos por professor por mês, somados na escola.** Nem todo professor usa toda semana, e o professor muito ativo usa o que os ocasionais deixam.

## Preço e margem

**Regra: o custo de IA não pode passar de 15% do preço do assento**, considerando a franquia inteira consumida (o pior caso).

- 100 créditos × US$ 0,02 = US$ 2,00 por professor → **R$ 12,00 de custo máximo**.
- Para esse custo ficar em 15% do preço, o **assento precisa ser de pelo menos R$ 80 por professor por mês**.
- Fórmula geral: **franquia que cabe = 1,25 × preço do assento** (em créditos).

| Assento (R$/professor/mês) | Franquia com IA ≤ 15% do preço | O que cabe, em planos por professor |
|---|---|---|
| R$ 30 | 37 créditos | ~4 planos |
| R$ 45 | 56 créditos | ~6 planos |
| R$ 60 | 75 créditos | ~8 planos |
| R$ 80 | 100 créditos | ~11 planos |
| R$ 100 | 125 créditos | ~14 planos |
| R$ 160 | 200 créditos | ~22 planos |

O preço do assento é decisão comercial. A tabela só mostra quanta franquia cada preço sustenta.

## Exemplos por escola (franquia de 100 créditos)

| Escola | Professores | Franquia/mês | Custo máximo de IA/mês |
|---|---|---|---|
| Pequena | 10 | 1.000 créditos | US$ 20 (R$ 120) |
| Média | 30 | 3.000 créditos | US$ 60 (R$ 360) |
| Grande | 80 | 8.000 créditos | US$ 160 (R$ 960) |

## Exemplo prático

**Colégio Exemplo** (fictício): 30 professores, assento de **R$ 80 por professor por mês** e franquia de **100 créditos por professor**.

- Mensalidade: 30 × R$ 80 = **R$ 2.400**.
- Franquia do mês: 30 × 100 = **3.000 créditos**, num saldo único da escola.

### A semana da Profa. Ana (5º ano)

| O que ela fez | Créditos |
|---|---|
| 2 planos de aula gerados | 2 × 9 = 18 |
| 1 adaptação para TEA | 1 × 4 = 4 |
| 1 avaliação de frações | 1 × 3 = 3 |
| **Total da semana** | **25** |

No mês, a Ana usa cerca de **100 créditos**: exatamente a parte dela na franquia. Custo de IA para o Didax: 100 × US$ 0,02 = **US$ 2,00 (R$ 12)**.

### Mês normal (março)

| | Créditos |
|---|---|
| 18 professores ativos, ~130 créditos cada | 2.340 |
| 12 professores ocasionais, ~30 créditos cada | 360 |
| **Uso do mês** | **2.700 de 3.000** |

- Sobram 300 créditos, que **não passam para abril**.
- A escola paga **R$ 2.400**.
- Custo de IA do Didax: 2.700 × US$ 0,02 = US$ 54 (R$ 324), ou **13,5% da mensalidade**.

### Mês de provas (junho)

No fim do bimestre o uso sobe: além do uso normal, os professores geram avaliações e corrigem provas por foto.

O uso normal da escola é de 90 créditos por dia (2.700 no mês). Em cima disso entram 150 avaliações (150 × 3 = 450 créditos) e a correção por foto de 200 provas (200 × 5 = 1.000 créditos).

| Dia | O que acontece | Créditos no período | Saldo usado |
|---|---|---|---|
| 1 | A franquia renova: 3.000 créditos | — | 0 |
| 1–15 | Uso normal | +1.350 | 1.350 |
| 16–18 | Uso normal + 150 avaliações geradas | +270 +450 | 2.070 |
| 19–20 | Uso normal + correção de 30 provas | +180 +150 | 2.400 (**80%**) |
| 20 | **Aviso** para a direção e para o operador do Didax | — | |
| 21–22 | Uso normal + correção de 84 provas | +180 +420 | 3.000 (**100%**) |
| 22 | **IA bloqueada.** O professor vê "A cota de IA da escola acabou este mês". O resto do Didax funciona. | — | |
| 22 | A coordenação pede um **pacote M (1.500 créditos, R$ 400)**. O operador libera no backoffice, com motivo registrado. | — | |
| 23–30 | Uso normal + correção das últimas 86 provas | +720 +430 | 4.150 (3.000 da franquia + 1.150 do pacote) |
| 1/jul | A franquia renova. Os **350 créditos que sobraram do pacote** continuam valendo por 12 meses. | — | |

**Fatura de junho:** R$ 2.400 (mensalidade) + R$ 400 (pacote) = **R$ 2.800**.

**Conta do Didax em junho:**

| | Valor |
|---|---|
| Receita da escola | R$ 2.800 |
| Custo de IA (4.150 × US$ 0,02 = US$ 83) | − R$ 498 |
| **Sobra antes dos outros custos** | **R$ 2.302** |
| Peso da IA na receita | 17,8% |

No mês de provas, a IA passa dos 15% porque a escola usou mais do que a franquia. O pacote cobre esse excesso: sem ele, o Didax arcaria com 1.150 créditos (US$ 23, R$ 138) sem receber nada.

## Pacotes extras

Para quando a franquia do mês acaba.

| Pacote | Créditos | Custo máximo | Preço sugerido | Margem bruta |
|---|---|---|---|---|
| P | 500 | US$ 10 (R$ 60) | R$ 150 | 60% |
| M | 1.500 | US$ 30 (R$ 180) | R$ 400 | 55% |
| G | 5.000 | US$ 100 (R$ 600) | R$ 1.200 | 50% |

Na prática a margem é maior, porque o crédito comprado nem sempre é usado.

## Regras do saldo

- **Virada:** a franquia renova no dia 1 de cada mês. **A franquia que sobra não acumula.**
- **Créditos extras** duram 12 meses e são gastos só depois da franquia do mês.
- **Aviso** para a direção e o operador quando o saldo chega a 80%.
- **Ao chegar a 100%:**
  - o professor vê "A cota de IA da escola acabou este mês. Fale com a coordenação.";
  - o restante do produto continua funcionando;
  - o operador do backoffice pode liberar créditos extras na hora.
- **Chamada que falhou também consome**, porque a Anthropic cobra por ela. Se a falha foi da IA (saída inválida), o Didax devolve o crédito à escola e absorve o custo.
- **Só professores e coordenação usam a IA.** Alunos não têm acesso, então a franquia é dimensionada só pelos professores.

## Liberação de créditos

Quem libera é o **operador do backoffice**. Cada liberação registra:

- escola, quantidade de créditos e motivo (pacote vendido, cortesia, piloto, compensação);
- quem liberou e quando, na auditoria do backoffice.

**Piloto:** franquia de cortesia, sem cobrança, para medir o uso real antes de fixar o preço.

## Saldo da Anthropic (lado do Didax)

- O crédito da Anthropic é pré-pago. O Didax compra crédito suficiente para cobrir a **soma das franquias do mês mais os extras vendidos**.
- **Comprometido** = franquias + extras liberados. **Disponível** = crédito comprado − gasto real. O disponível precisa ficar sempre acima do comprometido ainda não gasto.
- A Anthropic não tem API de saldo. O crédito comprado é informado à mão no backoffice, e o gasto vem do registro de uso do Didax.

## Riscos

- **Câmbio.** O custo é em dólar e o preço em real. A conta usa R$ 6,00; rever a tabela se o dólar passar de R$ 6,60 (10% acima).
- **Valores de referência sem medição.** As ações a US$ 0,097 não foram medidas, e perguntas e revisão estão bem acima do medido. Rever depois de 30 dias de piloto: o custo pode ser menor (folga desnecessária encarece o assento) ou maior (prejuízo).
- **Tuco caro por mensagem.** A 5 créditos por mensagem, uma conversa de 20 mensagens custa 100 créditos, a franquia inteira de um professor. Além disso, cada mensagem reenvia a conversa inteira, então conversas longas ficam ainda mais caras. Pode ser preciso limitar o tamanho da conversa.
- **Assento alto.** Com estes custos, a franquia de 100 créditos pede assento de pelo menos R$ 80. Com um assento menor, a franquia cai (tabela de preço e margem) ou o custo de IA passa de 15%.
- **Troca de modelo.** Um modelo mais caro exige subir os pesos ou o preço. Um mais barato, como o Haiku, mostrou qualidade insuficiente para plano e avaliação (teste de 26/11).

## Decisões em aberto

1. Preço do assento por professor.
2. Franquia por professor (a tabela de preço e margem mostra quanto cada assento sustenta).
3. Se a franquia que sobra acumula para o mês seguinte (proposta: não).
4. Se créditos extras vêm só em pacotes ou também como "pagar o que exceder".
5. Duração e tamanho da franquia de cortesia do piloto.
6. Se o Tuco entra na franquia ou tem um limite próprio de mensagens.
