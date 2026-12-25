"""API interna, chamada só pelo backend Go."""

import hmac
import logging
import os
import threading
from typing import Annotated

from fastapi import Depends, FastAPI, File, Form, Header, HTTPException, UploadFile

from .audio import InvalidAudio
from .pipeline import analyze
from .recognizers import Recognizer, build
from .schemas import Analysis

MAX_AUDIO_BYTES = 12 << 20  # igual a MaxReadingAudioBytes no backend Go
log = logging.getLogger("uvicorn.error")


def create_app(recognizer: Recognizer, token: str, max_parallel: int = 1) -> FastAPI:
    if len(token) < 32:
        raise ValueError("READING_ENGINE_TOKEN precisa ter pelo menos 32 caracteres")
    app = FastAPI(title="reading-ai-engine", docs_url=None, redoc_url=None, openapi_url=None)
    slots = threading.BoundedSemaphore(max_parallel)

    def authorize(authorization: Annotated[str, Header()] = "") -> None:
        if not hmac.compare_digest(authorization.encode(), f"Bearer {token}".encode()):
            raise HTTPException(401, "não autorizado")

    @app.get("/healthz")
    def health() -> dict[str, str]:
        return {"status": "ok"}

    # def comum: o FastAPI roda em thread e /healthz responde durante a análise.
    @app.post("/v1/analyses", dependencies=[Depends(authorize)])
    def create_analysis(
        audio: Annotated[UploadFile, File()],
        # Reservado ao alinhamento forçado (S03). Não chega ao reconhecedor.
        reference_text: Annotated[str, Form(min_length=1, max_length=20_000)],
        language: Annotated[str, Form(pattern="^pt$")] = "pt",
    ) -> Analysis:
        data = audio.file.read(MAX_AUDIO_BYTES + 1)
        if len(data) > MAX_AUDIO_BYTES:
            raise HTTPException(413, "áudio grande demais")
        # Ocupado: a fila do backend tenta de novo, em vez de acumular aqui.
        if not slots.acquire(blocking=False):
            raise HTTPException(503, "motor ocupado", headers={"Retry-After": "10"})
        try:
            result = analyze(data, recognizer, language)
        except InvalidAudio as err:
            raise HTTPException(422, str(err)) from err
        finally:
            slots.release()
        # Nunca registrar transcrição nem texto: é dado de criança.
        log.info(
            "análise status=%s duração=%.1fs processamento=%.1fs problemas=%s",
            result.status, result.quality.duration, result.processing_seconds, ",".join(result.quality.issues) or "-",
        )
        return result

    return app


def main() -> None:
    import uvicorn

    token = os.environ.get("READING_ENGINE_TOKEN", "")
    if len(token) < 32:
        raise SystemExit("defina READING_ENGINE_TOKEN com pelo menos 32 caracteres")
    recognizer = build(os.environ.get("READING_ENGINE_MODEL", "faster-whisper:small"))
    app = create_app(recognizer, token)
    uvicorn.run(app, host=os.environ.get("HOST", "127.0.0.1"), port=int(os.environ.get("PORT", "8090")))
