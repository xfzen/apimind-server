# Codex MCP Contract Smoke

Date: 2026-05-20

Scope:

- ApiMind contract usecase service for Space, Project, Group, and Interface reads/writes.
- MCP Streamable HTTP transport adapter mounted in the existing Go API process.
- Bearer token to `contract.RequestContext` conversion with project-scoped access.
- Web write paths routed through the same `contract.Service`.

Verification:

```bash
cd /Users/xguo/jsgroup/apimind-dev/apimind
go test ./internal/mcp ./internal/infra/persistence/mongo ./internal/contract -count=1
go vet ./...
```

Result: passed.

```bash
cd /Users/xguo/jsgroup/apimind-dev
make verify
```

Result: passed. `docker compose config` resolved the dev API image as `golang:1.25`, then `cd apimind && go test ./...` passed.

MCP-specific coverage:

- `internal/mcp` uses the official `github.com/modelcontextprotocol/go-sdk/mcp` Streamable HTTP handler.
- `TestHandlerExposesContractTools` starts an HTTP test server with bearer auth, connects with an MCP Streamable HTTP client, and verifies all first-stage tools are exposed, including explicit `search_spaces` and `search_projects` tools.
- Tool handlers call `internal/contract.Service` directly; they do not call existing `/api/*` HTTP routes.
- No delete tools are registered.

Live Mongo dogfooding:

- Run against the local dev Mongo container using a temporary ApiMind config with `MCP.Enabled=true` and `Port=8891`.
- Seeded one scoped `contract_token` document for project `11` and space `11` using `token_hash = domain.HashContractToken("codex-live-smoke-token")`.
- Connected with the official MCP Streamable HTTP client to `http://127.0.0.1:8891/mcp`.
- Verified this call chain:

```text
ping -> list_spaces -> search_spaces -> get_space -> list_projects -> search_projects -> list_groups -> upsert_group -> upsert_interface -> get_interface
```

Observed smoke write:

- Group: `Codex MCP Smoke`, id `39`, project `11`; first run created it, latest run updated it through `upsert_group`.
- Interface: `GET /codex/mcp/smoke`, id `27`, group `39`; first run created it, latest run updated it through `upsert_interface`.

Latest live run:

- Time: 2026-05-20 20:44 Asia/Shanghai.
- Endpoint: `http://127.0.0.1:8891/mcp`.
- Scope: `space_id=11`, `project_id=11`.
- `list_spaces` and `search_spaces` both returned space `11` (`p1-group2`).
- `list_projects` and `search_projects` both returned project `11` (`p1-project2`).
- `upsert_group` returned action `update` for group `39`.
- `upsert_interface` returned action `update` for interface `27`.
- `get_interface` returned `GET /codex/mcp/smoke` with response JSON schema content.
- Temporary server was stopped after the run; `nc -vz 127.0.0.1 8891` returned connection refused.

The temporary smoke server logged only `/mcp` requests; MCP did not call existing `/api/*` routes.

Docker dev verification:

- Time: 2026-05-20 21:07 Asia/Shanghai.
- `make dev` now starts ApiMind with `APIMIND_API_PORT=8889`.
- Docker Compose maps `127.0.0.1:8889 -> container:8888`, avoiding the occupied host port `8888`.
- `apimind/etc/apimind.docker.yaml` has `MCP.Enabled=true` and `MCP.Path=/mcp`.
- `GET http://127.0.0.1:8889/mcp` returned `401 no bearer token`, confirming the MCP route is active and protected.
- Authenticated MCP `list_projects` against `http://127.0.0.1:8889/mcp` returned project `11` (`p1-project2`).
- Local Codex App MCP config was updated to `url=http://127.0.0.1:8889/mcp` with `bearer_token_env_var=APIMIND_MCP_TOKEN`.
- `make verify` passed after the config change.
