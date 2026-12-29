"""Grade one candidate binary against the Python reference parser."""

from __future__ import annotations

import argparse
import json
import os
import subprocess
import sys
import time
from pathlib import Path

from gen_cases import SEED, generate

TIMEOUT_SEC = 2


def _drop_privileges() -> None:
    import pwd

    nobody = pwd.getpwnam("nobody")
    os.setgid(nobody.pw_gid)
    os.setuid(nobody.pw_uid)


def run_parser(command: list[str], payload: bytes, drop_user: bool) -> tuple[int, bytes, bytes, str | None]:
    kwargs = {}
    if drop_user:
        kwargs["preexec_fn"] = _drop_privileges
    try:
        proc = subprocess.run(
            command,
            input=payload,
            capture_output=True,
            timeout=TIMEOUT_SEC,
            **kwargs,
        )
    except subprocess.TimeoutExpired:
        return 124, b"", b"", "timeout"
    except OSError:
        return 125, b"", b"", "crash"
    return proc.returncode, proc.stdout, proc.stderr, None


def parse_json(stdout: bytes):
    text = stdout.decode("utf-8")
    return json.loads(text)


def same_result(oracle: tuple, candidate: tuple) -> bool:
    o_code, o_out, o_err, o_fail = oracle
    c_code, c_out, c_err, c_fail = candidate
    if o_fail or c_fail:
        return False
    if o_code != c_code:
        return False
    if o_code == 0:
        try:
            return parse_json(o_out) == parse_json(c_out)
        except (UnicodeDecodeError, json.JSONDecodeError):
            return False
    if o_code == 2:
        return o_err.decode("utf-8", "replace").strip() == c_err.decode("utf-8", "replace").strip()
    return False


def grade(candidate: list[str], parser: Path, drop_user: bool) -> dict:
    cases = generate(SEED)
    passed = 0
    failures: list[dict] = []
    started = time.perf_counter()
    failure_type = "none"

    for case in cases:
        oracle = run_parser([sys.executable, str(parser)], case["input"], drop_user=False)
        got = run_parser(candidate, case["input"], drop_user=drop_user)
        if same_result(oracle, got):
            passed += 1
            continue
        kind = got[3] or ("errors" if case["group"] == "errors" else case["group"])
        if failure_type == "none":
            failure_type = kind
        if len(failures) < 8:
            failures.append({"id": case["id"], "group": case["group"], "failure": kind})

    elapsed = time.perf_counter() - started
    total = len(cases)
    score = 1.0 if passed == total else 0.0
    return {
        "score": score,
        "cases_passed": passed,
        "cases_total": total,
        "percent": round(100.0 * passed / total, 2),
        "run_time_sec": round(elapsed, 3),
        "failure_type": failure_type if passed != total else "none",
        "seed": SEED,
        "failures": failures,
    }


def main() -> int:
    argp = argparse.ArgumentParser()
    argp.add_argument("--candidate", required=True)
    argp.add_argument("--parser", required=True)
    argp.add_argument("--drop-user", action="store_true")
    args = argp.parse_args()
    result = grade([args.candidate], Path(args.parser), args.drop_user)
    json.dump(result, sys.stdout)
    sys.stdout.write("\n")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
