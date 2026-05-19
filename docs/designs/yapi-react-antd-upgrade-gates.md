# YApi React And Antd Upgrade Gates

## Rule

React and antd upgrades are high-risk and must not be combined in one commit.

YApi Web remains the maintained frontend. These gates are intended to protect the existing YApi routes, forms, interface editor, mock server entry points, mock client/test collection flows, and Mongo-compatible backend contract while dependencies move forward.

## Current Risk Snapshot

The current YApi Web codebase still has broad React 16 and antd 3 coupling:

- Legacy lifecycle methods appear in 41 files under `yapi/client` and `yapi/exts`.
- antd 3 form APIs such as `Form.create` and `getFieldDecorator` appear in 15 files.
- antd 3 icon usage such as `<Icon type="...">` appears in 41 files.
- antd table, select, tabs, tree, upload, and modal surfaces appear in 42 files.

These counts were generated with:

```bash
rg -l "componentWillMount|componentWillReceiveProps|componentWillUpdate|UNSAFE_component" yapi/client yapi/exts --glob '!node_modules/**' | sort | wc -l
rg -l "Form\.create|getFieldDecorator" yapi/client yapi/exts --glob '!node_modules/**' | sort | wc -l
rg -l "<Icon\b|Icon\s*\(" yapi/client yapi/exts --glob '!node_modules/**' | sort | wc -l
rg -l "<Table\b|<Select\b|<Tabs\b|<Tree\b|<Upload\b|<Modal\b|Modal\." yapi/client yapi/exts --glob '!node_modules/**' | sort | wc -l
```

## React Gate

React upgrade work can begin only after all of these are true:

- Vite build passes with the current YApi Web entry.
- `make dev` plus `make web-dev` starts MongoDB, apimind, and local YApi Web.
- `npm run smoke:dev` passes.
- `npm run smoke:deps` passes against the Vite proxy and against explicit `APIMIND_API_BASE_URL`.
- Editor module smoke passes.
- Editor save smoke is verified in a browser: edit interface remarks, save, reload, and confirm the saved content.
- A tracked remediation list exists for every legacy lifecycle hit from:

  ```bash
  rg -n "componentWillMount|componentWillReceiveProps|componentWillUpdate|UNSAFE_component" yapi/client yapi/exts --glob '!node_modules/**'
  ```

- Route smoke covers at least login, home, group, project, interface list, interface detail, interface edit, interface run, member management, and test collection.
- The React upgrade commit contains React-family packages only. Do not include antd, axios, mockjs, schema editor, or backend contract changes in the same commit.

## React Verification

Run before committing a React-family upgrade:

```bash
cd /Users/xguo/jsgroup/apimind-dev/yapi
npx vite build --outDir /tmp/yapi-vite-build --emptyOutDir true
YAPI_WEB_BASE_URL=http://127.0.0.1:4001 npm run smoke:dev
YAPI_WEB_BASE_URL=http://127.0.0.1:4001 APIMIND_API_BASE_URL=http://127.0.0.1:8889 npm run smoke:deps
YAPI_WEB_BASE_URL=http://127.0.0.1:4001 npm run smoke:editor-module
```

Manual browser verification must then cover:

- login with `admin/admin`;
- project list and group navigation;
- create or open a project;
- create an interface;
- edit and save an interface;
- open the interface run page;
- member management;
- test collection/mock client run;
- mock server URL request;
- one source edit that hot-reloads through the local Vite dev server.

React lifecycle warnings from old components are not acceptable as unresolved noise after the React gate. Each warning must either be fixed or listed with the exact file, component, and follow-up owner.

## Antd Gate

antd major upgrade work can begin only after the React gate is complete.

Before an antd major upgrade, create a migration plan for:

- `Form.create` and `getFieldDecorator` to the target antd form model;
- `Icon type="..."` to the target icon package and import style;
- modal form flows, including project settings, interface forms, group/member dialogs, and advanced mock dialogs;
- table renderers and row key behavior;
- select controls, multi-select controls, tabs, tree, upload, and popconfirm/modal confirm behavior;
- locale provider behavior currently routed through `client/shims/LocaleProvider.js`;
- antd CSS import and theme compatibility with existing Sass/Less.

The antd upgrade commit must not include React-family package upgrades. If the target antd version requires a newer React baseline, complete that React upgrade first and commit it separately.

## Antd Verification

Run the same automatic checks as the React gate, then manually verify these UI surfaces:

- login and registration forms;
- add project and update project forms;
- project settings forms, including base path, project type, environment, request settings, data import/export, and token page;
- group settings and member management;
- interface list, category tree, add interface, edit interface, and interface detail tables;
- interface run page request editor;
- test collection list, case editor, and auto-test run;
- advanced mock plugin forms;
- swagger auto-sync plugin form;
- user profile upload.

## React 18 / Antd 6 Gate Result

Status: passed for the maintained YApi Web plus apimind local development path.

Completed scope:

- React runtime moved to React 18 `createRoot`.
- antd moved to `6.4.3` and icons moved to `@ant-design/icons` via `client/shims/antdIcon`.
- antd 3 `Form.create` / `getFieldDecorator` usage was removed.
- `json-schema-editor-visual` was replaced by the local `JsonSchemaEditor` wrapper around `jsoneditor` and AJV.
- Vite dev mode now uses an explicit frontend API base define and proxies both `/api` and `/mock`.

Required verification before further dependency waves:

```bash
cd /Users/xguo/jsgroup/apimind-dev/yapi
npm test
npx vite build --outDir /tmp/yapi-vite-build --emptyOutDir true
YAPI_WEB_BASE_URL=http://127.0.0.1:4001 npm run smoke:dev
YAPI_WEB_BASE_URL=http://127.0.0.1:4001 npm run smoke:editor-module
YAPI_WEB_BASE_URL=http://127.0.0.1:4001 APIMIND_API_BASE_URL=http://127.0.0.1:8889 npm run smoke:deps
```

Manual smoke minimum:

- login with `admin/admin`;
- member management page;
- interface preview, edit, and run tabs;
- test collection page;
- mock server URL through `http://127.0.0.1:4001/mock/...`;
- mock client / collection auto-test through `/api/open/run_auto_test`.

## Milkdown Gate

Milkdown can be introduced only for a new document management module.

Rules:

- Use an independent `DocEditor` wrapper.
- Use Markdown-first storage.
- Do not share editor state, storage fields, or migration paths with interface remarks or wiki remarks.
- Do not replace the existing TOAST UI editor shim as part of a Milkdown introduction.
- Keep document-management routes and persistence isolated from the YApi-compatible interface and mock flows.

Milkdown verification must include docs-only create, edit, save, reload, and Markdown export/import smoke before it is available outside the new document module.
