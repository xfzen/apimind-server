# Codex MCP Client Test Guide

Date: 2026-05-20

This guide describes how to configure Codex to connect to ApiMind's embedded MCP endpoint and how to verify the contract tools end to end.

## 1. Start ApiMind With MCP Enabled

MCP is disabled by default in `etc/apimind.yaml` and `etc/apimind.docker.yaml`.

For a local smoke run, use a temporary config:

```yaml
Name: apimind-mcp-smoke
Host: 127.0.0.1
Port: 8891
Mongo:
  URI: mongodb://127.0.0.1:27017
  Database: yapi
Yapi:
  RegisterEnabled: true
  LDAPEnabled: false
  ScriptEnable: false
  SequenceStep: 1
  DefaultUserEnabled: false
MCP:
  Enabled: true
  Path: /mcp
```

Run:

```bash
cd /Users/xguo/jsgroup/apimind-dev/apimind
go run api/apimind.go -f /private/tmp/apimind-mcp-smoke.yaml
```

Expected endpoint for this temporary smoke config:

```text
http://127.0.0.1:8891/mcp
```

For normal local development, `make dev` starts the Docker service with MCP enabled through `apimind/etc/apimind.docker.yaml`. The default host port is `8889`, because `8888` is commonly occupied by other local services:

```bash
cd /Users/xguo/jsgroup/apimind-dev
make dev
```

Expected Docker dev endpoint:

```text
http://127.0.0.1:8889/mcp
```

## 2. Create A Scoped Contract Token

ApiMind MCP uses bearer tokens stored in `contract_token`. The raw token is never stored; store its SHA-256 hash.

For local smoke only:

```bash
RAW_TOKEN='codex-live-smoke-token'
TOKEN_HASH=$(RAW_TOKEN="$RAW_TOKEN" python3 -c 'import hashlib, os; print(hashlib.sha256(os.environ["RAW_TOKEN"].strip().encode()).hexdigest())')
echo "$TOKEN_HASH"
```

Seed a token for one project and optional space:

```bash
docker exec apimind-mongo-dev mongo yapi --quiet --eval '
db.contract_token.updateOne(
  {_id:NumberLong(900001)},
  {$set:{
    name:"codex-live-smoke",
    token_hash:"'"${TOKEN_HASH}"'",
    actor_uid:NumberLong(11),
    actor_name:"codex",
    source:"codex",
    enabled:true,
    created_at:NumberLong(1770000000),
    updated_at:NumberLong(1770000000)
  }},
  {upsert:true}
);
printjson(db.contract_token.findOne({_id:NumberLong(900001)}, {_id:1,name:1,source:1,enabled:1}))
'
```

Production rules:

- Use a high-entropy token, not the smoke token above.
- MCP tokens authenticate ApiMind MCP access only. They do not restrict data visibility; target data is selected by workspace/project names.
- Use `source:"codex"` for Codex and `source:"claude"` for Claude.
- Disable tokens by setting `enabled:false`; do not delete documents for auditability.

## 3. Configure Codex App

Recommended Codex App setting:

```text
Settings -> MCP Servers -> Add server
```

Use these values:

```text
Name: apimind_mcp
Enabled: true
Transport: HTTP / Streamable HTTP
URL: http://127.0.0.1:8889/mcp
Bearer token env var: APIMIND_MCP_TOKEN
```

If the Codex App UI only writes `enabled` and `url`, manually confirm `~/.codex/config.toml` contains the bearer token env var:

```toml
[mcp_servers.apimind_mcp]
enabled = true
url = "http://127.0.0.1:8889/mcp"
bearer_token_env_var = "APIMIND_MCP_TOKEN"
```

If the App UI cannot save the MCP server form, use the CLI once to write the same App config:

```bash
codex mcp remove apimind_mcp
codex mcp add apimind_mcp \
  --url http://127.0.0.1:8889/mcp \
  --bearer-token-env-var APIMIND_MCP_TOKEN
codex mcp get apimind_mcp
```

Expected:

```text
apimind_mcp
  enabled: true
  transport: streamable_http
  url: http://127.0.0.1:8889/mcp
  bearer_token_env_var: APIMIND_MCP_TOKEN
```

For Codex Desktop on macOS, make sure the app process can read the token environment variable:

```bash
launchctl setenv APIMIND_MCP_TOKEN 'codex-live-smoke-token'
```

Verify the GUI launch environment:

```bash
launchctl print gui/$(id -u) | rg APIMIND_MCP_TOKEN
```

Then fully quit and reopen Codex App. The app process only reads environment variables at launch.

If the endpoint, port, or MCP path changes, update both the ApiMind config and the Codex MCP URL.

## 4. CLI Equivalent

Codex CLI uses the same local MCP config as Codex App. This command is an equivalent way to write the config:

```bash
export APIMIND_MCP_TOKEN='codex-live-smoke-token'
codex mcp add apimind_mcp \
  --url http://127.0.0.1:8889/mcp \
  --bearer-token-env-var APIMIND_MCP_TOKEN
```

Verify Codex configuration:

```bash
codex mcp list
codex mcp get apimind_mcp
```

The expected `codex mcp get apimind_mcp` shape is:

```text
apimind_mcp
  enabled: true
  transport: http
  url: http://127.0.0.1:8889/mcp
  bearer_token_env_var: APIMIND_MCP_TOKEN
```

For CLI-only verification, exporting the variable in the shell before launching `codex` is enough.

## 5. Codex App Verification Prompt

Start a new Codex session after adding the MCP server. Use a prompt that forces MCP usage and avoids shell/curl shortcuts:

```text
Use the apimind_mcp MCP server only. Do not use curl or shell commands.

1. Call ping.
2. Call list_spaces.
3. Call search_spaces with keyword "p1".
4. Call get_space with id 11.
5. Call list_projects with space_id 11.
6. Call search_projects with keyword "p1".
7. Call list_groups with project_id 11.
8. Call upsert_group with project_id 11, name "Codex MCP Smoke", change_reason "dogfood codex mcp contract write", change_summary "upsert smoke group through Codex MCP".
9. Call upsert_interface with project_id 11, the returned group_id, title "Codex MCP Smoke Interface", path "/codex/mcp/smoke", method "GET", res_body_type "json", res_body as a small JSON schema, res_body_is_json_schema true, change_reason "dogfood codex mcp contract write", change_summary "upsert smoke interface through Codex MCP".
10. Call get_interface for the returned interface id.

Report only the tool results and whether each step passed.
```

Expected result:

- `ping` returns `ok:true`.
- Space and project reads are limited to the token scope.
- `upsert_group` returns `create` on first run or `update` on later runs.
- `upsert_interface` returns `create` on first run or `update` on later runs.
- `get_interface` returns `GET /codex/mcp/smoke`.

## 6. Automated Local Smoke

The local live smoke client used by this implementation is:

```bash
cd /Users/xguo/jsgroup/apimind-dev/apimind
go run /private/tmp/apimind_mcp_live_client.go
```

It verifies:

```text
ping -> list_spaces -> search_spaces -> get_space -> list_projects -> search_projects -> list_groups -> upsert_group -> upsert_interface -> get_interface
```

The latest recorded live result is in:

```text
apimind/docs/test-reports/codex-mcp-contract-smoke.md
```

## 7. Safety Checks

Before considering the Codex MCP connection valid:

```bash
cd /Users/xguo/jsgroup/apimind-dev/apimind
go test ./internal/mcp -count=1
go test ./...
go vet ./...
```

Repository-level validation:

```bash
cd /Users/xguo/jsgroup/apimind-dev
make verify
```

After live smoke, stop the temporary server and verify the test port is closed:

```bash
nc -vz 127.0.0.1 8891
```

Expected after shutdown:

```text
connection refused
```

## 8. Troubleshooting

- Codex App does not show `apimind_mcp`: fully quit and reopen Codex App after changing MCP settings.
- `codex mcp list` does not show `apimind_mcp`: rerun `codex mcp add ...` or check `~/.codex/config.toml`.
- `~/.codex/config.toml` only has `enabled` and `url`: add `bearer_token_env_var = "APIMIND_MCP_TOKEN"` or configure the bearer token env var in the App UI.
- Codex App cannot save the MCP server form: use the CLI fallback in section 3; Codex App and CLI share `~/.codex/config.toml`.
- Codex reports unauthorized: confirm `APIMIND_MCP_TOKEN` is visible to the Codex process and that `contract_token.token_hash` matches the raw token.
- Reads return empty lists: confirm the requested workspace/project names match real ApiMind data and the MCP server is connected to the expected backend.
- Writes fail with `change_reason is required` or `change_summary is required`: all write tools must include both fields.
- Codex cannot connect: confirm ApiMind is running, `MCP.Enabled=true`, the path is `/mcp`, and the port in Codex config matches the running server.
- If using Codex Desktop, restart the app after changing MCP config or environment variables.
