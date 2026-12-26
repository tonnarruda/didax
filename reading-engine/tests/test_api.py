"""API do motor: B1 a B4."""

import io
import json
import logging
import tempfile
import threading

import pytest
from fastapi.testclient import TestClient

from reading_engine.analyze import analyze_audio
from reading_engine.api import MAX_AUDIO_BYTES, create_app
from reading_engine.asr import Transcript
from reading_engine.audio import InvalidAudioError
from reading_engine.models import SpokenWord
from reading_engine.server import require_service_key

KEY = "chave-de-teste"
AUTH = {"Authorization": f"Bearer {KEY}"}
AUDIO = b"RIFF" + b"\x00" * 64
EXPECTED = "O menino foi à escola."


class FakeRecognizer:
    provider, name = "fake", "v1"

    def __init__(self, text="o menino foi escola"):
        self.words = [SpokenWord(t, i, i + 0.5, 0.9) for i, t in enumerate(text.split())]

    def transcribe(self, samples):
        return Transcript(self.words, "fake", "v1")


class FakeAcoustic:
    provider, name = "fake-sound", "v1"

    def read(self, samples):
        return self

    def log_likelihood(self, words):
        return 0.0

    def heard(self):
        return []


def decode(audio: bytes):
    if audio == b"ruim":
        raise InvalidAudioError("could not decode audio")
    return [0.0] * 16000


def make_app(**kwargs):
    defaults = {
        "service_key": KEY,
        "recognizer": FakeRecognizer(),
        "acoustic": FakeAcoustic(),
        "decode_audio": decode,
    }
    return create_app(**(defaults | kwargs))


@pytest.fixture
def client():
    with TestClient(make_app()) as c:
        yield c


def payload(**overrides):
    data = {
        "request_id": "req-001",
        "expected_text": EXPECTED,
        "assessment_type": "text",
        "grade": "3",
        "language": "pt-BR",
    }
    data.update({k: v for k, v in overrides.items() if k != "audio"})
    audio = overrides.get("audio", AUDIO)
    files = {"audio": ("leitura.webm", io.BytesIO(audio), "audio/webm")}
    return data, files


def analyze(client, headers=AUTH, **overrides):
    data, files = payload(**overrides)
    return client.post("/v1/analyze", data=data, files=files, headers=headers)


def cli_result(expected=EXPECTED, assessment_type="text"):
    return analyze_audio(
        expected, decode(AUDIO), FakeRecognizer(), FakeAcoustic(), assessment_type
    )


# --- B1: rotas e campos do PRD-02, seção 4 ---


def test_health_reports_loaded_versions(client):
    r = client.get("/v1/health")
    assert r.status_code == 200
    body = r.json()
    assert body["status"] == "ok"
    assert body["engine_version"]
    assert body["asr"] == {"provider": "fake", "model": "v1"}
    assert body["acoustic"] == {"provider": "fake-sound", "model": "v1"}


def test_analyze_matches_cli_result(client):
    r = analyze(client)
    assert r.status_code == 200
    body = r.json()
    expected = json.loads(json.dumps(cli_result(), default=str))
    assert body["request_id"] == "req-001"
    for key, value in expected.items():
        assert body[key] == value


def test_word_list_uses_expected_words(client):
    words = ["casa", "bola", "pato"]
    r = analyze(
        client,
        assessment_type="words",
        expected_text="",
        expected_words=json.dumps(words),
    )
    assert r.status_code == 200
    expected = json.loads(json.dumps(cli_result(words, "words"), default=str))
    body = r.json()
    for key, value in expected.items():
        assert body[key] == value


def test_training_opt_out_false_is_rejected(client):
    r = analyze(client, training_opt_out="false")
    assert r.status_code == 400
    assert r.json()["error"]["code"] == "invalid_request"


def test_training_opt_out_true_is_accepted(client):
    r = analyze(client, training_opt_out="true")
    assert r.status_code == 200


def test_language_defaults_to_pt_br(client):
    data, files = payload()
    del data["language"]
    r = client.post("/v1/analyze", data=data, files=files, headers=AUTH)
    assert r.status_code == 200
    assert r.json()["request_id"] == "req-001"


@pytest.mark.parametrize(
    "missing",
    ["request_id", "audio", "assessment_type", "grade"],
)
def test_missing_required_field_is_rejected(client, missing):
    data, files = payload()
    if missing == "audio":
        r = client.post("/v1/analyze", data=data, headers=AUTH)
    else:
        del data[missing]
        r = client.post("/v1/analyze", data=data, files=files, headers=AUTH)
    assert r.status_code == 400
    err = r.json()["error"]
    assert err["retryable"] is False
    assert err["code"]


def test_text_assessment_requires_expected_text(client):
    r = analyze(client, expected_text="")
    assert r.status_code == 400
    assert r.json()["error"]["retryable"] is False


def test_words_assessment_requires_expected_words(client):
    r = analyze(client, assessment_type="words", expected_text="")
    assert r.status_code == 400
    assert r.json()["error"]["retryable"] is False


@pytest.mark.parametrize("grade", ["0", "6", "primeiro", ""])
def test_grade_must_be_first_to_fifth(client, grade):
    r = analyze(client, grade=grade)
    assert r.status_code == 400
    assert r.json()["error"]["retryable"] is False


def test_unsupported_language_is_rejected(client):
    r = analyze(client, language="en-US")
    assert r.status_code == 400
    assert r.json()["error"]["retryable"] is False


# --- B2: chave de serviço ---


def test_analyze_without_key_is_unauthorized(client):
    r = analyze(client, headers={})
    assert r.status_code == 401
    assert r.json()["error"]["retryable"] is False


def test_analyze_with_wrong_key_is_unauthorized(client):
    r = analyze(client, headers={"Authorization": "Bearer outra"})
    assert r.status_code == 401
    assert r.json()["error"]["retryable"] is False


def test_service_refuses_to_start_without_key(monkeypatch):
    monkeypatch.delenv("READING_ENGINE_KEY", raising=False)
    with pytest.raises(SystemExit):
        require_service_key()


def test_service_refuses_blank_key(monkeypatch):
    monkeypatch.setenv("READING_ENGINE_KEY", "   ")
    with pytest.raises(SystemExit):
        require_service_key()


def test_service_reads_key_from_environment(monkeypatch):
    monkeypatch.setenv("READING_ENGINE_KEY", "  abc  ")
    assert require_service_key() == "abc"


# --- B3: limites, uma análise por vez, erro estruturado ---


def test_audio_over_size_limit_is_rejected(client):
    r = analyze(client, audio=b"x" * (MAX_AUDIO_BYTES + 1))
    assert r.status_code == 413
    err = r.json()["error"]
    assert err["retryable"] is False
    assert err["code"] == "audio_too_large"


def test_invalid_audio_is_not_retryable(client):
    r = analyze(client, audio=b"ruim")
    assert r.status_code == 400
    err = r.json()["error"]
    assert err["retryable"] is False
    assert err["code"] == "invalid_audio"
    assert err["request_id"] == "req-001"


def test_temporary_failure_is_retryable():
    class Boom(FakeRecognizer):
        def transcribe(self, samples):
            raise RuntimeError("modelo caiu")

    with TestClient(make_app(recognizer=Boom())) as client:
        r = analyze(client)
    assert r.status_code == 503
    err = r.json()["error"]
    assert err["retryable"] is True
    assert err["code"] == "temporary_failure"


def test_second_analysis_waits_until_the_first_finishes():
    started = threading.Event()
    release = threading.Event()

    class Slow(FakeRecognizer):
        def transcribe(self, samples):
            started.set()
            release.wait(timeout=5)
            return super().transcribe(samples)

    app = make_app(recognizer=Slow())
    results = {}

    def first():
        with TestClient(app) as client:
            results["first"] = analyze(client, request_id="req-a")

    t = threading.Thread(target=first)
    t.start()
    assert started.wait(timeout=5)

    with TestClient(app) as client:
        busy = analyze(client, request_id="req-b")
    assert busy.status_code == 503
    err = busy.json()["error"]
    assert err["retryable"] is True
    assert err["code"] == "busy"

    release.set()
    t.join(timeout=5)
    assert results["first"].status_code == 200
    assert results["first"].json()["request_id"] == "req-a"


def test_error_body_is_structured(client):
    r = analyze(client, audio=b"ruim")
    body = r.json()
    assert set(body) == {"error"}
    assert set(body["error"]) >= {"code", "message", "retryable", "request_id"}


# --- B4: memória e log ---


def test_audio_is_not_written_to_disk(client, monkeypatch):
    created = []
    original = tempfile.NamedTemporaryFile

    def spy(*args, **kwargs):
        created.append(True)
        return original(*args, **kwargs)

    monkeypatch.setattr(tempfile, "NamedTemporaryFile", spy)
    monkeypatch.setattr(tempfile, "TemporaryFile", spy)
    r = analyze(client)
    assert r.status_code == 200
    assert created == []


def test_logs_do_not_contain_text_or_audio(client, caplog):
    caplog.set_level(logging.DEBUG)
    secret_text = "Texto secreto da avaliação da criança."
    secret_audio = b"AUDIOSECRETO" + b"\x00" * 32
    r = analyze(client, expected_text=secret_text, audio=secret_audio)
    assert r.status_code == 200
    logged = caplog.text
    assert secret_text not in logged
    assert "AUDIOSECRETO" not in logged
    assert EXPECTED not in logged


def test_create_app_requires_non_empty_key():
    with pytest.raises(ValueError):
        make_app(service_key="")
    with pytest.raises(ValueError):
        make_app(service_key="   ")
