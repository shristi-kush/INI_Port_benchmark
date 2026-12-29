"""Grade one INI-port submission."""

from __future__ import annotations

import argparse
import json
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent
RESULTS = ROOT / "results" / "results.json"
TASK_IMAGE = "ini-port-task"
VERIFIER_IMAGE = "ini-port-verifier"


def run(command: list[str], **kwargs) -> subprocess.CompletedProcess:
    return subprocess.run(command, check=False, **kwargs)


def build_images() -> None:
    task = run(
        ["docker", "build", "-t", TASK_IMAGE, "-f", str(ROOT / "task" / "Dockerfile"), str(ROOT)],
        capture_output=True,
        text=True,
    )
    if task.returncode != 0:
        sys.stderr.write(task.stdout + task.stderr)
        raise SystemExit("task image build failed")
    verifier = run(
        ["docker", "build", "-t", VERIFIER_IMAGE, "-f", str(ROOT / "verifier" / "Dockerfile"), str(ROOT)],
        capture_output=True,
        text=True,
    )
    if verifier.returncode != 0:
        sys.stderr.write(verifier.stdout + verifier.stderr)
        raise SystemExit("verifier image build failed")


def submission_dir(path: Path) -> Path:
    if path.is_dir():
        if not (path / "main.go").is_file():
            raise SystemExit(f"no main.go in {path}")
        return path
    if path.is_file() and path.name == "main.go":
        return path.parent
    raise SystemExit("submission must be a directory with main.go, or a main.go file")


def grade(submission: Path) -> dict:
    source = submission_dir(submission)
    with tempfile.TemporaryDirectory() as tmp:
        staged = Path(tmp) / "submission"
        staged.mkdir()
        shutil.copy2(source / "main.go", staged / "main.go")
        if (source / "go.mod").is_file():
            shutil.copy2(source / "go.mod", staged / "go.mod")
        proc = run(
            [
                "docker",
                "run",
                "--rm",
                "--network",
                "none",
                "--memory",
                "1g",
                "--pids-limit",
                "256",
                "-v",
                f"{staged}:/submission:ro",
                VERIFIER_IMAGE,
            ],
            capture_output=True,
            text=True,
        )
    if proc.returncode != 0:
        sys.stderr.write(proc.stdout + proc.stderr)
        raise SystemExit("verifier run failed")
    line = proc.stdout.strip().splitlines()[-1]
    result = json.loads(line)
    result["submission"] = str(submission)
    RESULTS.parent.mkdir(parents=True, exist_ok=True)
    RESULTS.write_text(json.dumps(result, indent=2) + "\n", encoding="utf-8")
    return result


def main() -> int:
    argp = argparse.ArgumentParser()
    sub = argp.add_subparsers(dest="command", required=True)
    sub.add_parser("build")
    grade_p = sub.add_parser("grade")
    grade_p.add_argument("submission")
    args = argp.parse_args()
    if args.command == "build":
        build_images()
        print("built", TASK_IMAGE, VERIFIER_IMAGE)
        return 0
    missing = run(["docker", "image", "inspect", VERIFIER_IMAGE], capture_output=True)
    if missing.returncode != 0:
        build_images()
    result = grade(Path(args.submission))
    json.dump(result, sys.stdout, indent=2)
    sys.stdout.write("\n")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
