#!/bin/sh
set -eu

repo_dir=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repo_dir"

git diff --check

unformatted=$(gofmt -l $(git ls-files -- '*.go'))
test -z "$unformatted" || {
  echo "gofmt required:" >&2
  echo "$unformatted" >&2
  exit 1
}

node scripts/render-go-provenance.mjs
git diff --exit-code -- PROVENANCE.md

./scripts/gencontracts.sh
git diff --exit-code -- docs/apimind.api api/internal/handler/routes.go api/internal/types/types.go api/internal/handler/compat_routes_gen.go api/openapi/v1/openapi.yaml api/mcp/v1/tools.json
./scripts/gencontracts.sh
git diff --exit-code -- docs/apimind.api api/internal/handler/routes.go api/internal/types/types.go api/internal/handler/compat_routes_gen.go api/openapi/v1/openapi.yaml api/mcp/v1/tools.json

go test ./...
go vet ./...
mkdir -p dist
CGO_ENABLED=0 GOOS=linux GOARCH=$(go env GOARCH) \
  go build -trimpath -o dist/apimind-server ./api

./scripts/mongo-compat-smoke.sh
go test ./tests/contracts ./internal/mcp ./internal/mock ./api/internal/handler/apimind -count=1
bash tests/licensing/draft_boundary_test.sh
bash tests/ci_policy_test.sh
./scripts/container-smoke.sh

git diff --check
status=$(git status --porcelain=v1 --untracked-files=all)
test -z "$status" || {
  echo "verification left a dirty worktree:" >&2
  echo "$status" >&2
  exit 1
}

echo 'server verification passed'
