"""Reference INI parser. Reads UTF-8 config text from stdin and writes JSON."""

from __future__ import annotations

import json
import sys


TRIM = " \t\r"


class ParseError(Exception):
    def __init__(self, line: int) -> None:
        super().__init__(str(line))
        self.line = line


def parse_quoted(value: str, line: int) -> str:
    if not value.startswith('"'):
        raise ParseError(line)
    chars: list[str] = []
    i = 1
    while i < len(value):
        ch = value[i]
        if ch == "\\":
            if i + 1 >= len(value):
                raise ParseError(line)
            nxt = value[i + 1]
            if nxt == "n":
                chars.append("\n")
            elif nxt == "t":
                chars.append("\t")
            elif nxt == '"':
                chars.append('"')
            elif nxt == "\\":
                chars.append("\\")
            else:
                raise ParseError(line)
            i += 2
            continue
        if ch == '"':
            if value[i + 1 :] != "":
                raise ParseError(line)
            return "".join(chars)
        chars.append(ch)
        i += 1
    raise ParseError(line)


def parse_value(value: str, line: int) -> str:
    if value.startswith('"'):
        return parse_quoted(value, line)
    return value


def parse_text(text: str) -> dict[str, dict[str, str]]:
    sections: dict[str, dict[str, str]] = {}
    current = ""
    saw_header = False

    for index, raw in enumerate(text.split("\n"), start=1):
        line = raw.strip(TRIM)
        if line == "" or line[0] in "#;":
            continue

        if line.startswith("[") and line.endswith("]"):
            name = line[1:-1].strip(TRIM)
            if name == "":
                raise ParseError(index)
            current = name
            saw_header = True
            sections.setdefault(current, {})
            continue

        if "=" not in line:
            raise ParseError(index)
        key, value = line.split("=", 1)
        key = key.strip(TRIM)
        value = value.strip(TRIM)
        if key == "":
            raise ParseError(index)

        if not saw_header:
            current = ""
            sections.setdefault(current, {})
        bucket = sections[current]
        if key in bucket:
            raise ParseError(index)
        bucket[key] = parse_value(value, index)

    if "" in sections and not sections[""]:
        del sections[""]
    return sections


def main() -> int:
    data = sys.stdin.buffer.read()
    try:
        text = data.decode("utf-8")
    except UnicodeDecodeError:
        sys.stderr.write("0\n")
        return 2
    try:
        parsed = parse_text(text)
    except ParseError as exc:
        sys.stderr.write(f"{exc.line}\n")
        return 2
    sys.stdout.write(json.dumps(parsed, ensure_ascii=False, sort_keys=True))
    sys.stdout.write("\n")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
