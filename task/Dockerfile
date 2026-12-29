FROM golang:1.24-bookworm

RUN apt-get update \
    && apt-get install -y --no-install-recommends python3 \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /task
COPY SPEC.md /task/SPEC.md
COPY task/reference /task/reference
COPY task/starter /task/starter
COPY task/examples /task/examples
