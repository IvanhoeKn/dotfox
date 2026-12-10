#!/bin/sh
# Сборка sb ВНУТРИ контейнера golang:…-trixie (его запускает setup.sh, тулчейн Go на хост не ставится).
# /src — исходники (только чтение), /out — результат. Контейнер работает от uid пользователя.
# $1 — BuildID (хеш исходников), попадает в `sb version`.
set -eu
export HOME=/tmp GOPATH=/tmp/go GOCACHE=/tmp/cache GOTOOLCHAIN=local GOFLAGS=-mod=readonly CGO_ENABLED=0
cd /src
# формат, vet и тесты — до сборки: красные тесты не ставим
bad=$(gofmt -l .)
if [ -n "$bad" ]; then
	echo "gofmt: $bad" >&2
	exit 1
fi
go vet ./...
go test -count=1 ./... >/tmp/test.log 2>&1 || { cat /tmp/test.log >&2; exit 1; }
grep -E '^(ok|FAIL|---)' /tmp/test.log || true
go build -trimpath -ldflags "-s -w -X main.BuildID=$1" -o /out/sb ./cmd/sb
