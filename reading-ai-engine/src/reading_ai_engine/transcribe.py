"""Transcreve um lote de gravações com um modelo local (V04).

Só transcreve. Quem compara com os especialistas é o leitura-benchmark, do
backend Go, porque a medição tem de ser a mesma da produção.
"""

import argparse
import csv
import json
import os
from pathlib import Path

from .audio import InvalidAudio
from .pipeline import analyze
from .recognizers import Recognizer, build


def read_text(path: Path) -> str:
    """UTF-8 ou a codificação antiga do Excel em português."""
    raw = path.read_bytes()
    try:
        return raw.decode("utf-8-sig")
    except UnicodeDecodeError:
        return raw.decode("cp1252")


def recordings(folder: Path) -> list[tuple[str, Path]]:
    text = read_text(folder / "gravacoes.csv")
    delimiter = ";" if ";" in text.partition("\n")[0] else ","
    out = []
    for row in csv.reader(text.splitlines(), delimiter=delimiter):
        cells = [c.strip() for c in row]
        if not out:
            header = [c.lower() for c in cells]
            if "id" not in header or "audio" not in header:
                raise SystemExit("gravacoes.csv: faltam as colunas id e audio")
            out.append((header.index("id"), header.index("audio")))
        elif any(cells):
            i, a = out[0]
            audio = (folder / cells[a]).resolve()
            if not audio.is_relative_to(folder.resolve()):
                raise SystemExit(f"{cells[i]}: o áudio deve ficar dentro da pasta do lote")
            out.append((cells[i], audio))
    return out[1:]


def run(folder: Path, recognizer: Recognizer) -> dict:
    rows = []
    for name, audio in recordings(folder):
        row = {"id": name, "status": "failed", "audio_seconds": 0, "processing_seconds": 0, "words": []}
        try:
            result = analyze(audio.read_bytes(), recognizer)
        except (InvalidAudio, OSError) as err:
            rows.append(row | {"issues": [str(err)]})
            continue
        rows.append(row | {
            "status": result.status,
            "issues": result.quality.issues,
            "audio_seconds": result.quality.duration,
            "processing_seconds": result.processing_seconds,
            "words": [w.model_dump() for w in result.words],
        })
    info = recognizer.info
    return {"model": f"{info.provider}:{info.name} ({info.library_version})", "usd_per_minute": 0, "recordings": rows}


def main() -> None:
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("folder", type=Path, help="pasta do lote, com gravacoes.csv")
    p.add_argument("--model", default="faster-whisper:small")
    p.add_argument("--output", type=Path, required=True)
    args = p.parse_args()
    result = run(args.folder, build(args.model))
    args.output.parent.mkdir(parents=True, exist_ok=True)
    fd = os.open(args.output, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600)
    with os.fdopen(fd, "w", encoding="utf-8") as f:
        json.dump(result, f, ensure_ascii=False, indent=2)
    failed = sum(r["status"] != "completed" for r in result["recordings"])
    print(f"{len(result['recordings'])} gravações, {failed} não transcritas.")
