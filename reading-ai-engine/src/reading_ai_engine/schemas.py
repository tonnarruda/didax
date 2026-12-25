"""Contrato HTTP com o backend Go. Tempos sempre em segundos."""

from typing import Literal

from pydantic import BaseModel

QualityIssue = Literal["too_short", "too_long", "silent", "low_volume", "clipping", "noisy", "mostly_silence"]


class Word(BaseModel):
    text: str
    start: float
    end: float
    confidence: float  # 0..1, dada pelo modelo; não é a chance de a criança ter lido certo


class AudioQuality(BaseModel):
    duration: float
    rms_dbfs: float
    peak_dbfs: float
    clipping_ratio: float
    silence_ratio: float
    snr_db: float | None  # estimativa: fala contra o ruído de fundo
    issues: list[QualityIssue]
    usable: bool  # falso: não atribuir nota


class Pause(BaseModel):
    start: float
    end: float


class Acoustics(BaseModel):
    """Medidas brutas. Não são nota de prosódia: a rubrica ainda não existe (V03)."""

    pauses: list[Pause]
    f0_median_hz: float | None
    f0_range_semitones: float | None  # percentis 5 a 95
    intensity_std_db: float | None


class ModelInfo(BaseModel):
    provider: str
    name: str
    library_version: str
    word_timing: str


class Analysis(BaseModel):
    status: Literal["completed", "rejected"]
    analysis_version: str
    model: ModelInfo | None
    transcript: str
    words: list[Word]
    quality: AudioQuality
    acoustics: Acoustics | None
    processing_seconds: float
