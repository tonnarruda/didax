#!/usr/bin/env python3
"""Confere o traceability.md de uma spec contra a spec e o código.

Uso: python3 scripts/check-traceability.py specs/003-escola-billing [specs/002-... ...]

Para cada pasta de spec:
  1. todo ID declarado em negrito na spec.md (**AR-01**, **FR-34**, **AC-57 (falsificação)**...)
     tem uma linha na traceability.md ("| FR-34 |"), e nenhuma linha cita ID que a spec não
     tem (DO-xx, que são do PRD, ficam fora dessa conta);
  2. todo teste citado (`TestXxx`) existe em algum *_test.go de backend/;
  3. quando o teste vem depois de um pacote (`school/internal/app`: `TestX`), o teste está
     nesse pacote. O pacote é procurado em backend/<p>, backend/services/<p> e
     backend/cmd/api/<p>; apelido que não resolve (ex.: `app` na SPEC-002) é pulado e contado.

Spec sem traceability.md (em andamento) é pulada com aviso. Sai com 1 se algo faltar,
sobrar ou estiver no lugar errado. Só usa a biblioteca padrão.
"""
from __future__ import annotations

import pathlib
import re
import sys

ID = r"(?:AR|BR|FR|AC|NF|D|DO)-\d+"
ROOT = pathlib.Path(__file__).resolve().parent.parent
BACKEND = ROOT / "backend"


def test_funcs(directory: pathlib.Path) -> set[str]:
    out: set[str] = set()
    for f in directory.glob("*_test.go"):
        out |= set(re.findall(r"^func (Test\w+)\(", f.read_text(), re.M))
    return out


def resolve(pkg: str) -> pathlib.Path | None:
    for base in (BACKEND, BACKEND / "services", BACKEND / "cmd" / "api"):
        d = base / pkg
        if d.is_dir() and any(d.glob("*_test.go")):
            return d
    return None


def check(spec_dir: pathlib.Path) -> bool:
    if not (spec_dir / "traceability.md").exists():
        # Spec em andamento: a rastreabilidade é a última task.
        print(f"{spec_dir.name}: pulada (sem traceability.md ainda)")
        return True
    spec = (spec_dir / "spec.md").read_text()
    trace = (spec_dir / "traceability.md").read_text()
    # "**AC-57 (falsificação)**" também declara: basta o negrito abrir no ID.
    declared = set(re.findall(r"\*\*(" + ID + r")\b", spec))
    rows = set(re.findall(r"^\| (" + ID + r") \|", trace, re.M))
    missing = sorted(declared - rows)
    # DO-xx são do PRD: aparecem na cobertura do PRD sem serem declarados na spec.
    extra = sorted(r for r in rows - declared if not r.startswith("DO-"))

    all_tests: set[str] = set()
    for d in {p.parent for p in BACKEND.rglob("*_test.go")}:
        all_tests |= test_funcs(d)
    cited = set(re.findall(r"`(Test\w+)`", trace))
    ghost = sorted(cited - all_tests)

    wrong, skipped = [], set()
    for line in trace.splitlines():
        for pkg, names in re.findall(r"ⓘ?`([\w./-]+)`: ((?:ⓘ?`Test\w+`(?: \([^)]*\))?(?:, )?)+)", line):
            d = resolve(pkg)
            if d is None:
                skipped.add(pkg)
                continue
            here = test_funcs(d)
            wrong += [f"{n} não está em {d.relative_to(ROOT)}" for n in re.findall(r"`(Test\w+)`", names) if n not in here]

    ok = not (missing or extra or ghost or wrong)
    print(f"{spec_dir.name}: {'OK' if ok else 'FALHA'}")
    print(f"  IDs: {len(declared)} na spec, {len(rows)} na rastreabilidade")
    print(f"  faltando: {', '.join(missing) or 'nenhum'}")
    print(f"  sobrando: {', '.join(extra) or 'nenhum'}")
    print(f"  testes citados: {len(cited)}; inexistentes: {', '.join(ghost) or 'nenhum'}")
    print(f"  no pacote errado: {'; '.join(sorted(set(wrong))) or 'nenhum'}")
    if skipped:
        print(f"  pacotes não resolvidos (pulados): {', '.join(sorted(skipped))}")
    return ok


def main(args: list[str]) -> int:
    if not args:
        print(__doc__)
        return 2
    results = [check(pathlib.Path(a).resolve()) for a in args]
    return 0 if all(results) else 1


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
