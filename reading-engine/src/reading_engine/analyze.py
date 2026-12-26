"""Ponto de entrada: texto esperado + palavras reconhecidas → resultado."""

import math
from collections.abc import Sequence
from dataclasses import asdict

from .acoustic import AcousticModel, AcousticReading
from .align import align
from .asr import SpeechRecognizer
from .audio import SAMPLE_RATE
from .events import detect
from .metrics import compute
from .models import AssessmentType, Settings, SpokenWord
from .text import tokenize
from .verify import verify

ENGINE_VERSION = "0.2.0"
MAX_EXPECTED_WORDS = 600
MAX_SPOKEN_WORDS = 1500


def analyze(
    expected: str | Sequence[str],
    spoken: str | Sequence[SpokenWord],
    assessment_type: AssessmentType | str = AssessmentType.TEXT,
    settings: Settings | None = None,
    sound: AcousticReading | None = None,
) -> dict:
    """Compara a leitura com o esperado.

    `expected` é o texto, ou a lista de palavras. `spoken` é a transcrição, ou
    as palavras com tempo e confiança. Sem tempos, não há medida de velocidade.
    Com `sound`, erro que o áudio não sustenta vai para revisão.
    """
    kind = AssessmentType(assessment_type)
    settings = settings or Settings()
    source = expected if isinstance(expected, str) else " ".join(expected)
    target = tokenize(source)
    if not target:
        raise ValueError("expected text has no words")
    heard = _spoken_words(spoken)
    if len(target) > MAX_EXPECTED_WORDS or len(heard) > MAX_SPOKEN_WORDS:
        raise ValueError("text or transcription is too long")

    base = {
        "engine_version": ENGINE_VERSION,
        "assessment_type": kind.value,
        "transcription": " ".join(w.text for w in heard),
        "sound_verified": sound is not None,
        "settings": asdict(settings),
        # Dependem de validação com gravações reais (PRD-02, seção 23).
        "classification": {"level": None, "status": "pending_rules"},
        "confidence": {"level": None, "status": "pending_validation"},
    }
    if not heard:
        # Nada reconhecido não prova que nada foi lido: sem métricas, sem zero.
        return base | {
            "status": "review_required",
            "reasons": ["no_speech_recognized"],
            "metrics": None,
            "events": [],
            "words": [],
        }

    events, words = detect(target, heard, align(target, heard), settings)
    if sound is not None:
        events, words = verify(events, words, sound, settings)
    events = _mark_long_pauses(words, events, settings)
    metrics = compute(kind, words, events, heard)
    reasons = ["inconclusive_words"] if metrics["inconclusive_words"] else []
    return base | {
        "status": "review_required" if reasons else "completed",
        "reasons": reasons,
        "metrics": metrics,
        "events": [asdict(e) for e in events],
        "words": [asdict(w) for w in words],
    }


def analyze_audio(
    expected: str | Sequence[str],
    samples,
    recognizer: SpeechRecognizer,
    acoustic: AcousticModel | None,
    assessment_type: AssessmentType | str = AssessmentType.TEXT,
    settings: Settings | None = None,
) -> dict:
    """Reconhece a gravação (de `load_audio`), compara com o esperado e confere pelo som."""
    heard = recognizer.transcribe(samples)
    # Sem palavras não há erro a conferir: poupa o segundo modelo.
    sound = acoustic.read(samples) if acoustic and heard.words else None
    result = analyze(expected, heard.words, assessment_type, settings, sound)
    return result | {
        "asr": {"provider": heard.provider, "model": heard.model},
        "acoustic": {"provider": acoustic.provider, "model": acoustic.name} if acoustic else None,
        "audio_seconds": round(len(samples) / SAMPLE_RATE, 3),
    }


def _mark_long_pauses(words, events, settings):
    """Pausa acima de 3s na palavra seguinte vira hesitação, se ela ainda não tem evento."""
    from .models import Event, EventStatus, EventType

    occupied = {e.position for e in events}
    timed = [w for w in words if w.start is not None and w.end is not None]
    extra = []
    for prev, cur in zip(timed, timed[1:]):
        if cur.start - prev.end > settings.hesitation_gap and cur.position not in occupied:
            extra.append(Event(EventType.HESITATION, EventStatus.DETECTED, cur.position, cur.expected, cur.spoken, cur.start, cur.end))
            occupied.add(cur.position)
    return events + extra


def _spoken_words(spoken: str | Sequence[SpokenWord]) -> list[SpokenWord]:
    if isinstance(spoken, str):
        return [SpokenWord(t) for t in tokenize(spoken)]
    out = []
    for w in spoken:
        for value in (w.start, w.end, w.confidence):
            if value is not None and not math.isfinite(value):
                raise ValueError("spoken word has an invalid number")
        if w.start is not None and w.end is not None and w.end < w.start:
            raise ValueError("spoken word ends before it starts")
        # O reconhecedor devolve " menino," com espaço e pontuação.
        tokens = tokenize(w.text)
        if len(tokens) == 1:
            out.append(SpokenWord(tokens[0], w.start, w.end, w.confidence))
        elif tokens:
            # Mais de uma palavra num item só: divide o tempo por igual.
            timed = w.start is not None and w.end is not None
            size = (w.end - w.start) / len(tokens) if timed else 0.0
            for i, t in enumerate(tokens):
                start = w.start + i * size if timed else None
                end = w.start + (i + 1) * size if timed else None
                out.append(SpokenWord(t, start, end, w.confidence))
    return out
