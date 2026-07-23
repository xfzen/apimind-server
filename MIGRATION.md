# Server Current-File Snapshot

This repository is prepared for publication from a reviewed current-file
snapshot. Publication does not copy private Git history, branches, tags,
reflogs, other refs, or unreachable objects.

## Included runtime

The repository root is the standalone Go module and contains `go.mod`, the Go
Server, committed API contracts, tests, runtime packaging, and documentation.
There is no `apimind/` wrapper directory.

The former `js-client` and `js-server` directories were reference snapshots
used while rewriting the backend service in Go. They are not current runtime
components and are excluded from this repository.

## Review boundary

No Git-history, reflog, other-ref, or unreachable-object scan was performed.
Current-file checks may enumerate tracked paths, hash current bytes, regenerate
committed contracts, and inspect the resulting current-file snapshot.

The Project Owner confirms that the Go Server was independently implemented
using compatible interfaces and behavior as references. This confirmation and
the repository license do not override third-party notices or the terms that
apply to dependencies and retained upstream assets. See `LICENSING.md`,
`PROVENANCE.md`, and `THIRD_PARTY_NOTICES.md`.

## Publication result

A public repository, if approved, will start from a clean initial commit made
from the verified current files only. This document records that publication
method; it does not claim that a remote was created, renamed, or updated.
