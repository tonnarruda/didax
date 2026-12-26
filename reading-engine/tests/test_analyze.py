import pytest

from reading_engine import analyze
from reading_engine.models import SpokenWord


def found(result):
    """[(código, esperada, falada)], na ordem."""
    return [(e["type"].value, e["expected"], e["spoken"]) for e in result["events"]]


def timed(*items):
    """(palavra, início, fim[, confiança])"""
    return [SpokenWord(*i) for i in items]


# Exemplos do PRD-01 (8.6) e do PRD-02 (6.2 a 6.9).
@pytest.mark.parametrize(
    ("expected", "spoken", "events", "correct"),
    [
        ("O menino foi à escola.", "o menino foi escola", [("OMIT", "à", None)], 4),
        ("A menina gosta de brincar.", "a menina gosta brincar", [("OMIT", "de", None)], 4),
        ("O gato subiu na árvore.", "o gato subiu na casa", [("SUBS", "árvore", "casa")], 4),
        ("O cachorro correu.", "o cachorro pulou", [("SUBS", "correu", "pulou")], 2),
        ("A menina correu.", "a menina correu muito", [("INS", None, "muito")], 3),
        ("O menino brincou.", "o menino pequeno brincou", [("INS", None, "pequeno")], 3),
        ("O cachorro correu.", "o cachorro cachorro correu", [("REP", "cachorro", "cachorro")], 3),
        ("A menina brincava.", "a men menina brincava", [("SELF_CORR", "menina", "men")], 3),
        ("A boneca caiu.", "a bo ne ca caiu", [("SYLL", "boneca", "bo ne ca")], 3),
    ],
)
def test_prd_examples(expected, spoken, events, correct):
    r = analyze(expected, spoken)
    assert found(r) == events
    assert r["metrics"]["correct_words"] == correct


def test_perfect_reading_has_no_events():
    r = analyze("O menino, feliz, foi à escola!", "O menino feliz foi à escola")
    assert found(r) == []
    assert r["status"] == "completed"
    assert r["metrics"]["accuracy_percent"] == 100.0


def test_accuracy_matches_prd_example():
    m = analyze("O menino foi à escola.", "O menino foi escola.")["metrics"]
    assert (m["expected_words"], m["uncorrected_errors"]) == (5, 1)
    assert (m["accuracy_percent"], m["error_rate_percent"]) == (80.0, 20.0)
    assert m["wcpm"] is None  # sem tempos não há velocidade


def test_phrase_repetition_does_not_inflate_correct_words():
    r = analyze("O menino correu para casa.", "o menino o menino correu para casa")
    assert found(r) == [("REP", "O", "o"), ("REP", "menino", "menino")]
    assert r["metrics"]["correct_words"] == 5


def test_correction_that_restarts_the_phrase():
    r = analyze("O gato subiu na árvore.", "o gato subiu na casa na árvore")
    assert found(r) == [("REP", "na", "na"), ("SELF_CORR", "árvore", "casa")]
    assert r["metrics"]["correct_words"] == 5
    assert r["metrics"]["uncorrected_errors"] == 0


def test_repeated_fragments_are_hesitation():
    r = analyze("A borboleta voou.", "a bor borbo borboleta voou")
    assert found(r) == [("HES", "borboleta", "bor"), ("HES", "borboleta", "borbo")]
    assert r["metrics"]["correct_words"] == 3


def test_pause_longer_than_three_seconds_is_hesitation():
    spoken = timed(("o", 0, 0.2), ("menino", 0.3, 0.6), ("foi", 4.0, 4.3))
    r = analyze("O menino foi.", spoken)
    assert ("HES", "foi", "foi") in found(r)


def test_correction_after_three_seconds_is_not_self_correction():
    spoken = timed(
        ("o", 0, 0.2),
        ("menino", 0.3, 0.8),
        ("fechou", 0.9, 1.4),
        ("abriu", 5.0, 5.4),
        ("a", 5.5, 5.6),
        ("porta", 5.7, 6.1),
    )
    event = analyze("O menino abriu a porta.", spoken)["events"][0]
    assert event["type"] != "SELF_CORR"


def test_pause_separates_correction_from_insertion():
    text = "O menino abriu a porta."
    head = [("o", 0, 0.2), ("menino", 0.3, 0.8), ("fechou", 0.9, 1.4)]
    slow = timed(*head, ("abriu", 2.6, 3.0), ("a", 3.1, 3.2), ("porta", 3.3, 3.8))
    fast = timed(*head, ("abriu", 1.5, 1.9), ("a", 2.0, 2.1), ("porta", 2.2, 2.7))
    unknown = analyze(text, "o menino fechou abriu a porta")["events"][0]
    slow_event = analyze(text, slow)["events"][0]
    fast_event = analyze(text, fast)["events"][0]
    assert (slow_event["type"], slow_event["status"]) == ("SELF_CORR", "uncertain")
    assert (fast_event["type"], fast_event["status"]) == ("INS", "detected")
    # Sem tempo, o motor assume que não sabe.
    assert (unknown["status"], unknown["alternative"]) == ("uncertain", "SELF_CORR")


@pytest.mark.parametrize(
    ("expected", "spoken"),
    [("à", "a"), ("há", "a"), ("mal", "mau"), ("caça", "cassa"), ("chá", "xá"), ("hora", "ora")],
)
def test_same_sound_is_correct(expected, spoken):
    r = analyze(f"Ele disse {expected} ontem", f"ele disse {spoken} ontem")
    assert found(r) == []


@pytest.mark.parametrize(
    ("expected", "spoken"),
    [("para", "pra"), ("está", "tá"), ("brincar", "brincá"), ("avó", "avô")],
)
def test_speech_variants_are_inconclusive_not_errors(expected, spoken):
    r = analyze(f"Ele disse {expected} ontem", f"ele disse {spoken} ontem")
    m = r["metrics"]
    assert found(r) == [("PRON", expected, spoken)]
    assert (m["uncorrected_errors"], m["inconclusive_words"]) == (0, 1)
    assert (m["accuracy_percent"], m["accuracy_percent_max"]) == (75.0, 100.0)
    assert r["status"] == "review_required"


@pytest.mark.parametrize(
    ("expected", "spoken"), [("pato", "bato"), ("faca", "vaca"), ("casa", "caça"), ("bola", "bolo")]
)
def test_near_words_are_still_errors(expected, spoken):
    """Falsificação: a tolerância de som não pode esconder troca real."""
    r = analyze(f"Eu vi {expected} ali", f"eu vi {spoken} ali")
    assert found(r) == [("SUBS", expected, spoken)]
    assert r["metrics"]["uncorrected_errors"] == 1


def test_low_confidence_does_not_become_error():
    words = [("o", 0, 0.2, 0.9), ("gato", 0.3, 0.7, 0.9), ("mia", 0.8, 1.2, 0.2)]
    m = analyze("O gato pula", timed(*words))["metrics"]
    assert (m["uncorrected_errors"], m["inconclusive_words"]) == (0, 1)


def test_wcpm_uses_reading_time_only():
    # 5 s de silêncio antes da leitura não contam: 3 palavras em 2 s.
    r = analyze("O gato pula", timed(("o", 5, 5.4), ("gato", 5.6, 6.2), ("pula", 6.4, 7.0)))
    assert r["metrics"]["reading_seconds"] == 2.0
    assert r["metrics"]["wcpm"] == 90.0


def test_word_list_has_no_wcpm():
    spoken = timed(("casa", 0, 1), ("bola", 2, 3), ("gato", 4, 6))
    r = analyze(["casa", "bola", "pato"], spoken, "words")
    assert found(r) == [("SUBS", "pato", "gato")]
    assert "wcpm" not in r["metrics"]
    assert r["metrics"]["seconds_per_word"] == 2.0


def test_stopped_reading_is_reported():
    m = analyze("O gato pula o muro alto", "o gato pula")["metrics"]
    assert m["trailing_omissions"] == 3


def test_silence_is_not_zero():
    r = analyze("O gato pula", "")
    assert (r["status"], r["metrics"]) == ("review_required", None)


def test_joined_and_hyphenated_words():
    assert found(analyze("De repente choveu", "derepente choveu")) == []
    assert found(analyze("O guarda-chuva caiu", "o guarda chuva caiu")) == []


def test_recognizer_punctuation_is_ignored():
    r = analyze("O gato pula", timed((" O", 0, 1), (" gato,", 1, 2), (" pula.", 2, 3)))
    assert found(r) == []


def test_never_classifies_yet():
    r = analyze("O gato pula", "o gato pula")
    assert r["classification"] == {"level": None, "status": "pending_rules"}
    assert r["confidence"]["level"] is None


def test_every_expected_word_is_counted_once():
    text = "O menino abriu a porta e viu a borboleta de repente no guarda-chuva"
    for spoken in ("a a a a", "porta", "o me menino viu viu a bor bo le ta derepente", "x y z"):
        r = analyze(text, spoken)
        m = r["metrics"]
        assert [w["position"] for w in r["words"]] == list(range(m["expected_words"]))
        assert (
            m["correct_words"] + m["uncorrected_errors"] + m["inconclusive_words"]
            == m["expected_words"]
        )


@pytest.mark.parametrize(
    ("expected", "spoken"),
    [("...", "a"), ("a", [SpokenWord("a", 2, 1)]), ("a", [SpokenWord("a", float("nan"), 1)])],
)
def test_invalid_input(expected, spoken):
    with pytest.raises(ValueError):
        analyze(expected, spoken)


def test_repetition_followed_by_fragment():
    r = analyze("Ela gosta de brincar", "ela gosta de de brin brincar")
    assert found(r) == [("REP", "de", "de"), ("SELF_CORR", "brincar", "brin")]


def test_abandoned_attempt_that_skipped_a_word():
    r = analyze("O menino abriu a porta", "o menino a porta o menino abriu a porta")
    assert [e["type"] for e in r["events"]] == ["REP"] * 4
    assert r["metrics"]["correct_words"] == 5


def test_words_carry_asr_confidence():
    r = analyze("O gato.", timed(("o", 0.1, 0.3, 0.42), ("gato", 0.3, 0.6, 0.91)))
    assert r["words"][0]["confidence"] == 0.42
    assert r["words"][1]["confidence"] == 0.91


def test_numbers_written_as_digits():
    assert found(analyze("Ana comprou três balas", "ana comprou 3 balas")) == []
    assert found(analyze("Ana comprou 2 balas", "ana comprou duas balas")) == []
    wrong = analyze("Ana comprou três balas", "ana comprou 4 balas")
    assert found(wrong) == [("SUBS", "três", "4")]
