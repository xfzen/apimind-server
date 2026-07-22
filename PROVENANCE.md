# Provenance

The current Server tree comes from `apimind/**` at parent source commit `19d6d428f544bb2da94337d6613a697e0c67819c`, transformed as documented in [`MIGRATION.md`](MIGRATION.md).

The parent migration decision is recorded in `docs/migration/source-overlap-summary.md`. It classifies `apimind/js-client/**` and `apimind/js-server/**` as reference snapshots used during the Go rewrite and excludes them from all new component repositories. No per-file upstream comparison or bulk license relabeling was performed.

Existing source-file copyright and license headers remain authoritative. Repository-level licensing work must not override third-party notices or imply that compatibility behavior alone establishes authorship. Current external Go dependencies are enumerated by `go.mod` and `go.sum` and retain their own license terms.

The empty `static/image/avatar.png` placeholder from the extraction baseline is not used at runtime. The self-contained Server embeds two assets copied from the exact Web source baseline `e6b9c575ceac31fb91d352a926c25eb30f66684b`:

| Embedded path | Web source path | SHA-256 |
| --- | --- | --- |
| `internal/assets/files/avatar.png` | `static/image/avatar.png` | `0798de4149e84f168bc694493cf6d765ed79442a3843b6ade226fb1254865da5` |
| `internal/assets/files/cross-request.zip` | `static/attachment/cross-request.zip` | `35a868b22a5f02ba8842132d242c22a4d9aa6bf98223c1b7bacc2292f8f2a738` |

They are isolated behind `internal/assets` and are not loaded from a Web checkout or parent path.
