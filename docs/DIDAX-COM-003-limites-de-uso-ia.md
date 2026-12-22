# DIDAX-COM-003 · Limites de uso da IA

Todos os limites e controles de uso da IA do Didax num lugar só: o que já está no produto, o que é só alerta e o que ainda depende de decisão. Complementa o [DIDAX-COM-001](DIDAX-COM-001-precificacao-escolas.md) (preço) e o [DIDAX-COM-002](DIDAX-COM-002-implementacao-cobranca-por-aluno.md) (implementação).

**Data:** 21/12/2026 · **Status:** limites 1 a 4 em produção; franquia mensal de IA (item 6, seção 6) implementada na branch `franquia-ia`; franquia de correção por aluno (seção 5) foi substituída pela franquia de IA, que vale para toda a IA exceto o Letramento.

## 1. Princípio

- **O professor usa a IA sem contador e sem saldo na tela.** Os limites existem contra abuso e para proteger a margem, não para racionar o uso normal.
- **Quem controla é a Didax, por escola.** A coordenação vê o uso como engajamento; números de saldo só aparecem para a gestão quando a escola paga por unidade (Letramento).
- **Ação que falha não conta.** Se a IA não entregou, nada é descontado.

## 2. Resumo dos limites

| # | Limite | Valor | Vale para | O que acontece ao atingir | Situação |
|---|---|---|---|---|---|
| 1 | **Ações de IA por semana** | **35 por turma do professor** (5 por dia × 7). Sem turma: 35 | Cada pessoa | Bloqueia até segunda-feira, com aviso | Em produção (PR #117) |
| 2 | Rajada por pessoa | 60 ações por minuto | Cada pessoa | Bloqueia por instantes ("tente em instantes") | Em produção |
| 3 | Teto da escola | 1.000 ações por hora | A escola inteira | Bloqueia a escola até a hora virar | Em produção |
| 4 | Correções do Letramento | Pacote comprado (ex.: 1.000 correções em 12 meses) | A escola | A correção do Letramento espera na fila | Em produção |
| 5 | Correção discursiva | Franquia de correção por aluno, somada no ano e na escola | A escola | — | Substituída pelo item 6 |
| 6 | **Franquia mensal de IA** | Valor em R$ por mês, definido pela Didax por contrato (sugestão: a reserva D-20) | A escola inteira, toda a IA exceto o Letramento | **Para a IA da escola** até virar o mês ou a Didax liberar extra | Implementada (`franquia-ia`) |

Alertas internos, que não bloqueiam ninguém (só a Didax vê):

| Alerta | Quando dispara | Onde aparece |
|---|---|---|
| IA acima do limite | Custo de IA do mês acima de **15%** do valor mensal do contrato | Backoffice: IA › Custo por escola |
| Uso excepcional | Acima de **20%** no mês e no mês anterior (COM-001 §8.4) | Backoffice: IA › Custo por escola |
| Uso justo por pessoa | Custo de uma pessoa acima de **US$ 15** no mês | Backoffice: IA › Uso justo |
| Pacote do Letramento | Escola sem correções, com 10% ou menos, ou vencendo em 30 dias | Backoffice e aviso à gestão da escola |
| Saldo na Anthropic | Saldo disponível não cobre a reserva do mês das escolas | Backoffice: Financeiro › Saldo no provedor |

## 3. Limite semanal de ações (item 1)

**Regra:** cada pessoa tem **35 ações de IA por turma por semana**. A semana vai de segunda a domingo, no horário de Brasília, e renova na segunda à 0h.

| Professor com | Ações por semana |
|---|---|
| Nenhuma turma (recém-convidado) | 35 |
| 1 turma | 35 |
| 2 turmas | 70 |
| 3 turmas | 105 |
| 8 turmas | 280 |

Coordenação e direção não têm turma e ficam com 35 (usam principalmente o chat).

**O que conta como 1 ação:** um pedido do professor, não as chamadas técnicas que a IA faz por dentro.

| Conta | Não conta |
|---|---|
| Gerar plano de aula, plano anual, sequência | Correção de provas (por questão, individual, leitura de prova impressa) |
| Revisar ou adaptar plano com IA | Sugestão de devolutiva na correção |
| Gerar prova, banco de questões, recuperação | Tudo do Letramento (tem pacote próprio) |
| Gerar material (slides, fichas) | Ação que falhou (é devolvida) |
| Gerar ou editar quiz | Repetir o mesmo pedido após queda de conexão |
| Mensagem no chat (Tuco) | |

**Por que semanal e não diário:** é comum o professor planejar a semana de uma vez. Com 5 por dia, um professor de 1 turma que prepara 5 aulas, 1 prova e 1 quiz no domingo seria bloqueado; com 35 na semana, não. O total do mês é o mesmo.

**O que o professor vê:** nada até atingir. Ao atingir: *"Você atingiu o limite de uso da IA desta semana. Ele renova na segunda-feira."*

**Onde se ajusta:** Backoffice › Configurações › IA › "Ações de IA por turma por semana". A alteração vale na hora e fica no histórico.

**Quanto isso custa no máximo:** 35 ações de plano de aula custam cerca de R$ 0,77 por turma por semana. Mesmo um professor que use o limite inteiro só em provas fica abaixo de R$ 10 por turma por mês.

## 4. Limites de rajada e da escola (itens 2 e 3)

Já existiam e continuam:

- **60 ações por minuto por pessoa:** impede scripts e cliques repetidos.
- **1.000 ações por hora por escola** (`AI_SCHOOL_QUOTA`): teto de segurança. Antes do limite semanal, uma única pessoa podia gastar até ~R$ 22 por hora e travar a IA dos colegas; com o limite semanal, isso deixa de ser possível.

## 5. Correção discursiva: franquia de correção por aluno (proposta, substituída pela franquia de IA da seção 6)

### 5.1 Por que é preciso

A correção discursiva é o único custo de IA que cresce sem teto: alunos × matérias × provas × questões. Medição em produção em 21/12/2026: 5 provas de 20 discursivas, 20 alunos cada, corrigidas pela IA (Sonnet 5.5).

| Item | COM-001 §4.1 | Medido em produção |
|---|---|---|
| Correção de 1 resposta discursiva | R$ 0,005 | **R$ 0,0070** |
| Prova de 20 discursivas, por aluno | R$ 0,12 | **R$ 0,14** |
| Gerar prova de 20 questões | ~R$ 0,046 | **R$ 0,059** |

Custos em R$ 6,40 por dólar. A geração é desprezível; a correção domina.

Escola de 680 alunos no Core (R$ 3.332/mês), 12 matérias no Médio e 9 no Fundamental:

| Cenário de provas | IA ÷ receita |
|---|---|
| Realista: 1 prova por matéria por mês, 4 discursivas | **7,6%** |
| 1 prova por matéria por mês, 20 discursivas | 23% |
| Pior caso: 2 provas por matéria por mês, 20 discursivas | **43%** |

Sem franquia, o preço por aluno não se sustenta no pior caso. Na escola do contrato mínimo (R$ 990), o pior caso chega a 43%.

### 5.2 Como seria

- **Saldo da escola, não do aluno nem do professor:** franquia × alunos × meses de vigência. Ex.: 680 alunos × 30 × 12 = **244.800 correções no ano**. Picos de semana de prova são compensados pelos meses calmos; uma matéria que usa mais é compensada por outra que usa menos.
- **Conta 1 correção:** cada resposta discursiva de um aluno que recebeu nota da IA. Objetiva, em branco, corrigida à mão ou com falha da IA não contam.
- **Professor não vê nada.** A coordenação vê o total do ano, a projeção ("dura até o fim do contrato" ou "acaba em setembro") e o uso por segmento e matéria, sem nome de professor.
- **Comunicado em provas, não em respostas:** "equivale a 1 prova por matéria por mês com 3 questões discursivas".

### 5.3 Números sugeridos (custo medido, planejamento pelo COM-001)

| Franquia (respostas por aluno por mês) | Core: IA ÷ R$ 4,90 | Gestão: IA ÷ R$ 7,90 |
|---|---|---|
| 30 | **7,9%** | 4,9% |
| 40 | 9,3% | 5,8% |
| 65 | 13,0% | **8,0%** |

Considera a franquia usada até o fim. Na escola do contrato mínimo (202 alunos), 30 respostas dão 8,5%.

**Sugestão:** **30 no Core e 65 no Gestão**, calculadas sobre os alunos reais com piso de 150. Excedente a **R$ 0,025 por resposta** (R$ 250 por 10.000), o que deixa a IA em ~30% do preço do excedente. Com isso, o pior caso da escola de 680 alunos cai de 43% para 19%.

### 5.4 Decisões pendentes dos sócios

1. Franquia de 30 (Core) e 65 (Gestão), ou outro número.
2. Ao acabar o saldo: **cobrar o excedente** na fatura seguinte (recomendado: o professor nunca é parado) ou **bloquear** a correção por IA até a compra de um pacote.
3. Contar por aluno (mais simples de explicar) ou por resposta diferente enviada à IA (respostas iguais são agrupadas).
4. Franquia de contrato de valor fechado sem número de alunos (rede pública): escrita no contrato.

## 6. Franquia mensal de IA por escola (item 6)

Decisão do Ton (21/12/2026): em vez da franquia só de correção, a Didax libera **um valor em reais por mês** para a escola, e **toda a IA** desconta dele, **exceto o Letramento** (pacote próprio). Ex.: escola de 200 alunos, franquia de IA de R$ 150/mês. Acabou, **a IA para**; a escola precisa ver a franquia secando.

| Regra | Como ficou |
|---|---|
| Valor | Por escola, em R$ por mês. Ao aplicar o contrato, a escola sem franquia recebe a reserva sugerida (D-20) como ponto de partida; o operador ajusta em Contratos › escola › **Franquia de IA**. 0 desliga. |
| Consumo | O custo real de cada chamada ao modelo (o mesmo do painel de consumo), em dólar, convertido pelo câmbio do cadastro na hora da leitura. Inclui chamadas que falharam (o custo existe). Letramento fora. |
| Mês | Calendário, horário de Brasília. Zera no dia 1º. Não acumula sobra. |
| Ao acabar | Toda rota de IA responde 429 `ai_budget_exhausted`: "A IA da escola atingiu o limite deste mês. Fale com a coordenação. O limite renova em 01/MM." A leitura de folha escaneada com discursivas não vai à IA: a página fica para o professor digitar. Correção em lote já enviada termina (pode passar um pouco do valor). |
| Extra | O operador libera R$ a mais só no mês corrente (**Liberar mais neste mês**), com motivo; fica na auditoria (`ia.franquia_extra`). |
| Quem vê | Coordenação e direção: cartão **IA do Didax neste mês** no Início, em **percentual** com previsão ("acaba em 27/12") e data de renovação; nunca valores em reais. Avisos no sino aos 80% e aos 100%. Professor: só a mensagem ao bater no limite. Didax: valores em reais no contrato e alerta no Painel (aviso ≥ 80%, crítico esgotado). |
| Limite semanal | Continua (item 1): a franquia protege a margem; o semanal impede uma pessoa de gastar a franquia da escola sozinha. |

Pontos de atenção:

- O contador do mês só existe a partir da subida da franquia: o gasto de dezembro anterior à subida não entra.
- R$ 150 para 200 alunos é ~15% de um contrato de R$ 990, acima da meta de 8% do COM-001. O sistema aceita qualquer valor; a sugestão automática parte da reserva.
- Como o custo é em dólar e convertido na leitura, uma troca de câmbio no meio do mês muda o percentual já usado.

## 7. Reserva na Anthropic

O saldo pré-pago na Anthropic é da Didax. O backoffice mostra, por contrato e somado, quanto reservar no mês (Financeiro › Saldo no provedor) e o aporte sugerido. A fórmula atual (COM-002 D-20) usa o custo de correção do COM-001 e deve passar a usar o medido (R$ 0,0070 por resposta) e a franquia de IA de cada escola.

## 8. O que muda para quem

| Quem | O que vê |
|---|---|
| Professor | Nada no uso normal. Aviso só se atingir o limite semanal, a franquia do mês da escola ou se o Letramento estiver sem pacote |
| Coordenação e direção | Cartão **IA do Didax neste mês** (percentual, previsão, renovação) e avisos aos 80% e 100%; cartão do Letramento (saldo de correções) |
| Didax (backoffice) | Franquia por escola em R$ (definir, liberar extra), alerta no Painel, custo por escola e % do contrato, uso justo por pessoa, pacotes, reserva na Anthropic, parâmetro do limite semanal |
