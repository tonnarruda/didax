# BNCC e Saeb lado a lado: proposta de tela

**Para:** Igor · **Data:** 14/12/2026 · **Status:** proposta, aguardando decisão

## Em uma frase

O professor continua planejando pela BNCC. Em todo lugar onde aparece uma habilidade BNCC (plano, avaliação, banco de questões), o Didax mostra junto o descritor do Saeb correspondente, e o resultado da prova sai nas duas leituras.

## O que já está pronto e o que esta proposta acrescenta

| | Hoje (já implementado) | Com esta proposta |
|---|---|---|
| Matriz | Saeb alinhado à BNCC, 316 descritores do Inep, do 2º ao 9º ano | igual |
| Questão | o professor escolhe o descritor numa lista; a IA sugere ao gerar | o descritor também vem sugerido pela habilidade BNCC da questão |
| Plano de aula | só BNCC | BNCC com o "Saeb relacionado" de cada habilidade |
| Banco de questões | descritor na questão | também um filtro por descritor |
| Resultado | por habilidade BNCC e por descritor do Saeb | igual |

## Como funciona

O Inep montou a matriz do Saeb a partir da BNCC, mas não publicou uma tabela que diga "esta habilidade BNCC corresponde a este descritor". Então o Didax monta essa tabela uma vez (com apoio de IA) e um pedagogo revisa. A partir dela, toda habilidade BNCC mostra o seu Saeb, inclusive em planos e provas que já existem.

A tabela **orienta, mas não pontua**. O resultado do Saeb só conta o descritor que o professor aceitou em cada questão. Assim, nenhum número do relatório depende de uma correspondência que não é oficial.

## As telas

### 1. Plano de aula

A proposta entra no card que o plano já tem, "Habilidades BNCC relacionadas" (aba Visão geral). Cada habilidade BNCC continua como está, com código, texto oficial e lixeira. Logo abaixo dela aparecem os descritores do Saeb relacionados, com código e texto oficiais do Inep, mais o eixo do conhecimento e o eixo cognitivo. O professor lê as duas matrizes no mesmo lugar, sem tela nova.

Competências gerais (como a CG02) não têm descritor do Saeb e ficam como hoje. Abaixo do card, uma linha avisa que a correspondência é sugerida pelo Didax e que o resultado do Saeb só conta o descritor marcado em cada questão.

Os códigos e textos do exemplo são oficiais (Matemática do 5º ano). A ligação entre cada habilidade BNCC e seus descritores é a correspondência sugerida pelo Didax, ainda sem revisão pedagógica.

**Na tela do plano (computador)**

![Plano de aula na tela real, computador](mockups/saeb-bncc/telas/plano-1440.png)

**O card em detalhe**

![Card de habilidades, computador](mockups/saeb-bncc/telas/plano-card-1440.png)

| Tablet | Celular |
|---|---|
| ![Card de habilidades, tablet](mockups/saeb-bncc/telas/plano-card-768.png) | ![Card de habilidades, celular](mockups/saeb-bncc/telas/plano-card-375.png) |

### 2. Avaliação gerada a partir do plano

A questão herda a sugestão de descritor pela habilidade BNCC. O professor aceita ou descarta, uma a uma ou todas de uma vez. Sugestão aparece tracejada; aceita, em cor cheia.

![Avaliação, computador](mockups/saeb-bncc/telas/avaliacao-1440.png)

### 3. Banco de questões

Novo filtro "Descritor Saeb", ao lado do de habilidade BNCC. Serve para montar simulado do Saeb com questões que já existem.

![Banco de questões, computador](mockups/saeb-bncc/telas/banco-1440.png)

### 4. Resultado da avaliação

Os dois resultados lado a lado. O do Saeb explica o que entrou na conta.

![Resultado, computador](mockups/saeb-bncc/telas/resultado-1440.png)

### No celular

| Plano | Avaliação | Banco | Resultado |
|---|---|---|---|
| ![](mockups/saeb-bncc/telas/plano-375.png) | ![](mockups/saeb-bncc/telas/avaliacao-375.png) | ![](mockups/saeb-bncc/telas/banco-375.png) | ![](mockups/saeb-bncc/telas/resultado-375.png) |

## O que o Igor precisa saber antes de decidir

- **Só Matemática tem código oficial do Inep** (ex.: 5N1.9). Nas outras áreas o Inep não numera as habilidades, e o código é do Didax, montado pela posição na matriz. A tela mostra qual é qual.
- **O Saeb alinhado à BNCC não cobre o Ensino Médio nem a Educação Infantil.** Nessas etapas, a tela avisa que não há descritor.
- **A correspondência da tabela é sugestão do Didax.** Ela aparece com esse selo em todas as telas até um pedagogo revisar.
- **Nem toda habilidade BNCC tem descritor**, e um descritor costuma juntar várias habilidades. É assim que o Inep montou a matriz.

## Decisões necessárias

1. **Aprovar a proposta:** mostrar o Saeb relacionado em plano, avaliação e banco, com a regra de que o resultado só conta o descritor aceito na questão.
2. **Quem revisa a tabela de correspondência.** Uma planilha com as habilidades do 1º ao 9º ano das áreas avaliadas e o descritor sugerido para cada uma. Sem revisor, ela vai ao ar marcada como "sugerida pelo Didax".

## Prazo estimado

Estimativa, não medida: de 3 a 4 dias de desenvolvimento depois da aprovação, mais o tempo de revisão da planilha pelo pedagogo. As telas desta proposta são um protótipo com a aparência real do produto, mas ainda não funcionam no app.
