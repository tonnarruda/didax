"""Reconhecedores de fala. Um modelo novo implementa Recognizer e entra em build()."""

import threading
from importlib.metadata import version
from typing import Protocol

import numpy as np

from .schemas import ModelInfo, Word


class Recognizer(Protocol):
    info: ModelInfo

    def recognize(self, samples: np.ndarray, language: str) -> list[Word]: ...


class FasterWhisper:
    """Whisper em CTranslate2. Uma transcrição por vez em cada instância.

    O texto esperado nunca é passado ao modelo: ele induziria a transcrição a
    repetir o texto e esconderia os erros da criança.
    """

    def __init__(self, name: str, device: str = "cpu", compute_type: str = "int8"):
        from faster_whisper import WhisperModel

        self._model = WhisperModel(name, device=device, compute_type=compute_type)
        self._lock = threading.Lock()
        self.info = ModelInfo(
            provider="faster-whisper",
            name=f"{name}:{compute_type}",
            library_version=version("faster-whisper"),
            word_timing="cross_attention",  # ainda não é alinhamento forçado (S03)
        )

    def recognize(self, samples: np.ndarray, language: str) -> list[Word]:
        with self._lock:
            segments, _ = self._model.transcribe(
                samples,
                language=language,
                temperature=0.0,
                word_timestamps=True,
                condition_on_previous_text=False,
            )
            return [
                Word(
                    text=w.word.strip(),
                    start=round(float(w.start), 3),
                    end=round(float(w.end), 3),
                    confidence=round(min(1.0, max(0.0, float(w.probability))), 4),
                )
                for s in segments
                for w in s.words or []
                if w.word.strip()
            ]


def build(spec: str) -> Recognizer:
    """Monta a partir de "provedor:modelo", por exemplo faster-whisper:small."""
    provider, _, name = spec.partition(":")
    if provider == "faster-whisper" and name:
        return FasterWhisper(name)
    raise ValueError(f"modelo desconhecido: {spec!r} (use faster-whisper:<nome>)")
