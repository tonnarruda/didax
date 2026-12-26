"""Sobe a API. Sem READING_ENGINE_KEY o processo encerra."""

import os

import uvicorn

from .acoustic import Wav2Vec2Acoustic
from .api import create_app
from .asr import WhisperRecognizer


def require_service_key() -> str:
    key = os.environ.get("READING_ENGINE_KEY", "").strip()
    if not key:
        raise SystemExit("READING_ENGINE_KEY is required")
    return key


def main() -> None:
    key = require_service_key()
    app = create_app(
        service_key=key,
        recognizer=WhisperRecognizer(),
        acoustic=Wav2Vec2Acoustic(),
    )
    uvicorn.run(
        app,
        host=os.environ.get("READING_ENGINE_HOST", "0.0.0.0"),
        port=int(os.environ.get("READING_ENGINE_PORT", "8090")),
        access_log=False,
    )
