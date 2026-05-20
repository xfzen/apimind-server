# YApi Plugin Internalization Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `superpowers:subagent-driven-development` or `superpowers:executing-plans` to implement this plan task-by-task. Keep checkbox status current during execution.

**Goal:** Stop recurring YApi plugin compatibility regressions by freezing the supported plugin set, moving supported backend plugin capabilities into Go, and converting core Web plugin entry points into built-in YApi Web modules.

**Architecture:** Preserve legacy `/api/plugin/*` and `/api/open/plugin/*` routes as compatibility aliases. Build explicit Go-owned services for supported backend capabilities. On the Web side, remove hook dependency from core pages first, then shrink the plugin registry to only explicitly supported compatibility entries.

**Tech Stack:** Go/go-zero, MongoDB-compatible YApi data model, YApi Web React 18 + antd migration, Vite ESM build, existing `pkg/yapi/*` compatibility packages.

---

## Current Baseline

- `yapi` still loads bundled plugin clients through `client/plugin.js` and generated `client/plugin-module.js`.
- Frontend plugin hooks still drive data import/export, setting tabs, advanced mock tabs, wiki, statistics menu/routes, and swagger auto sync.
- Go backend currently implements these legacy plugin-compatible routes:
  - `/api/plugin/export`
  - `/api/plugin/exportSwagger`
  - `/api/open/plugin/export-full`
  - `/api/plugin/advmock/case/list`
- Security hardening work is already in the worktree and must be committed before plugin internalization starts:
  - safe URL fetch for `/api/open/import_data` and `/api/project/swagger_url`
  - HTML sanitization for direct HTML render points
  - linear email validation
  - stricter Go mock script sandbox
  - production asset rebuild in `yapi/static/prd`
- Recent plugin regressions came from four boundaries: CJS-to-ESM conversion, async plugin registration, missing Go replacement routes, and React/antd DOM/style changes.

## Execution Principles

- Do not support arbitrary third-party YApi plugin runtime in this project.
- Freeze the supported plugin list to the bundled functionality currently needed by YApi Web.
- Do not remove old route aliases until Web no longer calls them and smoke coverage proves compatibility.
- Add tests before each backend capability change.
- Keep frontend changes page-scoped; do not redesign YApi Web.
- Commit after each stage. Stage only files owned by that stage.
- Browser/API smoke must create or discover its own test project and interface. Do not rely on hard-coded IDs like `18`.

---

## Task 0: Commit Current Security Hardening

**Purpose:** Separate security fixes from plugin internalization so later regressions can be bisected cleanly.

**Files already touched:**
- `apimind/pkg/yapi/safehttp/*`
- `apimind/api/internal/logic/apimind/importopendatalogic.go`
- `apimind/api/internal/logic/apimind/getswaggerurldatalogic.go`
- `apimind/pkg/yapi/mockscript/*`
- `yapi/common/sanitize.js`
- `yapi/common/validators.js`
- `yapi/common/postmanLib.js`
- YApi Web render and login files
- `yapi/static/prd/*`

- [ ] **Step 1: Verify current hardening**

Run:

```bash
cd /Users/xguo/jsgroup/apimind-dev/apimind
go test ./...

cd /Users/xguo/jsgroup/apimind-dev/yapi
npm test -- test/common/security.test.js
npm run build

cd /Users/xguo/jsgroup/apimind-dev
rg --pcre2 -n "rejectUnauthorized|httpsAgent|pattern: .*@|dangerouslySetInnerHTML=\\{\\{ __html: (?!sanitizeHTML)" yapi/client yapi/common yapi/exts -S
rg -n "http\\.Get|client\\.Get\\(" apimind/api apimind/internal apimind/pkg -S
```

Expected:
- Go tests pass.
- YApi security test passes.
- YApi production build passes.
- Both `rg` commands return no matches.

- [ ] **Step 2: Commit yapi submodule security changes**

```bash
cd /Users/xguo/jsgroup/apimind-dev/yapi
git status --short
git add client common exts package.json package-lock.json static/prd test
git commit -m "fix(yapi): harden security-sensitive web paths"
```

- [ ] **Step 3: Commit apimind security changes**

```bash
cd /Users/xguo/jsgroup/apimind-dev
git status --short
git add apimind/api/internal/logic/apimind apimind/pkg/yapi/safehttp apimind/pkg/yapi/mockscript yapi
git commit -m "fix(apimind): harden yapi compatibility security paths"
```

---

## Task 1: Freeze Supported Plugin Inventory

**Files:**
- Create: `apimind/docs/audits/yapi-plugin-inventory.md`
- Read: `yapi/common/config.js`
- Read: `yapi/exts/*/client.js`
- Read: `yapi/exts/*/server.js`
- Read: `yapi/client/plugin.js`
- Read: `yapi/client/plugin-module.js`
- Read: `apimind/api/internal/handler/routes.go`
- Read: `apimind/docs/apimind.api`

- [ ] **Step 1: Generate plugin source inventory**

Run:

```bash
cd /Users/xguo/jsgroup/apimind-dev
find yapi/exts -type f \( -name '*.js' -o -name '*.jsx' \) | sort
rg -n "bindHook\\(|add_router|add_ws_router|mock_after|interface_del|project_del" yapi/exts yapi/client yapi/common/config.js
rg -n "/api/plugin|/api/open/plugin" yapi/exts yapi/client apimind/docs/apimind.api apimind/api/internal/handler/routes.go
```

Expected: output lists every bundled plugin hook, plugin lifecycle hook, Web-side plugin API call, and plugin-owned backend route.

- [ ] **Step 2: Write supported plugin matrix**

Create `apimind/docs/audits/yapi-plugin-inventory.md` with this structure:

```markdown
# YApi Plugin Inventory

| Plugin | Enabled now | Frontend hook | Old backend route | Current Go route | Target | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| yapi-plugin-import-postman | yes | import_data | none | none | built-in page config | Postman import |
| yapi-plugin-import-har | yes | import_data | none | none | built-in page config | HAR import |
| yapi-plugin-import-swagger | yes | import_data | none | /api/project/swagger_url | built-in page config + safe fetch | Swagger import |
| yapi-plugin-import-yapi-json | yes | import_data | none | none | built-in page config | YApi JSON import |
| yapi-plugin-export-data | yes | export_data | /api/plugin/export | /api/plugin/export | built-in backend + legacy alias | JSON/Markdown/HTML export |
| yapi-plugin-export-swagger2-data | yes | export_data | /api/plugin/exportSwagger | /api/plugin/exportSwagger | built-in backend + legacy alias | OpenAPI v2 export |
| yapi-plugin-gen-services | yes | sub_setting_nav | /api/open/plugin/export-full | /api/open/plugin/export-full | built-in setting tab | ts services data source |
| yapi-plugin-advanced-mock | yes | interface_tab/add_reducer/mock_after | /api/plugin/advmock/get, /api/plugin/advmock/save, /api/plugin/advmock/case/save, /api/plugin/advmock/case/get, /api/plugin/advmock/case/list, /api/plugin/advmock/case/del, /api/plugin/advmock/case/hide | /api/plugin/advmock/case/list only | migrate missing routes before removing plugin runtime | Advanced mock cases and mock_after behavior |
| yapi-plugin-wiki | yes | sub_nav/add_router/add_ws_router | /api/plugin/wiki_desc/get, /api/plugin/wiki_desc/up, ws /api/plugin/wiki_desc/solve_conflict | not implemented | migrate before removing plugin runtime | Wiki |
| yapi-plugin-swagger-auto-sync | yes | sub_setting_nav/add_router | /api/plugin/autoSync/get, /api/plugin/autoSync/save | not implemented | disable explicitly until Go safe scheduler is implemented | Swagger sync |
| yapi-plugin-statistics | yes | header_menu/app_route/mock_after | /api/plugin/statismock/count, /api/plugin/statismock/get, /api/plugin/statismock/get_system_status, /api/plugin/statismock/group_data_statis | not implemented | disable explicitly unless product requires statistics | Header menu, statistics route, and mock_after collection |
```

Every enabled plugin must be classified as one of:

- `built-in now`
- `migrate now`
- `legacy alias now, migrate later`
- `disable explicitly`

- [ ] **Step 3: Verify no unclassified plugin remains**

Run after writing the real matrix:

```bash
cd /Users/xguo/jsgroup/apimind-dev
rg -n "unclassified|unknown|maybe|TBD|TODO|pending inventory" apimind/docs/audits/yapi-plugin-inventory.md
```

Expected: no matches. Do not commit a matrix that still contains placeholder route text such as `pending inventory`, `unknown`, or `sync routes`.

- [ ] **Step 4: Commit inventory**

```bash
cd /Users/xguo/jsgroup/apimind-dev
git add apimind/docs/audits/yapi-plugin-inventory.md
git commit -m "docs(apimind): inventory bundled yapi plugins"
```

---

## Task 2: Internalize Data Import and Export UI

**Why before registry freeze:** `ProjectData` is the highest-regression page. Removing `import_data` and `export_data` hook dependency from the page eliminates the main async plugin loading failure mode before changing the registry.

**Files:**
- Modify: `yapi/client/containers/Project/Setting/ProjectData/ProjectData.js`
- Modify: `yapi/client/containers/Project/Setting/ProjectData/ProjectData.scss`
- Create: `yapi/client/containers/Project/Setting/ProjectData/importers.js`
- Create: `yapi/client/containers/Project/Setting/ProjectData/exporters.js`
- Create: `yapi/test/common/project-data-config.test.js`
- Create: `yapi/test/fixtures/import-postman.json`
- Create: `yapi/test/fixtures/import-har.json`
- Create: `yapi/test/fixtures/import-yapi-json.json`
- Read: `yapi/exts/yapi-plugin-import-*`
- Read: `yapi/exts/yapi-plugin-export-*`

- [ ] **Step 1: Add a focused config test**

Create or update a YApi test that imports the new importer/exporter modules and asserts:
- import types include `swagger`, `postman`, `har`, and `yapi-json`.
- export types include `html`, `markdown`, `json`, and `swaggerjson`.
- each export type produces a non-empty route for a supplied project ID.
- every importer exposes a `run(raw)` function compatible with the old plugin contract.
- each importer fixture produces an object with `apis` array and `cats` array for `saveImportData`.
- the first API converted from each fixture has at least `title`, `path`, and `method`.

Fixture requirements:
- Use existing `yapi/test/swagger.v2.json` for Swagger import.
- Add a minimal Postman collection fixture with one `GET /postman/ping` request.
- Add a minimal HAR fixture with one `GET /har/ping` entry.
- Add a minimal YApi JSON fixture with one category and one `GET /json/ping` interface.

Run:

```bash
cd /Users/xguo/jsgroup/apimind-dev/yapi
npm test -- test/common/project-data-config.test.js
```

Expected before implementation: test fails because modules do not exist.

- [ ] **Step 2: Extract static importer/exporter config**

Move import/export option construction and import conversion functions into local modules. Keep route aliases unchanged. Do not make the page display-only; the new importers must preserve the old plugin `run(raw)` behavior for Swagger, Postman, HAR, and YApi JSON.

```js
export const exportModules = pid => ({
  html: {
    name: 'html',
    route: `/api/plugin/export?type=html&pid=${pid}`,
    desc: '导出项目接口文档为 html 文件'
  },
  markdown: {
    name: 'markdown',
    route: `/api/plugin/export?type=markdown&pid=${pid}`,
    desc: '导出项目接口文档为 markdown 文件'
  },
  json: {
    name: 'json',
    route: `/api/plugin/export?type=json&pid=${pid}`,
    desc: '导出项目接口文档为 json 文件,可使用该文件导入接口数据'
  },
  swaggerjson: {
    name: 'swaggerjson',
    route: `/api/plugin/exportSwagger?type=OpenAPIV2&pid=${pid}`,
    desc: '导出项目接口文档为(Swagger 2.0)Json文件'
  }
});
```

- [ ] **Step 3: Remove data-page hook dependency**

`ProjectData` must not call:
- `plugin.emitHook('import_data')`
- `plugin.emitHook('export_data')`

It should import local built-in config directly. Keep old plugin folders as references.

- [ ] **Step 4: Verify data page**

Run:

```bash
cd /Users/xguo/jsgroup/apimind-dev/yapi
npm test -- test/common/project-data-config.test.js
npm run build
```

Browser checks:
- Data import selector shows Swagger/Postman/HAR/YApi JSON.
- Data export selector shows html/markdown/json/swaggerjson.
- Selecting each export type produces a non-empty `href`.
- Upload box stays inside the panel at desktop width.

- [ ] **Step 5: Commit**

```bash
cd /Users/xguo/jsgroup/apimind-dev/yapi
git add client/containers/Project/Setting/ProjectData test/common/project-data-config.test.js
git commit -m "refactor(yapi): internalize data import export UI"

cd /Users/xguo/jsgroup/apimind-dev
git add yapi
git commit -m "chore(apimind): update yapi data management UI"
```

---

## Task 3: Internalize Gen Services Setting Page

**Files:**
- Modify: `yapi/client/containers/Project/Setting/Setting.js`
- Create: `yapi/client/containers/Project/Setting/settingTabs.js`
- Move or reference: `yapi/exts/yapi-plugin-gen-services/Services/Services.js`
- Do not reference: `yapi/exts/yapi-plugin-swagger-auto-sync/swaggerAutoSync/swaggerAutoSync.js` in this task

- [ ] **Step 1: Create static gen-services tab**

Create `settingTabs.js`:

```js
import Services from 'exts/yapi-plugin-gen-services/Services/Services.js';

export const builtinSettingTabs = [
  { key: 'gen-services', name: '生成 ts services', component: Services }
];
```

- [ ] **Step 2: Remove `sub_setting_nav` dependency from Setting**

Render `builtinSettingTabs` directly after core tabs. Do not call `plugin.emitHook('sub_setting_nav')` in `Setting.js`.

Swagger auto-sync is not added to `builtinSettingTabs` in this task because its Web component calls `/api/plugin/autoSync/get` and `/api/plugin/autoSync/save`, and those Go routes are not implemented in the current backend. Task 4 explicitly disables it until a safe Go scheduler/import implementation is planned.

- [ ] **Step 3: Verify project settings**

Browser checks:
- Open the project selected by the smoke setup.
- `/project/$PROJECT_ID/setting` shows core tabs.
- Clicking `生成 ts services` renders configuration text and export-full URL.
- `Swagger自动同步` is not shown after the runtime registry is shrunk unless Task 1 changes the classification and adds Go routes.

- [ ] **Step 4: Commit**

```bash
cd /Users/xguo/jsgroup/apimind-dev/yapi
git add client/containers/Project/Setting
git commit -m "refactor(yapi): internalize gen services setting tab"

cd /Users/xguo/jsgroup/apimind-dev
git add yapi
git commit -m "chore(apimind): update yapi gen services setting tab"
```

---

## Task 4: Shrink Runtime Plugin Registry

**Why after Tasks 2-3:** Freezing the registry before page-level internalization still imports old plugin modules and does not remove the failure mode. This task should run only after data and setting pages no longer depend on their hooks.

**Files:**
- Modify: `yapi/scripts/generate-plugin-module.js`
- Modify generated: `yapi/client/plugin-module.js`
- Create: `yapi/client/builtins/pluginRegistry.js`
- Test: `yapi/test/plugin-registry.test.js`

- [ ] **Step 1: Add registry test**

Assert:
- registry is explicit and stable.
- arbitrary `config.json` plugins are not loaded.
- `statistics` is explicitly classified based on Task 1.
- `swagger-auto-sync` is excluded when classified as disabled.
- migrated hooks are absent from required runtime features.

Run:

```bash
cd /Users/xguo/jsgroup/apimind-dev/yapi
npm test -- test/plugin-registry.test.js
```

Expected before implementation: test fails because generation still reads plugin config.

- [ ] **Step 2: Create explicit registry module**

Create `yapi/client/builtins/pluginRegistry.js`. Include only entries still needed at runtime after Tasks 2-3. Do not silently omit `statistics`; classify it explicitly as one of:
- keep temporarily
- migrate in this task
- disable explicitly with documented behavior loss

If Task 1 keeps the default classification from this plan, `swagger-auto-sync` is disabled and must not appear in the runtime registry. Its tab must remain absent until `/api/plugin/autoSync/get`, `/api/plugin/autoSync/save`, safe URL import, and scheduler behavior are implemented in Go.

- [ ] **Step 3: Update generation**

Update `scripts/generate-plugin-module.js` so generated `client/plugin-module.js` is based on the explicit registry. It must catch failed imports per plugin and log a bounded warning without breaking other supported entries.

- [ ] **Step 4: Verify frontend plugin loading**

Run:

```bash
cd /Users/xguo/jsgroup/apimind-dev/yapi
npm test -- test/plugin-registry.test.js
npm run build
```

Browser checks:
- No Vite overlay on project data, project setting, interface detail, Wiki, advanced mock, and statistics-related route/menu if statistics is kept.
- `Swagger自动同步` tab is absent if `swagger-auto-sync` is disabled.

- [ ] **Step 5: Commit**

```bash
cd /Users/xguo/jsgroup/apimind-dev/yapi
git add client/plugin-module.js scripts/generate-plugin-module.js client/builtins/pluginRegistry.js test/plugin-registry.test.js
git commit -m "refactor(yapi): shrink builtin plugin registry"

cd /Users/xguo/jsgroup/apimind-dev
git add yapi
git commit -m "chore(apimind): update yapi plugin registry"
```

---

## Task 5: Promote Go Export Routes From Legacy Plugin Routes to Built-In Services

**Scope note:** This task only extracts export-related backend logic. Import, mock, wiki, and swagger sync backend internalization are later tasks unless Task 1 identifies a blocking gap.

**Files:**
- Create: `apimind/internal/service/export/service.go`
- Move from: `apimind/api/internal/logic/apimind/exportfullplugindatalogic.go`
- Modify: export plugin logic/handlers under `apimind/api/internal/logic/apimind`
- Test: `apimind/internal/service/export/service_test.go`

- [ ] **Step 1: Add service tests for export shapes**

Cover:
- data export JSON uses relative interface path.
- gen-services export-full includes project basepath in interface path.
- Swagger export returns `swagger: "2.0"`, project `basePath`, and route parameters.

Run:

```bash
cd /Users/xguo/jsgroup/apimind-dev/apimind
go test ./internal/service/export -count=1
```

Expected before implementation: package does not exist or tests fail.

- [ ] **Step 2: Move export transformation logic into service package**

Create `apimind/internal/service/export/service.go` with methods:
- `DataExport(ctx, projectID int64, typ string, status string)`
- `SwaggerV2(ctx, projectID int64, status string)`
- `FullPathJSON(ctx, projectID int64, status string)`

Handlers and logic remain thin: parse requests, validate token/permission compatibility, set headers, and write response.

- [ ] **Step 3: Keep legacy aliases**

Do not remove:
- `/api/plugin/export`
- `/api/plugin/exportSwagger`
- `/api/open/plugin/export-full`

- [ ] **Step 4: Verify**

Run:

```bash
cd /Users/xguo/jsgroup/apimind-dev/apimind
go test ./...
```

Manual/API checks must use a project created or discovered by smoke setup:

```bash
curl -sS -o /tmp/export.json -w "%{http_code}\n" "http://127.0.0.1:4001/api/plugin/export?type=json&pid=${PROJECT_ID}&status=all"
curl -sS -o /tmp/swagger.json -w "%{http_code}\n" "http://127.0.0.1:4001/api/plugin/exportSwagger?type=OpenAPIV2&pid=${PROJECT_ID}"
```

Expected: both return `200`.

- [ ] **Step 5: Commit**

```bash
cd /Users/xguo/jsgroup/apimind-dev
git add apimind/internal/service/export apimind/api/internal/handler/apimind apimind/api/internal/logic/apimind
git commit -m "refactor(apimind): internalize yapi export services"
```

---

## Task 6: Add Repeatable Plugin Regression Smoke

**Files:**
- Create: `yapi/test/plugin-registry.test.js` if not already created by Task 4
- Create: `apimind/docs/test-reports/yapi-plugin-smoke.md`
- Create or modify: `scripts/yapi-plugin-smoke.sh`

- [ ] **Step 1: Script setup**

The smoke script must:
- start or assume local dev services based on existing Make targets.
- login with the default test account.
- create or discover a test group/project.
- create a category and one interface.
- create one test collection and one case that targets the created interface.
- fetch or create the project token.
- export `PROJECT_ID`, `CAT_ID`, `INTERFACE_ID`, `COL_ID`, `CASE_ID`, `PROJECT_TOKEN`, and `MOCK_URL` for subsequent checks.

- [ ] **Step 2: Script API smoke**

Check:
- `/api/plugin/export?type=json&pid=$PROJECT_ID`
- `/api/plugin/export?type=markdown&pid=$PROJECT_ID`
- `/api/plugin/export?type=html&pid=$PROJECT_ID`
- `/api/plugin/exportSwagger?type=OpenAPIV2&pid=$PROJECT_ID`
- `/api/open/plugin/export-full?type=json&pid=$PROJECT_ID` or token-compatible equivalent
- `/api/plugin/advmock/case/list?interface_id=$INTERFACE_ID`
- mock server: `GET $MOCK_URL` returns the created interface mock body.
- mock client: `/api/open/run_auto_test?id=$COL_ID&token=$PROJECT_TOKEN` runs the created collection and returns a successful case result.

- [ ] **Step 3: Browser smoke checklist**

Document manual/browser checks:
- Project data management import/export.
- Project settings gen-services.
- Interface advanced mock tab.
- Wiki tab.
- Swagger auto sync tab is absent when classified as disabled; if later kept, `/api/plugin/autoSync/get` and `/api/plugin/autoSync/save` must be implemented and smoke-tested first.
- Statistics menu/route if kept.

- [ ] **Step 4: Verify**

Run:

```bash
cd /Users/xguo/jsgroup/apimind-dev/apimind
go test ./...

cd /Users/xguo/jsgroup/apimind-dev/yapi
npm test
npm run build

cd /Users/xguo/jsgroup/apimind-dev
scripts/yapi-plugin-smoke.sh
```

- [ ] **Step 5: Commit**

```bash
cd /Users/xguo/jsgroup/apimind-dev
git add scripts/yapi-plugin-smoke.sh apimind/docs/test-reports/yapi-plugin-smoke.md yapi/test/plugin-registry.test.js yapi
git commit -m "test(apimind): add yapi plugin regression smoke"
```

---

## Recommended Execution Order

1. Task 0: commit current security hardening first.
2. Task 1: inventory and classification, including `statistics`.
3. Task 2: internalize data import/export UI.
4. Task 3: internalize gen-services project setting tab.
5. Task 4: shrink runtime plugin registry after page dependencies are removed.
6. Task 5: extract Go export service.
7. Task 6: add repeatable smoke guardrails.

## Acceptance Criteria

- Current security hardening is committed separately before plugin internalization.
- YApi Web no longer needs `plugin.emitHook('import_data')`, `plugin.emitHook('export_data')`, or `plugin.emitHook('sub_setting_nav')` for core supported features.
- `statistics` is explicitly kept, migrated, or disabled with documented behavior impact.
- Go backend owns export plugin backend capabilities as built-in services in this plan stage.
- Legacy plugin routes continue to work for old links and current Web compatibility.
- Vite build does not need broad CommonJS plugin heuristics for migrated built-in features.
- Browser smoke covers data management, project settings, advanced mock, wiki, mock server, mock client, and statistics if kept.
- Browser smoke confirms Swagger auto sync is absent when disabled; if it is kept later, Go autoSync routes and safe sync behavior must be implemented before enabling the tab.
- Smoke setup does not rely on fixed project/interface IDs.
- `go test ./...`, `npm test`, and `npm run build` pass at the end of every stage from the correct module directories.
