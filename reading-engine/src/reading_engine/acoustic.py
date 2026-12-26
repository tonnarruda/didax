"""Modelo de som: diz o quanto o áudio combina com uma sequência de palavras.

O Whisper escolhe palavras prováveis na língua e às vezes troca o que ouviu.
Este modelo dá letra por letra, sem dicionário: transcreve pior, mas serve de
segunda opinião e preserva fragmentos ("meni menina").
"""

import os
from typing import Protocol

from .audio import SAMPLE_RATE
from .models import SpokenWord
from .text import normalize

MODEL = "jonatasgrosman/wav2vec2-large-xlsr-53-portuguese"
REVISION = "634ac655299bcdc46c83bc01da9bab52d2987e4f"

FRAME = 320  # amostras por quadro do modelo (20 ms)
CHUNK = 20 * SAMPLE_RATE  # no máximo: a memória cresce com o quadrado do trecho
CONTEXT = 2 * SAMPLE_RATE  # sobra de cada lado, para não cortar palavra na emenda


class AcousticReading(Protocol):
    def log_likelihood(self, words: list[str]) -> float: ...

    def heard(self) -> list[SpokenWord]: ...


class AcousticModel(Protocol):
    provider: str
    name: str

    def read(self, samples) -> AcousticReading: ...


class Wav2Vec2Acoustic:
    provider = "wav2vec2"
    name = MODEL

    def __init__(self) -> None:
        # Sem isto, a biblioteca baixa em segundo plano uma cópia do modelo.
        os.environ.setdefault("DISABLE_SAFETENSORS_CONVERSION", "1")
        try:
            from transformers import Wav2Vec2CTCTokenizer, Wav2Vec2ForCTC
        except ImportError as e:
            raise RuntimeError("transformers is missing: run `uv sync --extra audio`") from e
        tokenizer = Wav2Vec2CTCTokenizer.from_pretrained(MODEL, revision=REVISION)
        self._vocab = tokenizer.get_vocab()
        self._blank = tokenizer.pad_token_id
        self._separator = tokenizer.word_delimiter_token
        self._model = Wav2Vec2ForCTC.from_pretrained(MODEL, revision=REVISION).eval()

    def read(self, samples) -> "CtcReading":
        import torch

        x = torch.as_tensor(samples, dtype=torch.float32)
        x = (x - x.mean()) / torch.sqrt(x.var(unbiased=False) + 1e-7)
        parts = []
        # Partes iguais: uma sobra curta no fim teria pouco contexto.
        count = -(-len(x) // CHUNK)
        size = -(-len(x) // (count * FRAME)) * FRAME
        for start in range(0, len(x), size):
            left = min(start, CONTEXT)
            piece = x[start - left : start + size + CONTEXT]
            if len(piece) < 2 * FRAME:
                break
            with torch.no_grad():
                logits = self._model(piece[None]).logits[0]
            skip = left // FRAME
            last = start + size >= len(x)
            parts.append(logits[skip:] if last else logits[skip : skip + size // FRAME])
        if not parts:
            return CtcReading(None, self._vocab, self._blank, self._separator)
        log_probs = torch.log_softmax(torch.cat(parts), dim=-1)
        return CtcReading(log_probs, self._vocab, self._blank, self._separator)


class CtcReading:
    def __init__(self, log_probs, vocab: dict[str, int], blank: int, separator: str) -> None:
        self._log_probs = log_probs
        self._vocab = vocab
        self._blank = blank
        self._separator = separator

    def log_likelihood(self, words: list[str]) -> float:
        """-inf quando o áudio é curto demais para caber as palavras."""
        import torch

        if self._log_probs is None:
            return float("-inf")
        text = self._separator.join(normalize(w) for w in words if normalize(w))
        ids = [self._vocab[c] for c in text if c in self._vocab]
        if not ids:
            return float(self._log_probs[:, self._blank].sum())
        loss = torch.nn.functional.ctc_loss(
            self._log_probs[:, None],
            torch.tensor([ids]),
            torch.tensor([len(self._log_probs)]),
            torch.tensor([len(ids)]),
            blank=self._blank,
            reduction="sum",
        )
        return -float(loss)

    def heard(self) -> list[SpokenWord]:
        """Letra mais provável em cada quadro, agrupada em palavras com tempo."""
        if self._log_probs is None:
            return []
        letters = {i: c for c, i in self._vocab.items()}
        seconds = FRAME / SAMPLE_RATE
        words: list[SpokenWord] = []
        text, start, end, previous = "", 0, 0, self._blank
        for frame, token in enumerate([*self._log_probs.argmax(-1).tolist(), None]):
            letter = self._separator if token is None else letters[token]
            if letter == self._separator:
                if text:
                    words.append(SpokenWord(text, start * seconds, end * seconds))
                text = ""
            elif token != self._blank:
                if not text:
                    start = frame
                if token != previous:
                    text += letter
                end = frame + 1
            previous = token
        return words
