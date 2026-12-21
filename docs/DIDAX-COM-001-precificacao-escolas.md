# DIDAX-COM-001 · Precificação para escolas (sem Letramento)

Proposta de cobrança do Didax para escolas privadas, montada do zero a partir dos custos que medimos em produção em dezembro de 2026. O Letramento fica fora: será vendido à parte e se soma a qualquer plano.

**Data:** 21/12/2026 · **Status:** proposta para decisão dos sócios.

## 1. Resumo

- **A escola paga por aluno, por mês, em contrato anual.** Professores são ilimitados.
- **O professor nunca vê crédito, saldo nem contador.** O uso de IA fica livre para ele; o controle é da Didax, por escola, sem aparecer na tela.
- **Dois planos:** Core a **R$ 4,90 por aluno/mês** (mínimo R$ 990) e Gestão a **R$ 7,90 por aluno/mês** (mínimo R$ 1.490). Mais uma **taxa de implantação de R$ 1.500**.
- **A IA custa pouco:** de 5% a 8% do preço no uso mais pesado que medimos, com correção de provas inteiramente discursivas. Os custos que definem o preço são impostos, suporte e a infraestrutura fixa.
- **Margem de contribuição** de 30% (escola pequena) a 58% (escola grande) no primeiro ano, já com comissão de venda. Sobe uns 10 pontos na renovação, quando não há comissão.
- **Ponto de equilíbrio:** cerca de **8 a 9 escolas médias** pagam a infraestrutura, as ferramentas e uma pessoa de suporte. Não inclui pró-labore dos sócios (seção 7).

## 2. O que cada plano inclui

| | Core | Gestão |
|---|---|---|
| Planos de aula com IA (geração, revisão, sequência, plano anual) | ✓ | ✓ |
| Banco de questões e avaliações com IA | ✓ | ✓ |
| Correção: caderno com QR, bolhas sem IA, discursivas transcritas e corrigidas pela IA | ✓ | ✓ |
| Painel da coordenação e da direção | ✓ | ✓ |
| Materiais (slides e fichas) com IA | | ✓ |
| Quiz ao vivo com IA | | ✓ |
| Diagnóstico por habilidade BNCC e intervenções | | ✓ |
| Portal dos responsáveis, frequência e boletim | | ✓ |
| Letramento (produção textual e fluência leitora) | à parte | à parte |

A divisão é a mesma que já existe no produto: o pacote Core não liga nenhum módulo, e o Gestão liga o módulo `gestao`.

## 3. Por que cobrar por aluno e não por professor ou por crédito

- **A escola já pensa por aluno.** Mensalidade, material didático e sistema de ensino são orçados por aluno. O preço cabe direto na conta do diretor: R$ 4,90 a R$ 7,90 por aluno é uma fração pequena de uma mensalidade.
- **Assento por professor freia a adoção.** Se cada professor a mais custa, a escola libera só alguns, e o produto não pega na equipe. Com professores ilimitados, a coordenação convida todo mundo.
- **Crédito na tela do professor não engaja.** Ele passa a racionar a IA e usar menos, que é o contrário do que queremos para renovar o contrato.
- **O custo acompanha o aluno, não o professor.** O que mais escala é a correção, e ela é proporcional ao número de alunos e de provas.

## 4. Todos os custos

### 4.1 IA (medida em produção, dez/2026)

Câmbio usado: **R$ 6,40 por dólar**, que é R$ 6,00 mais cerca de 6% de IOF e spread do cartão internacional. Os preços dos modelos são os cadastrados no sistema: Haiku 5.5 a US$ 0,10/0,50 (R$ 0,64/3,20) e Sonnet 5.5 a US$ 2/10 (R$ 12,80/64,00) por milhão de tokens de entrada/saída.

| Uso | Custo em US$ | Custo em R$ | Fonte |
|---|---|---|---|
| Plano de aula | US$ 0,0035 por plano | R$ 0,022 | 50 gerações reais |
| Avaliação com 10 questões | US$ 0,0036 | R$ 0,023 | 50 gerações reais |
| Banco com 10 questões | US$ 0,0127 (antes dos ajustes de 19/12) | R$ 0,081 | 50 gerações reais |
| Slides | US$ 0,0013 | R$ 0,008 | 50 gerações reais |
| Quiz e edição de quiz | US$ 0,0028 a 0,0029 | R$ 0,018 a 0,019 | 50 + 50 gerações reais |
| Transcrição da página de discursivas | US$ 0,0004 por página | R$ 0,0025 por página | 210 páginas reais, pelo app |
| Correção de discursiva | **US$ 0,0008 por resposta** | **R$ 0,005 por resposta** | 600 respostas reais, pelo app |
| **Prova inteira, pior caso** (20 discursivas, 30 alunos, impressa) | **US$ 0,58 · US$ 0,019 por aluno** | **R$ 3,70 · R$ 0,12 por aluno** | 230 chamadas reais, pelo app |
| Leitura das bolhas | zero | zero | leitura óptica, sem IA |

**Por professor, por mês (planejamento):**

- Um professor que usa muito (20 planos, 10 bancos, 8 avaliações, 20 materiais, 10 quizzes e 10 edições) gasta cerca de **US$ 0,31 (R$ 2,00)**.
- Somamos 50% de folga para o que não medimos (chat, adaptação de plano, revisões), o que dá **US$ 0,47 (R$ 3,00) por professor**.

**Por aluno, por mês (correção):** cada resposta discursiva corrigida custa cerca de US$ 0,001 (R$ 0,006), já com a transcrição da foto.

- Uso normal, com 2 provas de 4 discursivas (8 respostas): cerca de **US$ 0,008 (R$ 0,05)**.
- Uso pesado, com 2 provas inteiramente discursivas de 20 questões (40 respostas), igual à prova medida: cerca de **US$ 0,04 (R$ 0,25)**.

**Prova medida, o pior caso:** uma prova de História com 20 discursivas, impressa, para 30 alunos (600 respostas, todas diferentes). Foram 210 páginas transcritas e 20 chamadas de correção, ao custo total de **US$ 0,58 (R$ 3,70), ou R$ 0,12 por aluno**. A transcrição levou 5,4 minutos e a correção, 60 segundos. 594 das 600 respostas foram transcritas exatamente como escritas.

**Escola média, com 400 alunos e 20 professores, todos no uso pesado:** 20 × R$ 3,00 + 400 × R$ 0,25 = **cerca de US$ 25 (R$ 160) por mês**, 8% do preço no Core.

### 4.2 Infraestrutura (fixa, mensal)

**Estes valores são estimativas e precisam ser confirmados.** Hoje a produção roda em planos gratuitos que não servem para cliente pagante: a API dorme, o disco é apagado e o banco não tem backup.

| Item | Estimativa em US$ | Estimativa em R$ |
|---|---|---|
| API no Render (instância paga + worker para a fila de correção) | US$ 50 | R$ 320 |
| Banco MongoDB Atlas M10, com backup | US$ 70 | R$ 448 |
| Front e backoffice na Vercel (Pro) | US$ 20 | R$ 128 |
| Armazenamento das fotos de provas | US$ 5 | R$ 32 |
| E-mail transacional (convites, avisos) | US$ 20 | R$ 128 |
| Monitoramento e logs | US$ 30 | R$ 192 |
| Domínio e outros | US$ 10 | R$ 64 |
| **Total** | **cerca de US$ 205** | **cerca de R$ 1.310** |

### 4.3 Operação (fixa, mensal)

| Item | Estimativa |
|---|---|
| Contabilidade | R$ 700 |
| Ferramentas (e-mail corporativo, GitHub e outras) | R$ 500 |
| Jurídico e LGPD (contratos, termos, encarregado de dados) | R$ 500 |
| **Total** | **cerca de R$ 1.700** |

Somando infraestrutura e operação, o custo fixo é de **cerca de R$ 3.000 por mês**. Com 20 escolas, isso dá **R$ 150 por escola**; com 50 escolas, **R$ 60**.

### 4.4 Suporte e implantação (pessoas)

- **Suporte contínuo:** uma pessoa custa cerca de R$ 7.000 por mês com encargos e atende umas 40 escolas, o que dá **R$ 175 por escola por mês**. Escolas grandes pedem mais; contamos de R$ 175 a R$ 300.
- **Implantação:** são cerca de 8 horas por escola, entre cadastro de turmas e alunos e treinamento da equipe, o que custa uns R$ 600. É coberta pela taxa de implantação.

### 4.5 Custos sobre a receita

| Item | % da receita | Observação |
|---|---|---|
| Impostos | **16%** | Valor conservador. No Simples Nacional, software pode cair no Anexo III (a partir de 6%) se a folha for alta, ou no Anexo V (a partir de 15,5%). **Confirmar com o contador.** |
| Meio de pagamento (boleto e Pix) | 2% | |
| Inadimplência | 3% | |
| Comissão de venda | 10% | Só no primeiro ano do contrato |
| **Total** | **31%** (21% na renovação) | |

## 5. Tabela de preços

| | Core | Gestão |
|---|---|---|
| **Preço por aluno, por mês** | **R$ 4,90** | **R$ 7,90** |
| Mínimo mensal | R$ 990 (equivale a ~200 alunos) | R$ 1.490 (equivale a ~190 alunos) |
| Professores | ilimitados | ilimitados |
| Contrato | anual, cobrado por mês | anual, cobrado por mês |
| Implantação (uma vez) | R$ 1.500 | R$ 1.500 |
| Letramento | à parte | à parte |

- **Pagamento anual à vista:** 8% de desconto.
- **Escola-piloto:** a implantação é isenta e os 3 primeiros meses têm 50% de desconto, em troca de depoimento e uso medido.
- **Contagem de alunos:** alunos ativos no cadastro da escola no primeiro dia do mês.

## 6. Simulação por tamanho de escola (primeiro ano, 20 escolas na base)

| | Pequena · Core | Média · Core | Média · Gestão | Grande · Gestão |
|---|---|---|---|---|
| Alunos / professores | 150 / 8 | 400 / 20 | 400 / 20 | 1.000 / 50 |
| **Receita mensal** | R$ 990 (mínimo) | R$ 1.960 | R$ 3.160 | R$ 7.900 |
| Custos sobre a receita (31%) | R$ 307 | R$ 608 | R$ 980 | R$ 2.449 |
| IA (uso pesado) | R$ 62 | R$ 160 | R$ 174 | R$ 400 |
| Suporte | R$ 175 | R$ 175 | R$ 200 | R$ 300 |
| Parte do custo fixo | R$ 150 | R$ 150 | R$ 150 | R$ 150 |
| **Margem de contribuição** | **R$ 296 (30%)** | **R$ 867 (44%)** | **R$ 1.656 (52%)** | **R$ 4.601 (58%)** |
| Margem na renovação (sem comissão) | 40% | 54% | 62% | 68% |
| IA como % do preço | 6,3% | 8,2% | 5,5% | 5,1% |

**Leitura:**

- A escola pequena é a de menor margem: suporte e custo fixo não diminuem com o tamanho. O mínimo de R$ 990 existe por isso. Abaixo dele, a escola dá prejuízo.
- Com 50 escolas na base, o custo fixo por escola cai de R$ 150 para R$ 60, e todas as margens sobem de 4 a 10 pontos.

## 7. Ponto de equilíbrio

Custo fixo mensal sem pró-labore: R$ 3.000 de infraestrutura e operação, mais R$ 7.000 de uma pessoa de suporte, **R$ 10.000** no total.

- Cada escola média no Core contribui com R$ 1.192 por mês: receita menos custos sobre a receita e IA, antes de suporte e custo fixo.
- **São cerca de 8 a 9 escolas médias** para pagar a operação. Com o Gestão, umas 5.
- **O pró-labore dos sócios não está na conta.** Para cada R$ 10.000 por mês de pró-labore, são cerca de mais 8 escolas médias no Core.

## 8. Uso de IA sem crédito para o professor

O professor usa à vontade. Quem controla é a Didax, por escola, com o que já existe no sistema:

1. **Limites invisíveis contra abuso.** Já existe um limite de chamadas por escola por hora (`AI_SCHOOL_QUOTA`, padrão de 1.000 por hora). Um professor normal nunca encosta nele.
2. **Modo sombra no backoffice.** Cada escola tem a franquia medida sem bloqueio. O backoffice mostra o custo real de IA por escola e por mês.
3. **Alerta interno.** Se o custo de IA de uma escola passar de **15% do valor do contrato** num mês, a Didax recebe um alerta. Pela tabela da seção 6, isso só acontece com quase o dobro do uso mais pesado que medimos.
4. **Cláusula de uso excepcional no contrato.** Se o custo passar de 20% do contrato por 2 meses seguidos, a Didax conversa com a coordenação. A cobrança do excedente vai para a escola, a preço de custo mais 100%, ou o valor é revisto na renovação. **Nunca vai para o professor.**
5. **A coordenação vê o uso como engajamento,** não como saldo: quantos professores usam, planos gerados, provas corrigidas. Esse número ajuda a renovar.

## 9. Rede pública (não usar esta tabela)

A referência que temos é de R$ 65.000 por ano, com cerca de 40% de comissão. Somada a 16% de impostos, a comissão leva mais da metade da receita. Para rede pública:

- é preciso uma tabela própria, por aluno e com volume maior, a partir de uma estimativa inicial de R$ 2,50 a R$ 3,50 por aluno por mês;
- a comissão precisa ser negociada para baixo, ou ficar só no primeiro ano;
- o processo de compra (licitação ou adesão a ata) e o prazo de pagamento entram no custo.

Fica para um documento separado.

## 10. Riscos e o que confirmar antes de vender

1. **Regime tributário:** os 16% são conservadores. Se o contador confirmar o Anexo III do Simples, a margem sobe uns 10 pontos. Esse é o número que mais mexe na conta.
2. **Infraestrutura paga:** confirmar os preços da seção 4.2 e **sair dos planos gratuitos antes do primeiro contrato**. Sem backup do banco, um incidente apaga as provas corrigidas das escolas.
3. **Validação do preço:** testar R$ 4,90 e R$ 7,90 com 3 escolas-piloto antes de publicar. O preço está ancorado na margem, não na disposição a pagar, que ainda não medimos.
4. **Custos de IA não medidos:** o chat e as adaptações de plano não foram medidos. A folga de 50% cobre, mas convém medir.
5. **Câmbio:** o fornecedor de IA cobra em dólar. Uma alta de 20% no dólar mexe menos de 2 pontos na margem, porque a IA é de 5% a 8% do preço.
6. **Suporte:** a estimativa de 40 escolas por pessoa depende de o produto ser fácil de usar sem treinamento contínuo. Se for preciso o dobro de suporte, a margem da escola pequena some.
7. **Tempo da correção em semana de provas:** hoje as fotos são transcritas uma página por vez. Uma turma de 30 alunos com 20 discursivas leva 5,4 minutos; com 10 turmas enviando ao mesmo tempo, a última espera perto de 1 hora. O custo não muda, mas a espera do professor sim. Mais workers em paralelo resolvem e já estão previstos no item "worker" da seção 4.2.

## 11. Decisões necessárias dos sócios

1. Aprovar o modelo: preço por aluno, professores ilimitados, nenhum crédito visível.
2. Aprovar a tabela (R$ 4,90 e R$ 7,90, com mínimos de R$ 990 e R$ 1.490) ou definir outros valores para testar nos pilotos.
3. Aprovar a taxa de implantação de R$ 1.500 e a condição para pilotos.
4. Encaminhar ao contador a definição do regime tributário.
5. Aprovar a migração da infraestrutura para planos pagos antes do primeiro contrato.
