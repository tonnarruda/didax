# Cobrança do Didax: preço por professor e créditos de IA (v2)

14 de dezembro de 2026 · Ton

Substitui a v1 ([cobranca-ia.md](cobranca-ia.md)), escrita com custos de referência de 27/11. Esta versão usa o custo da IA medido em chamadas reais e propõe o preço. Não trata de implementação.

## Resumo

- **A IA custa pouco por professor.** Um professor muito ativo custa cerca de **R$ 4 por mês** em IA, medido em chamadas reais. A v1 estimava R$ 26.
- **O custo da IA deixou de limitar o preço.** O preço sai do valor percebido e do mercado, não da conta de tokens.
- **Proposta para escola privada:** de **R$ 45 a R$ 60 por professor por mês**, em contrato anual, com um mínimo de 10 professores por escola.
- **A IA vem inclusa numa franquia de 300 créditos por professor por mês**, somados num saldo único da escola. Ela cobre com folga o professor muito ativo.
- **O professor não vê crédito.** Só a coordenação vê o saldo. O professor recebe um aviso apenas se a escola inteira estiver perto do fim da franquia.
- **O peso de cada ação continua em créditos**, com no mínimo 1 crédito por ação. O crédito é um freio contra abuso, não um preço.
- **Com pró-labore de 30% do faturamento entre os 3 sócios, a empresa empata com cerca de 6 escolas.** Uma escola de 10 professores a R$ 49,90 é um contrato de **R$ 499 por mês (R$ 5.988 por ano)**. Para cada sócio tirar cerca de R$ 10 mil por mês, contando o lucro distribuído, são precisas cerca de **87 escolas** assim, ou **70** a R$ 59,90 (ver Projeções).

## A decisão que falta antes de tudo

Os valores que circularam na reunião de 08/12 ("R$ 240 por professor" e "R$ 3.700 por escola") **não dizem se são por mês ou por ano.** Isso muda tudo:

| Valor citado | Se for por mês | Se for por ano |
|---|---|---|
| R$ 240 por professor | Muito acima do mercado (ferramentas avulsas custam de R$ 30 a R$ 100 por mês) | R$ 20 por mês: abaixo do que um professor paga sozinho numa ferramenta avulsa |
| R$ 3.700 por escola | Fora da realidade de escola pequena | Cerca de R$ 308 por mês: uma escola de 7 professores a R$ 45 |

Proposta desta versão: **R$ 3.700 é o valor anual de uma escola pequena, e o preço de referência é por professor por mês.**

## O que mudou desde a v1

| | v1 (27/11) | v2 (hoje) |
|---|---|---|
| Base de custo | Valores de referência, sem medição | Chamadas reais registradas pelo Didax |
| Custo de um professor muito ativo | R$ 26 por mês | Cerca de R$ 4 por mês |
| Gerar plano de aula | 9 créditos | 6 créditos, mais 1 das perguntas antes de gerar |
| Revisar ou adaptar plano | 4 créditos | 1 crédito |
| Mensagem ao Tuco | 5 créditos | 1 crédito |
| Custo de 1 crédito para o Didax | US$ 0,02 (de referência) | Cerca de US$ 0,003 (medido) |
| Franquia por professor | 100 créditos | 300 créditos |
| Assento mínimo pela regra dos 15% | R$ 80 | Qualquer preço acima de R$ 30 cabe |

Três coisas explicam a queda:
- A revisão de plano e o Tuco passaram a usar um modelo mais barato (Haiku 5.5).
- A revisão ganhou proteções que impedem a IA de apagar partes do plano, e o resultado ficou confiável nesse modelo (teste com IA real em 14/12).
- Os pesos foram revistos com o custo medido.

## Quanto a IA custa de verdade

Custo médio por chamada, medido no Didax (câmbio de R$ 6,00):

| Ação | Modelo | Custo por chamada | Em reais | Chamadas medidas |
|---|---|---|---|---|
| Gerar plano de aula | Sonnet 5 | US$ 0,015 | R$ 0,09 | 12 |
| Perguntas antes de gerar o plano | Haiku 5.5 | US$ 0,0001 | R$ 0,001 | 18 |
| Revisar ou adaptar plano | Haiku 5.5 | US$ 0,0013 | R$ 0,008 | 133 |
| Gerar questões (lote de até 10) | Sonnet 5.5 | US$ 0,003 | R$ 0,02 | 29 |
| Gerar prova (lote de até 10) | Sonnet 5.5 | US$ 0,002 | R$ 0,01 | 4 |
| Mensagem ao Tuco | Haiku 5.5 | US$ 0,0008 | R$ 0,005 | 14 |
| Correção por foto (por folha) | Haiku 5.5 | **não medido** | | |

A correção por foto foi medida a US$ 0,023 por folha quando usava o Sonnet 5 (60 chamadas). Hoje ela usa o Haiku 5.5, que custa cerca de 20 vezes menos por token. A estimativa é de US$ 0,002 por folha, **mas precisa ser medida no piloto.** É a ação de maior risco de custo (ver Riscos).

Gerar plano anual, sequência de aulas, material e quiz têm poucas medições confiáveis. A conta abaixo usa estimativas para eles, e o peso deles no total é pequeno.

## Créditos: o que são

O crédito é a unidade que controla o uso de IA da escola. Ele não aparece na fatura e não tem preço para o cliente: a escola paga pelo professor, e a franquia de créditos vem inclusa.

| Ação | Créditos |
|---|---|
| Gerar plano de aula | 6, mais 1 das perguntas antes de gerar |
| Revisar, ajustar ou adaptar plano (TEA, TDAH, baixa alfabetização) | 1 |
| Plano anual | 7 |
| Sequência de aulas da unidade | 5 |
| Gerar questões, prova ou recuperação | 4 por lote de até 10 questões |
| Correção por foto | 1 por bloco de 4 folhas |
| Correção de questões abertas | 1 por bloco de 5 entregas |
| Material ou slides | 1 |
| Quiz (gerar ou editar com IA) | 2 |
| Feedback para aluno | 1 |
| Mensagem ao Tuco | 1 |

Falha da IA não consome crédito: o Didax devolve o crédito e absorve o custo.

### Por que não baixar para menos de 1 crédito por ação

A impressão de que "1 crédito por ação é caro" vem da tela, não do custo. Uma revisão custa ao Didax R$ 0,008. O que incomoda é o professor ver o saldo cair a cada clique e passar a evitar a IA.

A solução proposta é **esconder o saldo do professor e dar uma franquia folgada**, não zerar o peso:
- O sistema não aceita peso zero, e uma ação sem peso fica sem freio. O limite de uso justo hoje só avisa, não bloqueia: uma conta sem freio pode gastar a franquia da escola inteira.
- Com 300 créditos por mês, um professor pode fazer 300 revisões. Ninguém chega perto disso.

## Uso de um professor muito ativo

| Uso no mês | Créditos | Custo real |
|---|---|---|
| 12 planos de aula gerados | 84 | US$ 0,18 |
| 30 revisões ou adaptações | 30 | US$ 0,05 |
| 4 provas de 10 questões | 16 | US$ 0,03 |
| Correção por foto de 150 folhas | 38 | US$ 0,30 (estimado) |
| 40 mensagens ao Tuco | 40 | US$ 0,03 |
| 1 plano anual e 2 sequências | 17 | US$ 0,05 (estimado) |
| 4 materiais e 2 quizzes | 8 | US$ 0,02 (estimado) |
| **Total** | **233** | **cerca de US$ 0,65 (R$ 4)** |

Nesse uso, cada crédito custa ao Didax cerca de US$ 0,003. A maior parte do custo está em gerar planos e corrigir provas.

## Proposta de preço

### Escola privada

- **De R$ 45 a R$ 60 por professor por mês**, em contrato anual.
- **Mínimo de 10 professores** por escola (R$ 450 a R$ 600 por mês).
- **Franquia de 300 créditos por professor por mês**, somados no saldo da escola.
- Inclui o Didax Essencial. Os módulos pagos (Engajamento, Família, Vida escolar) são cobrados à parte, como em [modulos-produto.md](modulos-produto.md).

Por que nessa faixa:
- Um professor paga cerca de R$ 30 por mês, sozinho, numa ferramenta avulsa de plano de aula com IA (ver Referência de mercado).
- A escola leva mais que isso: painel da coordenação, diagnóstico por habilidade da BNCC, correção por foto e histórico da escola. Quem paga é a gestão.
- Abaixo de R$ 30 o Didax se compara com ferramenta grátis; acima de R$ 60, ainda sem referência de cliente, a venda fica difícil.

### Prefeitura

- A referência de R$ 65.000 por ano precisa ser convertida em **professores atendidos**, para comparar com a escola privada.
- Com a comissão de cerca de 40%, entram para o Didax cerca de R$ 39.000 por ano. Para ficar em R$ 45 por professor por mês, esse contrato cobre até cerca de 70 professores.
- Mesma franquia de 300 créditos por professor.

### Professor individual (se seguirmos por esse caminho)

- De **R$ 29 a R$ 39 por mês**, com franquia menor (150 créditos).
- É a faixa que o professor já compara, então o preço não tem muita margem para ser diferente.
- Depende das mudanças no produto descritas na análise de venda para professor: cadastro aberto, conta individual e cobrança automática.

### Piloto

- Sem cobrança, com franquia de cortesia de 300 créditos por professor.
- **Anunciar o preço desde o início**, para medir a reação da escola a um número concreto e não a uma hipótese.
- O piloto mede o que nenhuma conta resolve: quanto um professor de verdade usa por mês e quanto a escola aceita pagar.

## Franquia e margem

A regra da v1 continua: **o custo da IA não passa de 15% do preço do assento, mesmo se a franquia inteira for usada.** Com o custo medido (US$ 0,003 por crédito):

| Assento (R$/professor/mês) | Custo máximo de IA com 300 créditos | Peso da IA no preço |
|---|---|---|
| R$ 30 | R$ 5,40 | 18% |
| R$ 45 | R$ 5,40 | 12% |
| R$ 60 | R$ 5,40 | 9% |

A R$ 30 (professor individual), a franquia precisa cair para 150 créditos para ficar dentro dos 15%.

Esta tabela olha só a IA. Impostos, taxas, infraestrutura e pró-labore estão na seção seguinte.

## Custos da operação, pró-labore e projeções

Os preços dos serviços abaixo são de tabela, consultados de memória: **conferir antes de usar**. Câmbio de R$ 6,00.

### Custos fixos por mês

| Item | Até 30 escolas | Acima de 30 escolas | Observação |
|---|---|---|---|
| Render: API em plano pago | R$ 42 a 150 | R$ 150 a 300 | O plano gratuito de hoje dorme e perde os arquivos a cada deploy |
| Render: Postgres com backup | R$ 120 a 300 | R$ 300 a 600 | Substitui o banco gratuito, que não tem backup |
| Armazenamento de fotos e áudios | R$ 30 | R$ 60 | |
| Vercel Pro | R$ 120 | R$ 120 | O plano gratuito não permite uso comercial |
| GitHub | R$ 0 a 72 | R$ 72 | |
| E-mail transacional (convites, avisos) | R$ 0 a 120 | R$ 120 | |
| Domínio e Apple Developer (app iOS) | R$ 55 | R$ 55 | Google Play é pago uma vez só (US$ 25) |
| E-mail corporativo (3 pessoas) | R$ 105 a 150 | R$ 150 | |
| Contador (Simples, empresa de serviço) | R$ 300 a 700 | R$ 700 a 1.000 | |
| Certificado digital e conta bancária da empresa | R$ 20 a 80 | R$ 80 | |
| **Total usado nas projeções** | **R$ 1.400** | **R$ 2.700** | |

Gasto único no início: cerca de **R$ 5.000** com jurídico (termos de uso, contrato com a escola e adequação à LGPD). Esse valor é um palpite e precisa de orçamento.

### Impostos: Simples Nacional, Anexo III

Uma empresa de software no Simples paga pelo **Anexo III** quando a folha, que inclui o pró-labore, é de pelo menos 28% do faturamento (o "fator R"). Abaixo disso, paga pelo Anexo V, que começa em 15,5%. **O pró-labore de 30% do faturamento existe para manter a empresa no Anexo III.**

| Faturamento dos últimos 12 meses | Alíquota nominal | Parcela a deduzir | Alíquota efetiva |
|---|---|---|---|
| Até R$ 180 mil | 6% | — | 6% |
| De R$ 180 mil a R$ 360 mil | 11,2% | R$ 9.360 | de 6% a 8,6% |
| De R$ 360 mil a R$ 720 mil | 13,5% | R$ 17.640 | de 8,6% a 11,1% |
| De R$ 720 mil a R$ 1,8 milhão | 16% | R$ 35.640 | de 11,1% a 14,0% |

Alíquota efetiva = (faturamento de 12 meses × alíquota nominal − parcela a deduzir) ÷ faturamento de 12 meses. A contribuição patronal ao INSS já está dentro da guia do Simples no Anexo III. Cada sócio recolhe 11% de INSS e o imposto de renda sobre o próprio pró-labore, como pessoa física.

**Confirmar com o contador:** o enquadramento da atividade, o cálculo do fator R e a regra do primeiro ano de empresa, que usa a média dos meses já faturados.

### Um contrato: escola de 10 professores a R$ 49,90

Valor do contrato: 10 × R$ 49,90 = **R$ 499,00 por mês**, ou **R$ 5.988,00 no contrato anual**.

Para onde vai cada mensalidade:

| Item | Por mês | % do contrato |
|---|---|---|
| Faturamento | R$ 499,00 | 100% |
| Simples (6%) | R$ 29,94 | 6,0% |
| Taxa de pagamento (1%) | R$ 4,99 | 1,0% |
| Inadimplência (2%) | R$ 9,98 | 2,0% |
| IA, pior caso (10 × R$ 5,40) | R$ 54,00 | 10,8% |
| Pró-labore (30%) | R$ 149,70 | 30,0% |
| **Sobra para custos fixos e lucro** | **R$ 250,39** | **50,2%** |

O mesmo contrato ao longo do tempo (valores somados no período):

| Período | Faturamento | Simples | Taxa e inadimplência | IA | Pró-labore (total) | Pró-labore por sócio | Sobra para custos fixos e lucro |
|---|---|---|---|---|---|---|---|
| 1 mês | R$ 499,00 | R$ 29,94 | R$ 14,97 | R$ 54,00 | R$ 149,70 | R$ 49,90 | R$ 250,39 |
| 3 meses | R$ 1.497,00 | R$ 89,82 | R$ 44,91 | R$ 162,00 | R$ 449,10 | R$ 149,70 | R$ 751,17 |
| 6 meses | R$ 2.994,00 | R$ 179,64 | R$ 89,82 | R$ 324,00 | R$ 898,20 | R$ 299,40 | R$ 1.502,34 |
| 8 meses | R$ 3.992,00 | R$ 239,52 | R$ 119,76 | R$ 432,00 | R$ 1.197,60 | R$ 399,20 | R$ 2.003,12 |
| 12 meses | R$ 5.988,00 | R$ 359,28 | R$ 179,64 | R$ 648,00 | R$ 1.796,40 | R$ 598,80 | R$ 3.004,68 |

Os custos fixos são da empresa, não de cada contrato: **6 contratos como este pagam os custos fixos** de até 30 escolas (R$ 1.400 por mês), e **11 contratos** pagam os de acima de 30 escolas (R$ 2.700). A IA está no pior caso; no uso típico, a sobra por contrato passa de R$ 270 por mês.

### Premissas das projeções da empresa

| Premissa | Valor |
|---|---|
| Contrato | Escola de 10 professores a R$ 49,90 (R$ 499 por mês) |
| Piloto | 3 escolas, grátis, de janeiro a março de 2027; 2 viram pagantes em abril |
| Início da cobrança (mês 1) | Abril de 2027 |
| Escolas novas por mês, a partir do mês 1 | Conservador: 1. Base: 2. Otimista: 4 |
| Pró-labore | 30% do faturamento, dividido igualmente entre os 3 sócios |
| IA | R$ 5,40 por professor por mês (pior caso: franquia inteira usada) |
| Taxa de pagamento e inadimplência | 1% e 2% do faturamento |
| Custos fixos | Tabela acima, inclusive durante o piloto; R$ 5.000 de jurídico no início |
| Cancelamentos | Nenhum: os contratos são anuais |
| Prefeituras | Fora da conta: entram como ganho além do projetado |

"Lucro no mês" é o que sobra depois de todos os custos e do pró-labore. "Renda por sócio" é o pró-labore mais um terço do lucro do mês, como se todo o lucro fosse distribuído. O caixa acumulado começa negativo com o piloto (três meses sem receita) e o jurídico.

### Cenário conservador: 1 escola nova por mês

| Marco | Escolas | Faturamento no mês | Faturamento acumulado | Pró-labore por sócio | Lucro no mês | Caixa acumulado | Renda por sócio |
|---|---|---|---|---|---|---|---|
| 1 mês (abr/27) | 3 | R$ 1.497 | R$ 1.497 | R$ 150 | −R$ 649 | −R$ 10.335 | −R$ 67 |
| 3 meses (jun/27) | 5 | R$ 2.495 | R$ 5.988 | R$ 250 | −R$ 148 | −R$ 10.881 | R$ 200 |
| 6 meses (set/27) | 8 | R$ 3.992 | R$ 16.467 | R$ 399 | R$ 603 | −R$ 9.823 | R$ 600 |
| 8 meses (nov/27) | 10 | R$ 4.990 | R$ 25.948 | R$ 499 | R$ 1.104 | −R$ 7.866 | R$ 867 |
| 12 meses (mar/28) | 14 | R$ 6.986 | R$ 50.898 | R$ 699 | R$ 2.105 | −R$ 946 | R$ 1.400 |

### Cenário base: 2 escolas novas por mês

| Marco | Escolas | Faturamento no mês | Faturamento acumulado | Pró-labore por sócio | Lucro no mês | Caixa acumulado | Renda por sócio |
|---|---|---|---|---|---|---|---|
| 1 mês (abr/27) | 4 | R$ 1.996 | R$ 1.996 | R$ 200 | −R$ 398 | −R$ 10.084 | R$ 67 |
| 3 meses (jun/27) | 8 | R$ 3.992 | R$ 8.982 | R$ 399 | R$ 603 | −R$ 9.379 | R$ 600 |
| 6 meses (set/27) | 14 | R$ 6.986 | R$ 26.946 | R$ 699 | R$ 2.105 | −R$ 4.565 | R$ 1.400 |
| 8 meses (nov/27) | 18 | R$ 8.982 | R$ 43.912 | R$ 898 | R$ 3.107 | R$ 1.148 | R$ 1.934 |
| 12 meses (mar/28) | 26 | R$ 12.974 | R$ 89.820 | R$ 1.297 | R$ 5.110 | R$ 18.584 | R$ 3.001 |

### Cenário otimista: 4 escolas novas por mês

| Marco | Escolas | Faturamento no mês | Faturamento acumulado | Pró-labore por sócio | Lucro no mês | Caixa acumulado | Renda por sócio |
|---|---|---|---|---|---|---|---|
| 1 mês (abr/27) | 6 | R$ 2.994 | R$ 2.994 | R$ 299 | R$ 102 | −R$ 9.584 | R$ 334 |
| 3 meses (jun/27) | 14 | R$ 6.986 | R$ 14.970 | R$ 699 | R$ 2.105 | −R$ 6.374 | R$ 1.400 |
| 6 meses (set/27) | 26 | R$ 12.974 | R$ 47.904 | R$ 1.297 | R$ 5.110 | R$ 5.951 | R$ 3.001 |
| 8 meses (nov/27) | 34 | R$ 16.966 | R$ 79.840 | R$ 1.697 | R$ 5.813 | R$ 17.876 | R$ 3.634 |
| 12 meses (mar/28) | 50 | R$ 24.950 | R$ 167.664 | R$ 2.495 | R$ 9.820 | R$ 51.145 | R$ 5.768 |

Em todos os marcos, o faturamento dos últimos 12 meses fica abaixo de R$ 180 mil, então o Simples fica em 6%.

### O que as projeções mostram

- **A empresa empata cedo.** O lucro do mês fica positivo a partir de 6 escolas como a do exemplo. O caixa mais negativo é de cerca de R$ 10.900 (conservador, junho de 2027). Esse é o dinheiro que os sócios precisam colocar no início.
- **No primeiro ano de cobrança, a renda por sócio fica baixa:** de R$ 1.400 a R$ 5.800 por mês no 12º mês, conforme o cenário.
- **A meta que importa é a renda dos sócios.** Para cada sócio tirar cerca de R$ 10 mil por mês, contando o lucro distribuído:

| Preço por professor | Escolas de 10 professores | Faturamento por mês |
|---|---|---|
| R$ 49,90 | 87 | R$ 43.400 |
| R$ 59,90 | 70 | R$ 41.900 |

- **No cenário otimista, a meta chega cerca de 22 meses depois do início da cobrança (início de 2029). No base, cerca de 43 meses (fim de 2030). No conservador, cerca de 7 anos.**
- **R$ 59,90 em vez de R$ 49,90** aumenta a renda por sócio em cerca de 26% no mesmo cenário (no base, no 12º mês: de R$ 3.000 para R$ 3.800). O risco é perder escolas na negociação.

### Pró-labore abaixo do salário mínimo

Nos primeiros meses, 30% do faturamento dividido por 3 dá menos que um salário mínimo por sócio (R$ 150 no primeiro mês de cobrança, no cenário conservador). O pró-labore não deve ficar abaixo do salário mínimo, que é a base mínima de contribuição ao INSS. Três salários mínimos só cabem em 30% do faturamento a partir de cerca de **R$ 16.300 por mês**, perto de 33 escolas de 10 professores.

Até lá, há duas saídas, a decidir com o contador:
1. **Só um sócio recebe pró-labore** (um salário mínimo), o que mantém o fator R acima de 28% até o faturamento passar de cerca de R$ 5.800 por mês. Os outros dois recebem pela distribuição de lucro, quando houver.
2. **Os três recebem um salário mínimo** e a empresa banca a diferença com o caixa dos sócios nos primeiros meses.


## Exemplo prático

**Colégio Exemplo** (fictício): 20 professores, assento de **R$ 45 por professor por mês**, franquia de 300 créditos por professor.

- Mensalidade: 20 × R$ 45 = **R$ 900** (R$ 10.800 por ano).
- Franquia do mês: 20 × 300 = **6.000 créditos**, num saldo único.

### Mês normal

| | Créditos |
|---|---|
| 12 professores muito ativos, cerca de 230 cada | 2.760 |
| 8 professores ocasionais, cerca de 50 cada | 400 |
| **Uso do mês** | **3.160 de 6.000** |

Custo de IA para o Didax: 3.160 × US$ 0,003 = US$ 9,50, cerca de **R$ 57**, ou **6% da mensalidade**.

### Mês de provas

Além do uso normal, cada professor corrige por foto as provas de suas turmas: cerca de 3.000 folhas na escola, ou 750 créditos. O uso vai a cerca de 3.900 créditos, ainda dentro da franquia. Custo de IA: cerca de R$ 70, ou 8% da mensalidade.

Com 300 créditos por professor, a escola quase nunca chega ao fim da franquia. O pacote extra vira exceção.

## Pacotes extras

Para a escola que usa mais do que a franquia num mês.

| Pacote | Créditos | Custo máximo para o Didax | Preço sugerido |
|---|---|---|---|
| P | 1.000 | cerca de R$ 18 | R$ 80 |
| M | 3.000 | cerca de R$ 54 | R$ 200 |
| G | 10.000 | cerca de R$ 180 | R$ 600 |

Os preços dos pacotes são sugestão e devem ser revistos depois do piloto.

## Regras do saldo

- **O professor não vê o saldo de créditos.** Ele vê um aviso só quando a escola está perto do fim da franquia, e o motivo quando a IA estiver bloqueada.
- **A coordenação e a direção veem o saldo** e podem dividir a franquia entre os professores.
- **Virada:** a franquia renova no dia 1 de cada mês. O que sobra não acumula.
- **Créditos extras** duram 12 meses e só são usados depois da franquia do mês.
- **Aviso** para a direção e para o operador do Didax quando o saldo chega a 80%.
- **Ao chegar a 100%:** a IA para, e o resto do Didax continua funcionando. O operador do backoffice pode liberar créditos extras na hora, com o motivo registrado.
- **Falha da IA não consome crédito.**
- **Só professores e coordenação usam a IA.** Alunos não têm acesso.

## Referência de mercado

Preços encontrados em blogs e agregadores, **não confirmados nas páginas oficiais**. Confirmar antes de usar numa proposta.

| Ferramenta | Para quem | Preço |
|---|---|---|
| Teachy (Brasil) | Professor | Cerca de R$ 30 por mês no plano anual, R$ 40 no mensal; plano grátis com créditos diários |
| MagicSchool | Professor | Cerca de US$ 100 por ano no plano pago; preço de escola negociado |
| Khanmigo | Professor | Gratuito |
| Estuda.com, Arco | Escola | Não divulgam preço |

Não há referência pública de preço para plataforma de escola com correção de provas e diagnóstico, que é a categoria do Didax. O preço de escola deve ser validado em conversa com as escolas do piloto.

Fontes:
- [Teachy é gratuito? (Profez)](https://profez.com.br/teachy-e-gratuito)
- [Khanmigo em português (Khan Academy)](https://blog.khanacademy.org/pt-br/?p=20898)
- [Magic School AI (Plisio)](https://plisio.net/pt/ai/magic-school-ai)
- [IA na educação: escolas privadas e aplicativos internacionais (Correio 24 Horas)](https://www.correio24horas.com.br/estudio-correio/ia-na-educacao-a-tecnologia-que-personaliza-o-ensino-e-transforma-a-sala-de-aula-0125)

## Riscos

- **Correção por foto sem medição.** Se a correção no Haiku custar perto do que custava no Sonnet (US$ 0,023 por folha), 300 créditos usados só em correção custariam cerca de R$ 165 por professor por mês. Medir nas primeiras semanas do piloto, antes de fechar o preço.
- **Conversas longas com o Tuco.** Cada mensagem reenvia a conversa inteira, então o custo por mensagem cresce com o tamanho da conversa. Hoje ele é baixo (US$ 0,0008), mas pode ser preciso limitar o tamanho da conversa.
- **Câmbio.** O custo é em dólar e o preço em real. A conta usa R$ 6,00; rever se o dólar passar de R$ 6,60.
- **Troca de modelo.** Voltar a revisão de plano para o Sonnet multiplicaria o custo dela por cerca de 20. Ainda caberia no preço, mas pediria rever os pesos.
- **Ritmo de vendas.** As projeções dependem de quantas escolas entram por mês, e esse número ainda não tem histórico. O piloto deve medir quanto tempo leva para fechar uma escola.
- **Cancelamentos.** As projeções não têm cancelamento porque os contratos são anuais. A partir das primeiras renovações, em 2028, perder 10% das escolas por ano reduz bastante as projeções.
- **Custos de vender e de atender.** Visitas, viagens, material de venda e suporte não estão nas projeções, além do tempo dos sócios.
- **Medições pequenas.** Várias ações têm poucas chamadas medidas, e todas vieram de um ambiente de teste. Rever com 30 dias de uso real do piloto.

## Decisões em aberto

1. Se os valores de R$ 240 e R$ 3.700 são por mês ou por ano.
2. O preço por professor dentro da faixa de R$ 45 a R$ 60, e o mínimo de professores por escola.
3. A franquia por professor: proposta de 300 créditos.
4. Esconder o saldo de créditos do professor (proposta: sim).
5. Se o Didax vai vender também para o professor individual.
6. Os preços dos pacotes extras.
7. Quantos professores o contrato de R$ 65.000 da prefeitura atende.
8. Como pagar o pró-labore enquanto 30% do faturamento não cobre um salário mínimo por sócio: só um sócio recebe, ou os três recebem e o caixa cobre a diferença.
9. Quanto cada sócio coloca no início para cobrir o caixa negativo, cerca de R$ 10.900, ou R$ 3.650 por sócio.
