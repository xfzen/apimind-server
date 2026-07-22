# Third-Party Notices

ApiMind Server uses third-party Go modules declared in `go.mod` and locked by `go.sum`. Each module remains governed by its own license and copyright notices. Release packaging should generate a dependency/SBOM report and preserve all required notices from the exact module versions used.

The historical `apimind/js-client/` and `apimind/js-server/` reference snapshots are excluded from this repository. Their exclusion does not relicense them, and this file makes no ownership claim over those snapshots.

YApi-compatible HTTP and data behavior may be implemented by original Go code in this repository. Compatibility names and protocol behavior do not imply affiliation with, sponsorship by, or endorsement from YMFE or the official YApi project.

The embedded default avatar and cross-request archive were copied from YApi Web baseline `e6b9c575ceac31fb91d352a926c25eb30f66684b` under the upstream Apache License 2.0. Their exact source paths and checksums are recorded in [`PROVENANCE.md`](PROVENANCE.md). Existing notices inside the archive, if any, remain applicable.
