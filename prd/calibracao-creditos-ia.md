# Calibração dos créditos de IA (sugestão, dez/2026)

Status: **sugestão para decisão**. Nada foi alterado na tabela de pesos (`credits.go`, versão `2026-12-v8`).
Base: QA da IA do professor em 16/12/2026, ambiente local com a Anthropic real, 237 chamadas registradas pelo app
(US$ 0,79) mais cerca de 315 chamadas de medição direta na API. Complementa `prd/cobranca-ia-v2.md`.

## Resumo

- **Correção por foto e correção de discursivas passaram a dar prejuízo.** Depois da troca para o Sonnet 5.5
  (necessária: o Haiku lia a alternativa errada e dava notas diferentes para a mesma resposta), uma folha
  importada custa cerca de **US$ 0,038** e é cobrada como **0,25 crédito**. Pela regra da v2, ela precisaria de
  cerca de **11 créditos**. Uma prova de 30 alunos passaria a custar 330 créditos, mais que a franquia mensal de
  um professor (300).
- **Só subir o peso não resolve.** O caminho é baixar o custo da correção (cache de prompt, saída menor,
  imagem menor) e depois calibrar com o custo novo. Até lá, a sugestão é uma tabela de transição (abaixo).
- **Correção de redação (Letramento) no Sonnet custa US$ 0,030 por versão, cobrada a 4 créditos.** Pela regra da
  v2, ela precisaria de 9. A redação ENEM, que usa o mesmo peso, custa US$ 0,002 (Haiku): as duas precisam de
  pesos separados.
- **Todo o resto está folgado.** Planos, questões, provas, materiais, quiz e propostas custam de 3 a 40 vezes menos
  que o limite. Não sugiro baixar: o crédito é um freio contra abuso, não um preço (v2).
- **A tela de calibração do backoffice usa uma referência velha.** Ela considera 1 crédito = US$ 0,02 (v1).
  A regra da v2 implica no máximo **US$ 0,00375 por crédito**. Com a referência velha, a tela não acusa o prejuízo
  da correção.

## A regra usada

Da v2: **o custo da IA não passa de 15% do preço do assento, mesmo com a franquia inteira usada.**

| Premissa (v2) | Valor |
|---|---|
| Franquia | 300 créditos por professor por mês |
| Assento | R$ 45 (piso da faixa) a R$ 60 |
| Câmbio | R$ 6,00 |
| Teto de custo de IA por professor | 15% × R$ 45 = R$ 6,75 = US$ 1,125 |
| **Custo máximo por crédito** | US$ 1,125 ÷ 300 = **US$ 0,00375** (US$ 0,005 com assento de R$ 60) |

Peso necessário de uma ação = custo da ação ÷ US$ 0,00375, arredondado para cima. Usei o custo da maior
execução medida quando havia variação (o peso deve cobrir um uso grande).

Para comparação, a regra que a tela de calibração usa hoje é: peso = custo ÷ US$ 0,02.

## Custo medido por ação

Preços oficiais: Haiku 5.5 US$ 0,10 / 0,50 e Sonnet 5.5 US$ 2 / 10 por milhão de tokens de entrada e saída
[Certo: a tabela do app confere com a da Anthropic].

| Ação | Modelo | Unidade cobrada | Peso hoje | Peso sugerido | Custo medido (US$) | US$ por crédito hoje | Situação |
|---|---|---|---|---|---|---|---|
| Perguntas antes do plano | Haiku | ação | 1 | 1 | 0,0003 | 0,0003 | folga |
| Gerar plano de aula | Haiku | ação | 6 | 6 | 0,0058 (com novas tentativas) | 0,0010 | folga |
| Revisar ou adaptar plano | Haiku | ação | 1 | 1 (rever no piloto) | 0,0047 (QA) · 0,0013 (v2, 133 chamadas) | 0,0047 · 0,0013 | no limite (ver nota 1) |
| Plano anual | Haiku | ação | 7 | 7 | 0,0030 | 0,0004 | folga |
| Sequência de aulas | Haiku | ação | 5 | 5 | 0,0015 (1 medição) | 0,0003 | folga |
| Gerar questões | Haiku | lote de 10 | 4 | 4 | 0,0029 | 0,0007 | folga |
| Gerar prova | Haiku | lote de 10 | 4 | 4 | 0,0017 | 0,0004 | folga |
| Recuperação | Haiku | lote de 10 | 4 | 4 | 0,0021 | 0,0005 | folga |
| Material | Haiku | ação | 1 | 1 | 0,0020 (com revisão do gabarito) | 0,0020 | folga |
| Quiz | Haiku | ação | 2 | 2 | 0,0012 | 0,0006 | folga |
| Editar quiz com IA | Haiku | ação | 2 | 2 | 0,0015 | 0,0007 | folga |
| Devolutiva ao aluno | Haiku | ação | 1 | 1 | 0,0004 | 0,0004 | folga |
| **Correção por foto (importar provas)** | **Sonnet** | bloco de 4 folhas → folha | 1 por 4 folhas | **3 por folha** (com as discursivas) | **0,039 por folha** (leitura 0,024 + discursivas 0,014) | **0,156** | **prejuízo, 42×** |
| **Correção de discursivas ("Corrigir pelo gabarito")** | **Sonnet** | bloco de 5 entregas → entrega | 1 por 5 entregas | **2 por entrega** | **0,0145 por entrega** | **0,0725** | **prejuízo, 19×** |
| Proposta de produção textual | Haiku | ação | 3 | 3 | 0,0018 | 0,0006 | folga |
| Transcrição do manuscrito | Haiku | produção | 1 | 1 | 0,0011 | 0,0011 | folga |
| **Correção de redação (produção)** | **Sonnet** | versão | 4 | **8** | **0,0315** | **0,0079** | **prejuízo, 2×** |
| Correção de redação ENEM | Haiku | versão | 4 (mesmo peso) | 4 (separado da produção) | 0,0023 | 0,0006 | folga |
| Mensagem ao Tuco | Haiku | mensagem | 1 | 1 (chat escondido) | 0,0008 (v2) | — | sem uso: chat escondido em 16/12 |

O **peso sugerido** é o da tabela de transição (seção Recomendação): só mudam as três correções no Sonnet; o
resto fica como está. Depois da redução de custo da correção (medida 1), a folha deve caber em ~4 créditos e a
discursiva em ~2, e a tabela é revista com o custo novo.

Notas:
1. A revisão de plano medida no QA inclui reescritas completas e a geração de rubrica com saída longa (até 16 mil
   tokens). A média da v2 (133 chamadas, US$ 0,0013) é o uso típico. Manter 1 e conferir no piloto.
2. Na importação de provas, as discursivas são corrigidas pela IA, mas o custo entra sob `correcao_scan` e **só a
   leitura é cobrada**. A correção das discursivas na importação não gera débito.
3. As medições de correção vêm de 4 a 8 execuções cada, com folhas e textos de teste. [Provável] Folha real de
   celular custa mais (imagem maior e mais difícil). Remedir no piloto.

## Peso que cada ação precisaria hoje

| Ação | Peso hoje | Regra v2 (US$ 0,00375/crédito) | Regra v2 com assento de R$ 60 (US$ 0,005) | Regra do backoffice (US$ 0,02) |
|---|---|---|---|---|
| Folha importada com discursivas | 0,25 | **11 por folha** | 8 por folha | 2 por folha |
| Folha importada só com objetivas | 0,25 | 7 por folha | 5 por folha | 2 por folha |
| Discursivas online (por entrega) | 0,2 | **4 por entrega** | 3 por entrega | 1 por entrega |
| Correção de redação (Sonnet) | 4 | **9 por versão** | 7 por versão | 2 por versão |
| Correção ENEM (Haiku) | 4 | 1 | 1 | 1 |
| Demais ações | atuais | atuais bastam | atuais bastam | atuais bastam |

**O que isso significa para a escola:** com a regra v2, corrigir por foto a prova de uma turma de 30 alunos
custaria 330 créditos. A franquia de um professor no mês é 300. O exemplo da v2 ("mês de provas: 3.000 folhas
= 750 créditos") viraria 33.000 créditos, 5,5 vezes a franquia do Colégio Exemplo.

## Recomendação

### 1. Baixar o custo da correção antes de fechar os pesos (prioridade)

Estimativas [Palpite], a confirmar com medição:

| Medida | Onde | Efeito estimado |
|---|---|---|
| **Cache de prompt** (`cache_control` no prompt de sistema e nas instruções, que se repetem em toda folha da mesma prova) | leitura, discursivas, redação | entrada repetida cobrada a 10%: −30% a −40% por chamada a partir da 2ª folha |
| **Leitura só lê** (tirar `open_points` e `feedback` do esquema da leitura; as discursivas já são corrigidas por texto) | leitura | saída de ~900 para ~400 tokens: −US$ 0,005 por folha |
| **Imagem no tamanho necessário** (reduzir para ~1.500 px no lado maior antes de mandar) | leitura e transcrição | menos tokens de imagem: −30% a −50% da entrada |
| **Discursivas da turma num lote** (várias entregas da mesma prova numa chamada, com o gabarito uma vez só) | discursivas | o prompt e o gabarito deixam de ser repetidos a cada aluno |

Meta: folha importada abaixo de **US$ 0,015** e discursiva abaixo de **US$ 0,005** por entrega. Com isso, a
folha caberia em 4 créditos e a discursiva em 2.

### 2. Tabela de transição (até a medida 1 ser medida)

| Ação | Hoje | Sugestão de transição |
|---|---|---|
| Correção por foto | 1 por bloco de 4 folhas | **3 por folha**, já incluindo as discursivas da folha |
| Correção de discursivas online | 1 por bloco de 5 entregas | **2 por entrega** |
| Correção de redação (produção, Sonnet) | 4 por versão | **8 por versão** |
| Correção de redação ENEM (Haiku) | 4 por versão | **4** (separar a funcionalidade da produção textual) |
| Demais | | sem mudança |

A transição ainda fica acima do limite da v2: por folha, US$ 0,013 por crédito contra US$ 0,00375. Ela não
fecha a conta. Ela reduz o prejuízo enquanto a medida 1 não é medida e evita pesos que travem a franquia.

### 3. Correções no sistema de créditos

1. **Separar a correção ENEM da produção textual** (`FeatureLiteracyEvaluate` hoje serve às duas): custos de
   modelos diferentes, 13× de diferença.
2. **Cobrar as discursivas da importação** (hoje a IA corrige e nada é debitado), ou incluí-las no peso da folha.
3. **Atualizar a referência da tela de calibração** (`MicroUSDPerCredit`, US$ 0,02) para a da v2, cerca de
   US$ 0,00375. Sem isso, a tela não acusa prejuízo na correção por foto.
4. Mudança de peso muda a versão da tabela (`WeightsVersion`), como pede a SPEC-018.

## Decisões para o Ton

1. Aprovar a tabela de transição, ou manter o modo **sombra** (registra sem bloquear) até a medida 1 entrar.
2. Priorizar a redução de custo da correção (medida 1) antes do cliente usar a correção por foto em escala.
3. Separar ENEM de produção textual no peso.
4. Trocar a referência de US$ 0,02 por US$ 0,00375 na calibração do backoffice.
5. Rever no piloto, com 30 dias de uso real: correção por foto (folha real), revisão de plano e redação.

## Gasto do QA (16/12/2026), para referência

- **Saldo da Anthropic:** de pouco mais de US$ 7 para **US$ 3,15**: consumo de **US$ 3,85 a 4,05** [Certo].
- **Registrado pelo app:** 237 chamadas, **US$ 0,79** (`ai_calls` e `ai_call_log` conferem) [Certo].
- **Medições diretas na API** (fora do app, não aparecem no backoffice): cerca de 320 chamadas, **~US$ 3,1 a 3,2**
  pela diferença no saldo (a conta chamada a chamada dá US$ 3,0 a 3,6) [Provável]. Quase tudo no Sonnet: leitura de
  foto (~US$ 1,50), correção de redação (~US$ 1,00), ENEM (~US$ 0,40), discursivas (~US$ 0,20).
- **Erros e retrabalho:** ~US$ 0,30 a 0,45. Falhas de rede, chave inválida e esquema recusado não custaram nada;
  falhas registradas pelo app, US$ 0,014; respostas recusadas pela validação e refeitas, ~US$ 0,06 no app e
  ~US$ 0,25 a 0,35 nas medições (Sonnet devolvendo um critério só, antes da correção do A-42).
- Conferência pendente no Console da Anthropic (TC-24): divisão por modelo (o Sonnet deve ficar perto de 85%) e
  consumo fora do horário da sessão, por exemplo da produção, se usar a mesma conta.
