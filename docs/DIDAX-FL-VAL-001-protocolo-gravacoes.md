# Fluência Leitora: protocolo de gravação e marcação

| Campo | Valor |
|---|---|
| Para quem | Especialistas em alfabetização que marcam as gravações e quem organiza a coleta |
| Task | V02 do [plano](DIDAX-PRD-FL-001-fluxo-de-tasks.md) |
| Situação | Proposta, a confirmar com os especialistas |

**Não grave nenhuma criança antes da aprovação das [autorizações](DIDAX-FL-VAL-003-autorizacoes-lgpd.md).**

## Para que serve

O Didax ouve a leitura de uma criança e conta acertos e erros. Para saber se ele conta direito, comparamos o resultado com o de duas pessoas especialistas. Elas marcam cada gravação sem ver o resultado do sistema nem o da colega.

## 1. Escolher as gravações

O lote precisa ter variedade. Um lote só de bons leitores em sala silenciosa daria um resultado bom e enganoso.

| Coluna sugerida | Valores |
|---|---|
| `nivel` | iniciante, intermediario, fluente |
| `serie` | 1 a 9 |
| `sotaque` | região da criança |
| `ruido` | baixo, medio, alto |
| `aparelho` | celular, tablet, computador |

- **Quantidade:** o relatório só dá uma meta como decidida com pelo menos 20 alunos. Esse é o mínimo do cálculo, não o tamanho recomendado. Para concluir sobre um grupo, como "iniciantes", o mínimo vale dentro do grupo. O tamanho final é definido com os especialistas depois de um primeiro lote.
- **Leitores iniciantes:** devem ter peso maior no lote. São eles que mais erram, e é nos erros que o sistema precisa ser testado.
- **Várias gravações do mesmo aluno:** são aceitas, mas contam como um aluno só.

## 2. Montar a pasta do lote

A pasta fica em computador com disco criptografado, fora de e-mail, de nuvem pessoal e do repositório de código.

```
lote-01/
  gravacoes.csv
  textos/canoa.txt
  audios/g001.webm
```

`gravacoes.csv` tem uma linha por gravação:

| Coluna | O que colocar |
|---|---|
| `id` | código da gravação, como `g001` |
| `audio` | caminho do arquivo, como `audios/g001.webm` |
| `texto` | caminho do texto lido, como `textos/canoa.txt` |
| `aluno` | código do aluno, como `al07`. **Nunca o nome** |
| `cronometrada` | `sim` se só os primeiros 60 segundos contam; `nao` nos outros casos |
| outras colunas | os grupos da tabela acima |

A lista que liga o código ao nome da criança fica com a escola, separada do lote.

## 3. Marcar

Cada especialista recebe uma pasta com uma planilha por gravação e a planilha `leituras.csv`. Ouça quantas vezes precisar.

### Palavra por palavra

Preencha a coluna `resultado` de todas as palavras:

| Código | Quando usar | Coluna `lido` |
|---|---|---|
| **C** | leu certo | vazia |
| **T** | trocou por outra palavra ou leu errado | o que a criança disse, como você ouviu |
| **O** | pulou a palavra | vazia |

Para algo dito a mais, insira uma linha no ponto em que aconteceu, com `ordem` e `palavra` vazias:

| Código | Quando usar | Coluna `lido` |
|---|---|---|
| **A** | acrescentou uma palavra que não está no texto | a palavra |
| **R** | repetiu uma palavra | a palavra repetida |
| **AC** | errou e se corrigiu em seguida | a tentativa errada. A palavra do texto recebe **C** |

Regras para os casos difíceis:

- **Sotaque não é erro.** "Mininu" no lugar de "menino", quando é o jeito da região, recebe **C**. Se a dúvida for entre sotaque e erro, marque como ouviu e leve para a conversa final.
- **Acento muda a palavra.** "Avó" no lugar de "avô" recebe **T**.
- **Parou antes do fim:** marque **O** nas palavras que faltaram. O sistema não as conta como erro.
- **Leitura cronometrada:** marque só até os 60 segundos, contados da primeira palavra. As seguintes recebem **O**.
- Não altere nem apague a coluna `palavra`.

### Planilha `leituras.csv`

| Coluna | O que colocar |
|---|---|
| `situacao` | `ok`, ou `inaudivel` se não der para avaliar |
| `inicio` | segundo em que a primeira palavra começa, como `1,2` |
| `fim` | segundo em que a última palavra lida termina |
| `entonacao`, `ritmo`, `pausas`, `continuidade` | nota de 1 a 4 da [rubrica](DIDAX-FL-VAL-002-rubrica-prosodia.md). Preencha as quatro ou nenhuma |
| `observacao` | livre, sem nome de criança |

Se a situação for `inaudivel`, deixe o resto da linha vazio.

## 4. Chegar ao consenso

O sistema junta as duas marcações na pasta `final`. O que as duas marcaram igual já vem preenchido. O que divergiu vem em branco, com as duas versões na coluna `divergencia`. As especialistas ouvem de novo, juntas, e preenchem.

Se a dúvida continuar, uma terceira pessoa decide. Anote as regras novas que surgirem e atualize este documento antes do próximo lote.

## Comandos, para a equipe técnica

Rodar na pasta `backend`, com `go run ./cmd/leitura-benchmark`:

| Passo | Comando |
|---|---|
| Criar planilhas em branco | `preparar -avaliadores ana,bia <pasta>` |
| Medir a concordância | `concordar <pasta>` |
| Criar a marcação final | `consenso <pasta>` |
| Transcrever com o provedor da produção | `transcrever -saida producao.json <pasta>` |
| Comparar modelos | `avaliar -modelos producao.json,small.json -saida relatorio.md <pasta>` |

- Nenhum comando sobrescreve uma planilha existente.
- `transcrever` recusa enviar vozes a um serviço externo sem a opção `-permitir-envio-externo`, que só deve ser usada com a autorização aprovada.
- Os modelos locais são transcritos pelo [reading-ai-engine](../reading-ai-engine/README.md).
