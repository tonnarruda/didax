"""API interna do motor: POST /v1/analyze e GET /v1/health (PRD-02, seções 4 e 16)."""

import asyncio
import hmac
import json
import logging
import threading
from collections.abc import Callable

from fastapi import FastAPI, Request
from fastapi.responses import JSONResponse
from starlette.datastructures import UploadFile
from starlette.formparsers import MultiPartException, MultiPartParser

from .analyze import ENGINE_VERSION, analyze_audio
from .audio import InvalidAudioError, load_audio
from .models import AssessmentType

# Premissa técnica até a calibração (B6 / H5): 10 min de WAV 16 kHz cabem folgados.
MAX_AUDIO_BYTES = 32 * 1024 * 1024
MAX_FORM_OVERHEAD = 1024 * 1024
ALLOWED_LANGUAGE = "pt-BR"
ALLOWED_GRADES = {"1", "2", "3", "4", "5"}

log = logging.getLogger("reading_engine.api")

# Sem isto o Starlette grava partes grandes em disco (B4).
MultiPartParser.spool_max_size = MAX_AUDIO_BYTES + 1


class ApiError(Exception):
    def __init__(
        self,
        status: int,
        code: str,
        message: str,
        retryable: bool,
        request_id: str | None = None,
    ) -> None:
        super().__init__(message)
        self.status = status
        self.code = code
        self.message = message
        self.retryable = retryable
        self.request_id = request_id


def create_app(
    *,
    service_key: str,
    recognizer,
    acoustic,
    decode_audio: Callable = load_audio,
) -> FastAPI:
    """Monta a API. A chave vazia é recusada: o serviço não sobe sem ela."""
    key = (service_key or "").strip()
    if not key:
        raise ValueError("service key is required")

    app = FastAPI(docs_url=None, redoc_url=None, openapi_url=None)
    busy = threading.Lock()

    @app.exception_handler(ApiError)
    async def api_error(_request: Request, exc: ApiError) -> JSONResponse:
        return _error(exc.status, exc.code, exc.message, exc.retryable, exc.request_id)

    @app.exception_handler(MultiPartException)
    async def multipart_error(_request: Request, _exc: MultiPartException) -> JSONResponse:
        return _error(400, "invalid_request", "pedido inválido", False, None)

    @app.get("/v1/health")
    async def health() -> dict:
        acoustic_info = None
        if acoustic is not None:
            acoustic_info = {"provider": acoustic.provider, "model": acoustic.name}
        return {
            "status": "ok",
            "engine_version": ENGINE_VERSION,
            "asr": {
                "provider": getattr(recognizer, "provider", "faster-whisper"),
                "model": getattr(recognizer, "name", None),
            },
            "acoustic": acoustic_info,
        }

    @app.post("/v1/analyze")
    async def analyze(request: Request) -> dict:
        _require_key(request, key)
        _reject_oversized_body(request)
        form = await request.form()
        request_id = _text(form.get("request_id"))
        fields = _parse_fields(form, request_id)
        audio = await _read_audio(form.get("audio"), request_id)

        if not busy.acquire(blocking=False):
            raise ApiError(503, "busy", "já há uma análise em andamento", True, request_id)

        try:
            samples = decode_audio(audio)
            expected = (
                fields["expected_text"]
                if fields["assessment_type"] is AssessmentType.TEXT
                else fields["expected_words"]
            )
            result = await asyncio.to_thread(
                analyze_audio,
                expected,
                samples,
                recognizer,
                acoustic,
                fields["assessment_type"],
            )
        except InvalidAudioError:
            raise ApiError(400, "invalid_audio", "áudio inválido", False, request_id) from None
        except ValueError:
            raise ApiError(400, "invalid_request", "pedido inválido", False, request_id) from None
        except Exception:
            log.exception("analyze failed request_id=%s", request_id)
            raise ApiError(
                503, "temporary_failure", "falha temporária", True, request_id
            ) from None
        finally:
            busy.release()
            del audio

        log.info("analyze completed request_id=%s status=%s", request_id, result.get("status"))
        return {"request_id": request_id, **result}

    return app


def _require_key(request: Request, key: str) -> None:
    header = request.headers.get("authorization", "")
    scheme, _, token = header.partition(" ")
    if scheme.lower() != "bearer" or not hmac.compare_digest(token, key):
        raise ApiError(401, "unauthorized", "chave de serviço inválida", False)


def _reject_oversized_body(request: Request) -> None:
    length = request.headers.get("content-length")
    if length is None:
        return
    try:
        size = int(length)
    except ValueError:
        raise ApiError(400, "invalid_request", "pedido inválido", False) from None
    if size > MAX_AUDIO_BYTES + MAX_FORM_OVERHEAD:
        raise ApiError(413, "audio_too_large", "áudio acima do tamanho máximo", False)


def _parse_fields(form, request_id: str | None) -> dict:
    if not request_id:
        raise ApiError(400, "invalid_request", "request_id é obrigatório", False, request_id)

    raw_type = _text(form.get("assessment_type"))
    try:
        assessment_type = AssessmentType(raw_type)
    except ValueError:
        raise ApiError(
            400, "invalid_request", "assessment_type inválido", False, request_id
        ) from None

    grade = _text(form.get("grade"))
    if grade not in ALLOWED_GRADES:
        raise ApiError(400, "invalid_request", "grade deve ser de 1 a 5", False, request_id)

    language = _text(form.get("language")) or ALLOWED_LANGUAGE
    if language != ALLOWED_LANGUAGE:
        raise ApiError(400, "invalid_request", "language não suportado", False, request_id)

    expected_text = _text(form.get("expected_text"))
    expected_words = _parse_words(form.get("expected_words"), request_id)

    if assessment_type is AssessmentType.TEXT and not expected_text:
        raise ApiError(400, "invalid_request", "expected_text é obrigatório", False, request_id)
    if assessment_type is AssessmentType.WORDS and not expected_words:
        raise ApiError(400, "invalid_request", "expected_words é obrigatório", False, request_id)

    opt_out = _text(form.get("training_opt_out")).lower()
    if opt_out in {"false", "0", "no"}:
        raise ApiError(
            400, "invalid_request", "treino com voz de menor não é permitido", False, request_id
        )

    return {
        "assessment_type": assessment_type,
        "expected_text": expected_text,
        "expected_words": expected_words,
        "training_opt_out": True,
    }


def _parse_words(raw, request_id: str | None) -> list[str] | None:
    if raw is None or raw == "":
        return None
    if isinstance(raw, list):
        words = raw
    else:
        try:
            words = json.loads(str(raw))
        except json.JSONDecodeError:
            raise ApiError(
                400, "invalid_request", "expected_words inválido", False, request_id
            ) from None
    if not isinstance(words, list) or not all(isinstance(w, str) and w.strip() for w in words):
        raise ApiError(400, "invalid_request", "expected_words inválido", False, request_id)
    return words


async def _read_audio(upload, request_id: str | None) -> bytes:
    if not isinstance(upload, UploadFile):
        raise ApiError(400, "invalid_request", "audio é obrigatório", False, request_id)
    data = await upload.read(MAX_AUDIO_BYTES + 1)
    await upload.close()
    if not data:
        raise ApiError(400, "invalid_audio", "áudio inválido", False, request_id)
    if len(data) > MAX_AUDIO_BYTES:
        raise ApiError(413, "audio_too_large", "áudio acima do tamanho máximo", False, request_id)
    return data


def _text(value) -> str:
    if value is None or isinstance(value, UploadFile):
        return ""
    return str(value).strip()


def _error(
    status: int, code: str, message: str, retryable: bool, request_id: str | None
) -> JSONResponse:
    return JSONResponse(
        status_code=status,
        content={
            "error": {
                "code": code,
                "message": message,
                "retryable": retryable,
                "request_id": request_id,
            }
        },
    )
