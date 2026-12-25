# reading-ai-engine

Serviço interno que analisa uma gravação de leitura em voz alta. Recebe o áudio e devolve palavras com tempos, qualidade do som, medidas acústicas e a identificação do modelo.

**Situação:** só uso local. Não está ligado ao backend nem à produção. O modelo padrão é ponto de partida e não foi validado com crianças. Plano: [fluxo das tasks](../docs/DIDAX-PRD-FL-001-fluxo-de-tasks.md).

## O que fica fora daqui

Precisão, palavras por minuto, permissões, fila, revisão e banco continuam no backend Go. O serviço não acessa o MongoDB, não recebe nome de aluno e não guarda áudio nem transcrição.

## Rodar

Precisa do [uv](https://docs.astral.sh/uv/). Na primeira execução, o modelo é baixado do Hugging Face.

```sh
uv sync
export READING_ENGINE_TOKEN=$(openssl rand -hex 32)
uv run reading-ai-engine
```

| Variável | Padrão | Uso |
|---|---|---|
| `READING_ENGINE_TOKEN` | obrigatória | segredo compartilhado com o backend, com 32 caracteres ou mais |
| `READING_ENGINE_MODEL` | `faster-whisper:small` | `provedor:modelo` |
| `HOST` / `PORT` | `127.0.0.1` / `8090` | endereço |

## Contrato

`POST /v1/analyses`, multipart, com `Authorization: Bearer <token>`:

| Campo | Regra |
|---|---|
| `audio` | até 12 MB; WAV, MP3, M4A, WebM ou outro formato que o FFmpeg leia |
| `reference_text` | texto esperado; reservado ao alinhamento forçado (S03) |
| `language` | só `pt` |

O texto esperado é obrigatório no contrato, mas **ainda não é usado**. Ele não é passado ao reconhecedor de propósito: induziria o modelo a repetir o texto e esconderia erros.

| HTTP | Significado | O que o backend deve fazer |
|---|---|---|
| 200, `completed` | analisado; `quality.issues` pode trazer avisos | medir a leitura |
| 200, `rejected` | curto, longo ou silencioso demais | não dar nota e pedir nova gravação |
| 401 | token errado | corrigir a configuração |
| 413 / 422 | grande demais, corrompido ou campo inválido | não tentar de novo |
| 503 | ocupado | tentar depois, pela fila |

Os campos da resposta estão em [schemas.py](src/reading_ai_engine/schemas.py). `GET /healthz` responde sem token.

`acoustics` traz medidas brutas, **não nota de prosódia**. Os limites de qualidade em [audio.py](src/reading_ai_engine/audio.py) são provisórios.

## Benchmark

O manifesto tem um JSON por linha. O caminho do áudio é relativo ao manifesto:

```json
{"audio": "001.webm", "reference": "O menino pescava.", "spoken": "o menino pecava", "groups": {"nivel": "iniciante", "ruido": "baixo"}}
```

`spoken` é o que a criança leu de fato, transcrito por um especialista.

```sh
uv run reading-ai-benchmark datasets/manifesto.jsonl --model faster-whisper:small --output reports/small.json
```

| Medida | Significado |
|---|---|
| `wer` | erro da transcrição em relação ao que foi falado |
| `word_agreement` | concordância com o especialista sobre cada palavra: certa ou errada |
| `hidden_error_rate` | erros da criança que o modelo "consertou" |
| `false_error_rate` | palavras lidas certo que virariam erro |
| `processing_per_audio_second` | segundos de processamento por segundo de áudio |

O benchmark ainda não compara palavras por minuto, tipo de erro nem prosódia. `datasets/` e `reports/` ficam fora do git porque contêm dados de crianças.

## Testes

```sh
uv run pytest
uv run ruff check .
```

Os testes usam um reconhecedor simulado e não baixam o modelo.

## Trocar o modelo

Implemente `Recognizer` em [recognizers.py](src/reading_ai_engine/recognizers.py) e registre em `build`. O contrato não muda.
