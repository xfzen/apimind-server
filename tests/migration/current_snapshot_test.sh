#!/bin/sh
set -eu

repo_dir=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)

test -f "$repo_dir/go.mod"
test ! -e "$repo_dir/apimind"
test ! -e "$repo_dir/js-client"
test ! -e "$repo_dir/js-server"

grep -F 'current-file snapshot' "$repo_dir/MIGRATION.md" >/dev/null
grep -F 'No Git-history, reflog, other-ref, or unreachable-object scan was performed.' "$repo_dir/MIGRATION.md" >/dev/null
grep -F 'YApi compatibility does not establish ownership' "$repo_dir/PROVENANCE.md" >/dev/null
grep -F 'js-client' "$repo_dir/MIGRATION.md" >/dev/null
grep -F 'js-server' "$repo_dir/MIGRATION.md" >/dev/null

printf 'server current-snapshot boundary test passed\n'
