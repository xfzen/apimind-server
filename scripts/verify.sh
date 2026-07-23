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

node scripts/verify-docs.mjs scripts/verify-docs.config.json

node scripts/render-go-provenance.mjs
git diff --exit-code -- PROVENANCE.md

./tests/security_baseline_test.sh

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
bash tests/licensing/license_policy_test.sh
bash tests/ci_policy_test.sh
./scripts/container-smoke.sh

if [ -n "${APIMIND_GITLEAKS_BIN:-}" ]; then
  scan_dir=$(mktemp -d "${TMPDIR:-/tmp}/apimind-server-scan.XXXXXX")
  trap 'rm -rf "$scan_dir"' EXIT INT TERM
  git archive HEAD | tar -x -C "$scan_dir"
  "$APIMIND_GITLEAKS_BIN" dir "$scan_dir" --no-banner --redact --exit-code 1
fi

git diff --check
status=$(git status --porcelain=v1 --untracked-files=all)
test -z "$status" || {
  echo "verification left a dirty worktree:" >&2
  echo "$status" >&2
  exit 1
}

echo 'server verification passed'
