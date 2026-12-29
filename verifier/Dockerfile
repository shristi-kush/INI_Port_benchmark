FROM golang:1.24-bookworm

RUN apt-get update \
    && apt-get install -y --no-install-recommends python3 \
    && rm -rf /var/lib/apt/lists/* \
    && chmod -R go-rwx /usr/local/go

WORKDIR /verifier
COPY verifier/gen_cases.py /verifier/gen_cases.py
COPY verifier/verify.py /verifier/verify.py
COPY verifier/entrypoint.sh /verifier/entrypoint.sh
COPY task/reference/parser.py /verifier/parser.py

RUN chmod 755 /verifier/entrypoint.sh \
    && chmod -R go-rwx /verifier \
    && mkdir -p /tmp/build \
    && chmod 1777 /tmp

ENV GOPROXY=off
ENV GOFLAGS=-mod=mod

ENTRYPOINT ["/verifier/entrypoint.sh"]
