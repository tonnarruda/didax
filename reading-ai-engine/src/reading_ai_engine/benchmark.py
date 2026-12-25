"""Compara um modelo com gravações transcritas por especialistas (V04)."""

import argparse
import json
import unicodedata
from collections import defaultdict
from pathlib import Path

from .audio import InvalidAudio
from .pipeline import analyze
from .recognizers import Recognizer, build


def tokens(text: str) -> list[str]:
    """Palavras sem caixa nem pontuação. O acento fica: avó e avô são diferentes."""
    out = []
    for raw in unicodedata.normalize("NFC", text).lower().split():
        word = "".join(c for c in raw if c.isalnum() or c == "-").strip("-")
        if word:
            out.append(word)
    return out


def align(ref: list[str], got: list[str]) -> list[tuple[int | None, int | None]]:
    """Pares (posição em ref, posição em got) pela menor distância de edição."""
    n, m = len(ref), len(got)
    d = [[i + j if i == 0 or j == 0 else 0 for j in range(m + 1)] for i in range(n + 1)]
    for i in range(1, n + 1):
        for j in range(1, m + 1):
            d[i][j] = min(d[i - 1][j - 1] + (ref[i - 1] != got[j - 1]), d[i - 1][j] + 1, d[i][j - 1] + 1)
    pairs: list[tuple[int | None, int | None]] = []
    i, j = n, m
    while i or j:
        if i and j and d[i][j] == d[i - 1][j - 1] + (ref[i - 1] != got[j - 1]):
            i, j = i - 1, j - 1
            pairs.append((i, j))
        elif i and d[i][j] == d[i - 1][j] + 1:
            i -= 1
            pairs.append((i, None))
        else:
            j -= 1
            pairs.append((None, j))
    return pairs[::-1]


def read_correctly(reference: list[str], spoken: list[str]) -> list[bool]:
    """Para cada palavra do texto, se ela foi lida como está escrita."""
    ok = [False] * len(reference)
    for i, j in align(reference, spoken):
        if i is not None and j is not None:
            ok[i] = reference[i] == spoken[j]
    return ok


def compare(reference: str, spoken: str, recognized: str) -> dict[str, int]:
    """spoken é o que a criança leu de fato, segundo o especialista."""
    ref, human, machine = tokens(reference), tokens(spoken), tokens(recognized)
    truth, guess = read_correctly(ref, human), read_correctly(ref, machine)
    pairs = align(human, machine)
    return {
        "spoken_words": len(human),
        "word_edits": sum(i is None or j is None or human[i] != machine[j] for i, j in pairs),
        "reference_words": len(ref),
        "agreements": sum(t == g for t, g in zip(truth, guess)),
        "real_errors": truth.count(False),
        "hidden_errors": sum(not t and g for t, g in zip(truth, guess)),
        "false_errors": sum(t and not g for t, g in zip(truth, guess)),
    }


def _ratio(a: float, b: float) -> float | None:
    return round(a / b, 4) if b else None


def summarize(rows: list[dict]) -> dict:
    done = [r for r in rows if r["status"] == "completed"]
    s: dict[str, float] = defaultdict(float)
    for r in done:
        for k, v in r["counts"].items():
            s[k] += v
        s["audio"] += r["audio_seconds"]
        s["processing"] += r["processing_seconds"]
    return {
        "recordings": len(rows),
        "not_analyzed": len(rows) - len(done),
        "wer": _ratio(s["word_edits"], s["spoken_words"]),
        "word_agreement": _ratio(s["agreements"], s["reference_words"]),
        "real_errors": int(s["real_errors"]),
        # Erros da criança que o modelo "consertou": viram acerto falso.
        "hidden_error_rate": _ratio(s["hidden_errors"], s["real_errors"]),
        # Palavras lidas certo que o modelo marcaria como erro.
        "false_error_rate": _ratio(s["false_errors"], s["reference_words"] - s["real_errors"]),
        "processing_per_audio_second": _ratio(s["processing"], s["audio"]),
    }


def run(manifest: Path, recognizer: Recognizer) -> dict:
    rows = []
    for number, line in enumerate(manifest.read_text(encoding="utf-8").splitlines(), 1):
        if not line.strip():
            continue
        try:
            item = json.loads(line)
            audio, reference, spoken = item["audio"], item["reference"], item["spoken"]
        except (json.JSONDecodeError, KeyError, TypeError) as err:
            raise SystemExit(f"{manifest}:{number}: linha inválida ({err})") from err
        row = {"audio": audio, "groups": item.get("groups", {})}
        try:
            result = analyze((manifest.parent / audio).read_bytes(), recognizer)
        except InvalidAudio as err:
            rows.append(row | {"status": "invalid", "error": str(err)})
            continue
        row |= {
            "status": result.status,
            "issues": result.quality.issues,
            "audio_seconds": result.quality.duration,
            "processing_seconds": result.processing_seconds,
        }
        if result.status == "completed":
            row |= {"recognized": result.transcript, "counts": compare(reference, spoken, result.transcript)}
        rows.append(row)
    groups: dict[str, list[dict]] = defaultdict(list)
    for r in rows:
        for k, v in r["groups"].items():
            groups[f"{k}={v}"].append(r)
    return {
        "model": recognizer.info.model_dump(),
        "overall": summarize(rows),
        "by_group": {k: summarize(v) for k, v in sorted(groups.items())},
        "recordings": rows,
    }


def main() -> None:
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("manifest", type=Path, help="JSONL com audio, reference, spoken e groups")
    p.add_argument("--model", default="faster-whisper:small")
    p.add_argument("--output", type=Path, required=True)
    args = p.parse_args()
    report = run(args.manifest, build(args.model))
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(report, ensure_ascii=False, indent=2), encoding="utf-8")
    print(json.dumps({"overall": report["overall"], "by_group": report["by_group"]}, ensure_ascii=False, indent=2))
