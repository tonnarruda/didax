"""Uso local.

reading-engine --expected "O menino foi à escola." --spoken "o menino foi escola"
reading-engine --expected "O menino foi à escola." --audio leitura.m4a
"""

import argparse
import json
from pathlib import Path

from .acoustic import Wav2Vec2Acoustic
from .analyze import analyze, analyze_audio
from .asr import DEFAULT_MODEL, WhisperRecognizer
from .audio import load_audio
from .models import AssessmentType, SpokenWord


def main() -> None:
    parser = argparse.ArgumentParser(prog="reading-engine")
    parser.add_argument("--expected", required=True, help="texto esperado")
    group = parser.add_mutually_exclusive_group(required=True)
    group.add_argument("--spoken", help="transcrição da leitura")
    group.add_argument("--spoken-json", type=Path, help="lista de {text, start, end, confidence}")
    group.add_argument("--audio", type=Path, help="gravação da leitura")
    parser.add_argument("--model", default=DEFAULT_MODEL, help="modelo do Whisper")
    parser.add_argument(
        "--no-sound-check", action="store_true", help="só o Whisper, sem conferir pelo som"
    )
    parser.add_argument("--type", choices=[t.value for t in AssessmentType], default="text")
    args = parser.parse_args()

    if args.audio:
        samples = load_audio(args.audio)
        acoustic = None if args.no_sound_check else Wav2Vec2Acoustic()
        recognizer = WhisperRecognizer(args.model)
        result = analyze_audio(args.expected, samples, recognizer, acoustic, args.type)
        print(json.dumps(result, ensure_ascii=False, indent=2))
        return
    spoken = args.spoken
    if args.spoken_json:
        spoken = [SpokenWord(**w) for w in json.loads(args.spoken_json.read_text("utf-8"))]
    print(json.dumps(analyze(args.expected, spoken, args.type), ensure_ascii=False, indent=2))


if __name__ == "__main__":
    main()
