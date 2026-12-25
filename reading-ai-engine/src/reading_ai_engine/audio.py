"""Decodificação, qualidade e medidas acústicas do áudio."""

import io
import itertools
import math

import av
import numpy as np

from .schemas import Acoustics, AudioQuality, Pause

SAMPLE_RATE = 16_000
FRAME = 400  # 25 ms
HOP = 160  # 10 ms

# Limites PROVISÓRIOS, a calibrar com gravações reais (S02).
MIN_SECONDS = 1.0
MAX_SECONDS = 95.0  # o Didax grava até 90 s; folga para o fim da gravação
SILENT_DBFS = -60.0
LOW_VOLUME_DBFS = -40.0
MAX_CLIPPING_RATIO = 0.01
MIN_SNR_DB = 10.0
MAX_SILENCE_RATIO = 0.8
MIN_PAUSE_SECONDS = 0.25  # igual ao limite do backend Go

BLOCKING = {"too_short", "too_long", "silent"}


class InvalidAudio(ValueError):
    """O arquivo não pôde ser decodificado."""


def decode(data: bytes) -> np.ndarray:
    """Devolve mono float32 a 16 kHz. Para de ler pouco depois de MAX_SECONDS,
    para um arquivo pequeno não virar horas de áudio na memória."""
    limit = int((MAX_SECONDS + 1) * SAMPLE_RATE)
    chunks: list[np.ndarray] = []
    total = 0
    try:
        with av.open(io.BytesIO(data), mode="r") as container:
            if not container.streams.audio:
                raise InvalidAudio("arquivo sem áudio")
            resampler = av.AudioResampler(format="s16", layout="mono", rate=SAMPLE_RATE)
            for frame in container.decode(audio=0):
                for out in resampler.resample(frame):
                    chunk = out.to_ndarray().reshape(-1)
                    chunks.append(chunk)
                    total += chunk.size
                if total >= limit:
                    break
            else:
                for out in resampler.resample(None):
                    chunks.append(out.to_ndarray().reshape(-1))
    except (av.FFmpegError, EOFError) as err:
        raise InvalidAudio("arquivo corrompido ou formato não suportado") from err
    if not chunks:
        raise InvalidAudio("arquivo sem áudio")
    return np.concatenate(chunks).astype(np.float32) / 32768.0


def _db(value: float) -> float:
    return 20 * math.log10(max(value, 1e-6))


def frame_levels(samples: np.ndarray) -> np.ndarray:
    """Volume (dBFS) a cada 10 ms."""
    if samples.size < FRAME:
        return np.array([], dtype=np.float64)
    power = np.concatenate(([0.0], np.cumsum(samples.astype(np.float64) ** 2)))
    starts = np.arange(0, samples.size - FRAME + 1, HOP)
    mean = np.maximum((power[starts + FRAME] - power[starts]) / FRAME, 0)
    return 20 * np.log10(np.maximum(np.sqrt(mean), 1e-6))


def speech_frames(levels: np.ndarray) -> np.ndarray:
    """Quadros com fala, por volume relativo ao trecho mais alto da gravação."""
    if levels.size == 0:
        return np.array([], dtype=bool)
    return levels > max(float(np.percentile(levels, 95)) - 25, SILENT_DBFS)


def assess_quality(samples: np.ndarray) -> AudioQuality:
    duration = samples.size / SAMPLE_RATE
    rms = _db(float(np.sqrt(np.mean(samples.astype(np.float64) ** 2)))) if samples.size else -120.0
    peak = _db(float(np.max(np.abs(samples)))) if samples.size else -120.0
    clipping = float(np.mean(np.abs(samples) >= 0.999)) if samples.size else 0.0
    levels = frame_levels(samples)
    speech = speech_frames(levels)
    silence = 1 - float(np.mean(speech)) if speech.size else 1.0
    snr = None
    if levels.size:
        # Sem trechos baixos (fala contínua), o piso sobe e a estimativa fica pessimista.
        snr = float(np.percentile(levels, 95) - np.percentile(levels, 5))

    issues: list = []
    if duration < MIN_SECONDS:
        issues.append("too_short")
    if duration > MAX_SECONDS:
        issues.append("too_long")
    if rms <= SILENT_DBFS:
        issues.append("silent")
    else:
        if rms < LOW_VOLUME_DBFS:
            issues.append("low_volume")
        if clipping > MAX_CLIPPING_RATIO:
            issues.append("clipping")
        if snr is not None and snr < MIN_SNR_DB:
            issues.append("noisy")
        if silence > MAX_SILENCE_RATIO:
            issues.append("mostly_silence")
    return AudioQuality(
        duration=round(duration, 3),
        rms_dbfs=round(rms, 1),
        peak_dbfs=round(peak, 1),
        clipping_ratio=round(clipping, 4),
        silence_ratio=round(silence, 3),
        snr_db=None if snr is None else round(snr, 1),
        issues=issues,
        usable=not BLOCKING.intersection(issues),
    )


def find_pauses(speech: np.ndarray) -> list[Pause]:
    """Silêncios entre falas; o começo e o fim da gravação não contam."""
    voiced = np.flatnonzero(speech)
    pauses = []
    for before, after in itertools.pairwise(voiced):
        start, end = (before + 1) * HOP / SAMPLE_RATE, after * HOP / SAMPLE_RATE
        if end - start >= MIN_PAUSE_SECONDS:
            pauses.append(Pause(start=round(start, 3), end=round(end, 3)))
    return pauses


def measure_acoustics(samples: np.ndarray) -> Acoustics:
    import librosa  # importação lenta: só quando há áudio para medir

    levels = frame_levels(samples)
    speech = speech_frames(levels)
    # 75 a 600 Hz cobre voz adulta e infantil.
    f0, voiced, _ = librosa.pyin(samples, fmin=75, fmax=600, sr=SAMPLE_RATE, frame_length=1024, hop_length=HOP)
    pitch = f0[voiced & np.isfinite(f0)]
    median = spread = None
    if pitch.size >= 10:
        low, mid, high = np.percentile(pitch, [5, 50, 95])
        median, spread = round(float(mid), 1), round(12 * math.log2(high / low), 2)
    return Acoustics(
        pauses=find_pauses(speech),
        f0_median_hz=median,
        f0_range_semitones=spread,
        intensity_std_db=round(float(np.std(levels[speech])), 2) if speech.any() else None,
    )
