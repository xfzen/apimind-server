# YApi Plugin Regression Smoke

## Scope

This smoke guards the plugin internalization work by covering the supported legacy routes and the built-in Web replacements:

- data export aliases: `/api/plugin/export`
- OpenAPI v2 export alias: `/api/plugin/exportSwagger`
- gen-services data source alias: `/api/open/plugin/export-full`
- OpenAPI import alias: `/api/open/import_data`
- advanced mock CRUD aliases: `/api/plugin/advmock/*`
- wiki aliases: `/api/plugin/wiki_desc/*`
- mock server: `/mock/:projectId/:basepath/*`
- mock client/open auto-test: `/api/open/run_auto_test`

The script does not rely on fixed project, category, interface, collection, or case IDs. It logs in with the default test account, discovers the personal group, creates a fresh project, category, interface, collection, and case, then exports a sourceable env file with:

```bash
PROJECT_ID
CAT_ID
INTERFACE_ID
COL_ID
CASE_ID
ADVMOCK_CASE_ID
PROJECT_TOKEN
MOCK_URL
```

## Command

```bash
APIMIND_API_PORT=8889 YAPI_PLUGIN_SMOKE_KEEP=1 scripts/yapi-plugin-smoke.sh
```

## Latest Result

Result: passed on 2026-05-20 15:23:06 CST against `http://127.0.0.1:8889`.

Created resources:

| Resource | ID |
| --- | --- |
| Project | `24` |
| Category | `34` |
| Interface | `23` |
| Collection | `26` |
| Case | `18` |
| Advanced mock case | `12` |

Mock URL:

```bash
http://127.0.0.1:8889/mock/24/codex-plugin-smoke-20260520152306/ping?q=ok
```

Verified:

- `json`, `markdown`, and `html` data export returned HTTP 200 and contained the smoke interface plus wiki public info with `isWiki=true`.
- `exportSwagger?type=OpenAPIV2` returned `swagger: "2.0"` and `/ping`.
- `/api/open/import_data` imported both Swagger and YApi JSON payloads into MongoDB.
- `export-full` returned full project paths with `proBasepath`.
- `advmock/save`, `advmock/case/save`, and `advmock/case/list` persisted and returned the advanced mock case.
- mock server response contained the `plugin-smoke` marker.
- advanced mock server response returned HTTP 201 and contained the `advanced-smoke` marker.
- open auto-test returned `successNum=1` and `failedNum=0`.
- wiki get/up persisted and returned wiki content.

## Browser Checklist

Use the created `PROJECT_ID` from the smoke env file:

- Project data management page: import selector shows Swagger/Postman/HAR/json; export selector shows html/markdown/json/swaggerjson.
- Project settings page: `生成 ts services` tab is present and renders the `export-full` URL.
- Project settings page: `Swagger自动同步` tab is absent while Go auto-sync routes are not implemented.
- Interface detail page: advanced mock tab renders.
- Wiki route renders through the retained runtime plugin.
- Header does not show the disabled statistics menu.
