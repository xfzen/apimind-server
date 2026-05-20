# YApi Plugin Regression Smoke

## Scope

This smoke guards the plugin internalization work by covering the supported legacy routes and the built-in Web replacements:

- data export aliases: `/api/plugin/export`
- OpenAPI v2 export alias: `/api/plugin/exportSwagger`
- gen-services data source alias: `/api/open/plugin/export-full`
- advanced mock case list alias: `/api/plugin/advmock/case/list`
- mock server: `/mock/:projectId/:basepath/*`
- mock client/open auto-test: `/api/open/run_auto_test`

The script does not rely on fixed project, category, interface, collection, or case IDs. It logs in with the default test account, discovers the personal group, creates a fresh project, category, interface, collection, and case, then exports a sourceable env file with:

```bash
PROJECT_ID
CAT_ID
INTERFACE_ID
COL_ID
CASE_ID
PROJECT_TOKEN
MOCK_URL
```

## Command

```bash
APIMIND_API_PORT=8889 YAPI_PLUGIN_SMOKE_KEEP=1 scripts/yapi-plugin-smoke.sh
```

## Latest Result

Result: passed on 2026-05-20 against `http://127.0.0.1:8889`.

Created resources:

| Resource | ID |
| --- | --- |
| Project | `22` |
| Category | `29` |
| Interface | `20` |
| Collection | `22` |
| Case | `16` |

Mock URL:

```bash
http://127.0.0.1:8889/mock/22/codex-plugin-smoke-20260520135425/ping?q=ok
```

Verified:

- `json`, `markdown`, and `html` data export returned HTTP 200 and contained the smoke interface.
- `exportSwagger?type=OpenAPIV2` returned `swagger: "2.0"` and `/ping`.
- `export-full` returned full project paths with `proBasepath`.
- `advmock/case/list` returned the created case.
- mock server response contained the `plugin-smoke` marker.
- open auto-test returned `successNum=1` and `failedNum=0`.

## Browser Checklist

Use the created `PROJECT_ID` from the smoke env file:

- Project data management page: import selector shows Swagger/Postman/HAR/json; export selector shows html/markdown/json/swaggerjson.
- Project settings page: `生成 ts services` tab is present and renders the `export-full` URL.
- Project settings page: `Swagger自动同步` tab is absent while Go auto-sync routes are not implemented.
- Interface detail page: advanced mock tab renders.
- Wiki route renders through the retained runtime plugin.
- Header does not show the disabled statistics menu.
