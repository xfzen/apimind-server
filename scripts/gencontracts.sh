#!/bin/sh
set -eu

repo_dir=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repo_dir"

./scripts/genapi.sh
go run ./cmd/contractgen compat

swagger_dir=$(mktemp -d)
trap 'rm -rf "$swagger_dir"' EXIT HUP INT TERM
goctl api plugin \
  -plugin 'goctl-swagger="swagger -filename apimind.swagger.json"' \
  -api docs/apimind.api \
  -dir "$swagger_dir"
go run ./cmd/contractgen openapi "$swagger_dir/apimind.swagger.json"
go run ./cmd/contractgen mcp
