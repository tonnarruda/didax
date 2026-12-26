"""Métricas determinísticas (PRD-02, seções 7 a 9)."""

from .models import AssessmentType, Event, EventType, SpokenWord, WordResult, WordStatus


def compute(
    kind: AssessmentType,
    words: list[WordResult],
    events: list[Event],
    spoken: list[SpokenWord],
) -> dict:
    total = len(words)
    correct = sum(w.status is WordStatus.CORRECT for w in words)
    errors = sum(w.status is WordStatus.ERROR for w in words)
    inconclusive = total - correct - errors
    seconds = reading_seconds(spoken)

    result = {
        "expected_words": total,
        "correct_words": correct,
        "uncorrected_errors": errors,
        "inconclusive_words": inconclusive,
        # Omitidas em sequência até o fim: a criança pode ter parado antes.
        "trailing_omissions": _trailing_omissions(words),
        "accuracy_percent": _percent(correct, total),
        # Precisão se todas as inconclusivas estiverem certas.
        "accuracy_percent_max": _percent(correct + inconclusive, total),
        "error_rate_percent": _percent(errors, total),
        "events": {t.value: sum(e.type is t for e in events) for t in EventType},
        "reading_seconds": seconds,
    }
    # Palavra isolada tem medida própria: não existe PCPM de lista.
    if kind is AssessmentType.TEXT:
        result["wcpm"] = round(correct * 60 / seconds, 1) if seconds else None
    else:
        result["seconds_per_word"] = round(seconds / total, 2) if seconds else None
    return result


def reading_seconds(spoken: list[SpokenWord]) -> float | None:
    """Do início da primeira palavra ao fim da última. None sem tempos completos."""
    if not spoken or any(w.start is None or w.end is None for w in spoken):
        return None
    seconds = max(w.end for w in spoken) - min(w.start for w in spoken)
    return round(seconds, 3) if seconds > 0 else None


def _trailing_omissions(words: list[WordResult]) -> int:
    count = 0
    for w in reversed(words):
        if w.spoken is not None:
            break
        count += 1
    return count


def _percent(part: int, total: int) -> float:
    return round(part * 100 / total, 1)
