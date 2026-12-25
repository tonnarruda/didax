"""Análise de uma gravação, do arquivo ao resultado do contrato."""

import time

from . import ANALYSIS_VERSION
from .audio import assess_quality, decode, measure_acoustics
from .recognizers import Recognizer
from .schemas import Analysis


def analyze(data: bytes, recognizer: Recognizer, language: str = "pt") -> Analysis:
    started = time.perf_counter()
    samples = decode(data)
    quality = assess_quality(samples)
    words, acoustics = [], None
    if quality.usable:
        words = recognizer.recognize(samples, language)
        acoustics = measure_acoustics(samples)
    return Analysis(
        status="completed" if quality.usable else "rejected",
        analysis_version=ANALYSIS_VERSION,
        model=recognizer.info if quality.usable else None,
        transcript=" ".join(w.text for w in words),
        words=words,
        quality=quality,
        acoustics=acoustics,
        processing_seconds=round(time.perf_counter() - started, 3),
    )
