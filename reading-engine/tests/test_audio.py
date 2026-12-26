import math

import pytest

from reading_engine import analyze_audio
from reading_engine.asr import Transcript
from reading_engine.models import SpokenWord


class FakeRecognizer:
    def __init__(self, text):
        self.words = [SpokenWord(t, i, i + 0.5, 0.9) for i, t in enumerate(text.split())]

    def transcribe(self, samples):
        return Transcript(self.words, "fake", "v1")


class FakeAcoustic:
    """O som prefere a frase `truth`: cada palavra diferente custa `cost`."""

    provider, name = "fake-sound", "v1"

    def __init__(self, truth, heard=None, cost=20.0):
        self.truth, self.said, self.cost = truth.split(), (heard or truth).split(), cost
        self.calls = 0

    def read(self, samples):
        self.calls += 1
        return self

    def log_likelihood(self, words):
        words = [w.lower() for w in words if w]
        return -self.cost * len(set(words) ^ set(self.truth))

    def heard(self):
        return [SpokenWord(w) for w in self.said]


def run(expected, whisper, acoustic):
    return analyze_audio(expected, [0.0] * 16000, FakeRecognizer(whisper), acoustic)


def test_result_carries_models_and_duration():
    r = run("O gato pula", "o gato pula", FakeAcoustic("o gato pula"))
    assert r["asr"] == {"provider": "fake", "model": "v1"}
    assert r["acoustic"] == {"provider": "fake-sound", "model": "v1"}
    assert (r["audio_seconds"], r["sound_verified"], r["status"]) == (1.0, True, "completed")


def test_error_not_supported_by_sound_goes_to_review():
    r = run("O menino foi", "o medido foi", FakeAcoustic("o menino foi"))
    m = r["metrics"]
    assert (m["uncorrected_errors"], m["inconclusive_words"], m["correct_words"]) == (0, 1, 2)
    assert [(e["type"], e["status"]) for e in r["events"]] == [("SUBS", "uncertain")]
    assert r["status"] == "review_required"


def test_error_supported_by_sound_stays_error():
    """Falsificação: a conferência não pode absolver troca real."""
    r = run("O cachorro correu", "o cachorro pulou", FakeAcoustic("o cachorro pulou"))
    assert r["metrics"]["uncorrected_errors"] == 1
    assert r["events"][0]["status"] == "detected"


def test_omission_follows_the_same_rule():
    kept = run("Ela gosta de bolo", "ela gosta bolo", FakeAcoustic("ela gosta bolo"))
    doubt = run("Ela gosta de bolo", "ela gosta bolo", FakeAcoustic("ela gosta de bolo"))
    assert kept["metrics"]["uncorrected_errors"] == 1
    assert (doubt["metrics"]["uncorrected_errors"], doubt["metrics"]["inconclusive_words"]) == (
        0,
        1,
    )


def test_weak_preference_is_not_enough():
    r = run("O cachorro correu", "o cachorro pulou", FakeAcoustic("o cachorro pulou", cost=1.0))
    assert r["metrics"]["inconclusive_words"] == 1


def test_speech_variant_stays_inconclusive_even_if_sound_agrees():
    r = run("Vou para casa", "vou pra casa", FakeAcoustic("vou pra casa"))
    assert (r["metrics"]["uncorrected_errors"], r["metrics"]["inconclusive_words"]) == (0, 1)


def test_impossible_audio_does_not_support_error():
    class Impossible(FakeAcoustic):
        def log_likelihood(self, words):
            return -math.inf

    r = run("O cachorro correu", "o cachorro pulou", Impossible("x"))
    assert r["metrics"]["uncorrected_errors"] == 0


def test_fragment_erased_by_recognizer_is_recovered():
    sound = FakeAcoustic("a menina brincava", heard="a meni menina brincava")
    r = run("A menina brincava", "a menina brincava", sound)
    assert [(e["type"], e["spoken"], e["source"], e["status"]) for e in r["events"]] == [
        ("SELF_CORR", "meni", "sound", "uncertain")
    ]
    assert r["metrics"]["correct_words"] == 3
    assert r["status"] == "completed"


def test_fragment_heard_by_both_is_not_duplicated():
    sound = FakeAcoustic("a menina brincava", heard="a meni menina brincava")
    r = run("A menina brincava", "a meni menina brincava", sound)
    assert [(e["type"], e["source"]) for e in r["events"]] == [("SELF_CORR", "transcription")]


def test_silence_skips_the_sound_model():
    sound = FakeAcoustic("o gato")
    r = run("O gato pula", "", sound)
    assert (r["status"], r["metrics"], sound.calls) == ("review_required", None, 0)


def test_without_sound_check_is_declared():
    r = run("O gato pula", "o gato pula", None)
    assert (r["acoustic"], r["sound_verified"]) == (None, False)


def test_ctc_reading_groups_letters_and_scores():
    torch = pytest.importorskip("torch")
    from reading_engine.acoustic import CtcReading

    vocab = {"<pad>": 0, "|": 1, "o": 2, "s": 3, "a": 4}
    # "osso a": a letra dobrada só existe com o vazio no meio.
    frames = [2, 2, 3, 0, 3, 2, 1, 0, 4]
    probs = torch.full((len(frames), 5), 0.01)
    for t, token in enumerate(frames):
        probs[t, token] = 0.96
    reading = CtcReading(torch.log(probs), vocab, 0, "|")
    heard = reading.heard()
    assert [w.text for w in heard] == ["osso", "a"]
    assert (heard[0].start, round(heard[0].end, 2)) == (0.0, 0.12)
    assert reading.log_likelihood(["osso", "a"]) > reading.log_likelihood(["oso", "a"])
    assert reading.log_likelihood(["osso"] * 9) == -math.inf
