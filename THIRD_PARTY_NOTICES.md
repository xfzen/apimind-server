# Third-Party Notices

ApiMind Server uses third-party Go modules declared in `go.mod` and locked by `go.sum`. Each module remains governed by its own license and copyright notices. Release packaging should generate a dependency/SBOM report and preserve all required notices from the exact module versions used.

The historical `apimind/js-client/` and `apimind/js-server/` reference snapshots are excluded from this repository. Their exclusion does not relicense them, and this file makes no ownership claim over those snapshots.

YApi-compatible HTTP and data behavior may be implemented by original Go code in this repository. Compatibility names and protocol behavior do not imply affiliation with, sponsorship by, or endorsement from YMFE or the official YApi project. Any later inclusion of YApi-derived binary assets must record the exact source commit, path, checksum, and Apache-2.0 attribution here before release.
