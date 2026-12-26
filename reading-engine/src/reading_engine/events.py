"""Transforma o alinhamento em eventos de leitura e no resultado por palavra."""

from .align import Step
from .models import (
    Event,
    EventStatus,
    EventType,
    Settings,
    SpokenWord,
    WordResult,
    WordStatus,
)
from .text import is_fragment, is_pronunciation_variant, same_word, similarity

DETECTED, UNCERTAIN = EventStatus.DETECTED, EventStatus.UNCERTAIN


def detect(
    expected: list[str], spoken: list[SpokenWord], steps: list[Step], settings: Settings
) -> tuple[list[Event], list[WordResult]]:
    events: list[Event] = []
    words: list[WordResult] = []
    i = 0
    while i < len(steps):
        step = steps[i]
        if step.is_insertion:
            j = i
            while j < len(steps) and steps[j].is_insertion:
                j += 1
            run = [spoken[s.s0] for s in steps[i:j]]
            following = spoken[steps[j].s0] if j < len(steps) and not steps[j].is_omission else None
            events += _extra_words(expected, step.e0, run, following, settings)
            i = j
            continue
        event, results = _expected_words(expected, spoken, step, settings)
        events += event
        words += results
        i += 1
    return events, words


def _skipped_one(expected: list[str], at: int, spoken: str) -> bool:
    return (
        at + 1 < len(expected)
        and not same_word(expected[at], spoken)
        and same_word(expected[at + 1], spoken)
    )


def _low(word: SpokenWord, settings: Settings) -> bool:
    return word.confidence is not None and word.confidence < settings.min_confidence


def _expected_words(
    expected: list[str], spoken: list[SpokenWord], step: Step, settings: Settings
) -> tuple[list[Event], list[WordResult]]:
    pos, target = step.e0, expected[step.e0]
    if step.is_omission:
        event = Event(EventType.OMISSION, DETECTED, pos, target, None)
        return [event], [WordResult(pos, target, None, WordStatus.ERROR)]

    said = spoken[step.s0 : step.s1]
    text = " ".join(w.text for w in said)
    start, end = said[0].start, said[-1].end
    confidence = said[0].confidence

    if step.match:
        events = []
        # "guarda chuva" para "guarda-chuva" é grafia, não silabação.
        if len(said) > 1 and target.count("-") != len(said) - 1:
            events.append(Event(EventType.SYLLABICATION, DETECTED, pos, target, text, start, end))
        results = [
            WordResult(p, expected[p], text, WordStatus.CORRECT, start, end, confidence)
            for p in range(step.e0, step.e1)
        ]
        return events, results

    if is_pronunciation_variant(target, text):
        kind, status = EventType.PRONUNCIATION, UNCERTAIN
    else:
        kind = EventType.SUBSTITUTION
        status = UNCERTAIN if _low(said[0], settings) else DETECTED
    outcome = WordStatus.INCONCLUSIVE if status is UNCERTAIN else WordStatus.ERROR
    return (
        [Event(kind, status, pos, target, text, start, end)],
        [WordResult(pos, target, text, outcome, start, end, confidence)],
    )


def _extra_words(
    expected: list[str],
    pos: int,
    run: list[SpokenWord],
    following: SpokenWord | None,
    settings: Settings,
) -> list[Event]:
    """Classifica as palavras a mais ditas antes de expected[pos].

    São lidas como tentativas do trecho que começa em `pos`: igual ao esperado
    é repetição; diferente, autocorreção; sem relação com ele, inserção.
    """
    events: list[Event] = []
    offset = 0
    for i, word in enumerate(run):
        if offset and same_word(expected[pos], word.text):
            offset = 0  # recomeçou o trecho
        elif offset and _skipped_one(expected, pos + offset, word.text):
            offset += 1  # pulou uma palavra na tentativa que abandonou
        at = pos + offset
        target = expected[at] if at < len(expected) else None
        after = run[i + 1] if i + 1 < len(run) else following
        kind, status, alternative = _classify_extra(word, target, after, offset > 0, settings)
        # A inserção não consome palavra esperada; o fragmento ainda tenta a mesma.
        fragment = target is not None and is_fragment(word.text, target)
        if kind is EventType.INSERTION:
            target = None
        elif not fragment or offset:
            offset += 1
        if fragment and kind is EventType.SELF_CORRECTION and _repeats_fragment(events, at):
            kind = EventType.HESITATION
            events[-1] = _as_hesitation(events[-1])
        if _low(word, settings):
            status = UNCERTAIN
        events.append(Event(kind, status, at, target, word.text, word.start, word.end, alternative))
    return events


def _classify_extra(
    word: SpokenWord,
    target: str | None,
    after: SpokenWord | None,
    inside_attempt: bool,
    settings: Settings,
) -> tuple[EventType, EventStatus, EventType | None]:
    if target is None:
        return EventType.INSERTION, DETECTED, None
    if same_word(target, word.text):
        return EventType.REPETITION, DETECTED, None
    if is_fragment(word.text, target) or (
        similarity(target, word.text) >= settings.attempt_similarity
    ):
        return EventType.SELF_CORRECTION, DETECTED, None
    if inside_attempt:
        # "na casa, na árvore": retomou o trecho, logo estava corrigindo.
        return EventType.SELF_CORRECTION, DETECTED, None
    # "fechou... abriu" e "pequeno brincou" são iguais no texto: só a pausa separa.
    if word.end is None or after is None or after.start is None:
        return EventType.INSERTION, UNCERTAIN, EventType.SELF_CORRECTION
    gap = after.start - word.end
    if gap > settings.correction_max:
        return EventType.INSERTION, DETECTED, None
    if gap >= settings.correction_gap:
        return EventType.SELF_CORRECTION, UNCERTAIN, EventType.INSERTION
    return EventType.INSERTION, DETECTED, None


def _repeats_fragment(events: list[Event], at: int) -> bool:
    if not events:
        return False
    last = events[-1]
    return (
        last.position == at
        and last.type in (EventType.SELF_CORRECTION, EventType.HESITATION)
        and last.expected is not None
        and is_fragment(last.spoken or "", last.expected)
    )


def _as_hesitation(e: Event) -> Event:
    return Event(EventType.HESITATION, e.status, e.position, e.expected, e.spoken, e.start, e.end)
