# Live Smoke Test Plan

## Goal

Live smoke validates that the real development stack can run as a YApi-compatible system:

- YApi Web can reach the Go backend through the Vite proxy.
- The Go backend can read and write MongoDB using the original YApi-compatible collections.
- Core YApi Web API flows work with a browser-like cookie session.
- Mock Server and Mock Client paths work against real HTTP, not only in unit tests.
- Each run leaves a durable report under `apimind/docs/test-reports/`.

This is a runtime confidence check. It complements `make verify`, but does not replace unit tests or API-generation drift checks.

## Current Baseline

- Root `make dev` starts `mongo` and `apimind` with Docker Compose; YApi Web is started locally with `make web-dev`.
- Root `make verify` validates Compose config and runs `cd apimind && go test ./...`.
- `apimind/etc/apimind.docker.yaml` enables the default development account:
  - username/email: `admin`
  - password: `admin`
- `apimind/api/apimind.go` registers `/mock/*` and a custom `/api/open/run_auto_test` handler so collection auto-test can call the in-process Mock Server by real HTTP origin.
- There is currently no checked-in live smoke runner. Manual evidence is recorded under `apimind/docs/test-reports/`.

## Scope

### Required Smoke Surface

1. Stack readiness:
   - `docker compose config`
   - `make dev`
   - `make web-dev`
   - `docker compose ps`
   - backend accepts HTTP on `APIMIND_API_PORT`
   - local YApi Web accepts HTTP on `YAPI_WEB_PORT`

2. Session and Web bootstrap API:
   - `GET /api/user/status` before login returns YApi-shaped JSON and does not 404.
   - `POST /api/user/login` with `admin/admin` sets `_yapi_token` and `_yapi_uid`.
   - `GET /api/user/status` after login returns logged-in user data.
   - `GET /api/group/get_mygroup` and `GET /api/group/list` return usable group data for the Web home page.

3. CRUD path used to prepare the mock fixture:
   - Create or locate a smoke group.
   - Create a smoke project with a unique basepath.
   - Create a category.
   - Create an interface under that category.
   - Update or save the interface with a JSON mock response body.
   - Rotate or read the project open token.

4. Mock Server:
   - Call `/mock/{project_id}{basepath}{path}` over HTTP.
   - Assert response is raw mock JSON, not `{errcode, errmsg, data}`.
   - Assert query interpolation works for a simple `${query.id}` field.
   - Assert HTTP status is 2xx and CORS preflight returns successfully.

5. Mock Client / collection runner:
   - Create a collection.
   - Add one case linked to the smoke interface.
   - Run `/api/open/run_auto_test?id={col_id}&token={token}`.
   - Assert the response contains `message.len == 1`, `successNum == 1`, and `failedNum == 0`.

6. Open API and test utility routes:
   - `GET /api/open/project_interface_data?id={project_id}&token={token}` returns project/interface data.
   - `GET /api/interface/list_open?project_id={project_id}` returns the smoke interface.
   - `GET /api/test/get?foo=bar` echoes query data.
   - `POST /api/test/raw` preserves raw body behavior.

7. Mongo compatibility evidence:
   - Check documents exist in original YApi collection names: `user`, `group`, `project`, `interface_cat`, `interface`, `interface_col`, `interface_case`, `token`, `identitycounters`.
   - Check `_id` fields are numeric.
   - Check no smoke-created document contains `deleted_at`.
   - Check cookies and stored user password fields remain compatible: `passsalt`, `password`.

### Browser Smoke

Browser smoke is part of the complete live smoke when a local browser automation runtime is available. It may be skipped only in non-interactive CI or headless environments that cannot provide a browser, and the report must state the skip reason.

- Open `http://127.0.0.1:${YAPI_WEB_PORT}`.
- Fail on network 404/5xx for `/api/*`.
- Fail on uncaught promise errors from API response shape mismatches.
- Login with `admin/admin`.
- Verify the home page renders group/project navigation.
- Verify no `/group/undefined` route is reached.
- Verify the smoke group or project is visible in the Web page.
- Navigate to the smoke project page if the created project is visible.

React lifecycle warnings from old YApi components are recorded as warnings, not failures, unless they accompany a broken page or failed API call.
External YApi Web version-check failures, such as the hard-coded FastMock version endpoint, are recorded separately from `/api/*` compatibility failures.

## Dependency Upgrade Gate

Before each YApi Web dependency upgrade commit, run:

```bash
cd /Users/xguo/jsgroup/apimind-dev/yapi
YAPI_WEB_BASE_URL=http://127.0.0.1:4001 npm run smoke:dev
YAPI_WEB_BASE_URL=http://127.0.0.1:4001 APIMIND_API_BASE_URL=http://127.0.0.1:8889 npm run smoke:deps
```

This automatic gate checks local Vite Web readiness, the backend YApi envelope, and the maintained TOAST UI editor shim. If `APIMIND_API_BASE_URL` is omitted, `smoke:deps` checks the API through the local Vite proxy. It is intentionally cheaper than the complete browser smoke so it can run before every dependency wave.

Manual browser coverage for high-risk waves must include login, create project, enter project, create interface, edit interface, save interface, mock server URL, test collection/mock client execution, and one source edit that updates through the local Vite dev server without restarting it.

## Proposed Files

- Create `scripts/live-smoke.sh`
  - Root entrypoint.
  - Starts or reuses Compose stack.
  - Calls the Go smoke runner.
  - Writes report markdown.

- Create `apimind/cmd/live-smoke/main.go`
  - Implements HTTP flow with cookie jar.
  - Uses Go standard `net/http` plus small JSON assertion helpers.
  - Avoids shell quoting problems for nested JSON payloads.

- Create `apimind/internal/livesmoke/client.go`
  - HTTP client, cookie jar, request/response capture, YApi envelope assertions.

- Create `apimind/internal/livesmoke/flow.go`
  - Ordered smoke steps and pass/fail result aggregation.

- Create `apimind/internal/livesmoke/mongo_assert.go`
  - Direct Mongo compatibility assertions.
  - Uses the same official Mongo driver already used by the service.

- Create `apimind/internal/livesmoke/report.go`
  - Markdown report writer.
  - Redacts cookies and token values, but keeps route, status, and selected JSON fields.

- Create `apimind/internal/livesmoke/browser_optional.go`
  - Optional browser smoke hook.
  - First implementation may only document/skips unless `RUN_BROWSER_SMOKE=1`.

- Modify root `Makefile`
  - Add `live-smoke` target:

    ```make
    .PHONY: live-smoke
    live-smoke: ## Run real Docker Compose stack smoke and write a report.
    	./scripts/live-smoke.sh
    ```

  - Keep `make verify` unchanged unless we later decide live smoke should be part of a slower CI profile.

## Environment Contract

Default values:

```bash
APIMIND_API_PORT=8888
APIMIND_MONGO_PORT=27017
YAPI_WEB_PORT=4000
SMOKE_USER=admin
SMOKE_PASSWORD=admin
SMOKE_REPORT_DIR=apimind/docs/test-reports
SMOKE_KEEP_STACK=1
RUN_BROWSER_SMOKE=auto
```

Collision-safe run example:

```bash
APIMIND_API_PORT=8889 YAPI_WEB_PORT=4001 make live-smoke
```

The runner should generate unique names with a timestamp suffix:

- group: `codex-live-smoke-{timestamp}`
- project: `codex-live-smoke-{timestamp}`
- basepath: `/codex-live-smoke-{timestamp}`
- interface path: `/echo/{id}`
- collection: `codex-live-smoke-{timestamp}`

The first version should not delete the smoke data automatically. Keeping the fixture makes failures easier to inspect in MongoDB and YApi Web. Cleanup can be added later as an explicit `make live-smoke-clean`.

## Step Design

### Step 1: Preflight

Run:

```bash
docker compose config
make dev
```

Wait loops:

- `GET http://127.0.0.1:${APIMIND_API_PORT}/api/user/status`
- `GET http://127.0.0.1:${YAPI_WEB_PORT}/`

Pass:

- backend returns JSON with top-level `errcode`.
- Web returns an HTML page or Vite response with HTTP 200.

Fail:

- backend returns 404 for `/api/user/status`.
- Web is unreachable after timeout.
- containers exit or restart repeatedly during readiness.

### Step 2: Login Session

Requests:

```http
GET /api/user/status
POST /api/user/login
GET /api/user/status
```

Login body:

```json
{
  "email": "admin",
  "password": "admin"
}
```

Pass:

- login response has `errcode == 0`.
- cookie jar contains `_yapi_token` and `_yapi_uid`.
- post-login status has `errcode == 0` and user `username == "admin"` or `email == "admin"`.

### Step 3: Build API Fixture

Use the logged-in cookie jar for all `/api/*` requests.

Minimum route chain:

```http
GET  /api/group/get_mygroup
POST /api/group/add
POST /api/project/add
POST /api/interface/add_cat
POST /api/interface/add
POST /api/interface/save
GET  /api/project/update_token
GET  /api/project/token
```

Smoke interface response body:

```json
{
  "id": "${query.id}",
  "name": "@cname",
  "ok": true
}
```

The smoke runner should capture returned IDs from the actual API responses instead of assuming sequence values.

Pass:

- every mutation returns `errcode == 0`.
- created project/interface/category IDs are numeric.
- token is non-empty.

### Step 4: Mock Server

Requests:

```http
OPTIONS /mock/{project_id}{basepath}/echo/123
GET     /mock/{project_id}{basepath}/echo/123?id=123
```

Pass:

- `OPTIONS` returns 200.
- `GET` returns raw JSON.
- response has `id == "123"` and `ok == true`.
- response body does not have top-level YApi `errcode` unless the mock itself defines that field.

### Step 5: Collection Auto Test

Route chain:

```http
POST /api/col/add_col
POST /api/col/add_case
GET  /api/open/run_auto_test?id={col_id}&token={token}
```

Pass:

- collection and case creation return `errcode == 0`.
- open auto test returns the old runner-shaped payload, not a nested success envelope.
- `message.len == 1`.
- `message.successNum == 1`.
- `message.failedNum == 0`.

### Step 6: Open API and Utility Routes

Requests:

```http
GET  /api/open/project_interface_data?id={project_id}&token={token}
GET  /api/interface/list_open?project_id={project_id}
GET  /api/test/get?foo=bar
POST /api/test/raw
```

Pass:

- open project data includes the smoke project or interface.
- list-open includes the smoke interface path.
- test route responses remain compatible with old YApi helpers.

### Step 7: Mongo Compatibility Assertions

Use `mongodb://127.0.0.1:${APIMIND_MONGO_PORT}` and database `yapi`.

Pass:

- collections exist with original names.
- smoke project, interface category, interface, collection, case, and token can be found by their numeric `_id`.
- no smoke documents contain `deleted_at`.
- `identitycounters` contains `{ model, field: "_id", count }` style documents.

### Step 8: Report

Write:

```text
apimind/docs/test-reports/YYYY-MM-DD-live-smoke.md
```

Report sections:

- Summary: pass/fail, start/end time, ports, commit SHA.
- Stack: container status and readiness timings.
- API steps: route, method, status, assertion summary.
- Mock Server: mock URL and selected response fields.
- Mock Client: auto-test message summary.
- Mongo compatibility: collection/assertion table.
- Browser smoke: skipped/pass/fail and reason.
- Failure evidence: last response bodies, redacted cookies/tokens, relevant container log tail.

The report must redact:

- `_yapi_token`
- `_yapi_uid`
- open API token values
- raw cookie headers

## Failure Policy

Hard failures:

- `/api/user/status` is 404 or non-YApi-shaped.
- login does not set cookies.
- any required route returns non-zero `errcode` where success is expected.
- mock endpoint returns a YApi envelope instead of raw mock JSON.
- auto-test cannot call the real mock URL.
- Mongo compatibility assertions fail.

Soft warnings:

- old React lifecycle warnings in YApi Web.
- browser automation unavailable in local sandbox or CI.
- legacy YApi Web external version-check request fails while all local `/api/*` requests pass.

## Implementation Plan

1. Add `apimind/internal/livesmoke` package with HTTP client and assertion helpers.
2. Add failing unit tests for envelope parsing, redaction, and report generation.
3. Add `apimind/cmd/live-smoke` with CLI flags mapped to the environment contract.
4. Add `scripts/live-smoke.sh` to start Compose, wait for readiness, run the Go smoke command, and collect log tail on failure.
5. Add root `make live-smoke`.
6. Run `make verify`.
7. Run `APIMIND_API_PORT=8889 YAPI_WEB_PORT=4001 make live-smoke`.
8. Commit the runner and the first successful report.

## Acceptance Criteria

- `make live-smoke` is the only command developers need for the default smoke.
- The smoke uses the real Docker Compose stack and real MongoDB volume.
- The smoke validates at least one complete path from API fixture creation to Mock Server to Open API collection runner.
- A failed smoke exits non-zero and leaves enough report evidence to debug without rerunning immediately.
- A successful smoke writes a report proving the exact routes and compatibility checks that passed.
