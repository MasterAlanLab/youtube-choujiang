#!/bin/sh
set -eu
cd "$(dirname "$0")/.."

(cd web && bun install --frozen-lockfile && bun run build)

rm -rf static
mkdir -p static
cp -R web/dist/client/. static/
golangci-lint run
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o server main.go
