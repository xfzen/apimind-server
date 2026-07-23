#!/bin/sh
set -eu

repo_dir=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repo_dir"

workflow=.github/workflows/verify.yml
test -f "$workflow"
grep -Fq 'branches: [dev]' "$workflow"
if grep -Fq 'branches: [main]' "$workflow"; then
  echo 'server verify workflow must follow the dev default branch' >&2
  exit 1
fi
for action in \
  'actions/checkout@d23441a48e516b6c34aea4fa41551a30e30af803' \
  'actions/setup-go@924ae3a1cded613372ab5595356fb5720e22ba16' \
  'actions/setup-node@249970729cb0ef3589644e2896645e5dc5ba9c38' \
  'actions/upload-artifact@ea165f8d65b6e75b540449e92b4886f43607fa02'
do
  grep -Fq "uses: $action" "$workflow"
done

if grep -En 'uses: [^ ]+@(main|master|v[0-9])([[:space:]]|$)' "$workflow"; then
  echo 'workflow contains a floating action reference' >&2
  exit 1
fi
mongo_image='mongo@sha256:340c1c56fb10e95cf79ff547f8664b96bc6ead9909bc355238cbf865a9695a6f'
grep -Fq "image: $mongo_image" "$workflow"
grep -Fq "mongo_image=\"$mongo_image\"" scripts/mongo-compat-smoke.sh
grep -Fq "mongo_image=\"$mongo_image\"" scripts/container-smoke.sh
grep -Fq 'gitleaks_8.30.1_linux_x64.tar.gz' "$workflow"
grep -Fq 'curl -fsSLo "$RUNNER_TEMP/$asset"' "$workflow"
grep -Fq 'APIMIND_GITLEAKS_BIN=%s/gitleaks\n' "$workflow"
grep -Fq '"$RUNNER_TEMP" >> "$GITHUB_ENV"' "$workflow"
if grep -Fq 'curl -fsSLO' "$workflow"; then
  echo 'CI tools must be downloaded outside the repository worktree' >&2
  exit 1
fi
if grep -Eni 'docker[[:space:]]+(login|push)|gh[[:space:]]+release|cosign[[:space:]]+sign' "$workflow"; then
  echo 'server verify workflow must not publish artifacts or images' >&2
  exit 1
fi

for target in generate test build container-smoke verify; do
  grep -Eq "^${target}:" Makefile
done
grep -Fq 'VERSION ?= 0.1.0' Makefile
if grep -Fq 'VERSION ?= 0.1.0-dev' Makefile; then
  echo 'server release build version must be 0.1.0' >&2
  exit 1
fi

grep -Fq 'git archive HEAD' scripts/verify.sh
if grep -Eq 'gitleaks[^[:cntrl:]]+[[:space:]]git([[:space:]]|$)' scripts/verify.sh; then
  echo 'secret scan must not read Git history' >&2
  exit 1
fi
grep -Fq 'docs/test-reports/codex-mcp-client-test-guide\.md' .gitleaks.toml
grep -Fq 'MCP\.Enabled=true' .gitleaks.toml
grep -Fq 'docs/superpowers/plans/2026-05-20-codex-mcp-contract\.md' .gitleaks.toml
grep -Fq '"token_hash": "[0-9a-f]{64}"' .gitleaks.toml
if grep -Fq "paths = ['''.*''']" .gitleaks.toml; then
  echo 'secret allowlist must not cover every path' >&2
  exit 1
fi

echo 'CI policy checks passed'
