#!/bin/sh
set -eu

repo_dir=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)

test -f "$repo_dir/go.mod"
test ! -e "$repo_dir/apimind"
test ! -e "$repo_dir/js-client"
test ! -e "$repo_dir/js-server"
test -z "$(git -C "$repo_dir" remote)"
test "$(git -C "$repo_dir" branch --show-current)" = "main"

grep -F '19d6d428f544bb2da94337d6613a697e0c67819c' "$repo_dir/MIGRATION.md" >/dev/null
grep -F 'e0d967ba2604f81e412281b897e2f34b80d1e278' "$repo_dir/MIGRATION.md" >/dev/null
grep -F 'apimind/js-client/' "$repo_dir/MIGRATION.md" >/dev/null
grep -F 'apimind/js-server/' "$repo_dir/MIGRATION.md" >/dev/null
grep -F 'docs/migration/source-overlap-summary.md' "$repo_dir/PROVENANCE.md" >/dev/null
grep -F 'reference snapshots' "$repo_dir/THIRD_PARTY_NOTICES.md" >/dev/null

printf 'server migration boundary test passed\n'
