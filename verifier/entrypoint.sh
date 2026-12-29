#!/bin/sh
set -eu

if [ ! -f /submission/main.go ]; then
  echo '{"score": 0.0, "cases_passed": 0, "cases_total": 200, "percent": 0.0, "run_time_sec": 0, "failure_type": "compile_error", "seed": 20261229, "failures": []}'
  exit 0
fi

rm -rf /tmp/build
mkdir -p /tmp/build
cp /submission/main.go /tmp/build/main.go
if [ -f /submission/go.mod ]; then
  cp /submission/go.mod /tmp/build/go.mod
else
  printf 'module candidate\n\ngo 1.24\n' > /tmp/build/go.mod
fi

if ! (cd /tmp/build && go build -o /tmp/candidate .); then
  echo '{"score": 0.0, "cases_passed": 0, "cases_total": 200, "percent": 0.0, "run_time_sec": 0, "failure_type": "compile_error", "seed": 20261229, "failures": []}'
  exit 0
fi

chmod 755 /tmp/candidate
cd /verifier
python3 /verifier/verify.py --candidate /tmp/candidate --parser /verifier/parser.py --drop-user
