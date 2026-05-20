# YApi Plugin Inventory

## Scope

This inventory freezes the bundled YApi plugin surface that apimind supports. The project does not support arbitrary third-party YApi plugins at runtime. Existing legacy plugin routes stay available only as compatibility aliases while core behavior is moved into Go services and built-in YApi Web modules.

Evidence commands used:

```bash
find yapi/exts -type f \( -name '*.js' -o -name '*.jsx' \) | sort
rg -n "bindHook\\(|add_router|add_ws_router|mock_after|interface_del|project_del" yapi/exts yapi/client yapi/common/config.js
rg -n "/api/plugin|/api/open/plugin" yapi/exts yapi/client apimind/docs/apimind.api apimind/api/internal/handler/routes.go
```

## Enabled Plugin Matrix

| Plugin | Enabled now | Frontend hook | Old backend route | Current Go route | Target | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `yapi-plugin-import-postman` | yes | `import_data` | none | none | migrate now | Move Postman conversion into `ProjectData/importers.js`; preserve `run(raw)` output shape for `saveImportData`. |
| `yapi-plugin-import-har` | yes | `import_data` | none | none | migrate now | Move HAR conversion into `ProjectData/importers.js`; preserve `run(raw)` output shape for `saveImportData`. |
| `yapi-plugin-import-swagger` | yes | `import_data` | none | `/api/project/swagger_url`, `/api/open/import_data` | migrate now | Move Swagger conversion into `ProjectData/importers.js`; Go URL fetch is already constrained through `safehttp`. |
| `yapi-plugin-import-yapi-json` | yes | `import_data` | none | none | migrate now | Move YApi JSON conversion into `ProjectData/importers.js`; preserve category/API merge behavior. |
| `yapi-plugin-export-data` | yes | `export_data`, `add_router` | `/api/plugin/export` | `/api/plugin/export` | built-in backend + legacy alias | Keep legacy route; move Web option registration into `ProjectData/exporters.js`; later extract Go export service. |
| `yapi-plugin-export-swagger2-data` | yes | `export_data`, `add_router` | `/api/plugin/exportSwagger` | `/api/plugin/exportSwagger` | built-in backend + legacy alias | Keep legacy route; move Web option registration into `ProjectData/exporters.js`; later extract Go export service. |
| `yapi-plugin-gen-services` | yes | `sub_setting_nav`, `add_router` | `/api/open/plugin/export-full` | `/api/open/plugin/export-full` | migrate now | Render as a built-in project setting tab; keep route alias for generated client config. |
| `yapi-plugin-advanced-mock` | yes | `interface_tab`, `add_reducer`, `add_router`, `interface_del`, `project_del`, `mock_after` | `/api/plugin/advmock/get`, `/api/plugin/advmock/save`, `/api/plugin/advmock/case/save`, `/api/plugin/advmock/case/get`, `/api/plugin/advmock/case/list`, `/api/plugin/advmock/case/del`, `/api/plugin/advmock/case/hide` | `/api/plugin/advmock/case/list` only | legacy alias now, migrate later | Do not remove runtime plugin until missing Go routes and `mock_after` behavior are implemented. Existing Go route only maps cases from normal test cases. |
| `yapi-plugin-wiki` | yes | `sub_nav`, `add_router`, `add_ws_router` | `/api/plugin/wiki_desc/get`, `/api/plugin/wiki_desc/up`, WebSocket `/api/plugin/wiki_desc/solve_conflict` | none | legacy alias now, migrate later | Keep plugin runtime until Wiki routes and conflict handling are implemented in Go. |
| `yapi-plugin-swagger-auto-sync` | yes | `sub_setting_nav`, `add_router` | `/api/plugin/autoSync/get`, `/api/plugin/autoSync/save` | none | disable explicitly | Do not show this tab until Go owns safe URL fetch, persistence, scheduling, and sync logging. |
| `yapi-plugin-statistics` | yes | `header_menu`, `app_route`, `add_router`, `mock_after` | `/api/plugin/statismock/count`, `/api/plugin/statismock/get`, `/api/plugin/statismock/get_system_status`, `/api/plugin/statismock/group_data_statis` | none | disable explicitly | Current product flow does not depend on statistics. Re-enable only if Go owns routes and mock metrics collection. |

## Route Ownership

Current Go-owned plugin-compatible routes:

- `/api/plugin/export`
- `/api/plugin/exportSwagger`
- `/api/open/plugin/export-full`
- `/api/plugin/advmock/case/list`
- `/api/project/swagger_url`
- `/api/open/import_data`

Plugin routes still missing in Go:

- `/api/plugin/advmock/get`
- `/api/plugin/advmock/save`
- `/api/plugin/advmock/case/save`
- `/api/plugin/advmock/case/get`
- `/api/plugin/advmock/case/del`
- `/api/plugin/advmock/case/hide`
- `/api/plugin/wiki_desc/get`
- `/api/plugin/wiki_desc/up`
- WebSocket `/api/plugin/wiki_desc/solve_conflict`
- `/api/plugin/autoSync/get`
- `/api/plugin/autoSync/save`
- `/api/plugin/statismock/count`
- `/api/plugin/statismock/get`
- `/api/plugin/statismock/get_system_status`
- `/api/plugin/statismock/group_data_statis`

## Migration Order

1. Internalize data import/export Web modules: Postman, HAR, Swagger, YApi JSON, HTML/Markdown/JSON/OpenAPI export options.
2. Internalize the gen-services setting tab.
3. Shrink runtime plugin registry:
   - remove migrated import/export/gen-services entries from required runtime behavior.
   - exclude `swagger-auto-sync`.
   - exclude `statistics` unless a product requirement reopens it.
   - keep `advanced-mock` and `wiki` until their missing Go routes are implemented.
4. Extract Go export service behind the existing legacy aliases.
5. Add repeatable smoke coverage for plugin API compatibility, mock server, and mock client.

## Decisions

- `swagger-auto-sync` is disabled by default because enabling the Web tab without Go routes causes immediate 404s and unsafe scheduler behavior.
- `statistics` is disabled by default because it is not part of the core YApi compatibility workflow and requires additional mock metrics persistence.
- `advanced-mock` remains a legacy runtime dependency until its missing routes and `mock_after` behavior are implemented.
- `wiki` remains a legacy runtime dependency until its REST and WebSocket routes are implemented.
