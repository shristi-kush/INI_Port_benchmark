"""Generate the 200 hidden cases from a recorded seed."""

from __future__ import annotations

import random

SEED = 20261229

GROUPS = (
    ("normal", 60),
    ("quotes", 40),
    ("unicode", 40),
    ("errors", 40),
    ("large", 20),
)


def _word(rng: random.Random, alphabet: str, n: int) -> str:
    return "".join(rng.choice(alphabet) for _ in range(n))


def _normal(rng: random.Random, index: int) -> bytes:
    lines: list[str] = []
    if index % 5 == 0:
        lines.append("# generated comment")
        lines.append("")
    if index % 7 == 0:
        lines.append(f"pre_{index} = {_word(rng, 'abcxyz', 4)}")
    sections = 1 + (index % 3)
    for s in range(sections):
        name = f"sec_{index}_{s}"
        lines.append(f"[{name}]")
        keys = 1 + (index % 4)
        for k in range(keys):
            value = _word(rng, "abcXYZ012", 1 + (k % 5))
            if k == 0:
                value = value + " # kept"
            lines.append(f"key_{k} = {value}")
        if index % 4 == 0:
            lines.append(f"[{name}]")
            lines.append(f"extra_{s} = merged")
        if index % 6 == 0:
            lines.append(f"[empty_{index}_{s}]")
    text = "\n".join(lines) + "\n"
    return text.encode("utf-8")


def _quotes(rng: random.Random, index: int) -> bytes:
    samples = [
        r'"hello\nworld"',
        r'"a\tb"',
        r'"say \"hi\""',
        r'"C:\\tmp"',
        r'""',
        r'" leading"',
        r'"slash\\nnot-escape-wait"',
    ]
    # The last sample is a quoted value with an escaped backslash, then n.
    chosen = samples[index % len(samples)]
    if index % 2 == 0:
        chosen = '"' + _word(rng, "abc", 3) + r"\n" + _word(rng, "xyz", 2) + '"'
    text = f"[q_{index}]\nitem = {chosen}\nplain = back\\slash\n"
    return text.encode("utf-8")


def _unicode(rng: random.Random, index: int) -> bytes:
    cities = ["München", "東京", "São Paulo", "Kraków", "İstanbul"]
    city = cities[index % len(cities)]
    key = "café" if index % 2 == 0 else "naïve"
    if index % 4 == 0:
        text = f"  [{key}_{index}]  \r\n  city = {city}  \r\n"
    elif index % 4 == 1:
        text = f"[{key}_{index}]\n\tcity\t=\t{city}\n"
    elif index % 4 == 2:
        text = f"[{key}_{index}]\ncity = {city}\n"
    else:
        # CR alone is not a line break. The whole document is one line.
        text = f"solo = {city}\r"
    return text.encode("utf-8")


def _errors(index: int) -> bytes:
    kind = index % 10
    if kind == 0:
        text = "[a]\nk = 1\nk = 2\n"
    elif kind == 1:
        text = "[a]\nk = 1\n[a]\nk = 2\n"
    elif kind == 2:
        text = "[]\n"
    elif kind == 3:
        text = "[a]\nno-equals\n"
    elif kind == 4:
        text = "[a]\n = value\n"
    elif kind == 5:
        text = '[a]\nk = "unterminated\n'
    elif kind == 6:
        text = '[a]\nk = "bad\\x"\n'
    elif kind == 7:
        text = '[a]\nk = "ok" trailing\n'
    elif kind == 8:
        text = '[a]\nk = "trail\\\n'
    else:
        return b"[a]\nk = \xff\xfe\n"
    return text.encode("utf-8")


def _large(rng: random.Random, index: int) -> bytes:
    lines = [f"[large_{index}]"]
    count = 400 + index * 20
    for i in range(count):
        lines.append(f"k{i} = {_word(rng, 'abcdef', 8)}")
    if index % 2 == 0:
        lines.append("long = " + ("x" * (8000 + index * 100)))
    return ("\n".join(lines) + "\n").encode("utf-8")


def generate(seed: int = SEED) -> list[dict]:
    rng = random.Random(seed)
    cases: list[dict] = []
    builders = {
        "normal": lambda i: _normal(rng, i),
        "quotes": lambda i: _quotes(rng, i),
        "unicode": lambda i: _unicode(rng, i),
        "errors": lambda i: _errors(i),
        "large": lambda i: _large(rng, i),
    }
    for group, count in GROUPS:
        for i in range(count):
            cases.append(
                {
                    "id": f"{group}-{i:02d}",
                    "group": group,
                    "input": builders[group](i),
                }
            )
    if len(cases) != 200:
        raise RuntimeError(f"expected 200 cases, got {len(cases)}")
    return cases


if __name__ == "__main__":
    generated = generate()
    print(f"seed={SEED} cases={len(generated)}")
