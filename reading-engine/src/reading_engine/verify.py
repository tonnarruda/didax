"""Segunda opinião do som sobre o que o reconhecedor apontou.

O som nunca absolve: um erro que ele não sustenta vai para revisão. No
experimento de 2026-12-25, deixá-lo marcar como certo escondeu erro real.
"""

import math
from dataclasses import replace

from .acoustic import AcousticReading
from .align import align
from .events import detect
from .models import Event, EventSource, EventStatus, EventType, Settings, WordResult, WordStatus
from .text import is_fragment, similarity


def verify(
    events: list[Event], words: list[WordResult], sound: AcousticReading, settings: Settings
) -> tuple[list[Event], list[WordResult]]:
    suspects = [w for w in words if w.status is WordStatus.ERROR]
    if suspects:
        # As palavras certas entram como esperadas: só a duvidosa muda entre as hipóteses.
        heard = [w.expected if w.status is WordStatus.CORRECT else w.spoken or "" for w in words]
        as_heard = sound.log_likelihood(heard)
        doubtful = set()
        for w in suspects:
            as_expected = [*heard]
            as_expected[w.position] = w.expected
            margin = as_heard - sound.log_likelihood(as_expected)
            # NaN (as duas impossíveis) também não sustenta o erro.
            if math.isnan(margin) or margin <= settings.sound_margin:
                doubtful.add(w.position)
        words = [
            replace(w, status=WordStatus.INCONCLUSIVE) if w.position in doubtful else w
            for w in words
        ]
        events = [
            replace(e, status=EventStatus.UNCERTAIN)
            if e.position in doubtful and e.type in (EventType.OMISSION, EventType.SUBSTITUTION)
            else e
            for e in events
        ]
    return _with_fragments(events, words, sound, settings), words


def _with_fragments(
    events: list[Event], words: list[WordResult], sound: AcousticReading, settings: Settings
) -> list[Event]:
    """Acrescenta as tentativas interrompidas que o reconhecedor apagou.

    Saem como incertas e não mudam a contagem: a palavra foi lida depois.
    """
    expected = [w.expected for w in words]
    heard = sound.heard()
    extra, _ = detect(expected, heard, align(expected, heard), settings)
    known = {e.position for e in events if e.type is not EventType.SUBSTITUTION}
    found = [
        replace(e, status=EventStatus.UNCERTAIN, source=EventSource.SOUND)
        for e in extra
        if e.type in (EventType.SELF_CORRECTION, EventType.HESITATION)
        and e.position not in known
        and (
            is_fragment(e.spoken, e.expected)
            or similarity(e.spoken, e.expected) >= settings.attempt_similarity
        )
    ]
    # Estável: a tentativa vem antes do que já havia na mesma palavra.
    return sorted([*found, *events], key=lambda e: e.position)
