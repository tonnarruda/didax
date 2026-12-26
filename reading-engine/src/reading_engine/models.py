"""Tipos de entrada e saída do motor (PRD-02, seções 4, 6 e 14)."""

from dataclasses import dataclass
from enum import StrEnum


class AssessmentType(StrEnum):
    TEXT = "text"
    WORDS = "words"


class EventType(StrEnum):
    """Códigos do PRD-01, seção 8.5. PAUSE, RESTART e UNREC dependem do áudio."""

    OMISSION = "OMIT"
    SUBSTITUTION = "SUBS"
    INSERTION = "INS"
    REPETITION = "REP"
    SELF_CORRECTION = "SELF_CORR"
    HESITATION = "HES"
    SYLLABICATION = "SYLL"
    PRONUNCIATION = "PRON"


class EventStatus(StrEnum):
    # Sustentado pela transcrição. Não é erro confirmado: quem confirma é o professor.
    DETECTED = "detected"
    # A evidência não basta para dizer o que a criança fez.
    UNCERTAIN = "uncertain"


class EventSource(StrEnum):
    TRANSCRIPTION = "transcription"
    # Só o modelo de som percebeu; o reconhecedor de fala tinha apagado.
    SOUND = "sound"


class WordStatus(StrEnum):
    CORRECT = "correct"
    ERROR = "error"
    INCONCLUSIVE = "inconclusive"


@dataclass(frozen=True)
class SpokenWord:
    """Palavra reconhecida. Tempos em segundos; None quando não há áudio alinhado."""

    text: str
    start: float | None = None
    end: float | None = None
    confidence: float | None = None


@dataclass(frozen=True)
class Event:
    type: EventType
    status: EventStatus
    # Índice (a partir de 0) da palavra esperada. Inserção no fim: total de palavras.
    position: int
    expected: str | None
    spoken: str | None
    start: float | None = None
    end: float | None = None
    # Outra leitura possível do mesmo fato, quando a evidência é ambígua.
    alternative: EventType | None = None
    source: EventSource = EventSource.TRANSCRIPTION


@dataclass(frozen=True)
class WordResult:
    position: int
    expected: str
    spoken: str | None
    status: WordStatus
    start: float | None = None
    end: float | None = None
    confidence: float | None = None


@dataclass(frozen=True)
class Settings:
    """Limites técnicos, provisórios até a calibração no POC-01.

    Não são critérios pedagógicos: esses ficam em `leitura_criterios`, no Didax.
    """

    # Abaixo disto, a palavra reconhecida não sustenta um erro.
    min_confidence: float = 0.5
    # Semelhança a partir da qual uma palavra a mais é tentativa da próxima.
    attempt_similarity: float = 0.6
    # Silêncio (s) entre a palavra a mais e a seguinte que sugere autocorreção.
    correction_gap: float = 0.5
    # Autocorreção só vale se a retomada ocorre em até 3s (PRD Fluência §5.2).
    correction_max: float = 3.0
    # Pausa ou bloqueio acima disto é hesitação.
    hesitation_gap: float = 3.0
    # Quanto o som precisa preferir o que foi ouvido ao esperado para sustentar
    # o erro (diferença de log-verossimilhança).
    sound_margin: float = 3.0
