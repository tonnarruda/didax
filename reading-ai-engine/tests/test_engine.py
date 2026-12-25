import io
import json
import threading
import wave

import numpy as np
import pytest
from fastapi.testclient import TestClient

from reading_ai_engine import benchmark
from reading_ai_engine.api import MAX_AUDIO_BYTES, create_app
from reading_ai_engine.audio import SAMPLE_RATE, InvalidAudio, assess_quality, decode, measure_acoustics
from reading_ai_engine.recognizers import build
from reading_ai_engine.schemas import ModelInfo, Word

TOKEN = "t" * 32
AUTH = {"Authorization": f"Bearer {TOKEN}"}


def tone(seconds, hz=220.0, volume=0.3, rate=SAMPLE_RATE):
    t = np.arange(int(seconds * rate)) / rate
    return (volume * np.sin(2 * np.pi * hz * t)).astype(np.float32)


def silence(seconds):
    return np.zeros(int(seconds * SAMPLE_RATE), dtype=np.float32)


def wav(samples, rate=SAMPLE_RATE, channels=1):
    buf = io.BytesIO()
    with wave.open(buf, "wb") as w:
        w.setnchannels(channels)
        w.setsampwidth(2)
        w.setframerate(rate)
        w.writeframes(np.repeat((samples * 32767).astype("<i2"), channels).tobytes())
    return buf.getvalue()


class FakeRecognizer:
    info = ModelInfo(provider="fake", name="fake", library_version="0", word_timing="none")

    def __init__(self, text="o menino", wait=None):
        self.text, self.wait, self.calls, self.started = text, wait, 0, threading.Event()

    def recognize(self, samples, language):
        self.calls += 1
        self.started.set()
        if self.wait:
            assert self.wait.wait(10)
        return [Word(text=w, start=i, end=i + 0.5, confidence=0.9) for i, w in enumerate(self.text.split())]


def post(client, data, headers=AUTH, **form):
    return client.post("/v1/analyses", headers=headers, files={"audio": ("a.wav", data)},
                       data={"reference_text": "O menino", **form})


def test_decode_resamples_stereo():
    samples = decode(wav(tone(2, rate=44_100), rate=44_100, channels=2))
    assert abs(samples.size / SAMPLE_RATE - 2) < 0.05


def test_decode_rejects_garbage_and_stops_at_limit():
    with pytest.raises(InvalidAudio):
        decode(b"isto nao e audio")
    assert decode(wav(silence(300))).size / SAMPLE_RATE < 100


@pytest.mark.parametrize("samples,issue,usable", [
    (tone(0.5), "too_short", False),
    (tone(96), "too_long", False),
    (silence(3), "silent", False),
    (tone(3, volume=0.005), "low_volume", True),
    (np.clip(tone(3, volume=3), -1, 1), "clipping", True),
    (np.concatenate([tone(1), silence(9)]), "mostly_silence", True),
])
def test_quality(samples, issue, usable):
    q = assess_quality(samples)
    assert issue in q.issues
    assert q.usable is usable


def test_acoustics_finds_inner_pause_and_pitch():
    a = measure_acoustics(np.concatenate([silence(1), tone(1), silence(0.6), tone(1), silence(1)]))
    assert len(a.pauses) == 1
    assert a.pauses[0].start == pytest.approx(2, abs=0.06)
    assert a.pauses[0].end == pytest.approx(2.6, abs=0.06)
    assert a.f0_median_hz == pytest.approx(220, rel=0.03)


def test_api_contract():
    r = post(TestClient(create_app(FakeRecognizer(), TOKEN)), wav(tone(2)))
    assert r.status_code == 200
    body = r.json()
    assert body["status"] == "completed"
    assert body["transcript"] == "o menino"
    assert body["model"]["provider"] == "fake"
    assert body["analysis_version"]


def test_api_rejects_silence_without_calling_model():
    fake = FakeRecognizer()
    body = post(TestClient(create_app(fake, TOKEN)), wav(silence(3))).json()
    assert body["status"] == "rejected" and body["words"] == [] and body["model"] is None
    assert fake.calls == 0


def test_api_errors():
    client = TestClient(create_app(FakeRecognizer(), TOKEN))
    assert post(client, wav(tone(2)), headers={}).status_code == 401
    assert post(client, wav(tone(2)), headers={"Authorization": "Bearer errado"}).status_code == 401
    assert post(client, b"lixo").status_code == 422
    assert post(client, b"0" * (MAX_AUDIO_BYTES + 1)).status_code == 413
    assert post(client, wav(tone(2)), language="en").status_code == 422
    assert client.get("/healthz").status_code == 200


def test_api_refuses_second_analysis_while_busy_then_recovers():
    release = threading.Event()
    fake = FakeRecognizer(wait=release)
    client = TestClient(create_app(fake, TOKEN))
    first = []
    t = threading.Thread(target=lambda: first.append(post(client, wav(tone(2)))))
    t.start()
    assert fake.started.wait(10)
    busy = post(client, wav(tone(2)))
    release.set()
    t.join(30)
    assert busy.status_code == 503 and busy.headers["retry-after"]
    assert first[0].status_code == 200
    assert post(client, wav(tone(2))).status_code == 200


def test_weak_token_and_unknown_model_fail_at_startup():
    with pytest.raises(ValueError):
        create_app(FakeRecognizer(), "")
    with pytest.raises(ValueError):
        build("outro:modelo")


def test_compare_finds_hidden_and_false_errors():
    # A criança leu "pecava"; o modelo consertou para "pescava" e errou "lago".
    c = benchmark.compare("O avô pescava no lago.", "o avô pecava no lago", "O avô pescava no largo")
    assert (c["real_errors"], c["hidden_errors"], c["false_errors"]) == (1, 1, 1)
    assert c["word_edits"] == 2
    assert benchmark.compare("avó", "avô", "avô")["real_errors"] == 1


def test_benchmark_groups_and_counts_unusable(tmp_path):
    (tmp_path / "a.wav").write_bytes(wav(tone(2)))
    (tmp_path / "b.wav").write_bytes(wav(silence(2)))
    (tmp_path / "c.wav").write_bytes(b"lixo")
    lines = [{"audio": f"{n}.wav", "reference": "O menino", "spoken": "o menino", "groups": {"nivel": g}}
             for n, g in (("a", "1"), ("b", "2"), ("c", "2"))]
    m = tmp_path / "m.jsonl"
    m.write_text("\n".join(map(json.dumps, lines)))
    r = benchmark.run(m, FakeRecognizer())
    assert r["overall"]["recordings"] == 3 and r["overall"]["not_analyzed"] == 2
    assert r["overall"]["wer"] == 0
    assert r["by_group"]["nivel=2"]["wer"] is None
