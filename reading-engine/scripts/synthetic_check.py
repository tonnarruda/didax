"""O motor percebe os erros de leitura? Teste com a voz sintética do macOS.

uv run --extra audio python scripts/synthetic_check.py [voz]

Conta, por palavra, o erro falso e o erro perdido, só com o Whisper e com a
conferência pelo som. Voz sintética é adulta e nítida: um bom resultado aqui
não valida o motor com crianças.
"""

import subprocess
import sys
import tempfile
import time
from collections import Counter
from pathlib import Path

from reading_engine import analyze
from reading_engine.acoustic import Wav2Vec2Acoustic
from reading_engine.asr import WhisperRecognizer
from reading_engine.audio import SAMPLE_RATE, load_audio

VOICES = ["Luciana", "Sandy", "Flo", "Reed", "Shelley"]
# (nome, texto esperado, o que a voz diz, o que o motor deveria receber)
CASES = [
    ("leitura correta", "O menino foi à escola com a irmã.", None, None),
    ("omissão", "A menina gosta de brincar no parque.", "A menina gosta brincar no parque.", None),
    ("omissão de palavra longa", "O gato preto subiu na árvore.", "O gato subiu na árvore.", None),
    ("troca com sentido", "O cachorro correu para casa.", "O cachorro pulou para casa.", None),
    ("troca de uma letra", "O pato nadou no lago.", "O bato nadou no lago.", None),
    ("palavra inexistente", "A borboleta voou no jardim.", "A borbuleca voou no jardim.", None),
    ("concordância", "Os meninos correram na rua.", "Os menino correram na rua.", None),
    ("tempo verbal", "Ela comeu o bolo de milho.", "Ela come o bolo de milho.", None),
    ("inserção", "O menino abriu a porta.", "O menino pequeno abriu a porta.", None),
    ("repetição", "O cachorro correu na praia.", "O cachorro, cachorro correu na praia.", None),
    (
        "autocorreção",
        "O menino abriu a porta.",
        "O menino fechou [[slnc 900]] abriu a porta.",
        "O menino fechou abriu a porta.",
    ),
    (
        "fragmento",
        "A menina brincava na rua.",
        "A mení [[slnc 500]] menina brincava na rua.",
        "A meni menina brincava na rua.",
    ),
    (
        "silabação",
        "A boneca caiu no chão.",
        "A bó [[slnc 400]] né [[slnc 400]] cá [[slnc 400]] caiu no chão.",
        "A bo ne ca caiu no chão.",
    ),
]


def main() -> None:
    voice = sys.argv[1] if len(sys.argv) > 1 else VOICES[0]
    if voice not in VOICES:
        sys.exit(f"voz desconhecida; use uma de: {', '.join(VOICES)}")
    system_voice = voice if voice == "Luciana" else f"{voice} (Português (Brasil))"
    recognizer, acoustic = WhisperRecognizer(), Wav2Vec2Acoustic()
    count: Counter = Counter()
    audio_seconds = spent = 0.0
    with tempfile.TemporaryDirectory() as folder:
        path = Path(folder) / "reading.aiff"
        for name, expected, script, ideal in CASES:
            said = script or expected
            subprocess.run(["say", "-v", system_voice, "-r", "130", "-o", path, said], check=True)
            samples = load_audio(path)
            started = time.perf_counter()
            words = recognizer.transcribe(samples).words
            sound = acoustic.read(samples)
            after = analyze(expected, words, sound=sound)
            spent += time.perf_counter() - started
            audio_seconds += len(samples) / SAMPLE_RATE
            truth = analyze(expected, ideal or said)
            for label, result in (("whisper", analyze(expected, words)), ("com som", after)):
                for real, got in zip(truth["words"], result["words"], strict=True):
                    count[label, str(real["status"]), str(got["status"])] += 1
            marks = [
                f"{e['type']}{'?' if e['status'] == 'uncertain' else ''} {e['expected']}→{e['spoken']}"
                for e in after["events"]
            ]
            print(f"{name}: {after['transcription']}  {marks}")

    for label in ("whisper", "com som"):
        print(
            f"{label}: lidas certo e contadas como erro {count[label, 'correct', 'error']}, "
            f"para revisão {count[label, 'correct', 'inconclusive']}; "
            f"lidas errado e apontadas {count[label, 'error', 'error']}, "
            f"para revisão {count[label, 'error', 'inconclusive']}, "
            f"perdidas {count[label, 'error', 'correct']}"
        )
    print(f"{voice}: {spent / audio_seconds * 60:.0f} s por minuto de áudio")


if __name__ == "__main__":
    main()
