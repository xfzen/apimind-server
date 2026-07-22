# ApiMind Server Security Remediation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Upgrade ApiMind Server's supported direct dependencies, enforce the necessary transitive security floors, and reduce both Server filesystem and runtime-image Trivy findings to zero HIGH and zero CRITICAL vulnerabilities.

**Architecture:** Keep the existing go-zero, MongoDB Driver v1, MCP, HTTP, configuration, and runtime-image architecture. Add a Server-owned executable baseline gate, update the Go/module build graph, build the Linux binary on the host with Go 1.25.12, and retain the runtime-only distroless Dockerfile.

**Tech Stack:** Go 1.25.12, go-zero 1.10.2, MongoDB Driver v1.17.9, MCP Go SDK v1.6.1, OpenTelemetry 1.44.0, gRPC 1.82.1, Trivy 0.70.0, distroless Debian 12 nonroot.

## Global Constraints

- Server filesystem and runtime image must both finish at `0 HIGH / 0 CRITICAL`.
- Keep MongoDB; PostgreSQL remains a future target.
- Do not migrate to MongoDB Driver v2.
- Do not change HTTP/MCP contracts, routes, response shapes, authentication semantics, configuration formats, or stored fields.
- Do not modify Web, Skills, or PC App source.
- Compile and test on the host; Docker may only package the prebuilt `dist/apimind-server` binary.
- Do not add vulnerability ignores, risk acceptances, or scanner exemptions.
- Do not scan Git history.

---

### Task 1: Add the dependency and toolchain security baseline gate

**Files:**
- Create: `tests/security_baseline_test.sh`
- Modify: `scripts/verify.sh:8-24`

**Interfaces:**
- Consumes: the selected module graph returned by `go list -m -f '{{.Version}}'` and the active compiler returned by `go env GOVERSION`.
- Produces: an executable test that exits non-zero when the Go toolchain or a protected module is below its approved floor; `scripts/verify.sh` invokes this test before generation and compilation.

- [x] **Step 1: Write the failing baseline test**

Create `tests/security_baseline_test.sh` with:

```sh
#!/bin/sh
set -eu

version_at_least() {
  actual=${1#go}
  actual=${actual#v}
  minimum=${2#go}
  minimum=${minimum#v}
  awk -v actual="$actual" -v minimum="$minimum" 'BEGIN {
    split(actual, a, ".")
    split(minimum, m, ".")
    for (i = 1; i <= 3; i++) {
      a[i] += 0
      m[i] += 0
      if (a[i] > m[i]) exit 0
      if (a[i] < m[i]) exit 1
    }
    exit 0
  }'
}

require_module() {
  module=$1
  minimum=$2
  actual=$(go list -m -f '{{.Version}}' "$module")
  version_at_least "$actual" "$minimum" || {
    echo "$module must be at least $minimum; found $actual" >&2
    exit 1
  }
}

go_version=$(go env GOVERSION)
version_at_least "$go_version" go1.25.12 || {
  echo "Go must be at least go1.25.12; found $go_version" >&2
  exit 1
}

require_module github.com/zeromicro/go-zero v1.10.2
require_module go.mongodb.org/mongo-driver v1.17.9
require_module github.com/modelcontextprotocol/go-sdk v1.6.1
require_module go.opentelemetry.io/otel/sdk v1.44.0
require_module golang.org/x/crypto v0.52.0
require_module golang.org/x/net v0.55.0
require_module google.golang.org/grpc v1.82.1

echo 'server security dependency baseline passed'
```

Make it executable and add `./tests/security_baseline_test.sh` immediately before contract generation in `scripts/verify.sh`.

- [x] **Step 2: Run the test against the current baseline and verify RED**

Run: `./tests/security_baseline_test.sh`

Expected: FAIL, first reporting `Go must be at least go1.25.12; found go1.25.5`.

- [x] **Step 3: Verify shell syntax and repository diff**

Run: `sh -n tests/security_baseline_test.sh scripts/verify.sh && git diff --check`

Expected: PASS with no output.

- [x] **Step 4: Commit the failing gate**

```bash
git add tests/security_baseline_test.sh scripts/verify.sh
git commit -m "test: enforce server security baseline"
```

### Task 2: Upgrade the direct dependencies and enforce safe transitive floors

**Files:**
- Modify: `go.mod`
- Modify: `go.sum`

**Interfaces:**
- Consumes: the version floors encoded by `tests/security_baseline_test.sh`.
- Produces: a tidy module graph compatible with the existing source and buildable with Go 1.25.12.

- [x] **Step 1: Select Go 1.25.12 and upgrade supported direct dependencies**

Run with the official auto-downloaded toolchain:

```bash
GOTOOLCHAIN=go1.25.12+auto go mod edit -go=1.25.12
GOTOOLCHAIN=go1.25.12+auto go get github.com/zeromicro/go-zero@v1.10.2 go.mongodb.org/mongo-driver@v1.17.9 github.com/modelcontextprotocol/go-sdk@v1.6.1
```

Expected: `go.mod` selects the three requested direct versions.

- [x] **Step 2: Synchronize OpenTelemetry and set the required security floors**

Run:

```bash
GOTOOLCHAIN=go1.25.12+auto go get go.opentelemetry.io/otel@v1.44.0 go.opentelemetry.io/otel/metric@v1.44.0 go.opentelemetry.io/otel/trace@v1.44.0 go.opentelemetry.io/otel/sdk@v1.44.0 go.opentelemetry.io/otel/sdk/metric@v1.44.0 golang.org/x/crypto@v0.52.0 golang.org/x/net@v0.55.0 google.golang.org/grpc@v1.82.1
GOTOOLCHAIN=go1.25.12+auto go mod tidy
```

Expected: the selected graph meets or exceeds every gate in `tests/security_baseline_test.sh`; related OTel exporters may move together as required by module resolution.

- [x] **Step 3: Run the baseline gate and verify GREEN**

Run: `GOTOOLCHAIN=go1.25.12+auto ./tests/security_baseline_test.sh`

Expected: PASS with `server security dependency baseline passed`.

- [x] **Step 4: Run focused compile and tests**

Run:

```bash
GOTOOLCHAIN=go1.25.12+auto go test ./config ./internal/infra/persistence/mongo ./internal/mcp ./api/internal/handler/apimind
GOTOOLCHAIN=go1.25.12+auto go vet ./...
```

Expected: all packages pass and `go vet` emits no diagnostics.

- [x] **Step 5: Commit the dependency remediation**

```bash
git add go.mod go.sum
git commit -m "fix: upgrade server security dependencies"
```

### Task 3: Verify the complete Server and regenerate authoritative security evidence

**Files:**
- Modify: `docs/superpowers/plans/2026-07-22-server-security-remediation.md` (check completed steps)
- Modify in parent repository: `docs/migration/final-report.md`
- Regenerate ignored evidence: `.artifacts/security/final/trivy-fs-server.json`
- Regenerate ignored evidence: `.artifacts/security/final/trivy-image-apimind-server_local.json`

**Interfaces:**
- Consumes: the remediated module graph and a host-built Linux binary compiled by Go 1.25.12.
- Produces: passing functional verification and current Trivy JSON proving both Server scan targets have zero HIGH and zero CRITICAL findings.

- [x] **Step 1: Run complete Server verification with the safe host toolchain**

Run: `GOTOOLCHAIN=go1.25.12+auto make verify`

Expected: `server verification passed`, including tests, generation checks, MongoDB compatibility smoke, runtime-only image build, and container smoke.

- [x] **Step 2: Prove the binary toolchain and runtime-only Docker boundary**

Run:

```bash
go version -m dist/apimind-server
go test ./tests -run TestDockerPackagesPrebuiltBinaryWithoutCompiling -count=1
```

Expected: binary metadata reports `go1.25.12`; repository boundary test passes.

- [x] **Step 3: Run fixed Trivy against the Server filesystem**

From the parent integration repository, run:

```bash
.artifacts/toolchain/bin/trivy fs --skip-db-update --timeout 30m --cache-dir .artifacts/toolchain/trivy-cache --scanners vuln --severity HIGH,CRITICAL --format json --output .artifacts/security/final/trivy-fs-server.json --exit-code 0 server
```

Count findings with:

```bash
jq '[.Results[]?.Vulnerabilities[]? | select(.Severity == "HIGH")] | length, [.Results[]?.Vulnerabilities[]? | select(.Severity == "CRITICAL")] | length' .artifacts/security/final/trivy-fs-server.json
```

Expected: `0` and `0`.

- [x] **Step 4: Build the runtime-only image and scan it**

The binary already exists from the host build. Run from `server/`:

```bash
docker build -t apimind-server:local .
```

Then from the parent repository run:

```bash
.artifacts/toolchain/bin/trivy image --skip-db-update --timeout 30m --cache-dir .artifacts/toolchain/trivy-cache --scanners vuln --severity HIGH,CRITICAL --format json --output .artifacts/security/final/trivy-image-apimind-server_local.json --exit-code 0 apimind-server:local
```

Count findings using the same `jq` expressions. Expected: `0` and `0`.

Execution note: the repository's Trivy launcher is a digest-pinned official
container and does not mount the host Docker socket. The verified local image
was therefore exported with `docker image save` and scanned with Trivy
`image --input`; the temporary archive was removed after the JSON report was
written.

- [x] **Step 5: Update the migration security summary and commit final Server evidence references**

Update only the Server rows in `docs/migration/final-report.md` from `17 / 1` and `30 / 2` to `0 / 0`, record Go `1.25.12`, and state that Docker still packages a host-built binary. Do not change Web or Skills findings.

Commit the checked plan in Server:

```bash
git add docs/superpowers/plans/2026-07-22-server-security-remediation.md
git commit -m "docs: record server security remediation"
```

Commit the parent gitlink and report separately after confirming `git diff --submodule=short` contains only the Server pointer and the report:

```bash
git add server docs/migration/final-report.md
git commit -m "fix: integrate server security remediation"
```

- [x] **Step 6: Final clean-tree and scope verification**

From the parent repository run:

```bash
sh scripts/repo-split/check-app-tree.sh
sh scripts/verify-clean-tree.sh
git status --porcelain=v1 --untracked-files=all
```

Expected: App tree unchanged, recursive clean-tree verification passes, and final status is empty. Do not push unless the user explicitly asks.
