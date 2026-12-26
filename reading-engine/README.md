# reading-engine

Motor do módulo Fluência Leitora do Didax. Especificação: `docs/prd/` (PRD-02 e ADR-01).

Recebe o texto esperado e as palavras reconhecidas; devolve eventos de leitura, resultado por palavra e
métricas. Não guarda nada e não sabe quem é o aluno.

```sh
uv sync
uv run pytest
uv run reading-engine --expected "O menino foi à escola." --spoken "o menino foi escola"
```

Com áudio (Whisper e modelo de som locais, em CPU; baixam cerca de 2,8 GB no primeiro uso, e a gravação não sai da
máquina):

```sh
uv sync --extra audio
uv run --extra audio reading-engine --expected "O menino foi à escola." --audio leitura.m4a
```

API interna (`POST /v1/analyze`, `GET /v1/health`). Sem `READING_ENGINE_KEY` o processo não sobe:

```sh
export READING_ENGINE_KEY=...
uv run --extra audio reading-engine-api
```

A chamada leva a chave em `Authorization: Bearer …` e o áudio em `multipart/form-data`, com os campos do PRD-02.

## O que já faz

- Omissão, substituição, inserção, repetição, autocorreção, hesitação por fragmentos e silabação.
- Precisão, taxa de erros e palavras corretas por minuto. Sem os tempos das palavras, a velocidade fica vazia.
- Texto e lista de palavras. A lista não tem palavras por minuto.
- Separa erro de caso inconclusivo: baixa confiança do reconhecimento, "pra"/"para", "brincá"/"brincar" e
  diferença só de acento pedem revisão, não contam como erro.

## O que ainda não faz

- Não tem alinhamento próprio: os tempos são os do Whisper.
- Não detecta pausas, reinícios nem trechos não reconhecidos, que dependem do áudio.
- Não classifica o leitor nem dá nível de confiança: faltam os critérios pedagógicos e a calibração.

## Como a gravação é avaliada

1. O Whisper (`large-v3-turbo`) transcreve, sem receber o texto esperado como dica.
2. O motor compara a transcrição com o texto e aponta os eventos.
3. O modelo de som (`jonatasgrosman/wav2vec2-large-xlsr-53-portuguese`, Apache 2.0) confere cada erro: o áudio combina
   mais com o que o Whisper ouviu ou com a palavra esperada? Sem sustentação, a palavra vai para revisão.
4. O modelo de som também devolve as tentativas interrompidas que o Whisper apaga ("mení... menina"), como incertas.

O som nunca absolve: quando pôde, escondeu erro real. `--no-sound-check` desliga a conferência.

## Resultados com voz sintética

`scripts/synthetic_check.py` (só macOS) faz 13 leituras por voz, quase todas com um erro de propósito. Medido em
2026-12-25 e 26, em um M4. O limite foi escolhido com as vozes Luciana e Sandy e conferido em Flo, Reed e Shelley, com
as mesmas frases (216 palavras):

| Nas três vozes reservadas | Só Whisper | Com o som |
|---|---|---|
| Lidas certo (195): contadas como erro | 10 | 1 |
| Lidas certo (195): para revisão | 5 | 14 |
| Lidas errado (21): apontadas como erro | 18 | 15 |
| Lidas errado (21): para revisão | 1 | 4 |
| Lidas errado (21): perdidas | 2 | 2 |

- A confiança do Whisper não basta para achar os erros falsos: "menino" virou "medido" com 0,52.
- Fragmento recuperado nas 5 vozes, sem alarme falso nas outras leituras.
- Silabação não é reconhecida em nenhuma voz.
- O modelo `small` do Whisper acertou bem menos que o turbo e foi descartado.
- Custo: cerca de 4 GB de memória com os dois modelos. O som leva de 10 a 12 s por minuto de áudio, além do Whisper (12 a
  14 s em áudio de 25 s; clipes curtos saem bem mais caros por minuto).

Voz sintética não é criança: isto aponta problemas, não valida o motor.

## Limites conhecidos

- Palavra trocada seguida da certa ("fechou, abriu") e palavra a mais ("pequeno brincou") são iguais no texto. Só a
  pausa as separa; sem tempos, o evento sai como incerto, com a alternativa.
- Quando a criança lê certo e depois troca para errado, vale a leitura certa.
- Número composto em algarismo ("23") não é comparado com o extenso.
- Silabação só aparece se o Whisper a transcrever, e ele não transcreve.
- O som confere erro apontado pelo Whisper; não acha erro que o Whisper corrigiu sozinho ("os menino" → "os meninos").
- Palavra a mais (inserção) não é conferida pelo som. Ela não entra na precisão.
- Os limites em `Settings` são técnicos e provisórios, até a calibração com gravações reais.

Gravações de crianças nunca entram no repositório.
