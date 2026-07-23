# YApi API Completeness Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Complete the Go/go-zero implementation for the original YApi API surface used by bundled YApi Web, open API callers, mock/test runner flows, and the original MongoDB data model, excluding only explicitly documented P3 features.

**Execution status (2026-05-19):** Implemented and committed through `6712963 feat: complete bundled yapi plugin compatibility`. Completed route families include user, group/project, collection/case, interface helpers/import/schema/swagger, search/follow/log, open API baseline, test utility routes, LDAP disabled response, and bundled `plugin/advmock/case/list`. Verified with `go test ./...`, `make api-generate` with no drift, and `make verify APIMIND_API_PORT=8889 YAPI_WEB_PORT=4001`. Remaining P3 scope is limited to real LDAP binding, arbitrary old Node plugin runtime/export/import routes, WebSocket conflict collaboration, and deeper OpenAPI `import_data` plugin-specific import parsing.

**Architecture:** Use `apimind/js-server/router.js` plus `apimind/js-server/controllers/*.js` as the route and behavior source of truth. Use `yapi/client/**` and `apimind/js-client/**` only to identify Web-critical flows, not to remove API routes. Keep go-zero contracts in `apimind/docs/apis/*.api`, generated output in `apimind/api`, business behavior in `apimind/internal/service/*`, repositories in `apimind/internal/infra/persistence/mongo`, and reusable YApi compatibility code in `apimind/pkg/yapi/*`.

**Tech Stack:** Go 1.24, go-zero 1.9, MongoDB Go driver, existing `pkg/yapi/*` compatibility packages, original YApi Web client, Docker Compose dev stack.

---

## Scope

This plan finishes API compatibility from the old YApi router, not merely the currently generated Go contract.

Included:

- Build a route matrix from old `apimind/js-server/router.js` first, then compare old controllers, Web callers, current `.api` contracts, current Go handlers, and current logic files.
- Add missing core contracts such as `/api/open/project_interface_data`, `/api/open/run_auto_test`, `/api/open/import_data`, old `/api/test/*` helpers, `/api/user/project`, and old interface helper routes before implementing them.
- Remove generated `todo: add your logic here` stubs from executable non-P3 logic files.
- Implement user, group, project, interface, collection, case, follow, log, search, token, env, import, schema, open API, and bundled plugin compatibility routes.
- Add HTTP compatibility tests for each route family, using YApi envelope assertions and Mongo-backed persistence where behavior depends on old data layout.
- Keep `admin/admin` dev login as the smoke-test account.

Target status values in the matrix:

- `implemented`: route already works and has verification.
- `implement`: route must be implemented in this plan.
- `p3-deferred-with-compatible-response`: route is intentionally deferred, but the Go server must return a YApi-compatible disabled response where the old Web can call it over HTTP.
- `removed-with-evidence`: route is not implemented because old router/plugin docs prove it is outside this core server boundary; the matrix must cite that evidence.

Deferred P3 features:

- WebSocket conflict resolution and live collaboration.
- LDAP real directory binding beyond a compatible disabled response.
- Runtime loading of arbitrary old YApi plugins and plugin-defined export routes.
- Browser cross-request proxy replacement.

---

## Current Baseline

- `apimind/js-server/router.js` includes route groups `group`, `user`, `project`, `interface`, `col`, `test`, `open`, `log`, and `follow`.
- Old router includes open routes: `/api/open/project_interface_data`, `/api/open/run_auto_test`, and `/api/open/import_data`.
- Old router includes test helper routes under `/api/test/*`.
- Current `apimind/docs/apimind.api` does not yet include an `open` route group.
- `apimind/api/internal/logic/apimind` contains 83 logic files.
- 58 logic files still contain the goctl placeholder `todo: add your logic here`.
- Several routes are implemented directly in handlers for cookie/binary compatibility; those are allowed only where the handler has protocol-specific responsibilities.

Baseline commands:

```bash
cd /Users/xguo/jsgroup/apimind-dev
rg -n "open: \\[|projectInterfaceData|runAutoTest|importData" apimind/js-server/router.js
rg -n "/open/|project_interface_data|run_auto_test|import_data" apimind/docs/apis apimind/docs/apimind.api apimind/api/internal/handler/routes.go
rg -l "todo: add your logic" apimind/api/internal/logic/apimind | sort
```

Expected before Task 1: old open routes are found in `router.js`, missing or incomplete open routes are visible in current Go contracts, and unfinished logic stubs are listed.

---

## Task 1: Route and Behavior Matrix

**Files:**

- Create: `apimind/docs/audits/yapi-api-completeness-matrix.md`
- Modify: `apimind/docs/superpowers/plans/2026-05-19-yapi-api-completeness.md`
- Read: `apimind/js-server/router.js`
- Read: `apimind/js-server/controllers/*.js`
- Read: `yapi/client/**/*.js`
- Read: `apimind/js-client/**/*.js`
- Read: `apimind/docs/apis/*.api`
- Read: `apimind/api/internal/handler/routes.go`

- [ ] **Step 1: Generate source lists from the old router first**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  rg -n "routerConfig|action:|path:|method:|addPluginRouter|prefix: '/open/'" apimind/js-server/router.js > /tmp/yapi-old-router.txt
  rg -n "async [A-Za-z0-9_]+\\(|class .*Controller|@interface|createAction\\(" apimind/js-server/controllers > /tmp/yapi-old-controllers.txt
  rg -n "axios\\.(get|post|put|delete)|fetch\\(|buildApiUrl\\(|buildWsUrl\\(|buildMockUrl\\(" yapi/client apimind/js-client > /tmp/yapi-web-callers.txt
  rg -n "@handler|Path:" apimind/docs/apimind.api apimind/api/internal/handler/routes.go > /tmp/apimind-route-sources.txt
  rg -l "todo: add your logic" apimind/api/internal/logic/apimind | sort > /tmp/apimind-logic-stubs.txt
  ```

  Expected: `/tmp/yapi-old-router.txt` includes every old route group, including `open`; `/tmp/apimind-route-sources.txt` shows the current Go route surface.

- [ ] **Step 2: Create the matrix**

  Write `apimind/docs/audits/yapi-api-completeness-matrix.md` with one row per old router route and plugin route category:

  ```markdown
  # YApi API Completeness Matrix

  | Area | Method | Route | Old router action | Old controller | Web caller | Go contract | Current implementation | Target status | Evidence |
  | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
  | user | GET | /api/user/status | user.checkLogin | apimind/js-server/controllers/user.js | yapi/client/reducer/modules/user.js | apimind/docs/apis/user.api | implemented | implemented | handler test covers unauthenticated envelope |
  | open | GET | /api/open/project_interface_data | open.projectInterfaceData | apimind/js-server/controllers/open.js | external/open API | missing | missing | implement | old router exposes open API |
  ```

  The matrix must not infer removal from lack of Web caller. A route may be `removed-with-evidence` only when the evidence column cites the old plugin mechanism or another concrete source showing it is not a core server route.

- [ ] **Step 3: Verify no ambiguous route classification remains**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  rg -n "unknown|unclear|TBD|TODO|obsolete-not-web-called" apimind/docs/audits/yapi-api-completeness-matrix.md
  ```

  Expected: no matches.

- [ ] **Step 4: Commit the audit**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  git add apimind/docs/audits/yapi-api-completeness-matrix.md apimind/docs/superpowers/plans/2026-05-19-yapi-api-completeness.md
  git commit -m "docs: map yapi api completeness work"
  ```

---

## Task 2: User, Auth, and Avatar Completion

**Files:**

- Modify: `apimind/api/internal/logic/apimind/registerlogic.go`
- Modify: `apimind/api/internal/logic/apimind/logoutlogic.go`
- Modify: `apimind/api/internal/logic/apimind/finishstudylogic.go`
- Modify: `apimind/api/internal/logic/apimind/listuserslogic.go`
- Modify: `apimind/api/internal/logic/apimind/searchuserslogic.go`
- Modify: `apimind/api/internal/logic/apimind/finduserlogic.go`
- Modify: `apimind/api/internal/logic/apimind/updateuserlogic.go`
- Modify: `apimind/api/internal/logic/apimind/deleteuserlogic.go`
- Modify: `apimind/api/internal/logic/apimind/changepasswordlogic.go`
- Modify: `apimind/docs/apis/user.api`
- Modify generated files under: `apimind/api` if `/api/user/project` is added.
- Modify: `apimind/api/internal/handler/apimind/uploadavatarhandler.go`
- Modify: `apimind/api/internal/handler/apimind/getavatarhandler.go`
- Modify: `apimind/internal/service/user/service.go`
- Modify: `apimind/internal/infra/persistence/mongo/user_repo.go`
- Create or modify: `apimind/api/internal/handler/apimind/user_compat_test.go`

- [ ] **Step 1: Add HTTP tests for the user family**

  Cover:

  - `POST /api/user/reg` creates a normal `member` user with YApi password hash and cookies.
  - `GET /api/user/logout` clears YApi cookies.
  - `GET /api/user/up_study` marks current user `study=true`.
  - `GET /api/user/list`, `GET /api/user/search`, and `GET /api/user/find` return YApi-shaped user data.
  - `POST /api/user/update`, `POST /api/user/change_password`, and `POST /api/user/del` persist to the `user` collection.
  - `GET /api/user/project` returns the old user project list shape.
  - `POST /api/user/upload_avatar` stores image payload and `GET /api/user/avatar` returns binary or the old default behavior.

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/apimind
  go test ./api/internal/handler/apimind -run 'User|Login|Logout|Avatar' -count=1
  ```

  Expected before implementation: tests fail on unimplemented routes or missing persistence behavior.

- [ ] **Step 2: Add missing user project contract if absent**

  Add `/api/user/project` to `apimind/docs/apis/user.api`, import it from `apimind/docs/apimind.api`, and run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  make api-generate
  git diff -- apimind/docs/apimind.api apimind/api/internal/handler/routes.go apimind/api/internal/types/types.go
  ```

  Expected: diff adds only the user project route, generated handler, generated logic stub, and generated types.

- [ ] **Step 3: Implement user service and repository methods**

  Add focused methods rather than embedding Mongo filters in handlers:

  - `ListWithPaging`
  - `Search`
  - `FindByID`
  - `UpdateProfile`
  - `UpdatePassword`
  - `Delete`
  - `ListProjectsByUser`
  - `SaveAvatar`
  - `GetAvatar`

  Preserve existing YApi fields and do not add soft-delete fields.

- [ ] **Step 4: Wire logic files**

  Replace each user logic stub with calls into `svcCtx.UserService`. Keep cookie setting and binary response details in handlers where needed.

- [ ] **Step 5: Verify user family**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/apimind
  go test ./api/internal/handler/apimind -run 'User|Login|Logout|Avatar' -count=1
  rg -n "todo: add your logic" api/internal/logic/apimind/*user*logic.go api/internal/logic/apimind/*avatar*logic.go api/internal/logic/apimind/*password*logic.go api/internal/logic/apimind/logoutlogic.go api/internal/logic/apimind/registerlogic.go
  ```

  Expected: tests pass; search has no matches for the user files.

- [ ] **Step 6: Verify API generation is clean after user contract changes**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  make api-generate
  git diff --exit-code -- apimind/api apimind/docs
  ```

  Expected: no generated drift remains.

- [ ] **Step 7: Commit user completion**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  git add apimind/api apimind/internal apimind/pkg
  git commit -m "feat: complete yapi user api family"
  ```

---

## Task 3: Group and Project Management Completion

**Files:**

- Modify: `apimind/api/internal/logic/apimind/addgroupmemberlogic.go`
- Modify: `apimind/api/internal/logic/apimind/delgroupmemberlogic.go`
- Modify: `apimind/api/internal/logic/apimind/changegroupmemberrolelogic.go`
- Modify: `apimind/api/internal/logic/apimind/getgroupmemberslogic.go`
- Modify: `apimind/api/internal/logic/apimind/copyprojectlogic.go`
- Modify: `apimind/api/internal/logic/apimind/addprojectmemberlogic.go`
- Modify: `apimind/api/internal/logic/apimind/delprojectmemberlogic.go`
- Modify: `apimind/api/internal/logic/apimind/changeprojectmemberrolelogic.go`
- Modify: `apimind/api/internal/logic/apimind/changeprojectmemberemailnoticelogic.go`
- Modify: `apimind/api/internal/logic/apimind/getprojectmemberslogic.go`
- Modify: `apimind/api/internal/logic/apimind/updateenvlogic.go`
- Modify: `apimind/api/internal/logic/apimind/getenvlogic.go`
- Modify: `apimind/api/internal/logic/apimind/gettokenlogic.go`
- Modify: `apimind/api/internal/logic/apimind/updatetokenlogic.go`
- Modify: `apimind/api/internal/logic/apimind/updateprojecttaglogic.go`
- Modify: `apimind/api/internal/logic/apimind/upsetprojectlogic.go`
- Modify: `apimind/internal/service/group/service.go`
- Modify: `apimind/internal/service/project/service.go`
- Modify: `apimind/internal/infra/persistence/mongo/group_repo.go`
- Modify: `apimind/internal/infra/persistence/mongo/project_repo.go`
- Create or modify: `apimind/api/internal/handler/apimind/project_compat_test.go`

- [ ] **Step 1: Add HTTP tests for membership, env, token, and project copy**

  Tests must prove:

  - Adding/removing/changing group members mutates `group.members`.
  - Adding/removing/changing project members mutates `project.members`.
  - `get_env` and `up_env` preserve old `env` array structure.
  - `token` and `update_token` use the existing `token` collection and AES-compatible token package.
  - `copy` duplicates project, categories, and interfaces with new numeric IDs.

- [ ] **Step 2: Implement service methods**

  Keep role checks minimal but compatible: owner/admin can mutate, members can read, missing permission returns old YApi error envelope.

- [ ] **Step 3: Wire logic files**

  Replace all group/project management stubs with service calls and YApi response builders.

- [ ] **Step 4: Verify group/project family**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/apimind
  go test ./api/internal/handler/apimind -run 'Group|Project|Token|Env' -count=1
  rg -n "todo: add your logic" api/internal/logic/apimind/*group*logic.go api/internal/logic/apimind/*project*logic.go api/internal/logic/apimind/*token*logic.go api/internal/logic/apimind/getenvlogic.go api/internal/logic/apimind/updateenvlogic.go
  ```

  Expected: tests pass; search has no matches for the target files.

- [ ] **Step 5: Commit group/project completion**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  git add apimind/api apimind/internal apimind/pkg
  git commit -m "feat: complete yapi group project api family"
  ```

---

## Task 4: Collection and Case API Completion

**Files:**

- Modify: `apimind/api/internal/logic/apimind/addcollogic.go`
- Modify: `apimind/api/internal/logic/apimind/updatecollogic.go`
- Modify: `apimind/api/internal/logic/apimind/deletecollogic.go`
- Modify: `apimind/api/internal/logic/apimind/listcollectionslogic.go`
- Modify: `apimind/api/internal/logic/apimind/getcaselogic.go`
- Modify: `apimind/api/internal/logic/apimind/listcaseslogic.go`
- Modify: `apimind/api/internal/logic/apimind/listcaseenvslogic.go`
- Modify: `apimind/api/internal/logic/apimind/listcasesbyvarparamslogic.go`
- Modify: `apimind/api/internal/logic/apimind/addcaselogic.go`
- Modify: `apimind/api/internal/logic/apimind/addcaselistlogic.go`
- Modify: `apimind/api/internal/logic/apimind/clonecaselistlogic.go`
- Modify: `apimind/api/internal/logic/apimind/deletecaselogic.go`
- Modify: `apimind/api/internal/logic/apimind/updatecaselogic.go`
- Modify: `apimind/api/internal/logic/apimind/updatecaseindexlogic.go`
- Modify: `apimind/api/internal/logic/apimind/updatecolindexlogic.go`
- Modify: `apimind/internal/service/col/service.go`
- Modify: `apimind/internal/infra/persistence/mongo/interface_col_repo.go`
- Modify: `apimind/internal/infra/persistence/mongo/interface_case_repo.go`
- Create or modify: `apimind/api/internal/handler/apimind/col_compat_test.go`

- [ ] **Step 1: Add collection/case HTTP tests**

  Cover create, update, delete, list, order update, case clone, case bulk add, env listing, and var-params filtering.

- [ ] **Step 2: Implement collection repository operations**

  Preserve `interface_col` collection fields: `uid`, `project_id`, `name`, `desc`, `case_env`, `index`, `add_time`, `up_time`.

- [ ] **Step 3: Implement case repository operations**

  Preserve `interface_case` fields: `uid`, `col_id`, `project_id`, `interface_id`, `case_name`, `req_*`, `expect`, `index`, `add_time`, `up_time`.

- [ ] **Step 4: Wire logic files**

  Return old response shapes for collection lists and case lists so YApi Web reducers do not need changes.

- [ ] **Step 5: Verify collection/case family**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/apimind
  go test ./api/internal/handler/apimind -run 'Col|Case' -count=1
  rg -n "todo: add your logic" api/internal/logic/apimind/*col*logic.go api/internal/logic/apimind/*case*logic.go
  ```

  Expected: tests pass; search has no matches for the target files.

- [ ] **Step 6: Commit collection/case completion**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  git add apimind/api apimind/internal apimind/pkg
  git commit -m "feat: complete yapi collection case api family"
  ```

---

## Task 5: Core Interface Helper, Import, Schema, and Swagger Completion

**Files:**

- Modify: `apimind/docs/apis/interface.api`
- Modify generated files under: `apimind/api` if old interface helper routes are added.
- Modify: `apimind/api/internal/logic/apimind/saveimportdatalogic.go`
- Modify: `apimind/api/internal/logic/apimind/interuploadlogic.go`
- Modify: `apimind/api/internal/logic/apimind/schema2jsonlogic.go`
- Modify: `apimind/api/internal/logic/apimind/getswaggerurldatalogic.go`
- Modify: `apimind/internal/service/interface/service.go`
- Modify: `apimind/internal/service/project/service.go`
- Modify: `apimind/internal/infra/persistence/mongo/interface_repo.go`
- Modify: `apimind/internal/infra/persistence/mongo/interface_cat_repo.go`
- Create or modify: `apimind/api/internal/handler/apimind/import_schema_compat_test.go`

- [ ] **Step 1: Add import/schema/swagger tests**

  Cover:

  - `GET /api/interface/getCatMenu` returns all project categories and interfaces in old project data shape.
  - `GET /api/interface/list_open` returns open interfaces only.
  - `GET /api/interface/get_custom_field` returns custom field metadata or the old empty-compatible shape.
  - `POST /api/interface/save` imports YApi/interface JSON into existing project categories and interfaces.
  - `POST /api/interface/interUpload` imports uploaded interface data.
  - `POST /api/interface/schema2json` returns mock JSON using current `pkg/yapi/mockschema`.
  - `GET /api/project/swagger_url` fetches and parses swagger JSON when configured.

- [ ] **Step 2: Add missing interface helper contracts if absent**

  Add old helper routes from `apimind/js-server/router.js` to `apimind/docs/apis/interface.api` except `download_crx`, which is documented as `removed-with-evidence` because the Web caller is commented and the route serves the legacy browser extension artifact.

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  make api-generate
  git diff -- apimind/docs/apimind.api apimind/api/internal/handler/routes.go apimind/api/internal/types/types.go
  ```

  Expected: diff adds only `getCatMenu`, `list_open`, and `get_custom_field` contracts and generated files.

- [ ] **Step 3: Implement import and schema service methods**

  Keep import parsers explicit: YApi JSON first, Swagger/OpenAPI JSON second. Do not add Postman/HAR support in this task unless Task 1 matrix proves a core route requires it.

- [ ] **Step 4: Wire logic files**

  Replace import/schema/swagger stubs with service calls and YApi response builders.

- [ ] **Step 5: Verify interface helper/import/schema/swagger**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/apimind
  go test ./api/internal/handler/apimind -run 'Import|Schema|Swagger|CatMenu|ListOpen|CustomField' -count=1
  rg -n "todo: add your logic" api/internal/logic/apimind/saveimportdatalogic.go api/internal/logic/apimind/interuploadlogic.go api/internal/logic/apimind/schema2jsonlogic.go api/internal/logic/apimind/getswaggerurldatalogic.go api/internal/logic/apimind/*catmenu*logic.go api/internal/logic/apimind/*open*logic.go api/internal/logic/apimind/*custom*logic.go
  ```

  Expected: tests pass; search has no matches for the target files.

- [ ] **Step 6: Verify API generation is clean after interface contract changes**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  make api-generate
  git diff --exit-code -- apimind/api apimind/docs
  ```

  Expected: no generated drift remains.

- [ ] **Step 7: Commit interface helper/import/schema/swagger completion**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  git add apimind/api apimind/internal apimind/pkg
  git commit -m "feat: complete yapi interface helper api family"
  ```

---

## Task 6: Search, Follow, and Log Completion

**Files:**

- Modify: `apimind/api/internal/logic/apimind/searchlogic.go`
- Modify: `apimind/api/internal/logic/apimind/addfollowlogic.go`
- Modify: `apimind/api/internal/logic/apimind/delfollowlogic.go`
- Modify: `apimind/api/internal/logic/apimind/getfollowlistlogic.go`
- Modify: `apimind/api/internal/logic/apimind/listlogsbyupdatelogic.go`
- Modify: `apimind/internal/service/project/service.go`
- Modify: `apimind/internal/infra/persistence/mongo/follow_repo.go`
- Modify: `apimind/internal/infra/persistence/mongo/log_repo.go`
- Create or modify: `apimind/api/internal/handler/apimind/search_follow_log_compat_test.go`

- [ ] **Step 1: Add tests for search, follow, and log**

  Cover:

  - `GET /api/project/search` returns mixed group/project/interface results in old response shape.
  - `POST /api/follow/add`, `POST /api/follow/del`, and `GET /api/follow/list` persist to `follow`.
  - `GET /api/log/list_by_update` returns latest update rows.

- [ ] **Step 2: Implement search, follow, and log services**

  Search must query existing Mongo collections without introducing new index-only storage. Follow and log must use old collection names and field shapes.

- [ ] **Step 3: Wire logic files**

  Replace search/follow/log stubs with service calls and YApi response builders.

- [ ] **Step 4: Verify search/follow/log**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/apimind
  go test ./api/internal/handler/apimind -run 'Search|Follow|Log' -count=1
  rg -n "todo: add your logic" api/internal/logic/apimind/searchlogic.go api/internal/logic/apimind/*follow*logic.go api/internal/logic/apimind/listlogsbyupdatelogic.go
  ```

  Expected: tests pass; search has no matches for the target files.

- [ ] **Step 5: Commit search/follow/log completion**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  git add apimind/api apimind/internal
  git commit -m "feat: complete yapi search follow log api family"
  ```

---

## Task 7: Open API Contract and Implementation

**Files:**

- Create: `apimind/docs/apis/open.api`
- Modify: `apimind/docs/apimind.api`
- Modify generated files under: `apimind/api`
- Modify: `apimind/api/internal/svc/servicecontext.go`
- Modify: `apimind/internal/service/col/service.go`
- Modify: `apimind/internal/service/interface/service.go`
- Modify: `apimind/internal/infra/persistence/mongo/token_repo.go`
- Create or modify: `apimind/api/internal/handler/apimind/open_compat_test.go`

- [ ] **Step 1: Add open API contract**

  Add `apimind/docs/apis/open.api` for:

  ```go
  @handler GetOpenProjectInterfaceData
  get /open/project_interface_data (OpenProjectInterfaceDataReq) returns (YapiResp)

  @handler RunOpenAutoTest
  get /open/run_auto_test (OpenRunAutoTestReq) returns (YapiResp)

  @handler ImportOpenData
  post /open/import_data (OpenImportDataReq) returns (YapiResp)
  ```

  Request types must include old parameters from `apimind/js-server/controllers/open.js`: `id`, `token`, `mode`, `type`, `json`, `merge`, and project identifiers as needed by the old controller.

- [ ] **Step 2: Regenerate API and verify generated drift is intentional**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  make api-generate
  git diff -- apimind/docs/apimind.api apimind/api/internal/handler/routes.go apimind/api/internal/types/types.go
  ```

  Expected: diff adds only open route contracts, generated handlers, generated logic stubs, and generated types.

- [ ] **Step 3: Add open API tests**

  Cover:

  - `GET /api/open/project_interface_data` validates token and returns project/interface data in old export shape.
  - `GET /api/open/run_auto_test` validates token and executes the existing collection runner.
  - `POST /api/open/import_data` validates token and imports supported YApi JSON into the target project.
  - Invalid token returns YApi envelope error, not go-zero default error.

- [ ] **Step 4: Implement open API services and logic**

  Reuse existing token repository, project/interface repositories, and collection runner. Do not add plugin import handlers here; plugin-specific import types stay in Task 9.

- [ ] **Step 5: Verify open API**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/apimind
  go test ./api/internal/handler/apimind -run 'Open|AutoTest|ImportData' -count=1
  rg -n "todo: add your logic" api/internal/logic/apimind/*open*logic.go api/internal/logic/apimind/*autotest*logic.go api/internal/logic/apimind/*import*logic.go
  ```

  Expected: tests pass; search has no matches for generated open API logic files.

- [ ] **Step 6: Verify API generation is clean after implementation**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  make api-generate
  git diff --exit-code -- apimind/api apimind/docs
  ```

  Expected: no generated drift remains.

- [ ] **Step 7: Commit open API completion**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  git add apimind/docs apimind/api apimind/internal
  git commit -m "feat: complete yapi open api family"
  ```

---

## Task 8: Old Test Utility Routes

**Files:**

- Create: `apimind/docs/apis/test.api`
- Modify: `apimind/docs/apimind.api`
- Modify generated files under: `apimind/api`
- Create or modify: `apimind/api/internal/handler/apimind/test_compat_test.go`

- [ ] **Step 1: Add test API contract**

  Add `apimind/docs/apis/test.api` for old routes in `apimind/js-server/controllers/test.js`:

  - `GET /test/get`
  - `POST /test/post`
  - `PUT /test/put`
  - `DELETE /test/delete`
  - `HEAD /test/head`
  - `OPTIONS /test/options`
  - `PATCH /test/patch`
  - `POST /test/files/upload`
  - `POST /test/single/upload`
  - `POST /test/http/code`
  - `POST /test/raw`
  - `GET /test/response`

- [ ] **Step 2: Regenerate API and verify generated drift is intentional**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  make api-generate
  git diff -- apimind/docs/apimind.api apimind/api/internal/handler/routes.go apimind/api/internal/types/types.go
  ```

  Expected: diff adds only test route contracts, generated handlers, generated logic stubs, and generated types.

- [ ] **Step 3: Add test utility route tests**

  Cover echo behavior for GET/POST/PUT/PATCH/DELETE, status override for `/api/test/http/code`, raw body echo for `/api/test/raw`, and the non-envelope object response for `/api/test/response`.

- [ ] **Step 4: Implement test utility logic**

  Match old `controllers/test.js` behavior. These routes are utility compatibility routes and must not require login.

- [ ] **Step 5: Verify test utility routes**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/apimind
  go test ./api/internal/handler/apimind -run 'TestUtility|TestRoute' -count=1
  rg -n "todo: add your logic" api/internal/logic/apimind/*test*logic.go
  ```

  Expected: tests pass; search has no matches for generated test route logic files.

- [ ] **Step 6: Verify API generation is clean after test contract changes**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  make api-generate
  git diff --exit-code -- apimind/api apimind/docs
  ```

  Expected: no generated drift remains.

- [ ] **Step 7: Commit test route completion**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  git add apimind/docs apimind/api
  git commit -m "feat: complete yapi test utility routes"
  ```

---

## Task 9: Bundled Plugin Compatibility and P3 Boundaries

**Files:**

- Modify: `apimind/api/internal/logic/apimind/loginbyldaplogic.go`
- Modify: `apimind/api/internal/logic/apimind/listadvmockcaseslogic.go`
- Modify: `apimind/docs/apis/plugin.api`
- Modify generated files under: `apimind/api` if `plugin.api` changes.
- Modify: `apimind/docs/audits/yapi-api-completeness-matrix.md`
- Modify: `apimind/docs/designs/yapi-compatible-gozero-spec.md`
- Create or modify: `apimind/api/internal/handler/apimind/plugin_p3_compat_test.go`

- [ ] **Step 1: Return compatible disabled response for LDAP**

  `POST /api/user/login_by_ldap` must return YApi envelope with LDAP disabled message when `Yapi.LDAPEnabled=false`, not an empty 200 response.

- [ ] **Step 2: Implement bundled advanced mock list route**

  `/api/plugin/advmock/case/list` is already in current Go contract and is used by bundled advanced mock client code. Implement it as a core bundled plugin compatibility route, not as arbitrary plugin runtime loading.

- [ ] **Step 3: Document WebSocket conflict route as P3**

  Document `/api/interface/solve_conflict` as `p3-deferred-with-compatible-response` only if an HTTP fallback is required; otherwise mark it `removed-with-evidence` because the old caller uses WebSocket via `buildWsUrl`.

- [ ] **Step 4: Document arbitrary plugin export/import routes**

  Matrix rows for routes like `/api/plugin/export/*` must be `removed-with-evidence` or `p3-deferred-with-compatible-response`, with evidence from `apimind/js-client/plugin.js`, `yapi/client/plugin.js`, and old plugin registration in `apimind/js-server/router.js`.

- [ ] **Step 5: Verify plugin/P3 boundary**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/apimind
  go test ./api/internal/handler/apimind -run 'LDAP|Plugin|AdvMock|P3' -count=1
  rg -n "todo: add your logic" api/internal/logic/apimind/loginbyldaplogic.go api/internal/logic/apimind/listadvmockcaseslogic.go
  ```

  Expected: tests pass; search has no matches for the target files.

- [ ] **Step 6: Verify API generation if plugin contract changed**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  make api-generate
  git diff --exit-code -- apimind/api apimind/docs
  ```

  Expected: no generated drift remains.

- [ ] **Step 7: Commit plugin/P3 boundary cleanup**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  git add apimind/api apimind/docs apimind/internal
  git commit -m "feat: complete bundled yapi plugin compatibility"
  ```

---

## Task 10: Full API Verification and Frontend Smoke

**Files:**

- Modify: `apimind/docs/designs/yapi-compatible-gozero-spec.md`
- Modify: `apimind/docs/audits/yapi-api-completeness-matrix.md`
- Modify: `apimind/docs/superpowers/plans/2026-05-19-yapi-api-completeness.md`

- [ ] **Step 1: Run full Go tests**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/apimind
  go test ./...
  ```

  Expected: all packages pass.

- [ ] **Step 2: Verify generated API is deterministic**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  make api-generate
  git diff --exit-code -- apimind/api apimind/docs
  ```

  Expected: no generated drift remains after committed updates.

- [ ] **Step 3: Run root verification**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  make verify APIMIND_API_PORT=8889 YAPI_WEB_PORT=4001
  ```

  Expected: Compose config validates and `cd apimind && go test ./...` passes.

- [ ] **Step 4: Run live smoke against Docker Compose**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  make dev APIMIND_API_PORT=8889 YAPI_WEB_PORT=4001
  curl -sS -i -X POST http://127.0.0.1:8889/api/user/login -H 'Content-Type: application/json' -d '{"email":"admin","password":"admin"}'
  curl -sS http://127.0.0.1:8889/api/user/status
  ```

  Expected: login returns HTTP 200 with `errcode:0` and `_yapi_token` / `_yapi_uid` cookies; status returns YApi envelope.

- [ ] **Step 5: Run Web-critical API smoke**

  Using the authenticated cookies from Step 4, exercise the real Web flow:

  - create group with `/api/group/add`;
  - create project with `/api/project/add`;
  - update project env with `/api/project/up_env`;
  - create interface category with `/api/interface/add_cat`;
  - create interface with `/api/interface/add`;
  - update interface with `/api/interface/up`;
  - read menu/list/detail with `/api/interface/list_menu`, `/api/interface/list`, and `/api/interface/get`;
  - create collection with `/api/col/add_col`;
  - add case with `/api/col/add_case`;
  - run collection through `/api/open/run_auto_test`;
  - call mock URL through `/mock/{project_id}{basepath}{api_path}`;
  - call `/api/open/project_interface_data`;
  - call representative `/api/test/get`, `/api/test/post`, and `/api/test/response`;
  - call LDAP and P3/plugin deferred routes and assert YApi-compatible disabled or documented response.

  Expected: no 404, no empty 200, no go-zero default error body, and no frontend-crashing missing `errcode/errmsg/data` shape for JSON APIs.

- [ ] **Step 6: Verify no unfinished executable stubs remain**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  rg -n "todo: add your logic|TBD|not implemented|未实现" apimind/api apimind/internal apimind/pkg
  ```

  Expected: no matches in executable Go implementation.

- [ ] **Step 7: Update completion docs**

  Update the spec and matrix with completed commands, commit hashes, Web smoke endpoints, and final P3-only gap list.

- [ ] **Step 8: Commit final verification docs**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  git add apimind/docs
  git commit -m "docs: record yapi api completeness verification"
  ```

---

## Execution Order

1. Task 1 first, because it makes old router coverage the acceptance source and prevents guessing from the incomplete Go contract.
2. Task 2 and Task 3 can run independently after Task 1 if workers own disjoint files.
3. Task 4 depends on project/interface basics being stable.
4. Task 5 depends on interface/project repositories from Tasks 3 and 4.
5. Task 6 can run after Task 2 and Task 3 because search/follow/log depend on users, projects, groups, and interfaces.
6. Task 7 depends on Tasks 3, 4, and 5 because open export/import/runner compose project, interface, token, and collection data.
7. Task 8 can run after Task 1 because old test utilities are self-contained.
8. Task 9 can run after Task 1, but final verification should wait until Tasks 2-8 finish.
9. Task 10 runs last.

## Self-Review

- Spec coverage: The plan now covers old router groups `user`, `group`, `project`, `interface`, `col`, `follow`, `log`, `test/open-adjacent runner`, `open`, and bundled plugin compatibility. P3 features remain explicitly named and excluded with matrix evidence requirements.
- Review correction: The plan no longer treats current `.api` coverage as complete. It explicitly adds missing open API contract work and disallows `obsolete-not-web-called`.
- Verification coverage: API generation checks are included in every task that may modify contracts, and final smoke covers real Web-critical workflows beyond login.
- Type consistency: The plan preserves current go-zero contract ownership in `docs/apis/*.api`, generated output in `api/`, business services in `internal/service`, Mongo repositories in `internal/infra/persistence/mongo`, and shared YApi compatibility packages in `pkg/yapi`.
