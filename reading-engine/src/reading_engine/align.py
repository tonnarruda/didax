"""Alinhamento entre as palavras esperadas e as reconhecidas."""

from dataclasses import dataclass

from .models import SpokenWord
from .text import normalize, same_word, similarity, sound

GAP_COST = 1.0
JOIN_COST = 0.1
MAX_FRAGMENTS = 8


@dataclass(frozen=True)
class Step:
    """Trecho esperado [e0, e1) alinhado ao trecho falado [s0, s1)."""

    e0: int
    e1: int
    s0: int
    s1: int
    match: bool

    @property
    def is_insertion(self) -> bool:
        return self.e0 == self.e1

    @property
    def is_omission(self) -> bool:
        return self.s0 == self.s1


def align(expected: list[str], spoken: list[SpokenWord]) -> list[Step]:
    """Menor custo de edição, aceitando palavra lida em pedaços ("bo ne ca")
    e duas palavras reconhecidas como uma ("derepente")."""
    n, m = len(expected), len(spoken)
    words = [w.text for w in spoken]
    keys = [normalize(w) for w in words]
    # cost[i][j]: custo de alinhar expected[i:] com spoken[j:].
    cost = [[0.0] * (m + 1) for _ in range(n + 1)]
    move: list[list[Step | None]] = [[None] * (m + 1) for _ in range(n + 1)]

    for i in range(n, -1, -1):
        for j in range(m, -1, -1):
            if i == n and j == m:
                continue
            options: list[tuple[float, Step]] = []
            if i < n and j < m:
                if same_word(expected[i], words[j]):
                    options.append((cost[i + 1][j + 1], Step(i, i + 1, j, j + 1, True)))
                target, joined = normalize(expected[i]), keys[j]
                for k in range(j + 1, min(m, j + MAX_FRAGMENTS)):
                    if not target.startswith(joined):
                        break
                    joined += keys[k]
                    if joined == target or sound(joined) == sound(target):
                        step = Step(i, i + 1, j, k + 1, True)
                        options.append((JOIN_COST + cost[i + 1][k + 1], step))
                        break
                if i + 1 < n and keys[j] == target + normalize(expected[i + 1]):
                    step = Step(i, i + 2, j, j + 1, True)
                    options.append((JOIN_COST + cost[i + 2][j + 1], step))
                # Sempre abaixo de omitir + inserir (2,0), e menor se parecidas.
                sub = 0.6 + 0.9 * (1 - similarity(expected[i], words[j]))
                options.append((sub + cost[i + 1][j + 1], Step(i, i + 1, j, j + 1, False)))
            if j < m:
                options.append((GAP_COST + cost[i][j + 1], Step(i, i, j, j + 1, False)))
            if i < n:
                options.append((GAP_COST + cost[i + 1][j], Step(i, i + 1, j, j, False)))
            # No empate fica a primeira opção: mesma entrada, mesmo resultado.
            cost[i][j], move[i][j] = min(options, key=lambda o: round(o[0], 9))

    steps: list[Step] = []
    i = j = 0
    while (step := move[i][j]) is not None:
        steps.append(step)
        i, j = step.e1, step.s1
    return _keep_last_attempt(steps, words)


def _keep_last_attempt(steps: list[Step], words: list[str]) -> list[Step]:
    """Em "o cachorro, cachorro correu", a leitura que vale é a última.

    Quando a palavra que acabou de ser casada volta entre as palavras a mais,
    o par passa para a última ocorrência e a primeira vira a palavra a mais.
    Assim toda tentativa fica antes da leitura que vale.
    """
    out = list(steps)
    changed = True
    while changed:
        changed = False
        for a in range(len(out) - 1):
            b = a + 1
            while b < len(out) and out[b].is_insertion:
                b += 1
            hit, run = out[a], out[a + 1 : b]
            if not run or not hit.match or hit.e1 - hit.e0 != 1 or hit.s1 - hit.s0 != 1:
                continue
            again = [k for k, s in enumerate(run) if same_word(words[hit.s0], words[s.s0])]
            if not again:
                continue
            last = run[again[-1]]
            moved = [Step(hit.e0, hit.e0, s, s + 1, False) for s in range(hit.s0, last.s0)]
            kept = Step(hit.e0, hit.e1, last.s0, last.s1, True)
            out[a:b] = [*moved, kept, *run[again[-1] + 1 :]]
            changed = True
            break
    return out
