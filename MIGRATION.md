# Server Repository Migration

ApiMind Server was extracted locally from the parent ApiMind repository. No target remote is configured and no content has been pushed.

## Source

- Source repository: `xfzen/apimind-dev` local worktree
- Approved source commit: `19d6d428f544bb2da94337d6613a697e0c67819c`
- Approved source tree: `db181b56c72d53e9db7c49ec2cccd9cd2921da11`
- Source path: `apimind/`
- Tool: `git-filter-repo` 2.47.0, verified script identifier `a40bce548d2c`

## Transformation

One filename callback performed the transformation in a fresh `git clone --no-local` without `--force`:

- retain paths below `apimind/` and promote them to the repository root;
- exclude `apimind/js-client/`;
- exclude `apimind/js-server/`;
- discard all paths outside `apimind/`.

The two excluded directories were reference snapshots used while rewriting the backend in Go. They are not current runtime components.

## Result

- Filter result commit: `e0d967ba2604f81e412281b897e2f34b80d1e278`
- Current files immediately after filtering: 414
- Branch: `main`
- Remote: none
- Root contains `go.mod`; there is no `apimind/` wrapper and no current `js-client/` or `js-server/` directory.

Per user direction, migration security checks inspect current files only. No Git-history, reflog, unreachable-object, or historical-secret scan was run.

The current-file scan reports two `generic-api-key` documentation examples. Both were reviewed as non-production fixtures and are bound to exact current blob IDs in `security/current-file-secret-allowlist.json`; any edit makes the allowlist stale and requires a new review.
