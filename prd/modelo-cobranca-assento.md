# Modelo de cobrança por assento

16 de dezembro de 2026 · Ton

Este documento reúne o que já foi decidido sobre cobrar a escola por professor ("assento"): o preço, o que está incluído, a franquia de IA, cada custo que sai da mensalidade, o contrato e dois exemplos de contratação.

Fontes: [cobranca-ia-v2.md](cobranca-ia-v2.md), [modulos-produto.md](modulos-produto.md), [contrato-reformulacao.md](contrato-reformulacao.md) e [calibracao-creditos-ia.md](calibracao-creditos-ia.md).

## Decisões aplicadas em 16/12/2026

| Item | Antes | Agora | Onde |
|---|---|---|---|
| Valor de referência de 1 crédito | US$ 0,02 | **US$ 0,009** | `MicroUSDPerCredit`, `backend/internal/domain/credits/credits.go:21` |
| Franquia sugerida na proposta | 200 créditos por professor | **300 créditos por professor** | `DefaultCreditsPerTeacher`, `backend/internal/domain/proposal/proposal.go:56` |
| Pesos | tabela v8 | **tabela v9** (correção por foto: 3 créditos por folha) | `backend/internal/domain/credits/credits.go` |

**A referência não muda o custo da IA.** Ela é a régua usada em dois lugares: a calibração dos pesos e o custo máximo de IA que a proposta mostra. Quanto custa de verdade cada ação está na seção "Todos os custos", e não depende dela.

**O que US$ 0,009 quer dizer na proposta.** A proposta estima o custo máximo de IA como a franquia inteira a US$ 0,009 por crédito: 300 créditos × US$ 0,009 × R$ 6 = **R$ 16,20 por professor por mês**. Ela alerta quando esse custo passa de 15% do valor. Isso só deixa de acontecer com assento a partir de R$ 108:

| Assento | Teto de IA por professor pela referência | Peso no preço | Alerta da proposta |
|---|---|---|---|
| R$ 45,00 | R$ 16,20 | 36% | sim |
| R$ 49,90 | R$ 16,20 | 32% | sim |
| R$ 59,90 | R$ 16,20 | 27% | sim |
| R$ 108,00 | R$ 16,20 | 15% | não |

Com a faixa de preço proposta, de R$ 45 a R$ 60, **toda proposta vai mostrar o alerta**. O alerta não bloqueia a venda, mas deixa de distinguir proposta boa de proposta ruim. O custo real mais alto que foi medido é de R$ 9,90 por professor, com a franquia inteira gasta em correção por foto.

**O que US$ 0,009 quer dizer na calibração.** A tela marca:
- **"prejuízo"**: ações que custam mais de US$ 0,009 por crédito. Nenhuma ação está nessa faixa hoje.
- **"folga"** (peso alto): ações que custam menos de US$ 0,0045 por crédito. São todas, menos revisar plano (US$ 0,0047) e correção por foto (US$ 0,0055).

A sugestão da tela passa a ser **baixar** pesos: correção por foto de 3 para 2 por folha, discursivas de 2 para 1 e redação de 8 para 4. Os pesos v9 continuam em vigor. **Não siga essas sugestões sem decidir antes.** Com 2 créditos por folha, a franquia inteira em correção por foto custa R$ 14,85 por professor, 25% de um assento de R$ 59,90.

**Tabela já salva.** A franquia de 300 é só a sugestão para quem ainda não salvou a tabela de preços do backoffice. Se alguém já salvou com 200, o operador precisa trocar o valor na aba "Tabela de preços". No banco local de QA não há tabela salva. Em produção, não verifiquei.

## O que é um assento

- **Um assento é uma vaga de professor no contrato.** A mensalidade é o número de vagas vezes o preço por professor (RN-01). Ela não muda com o número de professores ativos no mês: a escola paga a vaga mesmo se ela estiver vazia.
- **Ocupam vaga** o professor ativo e o convidado que ainda não entrou (`TeacherSeats.Used`, `backend/internal/app/backoffice/teachers.go:23`). O professor desativado libera a vaga. Coordenação, direção, secretaria e alunos não ocupam vaga.
- **O limite de vagas é aplicado.** Quando a escola chega ao limite, o sistema recusa mais um professor com a mensagem "A escola chegou ao limite de N professores do plano". A escola recebe um aviso quando a ocupação passa de 90%. Limite 0 quer dizer sem limite.
- **O cadastro de professor passa pelo operador do backoffice** (`adduser.go:162` e a reativação, `service.go:265`). Não verifiquei se a escola tem outro caminho para cadastrar professor que não passe pelo limite.

## Preço

| Cliente | Forma de cobrança | Valor proposto | Franquia de IA |
|---|---|---|---|
| Escola privada | Por professor | R$ 45 a R$ 60 por professor por mês, em contrato anual, com mínimo de 10 professores | 300 créditos por professor por mês |
| Prefeitura | Valor fechado, por mês ou por ano | R$ 65.000 por ano. Descontada a comissão de cerca de 40%, entram cerca de R$ 39.000 | 300 créditos por professor |
| Professor individual (se houver) | Assinatura | R$ 29 a R$ 39 por mês | 150 créditos |
| Piloto | Sem cobrança, com o preço anunciado desde o início | — | 300 créditos de cortesia |

O sistema calcula a proposta assim: professores × (preço do nível + Letramento) − desconto (`backend/internal/domain/proposal/proposal.go:23`). Antes da primeira proposta, a tabela de preços do backoffice precisa ser preenchida: ela começa zerada.

O assento inclui o nível contratado e a franquia de IA. Os módulos pagos (Engajamento, Família, Vida escolar e Letramento) são cobrados à parte e ainda não têm preço. Os nomes dos níveis também não batem: o documento de módulos fala em "Essencial", e o sistema vende "Core" e "Gestão" (`backend/internal/domain/school/modules.go:80-88`).

## Todos os custos de um assento

### 1. IA (Anthropic)

O custo de cada ação foi medido com a Anthropic real no QA de 16/12/2026 e convertido a R$ 6,00 por dólar.

| Ação | Modelo | Créditos (v9) | Custo por uso | Custo por crédito |
|---|---|---|---|---|
| Perguntas antes do plano | Haiku 5.5 | 1 | US$ 0,0003 | US$ 0,0003 |
| Gerar plano de aula | Haiku 5.5 | 6 | US$ 0,0058 | US$ 0,0010 |
| Revisar ou adaptar plano | Haiku 5.5 | 1 | US$ 0,0047 | US$ 0,0047 |
| Plano anual | Haiku 5.5 | 7 | US$ 0,0030 | US$ 0,0004 |
| Sequência de aulas | Haiku 5.5 | 5 | US$ 0,0015 | US$ 0,0003 |
| Gerar questões, prova ou recuperação (lote de 10) | Haiku 5.5 | 4 | US$ 0,0017 a 0,0029 | US$ 0,0004 a 0,0007 |
| Material | Haiku 5.5 | 1 | US$ 0,0020 | US$ 0,0020 |
| Quiz (gerar ou editar) | Haiku 5.5 | 2 | US$ 0,0012 a 0,0015 | US$ 0,0007 |
| Devolutiva ao aluno | Haiku 5.5 | 1 | US$ 0,0004 | US$ 0,0004 |
| **Correção por foto (por folha)** | Sonnet 5.5 | **3** | **US$ 0,0165** | **US$ 0,0055** |
| Correção de discursivas (por entrega) | Sonnet 5.5 | 2 | US$ 0,008 | US$ 0,0040 |
| Correção de redação (produção textual) | Sonnet 5.5 | 8 | US$ 0,0315 | US$ 0,0039 |
| Correção de redação ENEM | Haiku 5.5 | 4 | US$ 0,0023 | US$ 0,0006 |
| Transcrição do manuscrito | Haiku 5.5 | 1 | US$ 0,0011 | US$ 0,0011 |
| Proposta de produção textual | Haiku 5.5 | 3 | US$ 0,0018 | US$ 0,0006 |

Valores de correção medidos com o cache de prompt, a partir da 2ª folha da mesma prova. A 1ª folha custa US$ 0,029. A medição da correção de redação é anterior ao cache.

**Custo de IA por professor por mês, em três cenários:**

| Cenário | Créditos usados | Custo em US$ | Custo em R$ |
|---|---|---|---|
| Professor muito ativo (abaixo) | 275 | US$ 0,90 | **R$ 5,38** |
| Pior caso medido: a franquia inteira em correção por foto (100 folhas) | 300 | US$ 1,65 | **R$ 9,90** |
| Teto pela referência (o que a proposta mostra): 300 × US$ 0,009 | 300 | US$ 2,70 | **R$ 16,20** |

Uso do professor muito ativo no mês:

| Uso | Créditos | Custo |
|---|---|---|
| 12 planos de aula, com as perguntas | 84 | US$ 0,073 |
| 30 revisões ou adaptações | 30 | US$ 0,141 |
| 4 provas de 10 questões | 16 | US$ 0,007 |
| Correção por foto de 40 folhas | 120 | US$ 0,660 |
| 1 plano anual e 2 sequências | 17 | US$ 0,006 |
| 4 materiais e 2 quizzes | 8 | US$ 0,010 |
| **Total** | **275** | **US$ 0,90 (R$ 5,38)** |

Neste uso, 73% do custo é a correção por foto. Daqui em diante, as contas usam o **pior caso medido, R$ 9,90 por professor**. Com os pesos v9, nenhuma combinação de ações gasta mais que isso dentro da franquia. A linha "se a IA chegar à referência" mostra a conta com R$ 16,20, que é o que a proposta exibe. Esse valor só seria alcançado se os pesos baixassem para o que a calibração sugere agora.

**Outros custos de IA:**
- **Falhas.** Quando uma chamada da IA falha, o crédito volta para a escola e o Didax paga o custo. Esse custo não foi medido com uso real.
- **Câmbio.** O custo é em dólar. A R$ 6,60 por dólar, o pior caso sobe de R$ 9,90 para R$ 10,89 por professor.
- **Crédito pré-pago na Anthropic.** A conta da Anthropic é pré-paga, então é preciso manter saldo antes de usar. Isso afeta o caixa, não o custo.

### 2. Impostos e taxas (proporcionais à mensalidade)

| Item | % da mensalidade | Observação |
|---|---|---|
| Simples Nacional, Anexo III | 6% | Vale até R$ 180 mil de faturamento em 12 meses. De R$ 180 mil a R$ 360 mil, a alíquota efetiva vai de 6% a 8,6% |
| Taxa do meio de pagamento | 1% | Boleto ou PIX; estimativa |
| Inadimplência | 2% | Estimativa; ainda não há histórico |
| Pró-labore | 30% | Mantém a empresa no Anexo III (fator R de pelo menos 28%). Se a folha ficar abaixo de 28% do faturamento, a empresa passa ao Anexo V, que começa em 15,5% |

O pró-labore não é custo do assento, mas sai de cada mensalidade. Por isso entra nas contas.

### 3. Infraestrutura (fixa, rateada por professor)

Preços de tabela consultados de memória. **Conferir antes de usar.** Câmbio de R$ 6,00. Os itens seguem a infraestrutura real do Didax: API no Render, banco no MongoDB Atlas, arquivos no Cloudflare R2 e front-end na Vercel.

| Item | Por mês | Observação |
|---|---|---|
| Render: API em plano pago (Standard) | R$ 150 | O plano gratuito usado hoje dorme depois de 15 minutos parado e perde os arquivos a cada deploy |
| MongoDB Atlas M10, com backup | R$ 342 | Hoje é o M0, gratuito e sem backup. Precisa mudar antes do primeiro cliente |
| Cloudflare R2: fotos de provas e áudios | R$ 30 | |
| Vercel Pro (app, backoffice e landing) | R$ 120 | O plano gratuito não permite uso comercial |
| GitHub Team (3 pessoas) | R$ 72 | |
| E-mail transacional (convites e avisos) | R$ 120 | |
| Domínio e Apple Developer | R$ 55 | |
| **Total de infraestrutura** | **R$ 889** | Vale até cerca de 30 escolas. Acima disso, API e banco precisam de planos maiores |

Como a infraestrutura não cresce com cada professor, o custo por professor depende de quantos professores pagantes dividem a conta:

| Professores pagantes na base | Infra por professor por mês |
|---|---|
| 100 (10 escolas de 10) | R$ 8,89 |
| **200 (premissa dos exemplos)** | **R$ 4,45** |
| 500 | R$ 1,78 |

### 4. Custos administrativos (fixos, fora dos exemplos)

| Item | Por mês |
|---|---|
| Contador (Simples, empresa de serviço) | R$ 700 |
| E-mail corporativo (3 pessoas) | R$ 150 |
| Certificado digital e conta bancária | R$ 80 |
| **Total** | **R$ 930** |

Há também um gasto único de cerca de R$ 5.000 com jurídico no início. Os exemplos abaixo mostram quantos contratos iguais pagam esses R$ 930 por mês.

### 5. Custos que ficaram fora da conta

Venda e implantação (visitas, viagens, material de venda), suporte e a comissão de parceiro. A comissão de cerca de 40% só aparece no contrato de prefeitura.

## Exemplo 1: escola com 10 professores

Contrato anual com 10 vagas e franquia de 3.000 créditos por mês (10 × 300), num saldo único da escola.

| Por mês | R$ 49,90 por professor | % | R$ 59,90 por professor | % | **R$ 79,90 por professor** | % |
|---|---|---|---|---|---|---|
| **Mensalidade** | **R$ 499,00** | 100% | **R$ 599,00** | 100% | **R$ 799,00** | 100% |
| Simples (6%) | − R$ 29,94 | 6,0% | − R$ 35,94 | 6,0% | − R$ 47,94 | 6,0% |
| Taxa de pagamento (1%) | − R$ 4,99 | 1,0% | − R$ 5,99 | 1,0% | − R$ 7,99 | 1,0% |
| Inadimplência (2%) | − R$ 9,98 | 2,0% | − R$ 11,98 | 2,0% | − R$ 15,98 | 2,0% |
| Pró-labore (30%) | − R$ 149,70 | 30,0% | − R$ 179,70 | 30,0% | − R$ 239,70 | 30,0% |
| IA, pior caso medido (10 × R$ 9,90) | − R$ 99,00 | 19,8% | − R$ 99,00 | 16,5% | − R$ 99,00 | 12,4% |
| Infra rateada (10 × R$ 4,45) | − R$ 44,45 | 8,9% | − R$ 44,45 | 7,4% | − R$ 44,45 | 5,6% |
| **Sobra para custos administrativos e lucro** | **R$ 160,94** | 32,3% | **R$ 221,94** | 37,1% | **R$ 343,94** | 43,0% |
| Sobra se a IA chegar à referência (10 × R$ 16,20 = R$ 162,00) | R$ 97,94 | 19,6% | R$ 158,94 | 26,5% | R$ 280,94 | 35,2% |

| No ano (12 mensalidades) | R$ 49,90 | R$ 59,90 | R$ 79,90 |
|---|---|---|---|
| Valor do contrato | R$ 5.988,00 | R$ 7.188,00 | R$ 9.588,00 |
| IA, pior caso medido | R$ 1.188,00 | R$ 1.188,00 | R$ 1.188,00 |
| Infra rateada | R$ 533,40 | R$ 533,40 | R$ 533,40 |
| Sobra para custos administrativos e lucro | R$ 1.931,28 | R$ 2.663,28 | R$ 4.127,28 |
| Contratos iguais a este para pagar R$ 930 de custo administrativo por mês | 6 | 5 | 3 |

Na proposta do backoffice, o alerta de IA acima de 15% aparece nos três preços. Pela referência, a IA fica em 32%, 27% e 20% da mensalidade.

No uso do professor muito ativo (R$ 5,38 por professor), a IA custa R$ 53,80 por mês e a sobra sobe R$ 45,20.

**Mês de provas.** Se os 10 professores corrigirem 100 folhas por foto cada um, a escola gasta os 3.000 créditos só com a correção. A IA desse mês custa R$ 99,00 e para até o dia 1 do mês seguinte, a não ser que a escola compre um pacote. O pacote P (1.000 créditos por R$ 80) corrige mais 333 folhas, que custam ao Didax cerca de R$ 33.

## Exemplo 2: escola com 30 professores

Contrato anual com 30 vagas e franquia de 9.000 créditos por mês (30 × 300). Sem desconto por volume (ver Decisões em aberto).

| Por mês | R$ 49,90 por professor | % | R$ 59,90 por professor | % | **R$ 79,90 por professor** | % |
|---|---|---|---|---|---|---|
| **Mensalidade** | **R$ 1.497,00** | 100% | **R$ 1.797,00** | 100% | **R$ 2.397,00** | 100% |
| Simples (6%) | − R$ 89,82 | 6,0% | − R$ 107,82 | 6,0% | − R$ 143,82 | 6,0% |
| Taxa de pagamento (1%) | − R$ 14,97 | 1,0% | − R$ 17,97 | 1,0% | − R$ 23,97 | 1,0% |
| Inadimplência (2%) | − R$ 29,94 | 2,0% | − R$ 35,94 | 2,0% | − R$ 47,94 | 2,0% |
| Pró-labore (30%) | − R$ 449,10 | 30,0% | − R$ 539,10 | 30,0% | − R$ 719,10 | 30,0% |
| IA, pior caso medido (30 × R$ 9,90) | − R$ 297,00 | 19,8% | − R$ 297,00 | 16,5% | − R$ 297,00 | 12,4% |
| Infra rateada (30 × R$ 4,45) | − R$ 133,35 | 8,9% | − R$ 133,35 | 7,4% | − R$ 133,35 | 5,6% |
| **Sobra para custos administrativos e lucro** | **R$ 482,82** | 32,3% | **R$ 665,82** | 37,1% | **R$ 1.031,82** | 43,0% |
| Sobra se a IA chegar à referência (30 × R$ 16,20 = R$ 486,00) | R$ 293,82 | 19,6% | R$ 476,82 | 26,5% | R$ 842,82 | 35,2% |

| No ano (12 mensalidades) | R$ 49,90 | R$ 59,90 | R$ 79,90 |
|---|---|---|---|
| Valor do contrato | R$ 17.964,00 | R$ 21.564,00 | R$ 28.764,00 |
| IA, pior caso medido | R$ 3.564,00 | R$ 3.564,00 | R$ 3.564,00 |
| Infra rateada | R$ 1.600,20 | R$ 1.600,20 | R$ 1.600,20 |
| Sobra para custos administrativos e lucro | R$ 5.793,84 | R$ 7.989,84 | R$ 12.381,84 |
| Contratos iguais a este para pagar R$ 930 de custo administrativo por mês | 2 | 2 | 1 |

**O que muda em relação à escola de 10 professores:** em percentual, nada, porque todos os custos crescem junto com as vagas. A diferença está na empresa. A escola de 30 sobra o triplo, e um único contrato dela paga todo o custo administrativo, desde que o preço seja R$ 79,90. Por outro lado, é nessa escola que um desconto por volume pesa mais: 10% de desconto a R$ 49,90 levam a IA do pior caso a 22% da mensalidade.

**Mês de provas.** A franquia de 9.000 créditos corrige 3.000 folhas, cerca de 100 por professor. Como o saldo é da escola, os professores que não corrigem por foto deixam créditos para os que corrigem.

**Por que R$ 79,90 rende mais.** Imposto, taxa e pró-labore são percentuais e crescem com o preço. IA e infra são fixas por professor. A R$ 79,90, cada professor a mais deixa R$ 34,39 de sobra. A R$ 49,90, deixa R$ 16,09. A pergunta que esse preço não responde é se a escola aceita pagar R$ 79,90: a v2 punha o teto de mercado em R$ 60.

## Pacotes extras

| Pacote | Créditos | Preço sugerido | Custo para o Didax, pior caso medido (correção por foto) | Custo pela referência (US$ 0,009) |
|---|---|---|---|---|
| P | 1.000 | R$ 80 | R$ 33 (333 folhas) | R$ 54 |
| M | 3.000 | R$ 200 | R$ 99 (1.000 folhas) | R$ 162 |
| G | 10.000 | R$ 600 | R$ 330 (3.333 folhas) | R$ 540 |

Desconto feito de 9% para imposto, taxa e inadimplência, a margem no pior caso medido fica em cerca de 50% no pacote P e 36% no G. **Pela referência, o pacote G empata (R$ 6 de sobra).** Os preços foram feitos para US$ 0,003 por crédito e devem ser revistos.

## Regras da franquia

- A franquia da escola é o número de vagas × os créditos por professor (CP-01). Ela forma um saldo único da escola.
- A coordenação e a direção veem o saldo e podem dividi-lo entre os professores. O professor não vê créditos.
- A franquia renova no dia 1 de cada mês. O que sobra não passa para o mês seguinte.
- Os pacotes duram 12 meses e só são usados depois que a franquia acaba.
- A escola recebe um aviso quando gasta 80% do saldo. Ao chegar a 100%, a IA para e o resto do Didax continua funcionando.
- Quando a IA falha, o crédito volta para a escola.

## Contrato e mensalidades

Regras aprovadas em [contrato-reformulacao.md](contrato-reformulacao.md):

- **Mensalidade:** vagas × preço por professor, fixa pelo contrato (RN-01).
- **Cronograma:** gerado inteiro quando o contrato é criado, com vencimento no dia escolhido, padrão dia 10 (RN-02). A vigência padrão é de 12 meses (RN-03).
- **Pagamento anual à vista:** só no contrato de valor fechado (RN-04).
- **Pagamentos:** podem ser parciais, adiantados ou estornados. Não se aceita pagamento acima do devido (RN-05 a RN-10).
- **Ajuste:** exige motivo. É como se dá o primeiro mês grátis do piloto (RN-08).
- **Mudança de vagas:** vale a partir do mês escolhido. A franquia acompanha o novo número de vagas (RN-13).
- **Encerramento antes do fim:** a mensalidade do mês é devida inteira, sem pró-rata. As mensalidades seguintes são canceladas (RN-14).
- **Renovação:** manual (RN-17).
- **Atraso:** a direção vê um aviso no sininho a partir de 5 dias de atraso. Nada é bloqueado (RN-18, RN-19).
- **Emissão:** a cobrança é emitida fora do sistema. O Didax só registra.

## Decisões em aberto

1. **Referência de US$ 0,009 ou alerta útil na proposta.** Com US$ 0,009 e assento de R$ 45 a R$ 60, toda proposta mostra o alerta de IA acima de 15%. Duas saídas: baixar a referência para o custo real, perto de US$ 0,0055, ou subir o limite do alerta para cerca de 30%.
2. **Sugestões de peso da calibração.** A tela agora sugere baixar os pesos, por exemplo a correção por foto de 3 para 2 por folha. Decida se os pesos v9 ficam até o piloto (recomendado).
3. **Preço por professor:** dentro da faixa da v2 (R$ 45 a R$ 60) ou R$ 79,90. R$ 79,90 sobra o dobro de R$ 49,90 por professor, mas fica acima do teto de mercado estimado na v2. Validar com as escolas do piloto.
4. **Desconto por volume** para escolas grandes, como a de 30 professores: se haverá e qual o máximo.
5. **Mínimo de 10 professores:** se vale para escola menor, que pagaria vagas vazias.
6. **Mês de provas:** se a escola pode adiantar a franquia do mês seguinte, ou se a saída é comprar pacote.
7. **Preços dos pacotes**, que pela referência atual deixam o G sem margem.
8. **Periodicidade dos valores de R$ 240 e R$ 3.700:** por mês ou por ano.
9. **Preço dos módulos pagos e do Letramento**, e os nomes dos níveis: Essencial, ou Core e Gestão.
10. **Prefeitura:** quantos professores o contrato de R$ 65.000 atende.
11. **Custo de venda, implantação e suporte por escola.** Não entra em nenhuma conta, e é o maior risco de prejuízo.
12. **Infra paga antes do primeiro cliente:** Atlas com backup e Render pago. Hoje os dois estão no plano gratuito.
