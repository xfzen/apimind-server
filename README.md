# ApiMind Server

ApiMind Server is the standalone Go backend for YApi-compatible HTTP APIs, Mock routes, and ApiMind MCP tools. MongoDB is the current and only implemented storage backend. PostgreSQL is a roadmap target, not a supported runtime capability.

This repository does not contain or build the independent PC App or WebUI. Web clients must use the public HTTP API; skills and agents use the public MCP/HTTP contracts.

## Local development

Requirements: Go 1.25.x, MongoDB 4.4, goctl 1.8.5, and goctl-swagger 0.2.0 (`20220621`) for contract generation.

Start MongoDB separately, then run:

```bash
go run ./api -f etc/apimind.yaml
```

The default HTTP address is `http://127.0.0.1:8888` when `Host` is overridden locally. Configuration can be supplied through the YAML file or the documented `APIMIND_*` environment variables in `config/load.go`. Production mode rejects enabled MCP without bearer-token authentication.

Useful endpoints:

- `GET /api/ping`
- `GET /api/meta/version`
- `GET /api/meta/capabilities`
- `GET /api/meta/compatibility`
- MCP transport at `/mcp` when enabled

## Build and verify

```bash
make generate
make test
make build
make verify
```

`make build` compiles `dist/apimind-server` on the host. The Dockerfile is runtime-only: it copies that prebuilt binary and never downloads dependencies, tests, or compiles inside Docker.

Committed contracts are generated artifacts:

- `api/compatibility/v1/routes.yaml` — manual YApi HTTP compatibility source
- `api/openapi/v1/openapi.yaml` — OpenAPI 3 snapshot
- `api/mcp/v1/transport.yaml` — MCP transport contract
- `api/mcp/v1/tools.json` — actual MCP `ListTools` manifest

## Licensing status

The legal files in this repository are review drafts and are not effective licenses or agreements. Read `LICENSING.md`, `PROVENANCE.md`, and `THIRD_PARTY_NOTICES.md` before distribution.
