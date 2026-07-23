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

The current-file review does not by itself determine authorship or relicensing
rights. Existing file notices and third-party terms remain controlling until
the source-rights and legal review documented in `LICENSING.md` is complete.

## Publication result

A public repository, if approved, will start from a clean initial commit made
from the verified current files only. This document records that publication
method; it does not claim that a remote was created, renamed, or updated.
