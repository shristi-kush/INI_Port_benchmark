# INI Port Benchmark

A small reference-backed task. An agent receives a Python INI parser, `SPEC.md`, an empty Go starter, and 10 public examples. The agent must port the parser to Go. Hidden cases grade the port.

This is a practice task. One small parser is far below a 2,000-line frontier task, and it does not show systems or concurrency skill.

## What the agent sees

The task image contains only:

- `SPEC.md`
- `reference/parser.py`
- `starter/main.go`
- `examples/`

The Go solution, the verifier, and the hidden cases stay out of that image.

## Grade

Docker must be running.

```
python harness.py build
python harness.py grade solution
```

`grade` compiles the submission inside the verifier image, generates 200 cases from seed `20261229`, and writes `results/results.json`. The container runs with `--network none`, a 1g memory limit, and a process limit. The graded binary runs as `nobody` and cannot read the verifier files.

A score of `1.0` means all 200 cases matched the Python reference on parsed JSON and exit code. The result also records the pass percentage, run time, and failure type. Each case has a 2 second timeout.

## Gates

Measured with the commands above:

| Submission | Score | Cases passed |
|---|---|---|
| `solution` | 1.0 | 200 / 200 |
| `solution`, second run | 1.0 | 200 / 200 |
| `solution`, third run | 1.0 | 200 / 200 |
| `task/starter` | 0.0 | 0 / 200 |
| `verifier/broken/ignore_duplicates` | 0.0 | 192 / 200 |
| `verifier/broken/bad_escapes` | 0.0 | 174 / 200 |
| `verifier/broken/hardcoded` | 0.0 | 0 / 200 |

The three solution runs returned the same score. The broken programs fail because a score of 1.0 requires every case to match.

## Agent runs

Five independent runs of a Cursor coding agent. Each run started from a clean copy that contained only `SPEC.md`, `reference/parser.py`, the empty starter, and the 10 public examples. The solution and the hidden cases were not in that copy. Each finished `main.go` was then graded on the 200 hidden cases.

| Run | Cases passed | Time | Failure type |
|---|---|---|---|
| 1 | 200 / 200 | 100.3 s | none |
| 2 | 200 / 200 | 75.4 s | none |
| 3 | 200 / 200 | 93.3 s | none |
| 4 | 200 / 200 | 93.3 s | none |
| 5 | 200 / 200 | 80.3 s | none |

All five runs passed every hidden case. Time is the agent run duration. The graded submissions are in `results/agent-runs/`.

## Limitations

- One small parser does not show systems-level or concurrency skill.
- A handful of runs of one agent cannot support general claims about AI agents.
- This task is far smaller than the 2,000-line tasks used to test frontier coding agents.
