"""Reconhecimento de fala. O motor depende só de `SpeechRecognizer`: trocar de
fornecedor é escrever outra classe (ADR-01, seção 18)."""

from dataclasses import dataclass
from typing import Protocol

from .models import SpokenWord

DEFAULT_MODEL = "large-v3-turbo"


@dataclass(frozen=True)
class Transcript:
    words: list[SpokenWord]
    provider: str
    model: str


class SpeechRecognizer(Protocol):
    def transcribe(self, samples) -> Transcript: ...


class WhisperRecognizer:
    """faster-whisper local, em CPU. O modelo é baixado no primeiro uso; o áudio não sai daqui."""

    def __init__(self, model: str = DEFAULT_MODEL) -> None:
        try:
            from faster_whisper import WhisperModel
        except ImportError as e:
            raise RuntimeError("faster-whisper is missing: run `uv sync --extra audio`") from e
        self.name = model
        self._model = WhisperModel(model, device="cpu", compute_type="int8")

    def transcribe(self, samples) -> Transcript:
        # Tudo aqui reduz a chance de o modelo "corrigir" a criança: o texto
        # esperado nunca vai como dica, um trecho não influencia o seguinte, e
        # sem sorteio (temperatura 0) a mesma gravação dá o mesmo resultado.
        segments, _ = self._model.transcribe(
            samples,
            language="pt",
            word_timestamps=True,
            temperature=0.0,
            condition_on_previous_text=False,
            vad_filter=True,
        )
        words = [
            SpokenWord(w.word, float(w.start), float(w.end), float(w.probability))
            for s in segments
            for w in s.words or []
        ]
        return Transcript(words, "faster-whisper", self.name)
