# Provenance

The current Server tree comes from `apimind/**` at parent source commit `19d6d428f544bb2da94337d6613a697e0c67819c`, transformed as documented in [`MIGRATION.md`](MIGRATION.md).

The parent migration decision is recorded in `docs/migration/source-overlap-summary.md`. It classifies `apimind/js-client/**` and `apimind/js-server/**` as reference snapshots used during the Go rewrite and excludes them from all new component repositories. No per-file upstream comparison or bulk license relabeling was performed.

Existing source-file copyright and license headers remain authoritative. Repository-level licensing work must not override third-party notices or imply that compatibility behavior alone establishes authorship. Current external Go dependencies are enumerated by `go.mod` and `go.sum` and retain their own license terms.

The current `static/image/avatar.png` placeholder is empty at the extraction baseline. Runtime asset provenance and replacement are handled as a separate, explicit Server task before release.
