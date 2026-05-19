# Live Smoke Report - 2026-05-19

## Summary

- Result: pass for the required apimind/YApi-compatible runtime path after fixing blockers found by the smoke.
- Stack: Docker Compose `mongo`, `apimind`, `yapi`.
- API base: `http://127.0.0.1:8889`
- Web base: `http://127.0.0.1:4001`
- Mongo: `127.0.0.1:27017`, database `yapi`
- Smoke fixture: `codex-full-smoke-20260519191858`

## Preflight

| Check | Result | Evidence |
| --- | --- | --- |
| Compose config | pass | `make verify APIMIND_API_PORT=8889 YAPI_WEB_PORT=4001` rendered a valid Compose config |
| Unit tests | pass | `cd apimind && go test ./...` passed |
| Build | pass | `go build -o /private/tmp/apimind-api ./api` passed |
| Backend runtime | pass | `apimind-api-dev` reported `running false 0 0` after restart |
| Avatar compatibility | pass | `/api/user/avatar?uid=12` and `/api/user/avatar?uid=undefined` returned HTTP 200 `image/png` |

## Session And Web Bootstrap

| Step | Result | Evidence |
| --- | --- | --- |
| Login | pass | `POST /api/user/login` with `admin/admin` returned `errcode=0` and user `admin` |
| Private group bootstrap | pass | `GET /api/group/get_mygroup` returned `_id=14`, `type=private`, `uid=12` |
| Group list shape | pass | `GET /api/group/list` returned `_id` fields and included `codex-full-smoke-20260519191858` |
| Chrome page smoke | pass | Chrome reached `http://127.0.0.1:4001/group/11`, `hasUndefinedGroup=false`, full-smoke group visible |

Chrome still logs old React lifecycle warnings from YApi components. It also logs one Axios `Network Error` from the legacy YApi Web external version check in `client/components/Notify/Notify.js` (`https://www.fastmock.site/.../versions`). Backend logs for the same Chrome run show all `/api/*` requests returning HTTP 200.

## JS Client/Server Field Compatibility Smoke

This pass was added after comparing the Go contracts against the original YApi `js-client` and `js-server` request/response fields.

| Check | Result | Evidence |
| --- | --- | --- |
| Project add payload | pass | `POST /api/project/add` accepted Web-shaped `group_id`, `group_name`, `project_type` and returned `data._id=15` |
| Project list query | pass | `GET /api/project/list?group_id=13&page=1&limit=10` returned project rows with `_id` |
| Project detail categories | pass | `GET /api/project/get?id=16` returns `cat`, matching JS server behavior used by `AddInterfaceForm` |
| Interface add payload | pass | `POST /api/interface/add` accepted mixed `project_id` number/string and `catid` string from YApi Web |
| Interface response shape | pass | `POST /api/interface/add` and `GET /api/interface/list_menu` return interface `_id` fields |
| Collection list shape | pass | `GET /api/col/list?project_id=15` returns lowercase `_id`, `caseList`, and no duplicate capital `Data` |
| Case list shape | pass | `GET /api/col/case_list?col_id=13` returns `path`, `method`, `title`, `res_body_type`, and top-level `colData` like JS server |
| Project token shape | pass | `GET /api/project/token?project_id=15` returns only lower-case `data` |

Chrome UI evidence:

- Created project through YApi Web: `codex-ui-field-1779192229672`, routed to `/project/16/interface/api`.
- Opened the Add Interface modal after restoring `project.get.data.cat`.
- Created interface through YApi Web: `UI Echo 1779192467750`, routed to `/project/16/interface/api/15`.
- Verified UI mock server URL: `GET /mock/16/codex-ui-field-1779192229672/ui/echo2` returned raw `{}`.
- Added a collection case against UI-created interface `15`, then ran mock client auto-test: `successNum=1`, `failedNum=0`.

## Fixture

| Resource | ID | Evidence |
| --- | --- | --- |
| user | `12` | login/status returned the default admin user |
| public group | `13` | `codex-full-smoke-20260519191858` |
| private group | `14` | auto-created `User-12` for old YApi Web bootstrap |
| project | `13` | basepath `/codex-full-smoke-20260519191858` |
| category | `16` | `full-smoke` |
| interface | `13` | `GET /echo/{id}`, `api_opened=true` |
| collection | `12` | `codex-full-smoke-20260519191858` |
| case | `12` | `full echo case`, query `id=456` |
| token | redacted | project `13`, token exists in Mongo |

## Mock Server

| Check | Result | Evidence |
| --- | --- | --- |
| Bare OPTIONS | pass | `OPTIONS /mock/13/codex-full-smoke-20260519191858/echo/456` returned `ok` |
| CORS preflight | pass | `OPTIONS` with `Origin` and `Access-Control-Request-Method: GET` returned `ok` |
| Raw mock response | pass | `GET /mock/13/codex-full-smoke-20260519191858/echo/456?id=456` returned raw JSON |
| Path/query interpolation | pass | response contained `"id":"456"` and `"source":"full-smoke"` |

## Mock Client / Auto Test

| Check | Result | Evidence |
| --- | --- | --- |
| Open auto-test route | pass | `GET /api/open/run_auto_test?id=12&token=<redacted>` returned raw runner payload |
| Runner result | pass | `message.len=1`, `successNum=1`, `failedNum=0` |
| Mock callback | pass | case response body contained `id="456"`, `ok=true`, `source="full-smoke"` |

## Open API And Utility Routes

| Route | Result | Evidence |
| --- | --- | --- |
| `GET /api/open/project_interface_data` | pass | returned project `13`, categories `15/16`, and interface `13` |
| `GET /api/interface/list_open?project_id=13` | pass | returned interface `13`, path `/echo/{id}`, basepath `/codex-full-smoke-20260519191858` |
| `GET /api/col/case_list?col_id=12` | pass | returned case `12` |
| `GET /api/test/get?foo=full` | pass | returned `data.foo="full"` |
| `POST /api/test/raw` | pass | returned raw request body in a YApi envelope |

## Mongo Compatibility

| Collection | Result | Evidence |
| --- | --- | --- |
| `group` | pass | `_id=13` public smoke group and `_id=14` private user group exist |
| `project` | pass | `_id=13`, numeric `_id`, original YApi collection name |
| `interface_cat` | pass | `_id=16`, numeric `_id` |
| `interface` | pass | `_id=13`, path `/echo/{id}`, `api_opened=true` |
| `interface_col` | pass | `_id=12`, collection name `codex-full-smoke-20260519191858` |
| `interface_case` | pass | `_id=12`, linked to project `13`, interface `13`, collection `12` |
| `token` | pass | token document exists for `project_id=13` |
| `identitycounters` | pass | contains `{model, field:"_id", count}` documents for user/group/project/interface_cat/interface/token/interface_col/interface_case |

No smoke-created document observed in these checks contained `deleted_at`.

## Issues Found And Fixed

1. Backend restart failed with `duplicated item for /api/open/run_auto_test`.
   - Fix: removed duplicate manual route registration and kept the generated route with custom handler behavior.

2. Token, collection, and case endpoints rejected old YApi snake_case parameters.
   - Fix: added `json/form` tags in `.api` contracts and regenerated types.

3. Mock client used the external host port from inside Docker and requested `/echo/%7Bid%7D`.
   - Fix: normalized loopback origin to the internal service port and rendered `{id}` / `:id` path placeholders from case query values.

4. YApi Web entered `/group/undefined`.
   - Fix: returned YApi-compatible `_id` group fields and ensured a private group exists for the logged-in user.

5. YApi Web requested `/api/user/avatar?uid=undefined`.
   - Fix: made avatar handler tolerate non-numeric `uid` and return the current/default avatar instead of go-zero parse 400.

6. Mock server bare `OPTIONS` returned a YApi 404 envelope.
   - Fix: mock server now returns `ok` for all `OPTIONS` requests under mock routes, with unit test coverage.

7. YApi Web project/interface flow still broke when driven through the real JS client.
   - Fix: aligned project/interface/collection/case `_id`, `cat`, `colData`, `caseList`, snake_case query/body fields, and mixed number/string parsing with the original `js-client` and `js-server`.

## Verification Commands

```bash
go test ./...
go build -o /private/tmp/apimind-api ./api
docker compose restart apimind
make verify APIMIND_API_PORT=8889 YAPI_WEB_PORT=4001
curl -sS -X OPTIONS 'http://127.0.0.1:8889/mock/13/codex-full-smoke-20260519191858/echo/456'
curl -sS 'http://127.0.0.1:8889/api/open/run_auto_test?id=12&token=<redacted>'
docker exec apimind-mongo-dev mongo --quiet yapi --eval '<mongo assertions>'
```

## Remaining Notes

- The only Chrome console error after backend fixes is the old YApi Web external version-check request; this is outside apimind API compatibility and was not changed.
- Historical Chrome console entries from pre-fix attempts remain visible in the current browser log buffer. Fresh backend requests after the compatibility fixes return HTTP 200 for the tested `/api/*` paths.
