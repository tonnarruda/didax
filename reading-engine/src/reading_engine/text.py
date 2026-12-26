"""Tokenização e comparação de palavras em português brasileiro."""

import re
import unicodedata
from functools import lru_cache

_WORD = re.compile(r"[^\W_]+(?:[-'’][^\W_]+)*")
_GRAVE = "\u0300"
_VOWELS = "aeiouáéíóúâêôãõ"

# Reduções naturais da fala: não provam erro de leitura (PRD-01, seção 8.7).
_REDUCTIONS = {("para", "pra"), ("está", "tá"), ("estou", "tô"), ("você", "cê")}


# O reconhecedor costuma escrever o número em algarismo. Só os de uma palavra.
_NUMBERS = {
    "0": {"zero"},
    "1": {"um", "uma"},
    "2": {"dois", "duas"},
    "3": {"três"},
    "4": {"quatro"},
    "5": {"cinco"},
    "6": {"seis"},
    "7": {"sete"},
    "8": {"oito"},
    "9": {"nove"},
    "10": {"dez"},
    "11": {"onze"},
    "12": {"doze"},
    "13": {"treze"},
    "14": {"quatorze", "catorze"},
    "15": {"quinze"},
    "16": {"dezesseis"},
    "17": {"dezessete"},
    "18": {"dezoito"},
    "19": {"dezenove"},
    "20": {"vinte"},
    "30": {"trinta"},
    "40": {"quarenta"},
    "50": {"cinquenta"},
    "60": {"sessenta"},
    "70": {"setenta"},
    "80": {"oitenta"},
    "90": {"noventa"},
    "100": {"cem"},
    "1000": {"mil"},
}


def tokenize(text: str) -> list[str]:
    return _WORD.findall(unicodedata.normalize("NFC", text))


@lru_cache(maxsize=8192)
def normalize(word: str) -> str:
    """Minúsculas, sem hífen, apóstrofo nem pontuação; mantém os acentos."""
    return re.sub(r"[\W_]", "", unicodedata.normalize("NFC", word).lower())


@lru_cache(maxsize=8192)
def plain(word: str) -> str:
    """`normalize` sem acentos nem cedilha."""
    decomposed = unicodedata.normalize("NFD", normalize(word))
    return "".join(c for c in decomposed if not unicodedata.combining(c))


@lru_cache(maxsize=8192)
def sound(word: str) -> str:
    """Chave aproximada de som.

    O reconhecedor escolhe uma grafia entre as que soam igual ("à"/"a"/"há",
    "mal"/"mau"). Mesma chave: a leitura está correta.
    """
    w = unicodedata.normalize("NFD", normalize(word)).replace(_GRAVE, "")
    w = unicodedata.normalize("NFC", w)
    w = re.sub(r"^h", "", w)
    if w == "á":
        return "a"
    w = w.replace("ch", "x").replace("ç", "ss")
    w = re.sub(r"s?c(?=[eiéíêî])", "ss", w)
    w = re.sub(r"g(?=[eiéíêî])", "j", w)
    w = re.sub(rf"(?<=[{_VOWELS}])s(?=[{_VOWELS}])", "z", w)
    w = w.replace("ss", "s")
    return re.sub(rf"(?<=[{_VOWELS}])l$", "u", w)


def same_word(expected: str, spoken: str) -> bool:
    e, s = normalize(expected), normalize(spoken)
    if e == s or sound(expected) == sound(spoken):
        return True
    return s in _NUMBERS.get(e, ()) or e in _NUMBERS.get(s, ())


def is_pronunciation_variant(expected: str, spoken: str) -> bool:
    """Diferença que pode ser fala regional ou escolha do reconhecedor, não leitura."""
    e, s = normalize(expected), normalize(spoken)
    if (e, s) in _REDUCTIONS or plain(e) == plain(s):
        return True
    # "brincar" lido "brincá": o r final cai na fala de quase todo o país.
    return len(e) > 3 and e.endswith("r") and plain(e)[:-1] == plain(s)


def is_fragment(spoken: str, target: str) -> bool:
    """Começo interrompido da palavra: "men" antes de "menina"."""
    s, t = plain(spoken), plain(target)
    return 2 <= len(s) < len(t) and t.startswith(s)


@lru_cache(maxsize=65536)
def similarity(a: str, b: str) -> float:
    """1 para iguais, 0 para nada em comum (distância de edição sem acentos)."""
    a, b = plain(a), plain(b)
    if not a or not b:
        return 0.0
    row = list(range(len(b) + 1))
    for i, ca in enumerate(a, 1):
        diagonal, row[0] = row[0], i
        for j, cb in enumerate(b, 1):
            diagonal, row[j] = row[j], min(row[j] + 1, row[j - 1] + 1, diagonal + (ca != cb))
    return 1 - row[-1] / max(len(a), len(b))
