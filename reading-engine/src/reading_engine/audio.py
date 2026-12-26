"""Leitura do arquivo de áudio."""

import io
from pathlib import Path

SAMPLE_RATE = 16000
MAX_AUDIO_SECONDS = 600


class InvalidAudioError(ValueError):
    """Arquivo ilegível, vazio ou longo demais. Tentar de novo não resolve."""


def load_audio(audio: Path | bytes):
    """Gravação em mono, 16 kHz, como vetor de amostras entre -1 e 1."""
    from av.error import FFmpegError
    from faster_whisper.audio import decode_audio

    source = io.BytesIO(audio) if isinstance(audio, bytes) else str(audio)
    try:
        samples = decode_audio(source, sampling_rate=SAMPLE_RATE)
    except FFmpegError as e:  # só arquivo ruim; defeito nosso tem de aparecer como tal
        raise InvalidAudioError("could not decode audio") from e
    if not 0 < len(samples) <= MAX_AUDIO_SECONDS * SAMPLE_RATE:
        raise InvalidAudioError(f"audio must have up to {MAX_AUDIO_SECONDS} s")
    return samples
