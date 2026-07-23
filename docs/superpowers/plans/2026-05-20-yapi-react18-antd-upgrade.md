# YApi React 18 And Antd Upgrade Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Upgrade the maintained YApi Web frontend to React 18 and a React-18-native antd stack, while removing or replacing dependencies that still pull React 16-era packages.

**Architecture:** Keep the existing YApi Web routes and UX, but migrate the framework foundation in controlled gates: dependency baseline, React 18 runtime, antd component compatibility layer, then antd component rewrites. Do not rebuild `webui`; preserve compatibility with the apimind YApi-compatible backend and MongoDB data shape.

**Tech Stack:** YApi Web, React 18.3.1, React DOM 18.3.1, antd 6.4.3 target, @ant-design/icons 6.2.3, Redux 4.2.1, react-redux 8.1.3, react-router-dom 5.3.4, Vite 5, TOAST UI Editor 3.2.2, jsoneditor 10.4.3, AJV 8.20.0, antd token theme, npm lockfile, local `make web-dev`.

---

## Decision Summary

Use React 18 as the target baseline.

Use antd 6 as the standard target because current npm metadata reports `antd@6.4.3` with peer dependencies `react >=18.0.0` and `react-dom >=18.0.0`. `antd@4.24.16` remains a fallback only if antd 6 migration blocks core YApi flows; it supports React >=16.9 but is not the final target.

Do not keep dependencies that hard-install old React:

- Remove `reactabular-table`, `reactabular-dnd`, `table-resolver`, `react-dnd`, and `react-dnd-html5-backend`.
- Remove `redux-devtools`, `redux-devtools-dock-monitor`, and `redux-devtools-log-monitor`.
- Replace `json-schema-editor-visual`; its latest published version is `2.0.0` and still depends on `react@^16.13.1`, `react-dom@^16.13.1`, `react-redux@^5.0.6`, and `antd@^4`.

Keep the upgrade split into small commits even if execution happens in one session. React and antd should not be mixed in a single commit unless a package peer dependency makes a temporary combined lockfile unavoidable.

## Current Baseline

Current YApi dependency state is already mid-upgrade:

```text
antd@3.26.20
react@17.0.2
react-dom@17.0.2
react-redux@7.2.9
recharts@2.15.4
json-schema-editor-visual@1.1.1
```

Current dirty YApi files must be handled before starting this plan:

```bash
cd /Users/xguo/jsgroup/apimind-dev/yapi
git status --short
```

Expected current dirty files:

```text
 M client/containers/DevTools/DevTools.js
 M client/containers/Project/Interface/InterfaceCol/InterfaceColContent.js
 M package-lock.json
 M package.json
 M vite.config.mjs
```

Important migration surface:

- `ReactDOM.render` exists in `yapi/client/index.jsx` and `yapi/client/Application.js`.
- `Form.create` or `getFieldDecorator` exists in 15 files.
- `Icon type="..."` exists in 41 files.
- antd imports exist in 89 frontend files.
- `LocaleProvider` compatibility is isolated in `yapi/client/shims/LocaleProvider.js`.

## Target Dependency Matrix

| Package | Target | Reason |
| --- | --- | --- |
| `react` | `18.3.1` | Latest React 18 line already confirmed available from npm. |
| `react-dom` | `18.3.1` | Must match React runtime and provide `createRoot`. |
| `antd` | `6.4.3` | Current npm latest, peer requires React 18. |
| `@ant-design/icons` | `6.2.3` | Replaces removed antd 3 `<Icon type="...">` API. |
| `redux` | `4.2.1` | Required by `react-redux@8.1.3`; existing `createStore` API remains available. |
| `react-redux` | `8.1.3` | Supports React 18 and Redux 4 without jumping to Redux 5. |
| `react-router-dom` | `5.3.4` | Keeps `BrowserRouter`, `Route`, and `Switch` style APIs while supporting React 18. |
| `recharts` | `2.15.4` | React 18-compatible without requiring React 19-oriented peer packages. |
| `@toast-ui/editor` | `3.2.2` | Official editor package replacing old vendored TUI editor files. |
| `jsoneditor` | `10.4.3` | React-independent JSON tree/code editor for schema editing replacement. |
| `ajv` | `8.20.0` | Modern JSON Schema validation for the replacement schema editor wrapper. |

## File Structure

Dependency and build files:

- Modify: `yapi/package.json`
- Modify: `yapi/package-lock.json`
- Modify: `yapi/vite.config.mjs`

React runtime files:

- Modify: `yapi/client/index.jsx`
- Modify: `yapi/client/Application.js`
- Modify: `yapi/client/components/MyPopConfirm/MyPopConfirm.js`
- Create: `yapi/client/shims/reactRoot.js`

antd migration files:

- Modify: `yapi/client/shims/LocaleProvider.js`
- Create: `yapi/client/shims/antdIcon.js`
- Create: `yapi/client/styles/antdTheme.js`
- Create: `yapi/client/styles/antd-overrides.scss`
- Modify: `yapi/client/styles/theme.less`
- Modify: `yapi/client/index.jsx`
- Modify: every file currently using `Form.create`, `getFieldDecorator`, or `Icon type`.

Schema editor replacement files:

- Create: `yapi/scripts/smoke/schema-editor-contract-smoke.mjs`
- Create: `yapi/client/components/JsonSchemaEditor/schemaContract.mjs`
- Create: `yapi/client/components/JsonSchemaEditor/JsonSchemaEditor.js`
- Create: `yapi/client/components/JsonSchemaEditor/JsonSchemaEditor.scss`
- Modify: `yapi/client/containers/Project/Interface/InterfaceList/InterfaceEditForm.js`

Verification files:

- Modify: `yapi/scripts/smoke/dependency-smoke.mjs`
- Modify: `yapi/scripts/smoke/dev-server-smoke.mjs`
- Modify: `apimind/docs/test-reports/yapi-web-dependency-modernization.md`
- Modify: `apimind/docs/designs/yapi-react-antd-upgrade-gates.md`

---

## Task 1: Freeze Baseline And Finish Existing Cleanup

**Files:**

- Modify: `yapi/client/containers/DevTools/DevTools.js`
- Modify: `yapi/client/containers/Project/Interface/InterfaceCol/InterfaceColContent.js`
- Modify: `yapi/package.json`
- Modify: `yapi/package-lock.json`
- Modify: `yapi/vite.config.mjs`

- [ ] **Step 1: Confirm the dirty baseline**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  git status --short
  npm ls react react-dom react-redux antd json-schema-editor-visual recharts --depth=0
  ```

  Expected:

  ```text
  react@17.0.2
  react-dom@17.0.2
  react-redux@7.2.9
  antd@3.26.20
  json-schema-editor-visual@1.1.1
  recharts@2.15.4
  ```

- [ ] **Step 2: Reinstall after the current package override**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  npm install --legacy-peer-deps
  ```

  Expected:

  - `package-lock.json` is consistent with `package.json`.
  - `npm ls react react-dom --depth=0` exits 0.

- [ ] **Step 3: Verify current cleanup before broader upgrades**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  npm test
  npx vite build --outDir /tmp/yapi-vite-build --emptyOutDir true
  npm run smoke:editor-module
  ```

  Expected:

  - `npm test` passes.
  - Vite build completes.
  - Editor module smoke completes.

- [ ] **Step 4: Commit the cleanup checkpoint**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  git add client/containers/DevTools/DevTools.js client/containers/Project/Interface/InterfaceCol/InterfaceColContent.js package.json package-lock.json vite.config.mjs
  git commit -m "chore: prepare yapi web for react upgrade"
  ```

  Expected:

  - A checkpoint commit exists before React 18 and antd work begins.

## Task 2: Upgrade React Runtime To React 18

**Files:**

- Modify: `yapi/package.json`
- Modify: `yapi/package-lock.json`
- Create: `yapi/client/shims/reactRoot.js`
- Modify: `yapi/client/index.jsx`
- Modify: `yapi/client/Application.js`
- Modify: `yapi/client/components/MyPopConfirm/MyPopConfirm.js`

- [ ] **Step 1: Install React 18**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  npm install react@18.3.1 react-dom@18.3.1 --save-dev --legacy-peer-deps
  ```

  Expected:

  - `package.json` contains `react@^18.3.1`.
  - `package.json` contains `react-dom@^18.3.1`.

- [ ] **Step 2: Add a root helper for dynamic mounts**

  Create `yapi/client/shims/reactRoot.js`:

  ```js
  import { createRoot } from 'react-dom/client';

  const roots = new WeakMap();

  export function renderInto(container, element) {
    let root = roots.get(container);
    if (!root) {
      root = createRoot(container);
      roots.set(container, root);
    }
    root.render(element);
    return root;
  }

  export function unmountFrom(container) {
    const root = roots.get(container);
    if (root) {
      root.unmount();
      roots.delete(container);
    }
  }
  ```

- [ ] **Step 3: Migrate the app entry**

  In `yapi/client/index.jsx`, replace:

  ```js
  import ReactDOM from 'react-dom';
  ```

  with:

  ```js
  import { renderInto } from './shims/reactRoot';
  ```

  Replace:

  ```js
  ReactDOM.render(
    <Provider store={store}>
      <LocaleProvider locale={zhCN}>
        <App />
      </LocaleProvider>
    </Provider>,
    document.getElementById('yapi')
  );
  ```

  with:

  ```js
  renderInto(
    document.getElementById('yapi'),
    <Provider store={store}>
      <LocaleProvider locale={zhCN}>
        <App />
      </LocaleProvider>
    </Provider>
  );
  ```

- [ ] **Step 4: Make route confirmation safe for React 18 unmounting**

  In `yapi/client/components/MyPopConfirm/MyPopConfirm.js`, replace:

  ```js
  yes = () => {
    this.props.callback(true);
    this.setState({ visible: false });
  }

  no = () => {
    this.props.callback(false);
    this.setState({ visible: false });
  }
  ```

  with:

  ```js
  complete = ok => {
    this.setState({ visible: false }, () => {
      this.props.callback(ok);
    });
  };

  yes = () => {
    this.complete(true);
  };

  no = () => {
    this.complete(false);
  };
  ```

  Expected:

  - The component updates its own state before the callback removes its React root.
  - No `setState` runs after `unmountFrom(container)`.

- [ ] **Step 5: Migrate router confirm dynamic render**

  In `yapi/client/Application.js`, replace:

  ```js
  import ReactDOM from 'react-dom';
  ```

  with:

  ```js
  import { renderInto, unmountFrom } from './shims/reactRoot';
  ```

  Replace `showConfirm` with:

  ```js
  showConfirm = (msg, callback) => {
    const container = document.createElement('div');
    document.body.appendChild(container);
    const close = ok => {
      callback(ok);
      unmountFrom(container);
      if (container.parentNode) {
        container.parentNode.removeChild(container);
      }
    };
    renderInto(container, <MyPopConfirm msg={msg} callback={close} />);
  };
  ```

- [ ] **Step 6: Verify React 18 entry migration**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  rg -n "ReactDOM\\.render|react-dom'" client
  npm ls react react-dom --depth=0
  npm test
  npx vite build --outDir /tmp/yapi-vite-build --emptyOutDir true
  ```

  Expected:

  - `rg` returns no `ReactDOM.render`.
  - `npm ls` shows React 18.3.1 and React DOM 18.3.1.
  - Tests and build pass.

- [ ] **Step 7: Commit React 18 runtime**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  git add package.json package-lock.json client/index.jsx client/Application.js client/components/MyPopConfirm/MyPopConfirm.js client/shims/reactRoot.js
  git commit -m "chore: upgrade yapi web to react 18"
  ```

## Task 3: Upgrade Redux And Router To React 18-Compatible Lines

**Files:**

- Modify: `yapi/package.json`
- Modify: `yapi/package-lock.json`
- Modify: `yapi/client/reducer/create.js`
- Modify: `yapi/client/containers/DevTools/DevTools.js`

- [ ] **Step 1: Upgrade Redux family**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  npm install redux@4.2.1 react-redux@8.1.3 react-router-dom@5.3.4 --save-dev --legacy-peer-deps
  ```

  Expected:

  - `redux@4.2.1` is installed.
  - `react-redux@8.1.3` is installed.
  - `react-router-dom@5.3.4` is installed.

- [ ] **Step 2: Keep DevTools disabled**

  Ensure `yapi/client/containers/DevTools/DevTools.js` exports a no-op enhancer:

  ```js
  export default function DevTools() {
    return null;
  }

  DevTools.instrument = function instrument() {
    return next => next;
  };
  ```

- [ ] **Step 3: Verify Redux and Router**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  npm ls redux react-redux react-router-dom --depth=0
  npm test
  npx vite build --outDir /tmp/yapi-vite-build --emptyOutDir true
  ```

  Expected:

  - Dependency tree shows only the target direct versions.
  - Login and route modules compile.

- [ ] **Step 4: Commit Redux and Router upgrade**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  git add package.json package-lock.json client/reducer/create.js client/containers/DevTools/DevTools.js
  git commit -m "chore: update yapi react state dependencies"
  ```

## Task 4: Replace React 16-Only Schema Editor Dependency

**Files:**

- Modify: `yapi/package.json`
- Modify: `yapi/package-lock.json`
- Create: `yapi/scripts/smoke/schema-editor-contract-smoke.mjs`
- Create: `yapi/client/components/JsonSchemaEditor/schemaContract.mjs`
- Create: `yapi/client/components/JsonSchemaEditor/JsonSchemaEditor.js`
- Create: `yapi/client/components/JsonSchemaEditor/JsonSchemaEditor.scss`
- Modify: `yapi/client/containers/Project/Interface/InterfaceList/InterfaceEditForm.js`

- [ ] **Step 1: Add schema editor contract helpers**

  Create `yapi/client/components/JsonSchemaEditor/schemaContract.mjs`:

  ```js
  export function parseSchema(text) {
    if (!text) {
      return {};
    }
    if (typeof text === 'object') {
      return text;
    }
    return JSON.parse(text);
  }

  export function serializeSchema(value) {
    return JSON.stringify(value || {}, null, 2);
  }
  ```

  Expected:

  - The schema parser and serializer are testable without mounting React or `jsoneditor`.
  - The React wrapper and smoke test use the same contract code.

- [ ] **Step 2: Add a schema editor contract smoke**

  Create `yapi/scripts/smoke/schema-editor-contract-smoke.mjs`:

  ```js
  import { parseSchema, serializeSchema } from '../../client/components/JsonSchemaEditor/schemaContract.mjs';

  const schema = {
    type: 'object',
    properties: {
      id: {
        type: 'integer',
        description: '用户 ID',
        mock: {
          mock: '@integer(1, 100)'
        }
      },
      name: {
        type: 'string',
        description: '用户名',
        mock: {
          mock: '@name'
        }
      }
    },
    required: ['id']
  };

  const schemaText = serializeSchema(schema);
  const parsed = parseSchema(schemaText);
  const roundTrip = parseSchema(serializeSchema(parsed));

  if (roundTrip.type !== 'object') {
    throw new Error('schema root type must be preserved');
  }

  if (roundTrip.properties.id.description !== '用户 ID') {
    throw new Error('schema description must be preserved');
  }

  if (roundTrip.properties.id.mock.mock !== '@integer(1, 100)') {
    throw new Error('YApi mock metadata must be preserved');
  }

  if (!roundTrip.required.includes('id')) {
    throw new Error('required fields must be preserved');
  }

  console.log('schema editor contract smoke passed');
  ```

  Add the script to `yapi/package.json`:

  ```json
  "smoke:schema-editor": "node scripts/smoke/schema-editor-contract-smoke.mjs"
  ```

  Expected:

  - The contract protects schema text round-trip, `required`, `description`, and YApi mock metadata using the same helper functions imported by the new wrapper.

- [ ] **Step 3: Install React-independent schema editor dependencies**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  npm uninstall json-schema-editor-visual
  npm install jsoneditor@10.4.3 ajv@8.20.0 --save --legacy-peer-deps
  ```

  Expected:

  - `json-schema-editor-visual` is absent from `package.json`.
  - `jsoneditor` and `ajv` are present in runtime dependencies because the browser bundle imports them.

- [ ] **Step 4: Add a contract-preserving React 18 wrapper component**

  Create `yapi/client/components/JsonSchemaEditor/JsonSchemaEditor.js`:

  ```js
  import React, { PureComponent as Component } from 'react';
  import PropTypes from 'prop-types';
  import JSONEditor from 'jsoneditor';
  import Ajv from 'ajv';
  import { parseSchema, serializeSchema } from './schemaContract.mjs';
  import 'jsoneditor/dist/jsoneditor.css';
  import './JsonSchemaEditor.scss';

  const ajv = new Ajv({ allErrors: true, strict: false });

  export default class JsonSchemaEditor extends Component {
    static propTypes = {
      data: PropTypes.oneOfType([PropTypes.string, PropTypes.object]),
      onChange: PropTypes.func,
      isMock: PropTypes.bool
    };

    componentDidMount() {
      this.editor = new JSONEditor(this.container, {
        mode: 'tree',
        modes: ['tree', 'code'],
        mainMenuBar: true,
        navigationBar: false,
        statusBar: true,
        onChange: this.handleChange
      });
      this.editor.set(parseSchema(this.props.data));
    }

    componentDidUpdate(prevProps) {
      if (prevProps.data !== this.props.data && this.editor) {
        this.editor.update(parseSchema(this.props.data));
      }
    }

    componentWillUnmount() {
      if (this.editor) {
        this.editor.destroy();
        this.editor = null;
      }
    }

    handleChange = () => {
      if (!this.editor || !this.props.onChange) {
        return;
      }
      try {
        const value = this.editor.get();
        ajv.compile(value);
        this.props.onChange(serializeSchema(value));
      } catch (e) {
        this.props.onChange(this.editor.getText());
      }
    };

    render() {
      return <div className="json-schema-editor" ref={node => (this.container = node)} />;
    }
  }
  ```

  Expected:

  - `data` accepts the same JSON string passed by `InterfaceEditForm`.
  - `onChange` emits a JSON string with existing `mock`, `description`, `required`, and nested schema fields preserved.
  - `isMock` remains accepted so existing call sites do not break, even though mock metadata is represented as normal schema JSON in the first pass.

- [ ] **Step 5: Add stable editor sizing**

  Create `yapi/client/components/JsonSchemaEditor/JsonSchemaEditor.scss`:

  ```scss
  .json-schema-editor {
    min-height: 420px;
    border: 1px solid #d9d9d9;
  }
  ```

- [ ] **Step 6: Replace `json-schema-editor-visual` import**

  In `yapi/client/containers/Project/Interface/InterfaceList/InterfaceEditForm.js`, replace:

  ```js
  import * as jSchemaModule from 'json-schema-editor-visual';

  const jSchema = jSchemaModule.default || jSchemaModule;
  const ResBodySchema = jSchema({ lang: 'zh_CN', mock: MOCK_SOURCE });
  const ReqBodySchema = jSchema({ lang: 'zh_CN', mock: MOCK_SOURCE });
  ```

  with:

  ```js
  import JsonSchemaEditor from 'client/components/JsonSchemaEditor/JsonSchemaEditor';

  const ResBodySchema = JsonSchemaEditor;
  const ReqBodySchema = JsonSchemaEditor;
  ```

- [ ] **Step 7: Verify schema editor replacement**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  rg -n "json-schema-editor-visual|jSchemaModule" package.json package-lock.json client
  npm ls json-schema-editor-visual --depth=0 || true
  npm run smoke:schema-editor
  npm test
  npx vite build --outDir /tmp/yapi-vite-build --emptyOutDir true
  ```

  Expected:

  - `rg` returns no active import.
  - `npm ls json-schema-editor-visual --depth=0` does not show an installed direct dependency.
  - Schema contract smoke passes.
  - Interface edit builds.

- [ ] **Step 8: Commit schema editor replacement**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  git add package.json package-lock.json scripts/smoke/schema-editor-contract-smoke.mjs client/components/JsonSchemaEditor client/containers/Project/Interface/InterfaceList/InterfaceEditForm.js
  git commit -m "refactor: replace legacy yapi schema editor dependency"
  ```

## Task 5: Prepare Antd 6 Theme And Style Migration

**Files:**

- Create: `yapi/client/styles/antdTheme.js`
- Create: `yapi/client/styles/antd-overrides.scss`

- [ ] **Step 1: Add a token theme file**

  Create `yapi/client/styles/antdTheme.js`:

  ```js
  const antdTheme = {
    token: {
      colorPrimary: '#2395f1',
      colorInfo: '#2395f1',
      colorSuccess: '#57cf27',
      colorError: '#ff561b',
      colorWarning: '#fac200',
      borderRadius: 4,
      fontSize: 13
    },
    components: {
      Layout: {
        bodyBg: '#eceef1'
      },
      Button: {
        borderRadius: 4
      },
      Modal: {
        borderRadiusLG: 4
      },
      Table: {
        borderRadius: 4
      }
    }
  };

  export default antdTheme;
  ```

  Expected:

  - YApi's old primary color, font size, and border radius have an antd 6 token home.

- [ ] **Step 2: Add CSS overrides for styles no longer covered by Less variables**

  Create `yapi/client/styles/antd-overrides.scss`:

  ```scss
  .ant-layout,
  .ant-layout-content {
    background: #eceef1;
  }

  .ant-modal-confirm .ant-modal-confirm-btns {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
  }

  .ant-table-wrapper .ant-table {
    font-size: 13px;
  }
  ```

  Expected:

  - Global differences caused by removing antd 3 Less variables have one explicit override file.

- [ ] **Step 3: Keep the current antd 3 Less entry untouched until antd 6 is installed**

  Do not change this line in `yapi/client/styles/theme.less` during Task 5:

  ```less
  @import 'antd/dist/antd.less';
  ```

  Expected:

  - The current antd 3 UI keeps its component styles until Task 6 installs antd 6 and adds `antd/dist/reset.css` in the same commit.
  - Task 5 is only a no-risk preparation commit.

- [ ] **Step 4: Verify the preparation files do not affect the current build**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  npm test
  npx vite build --outDir /tmp/yapi-vite-build --emptyOutDir true
  ```

  Expected:

  - Build still passes before switching the installed antd package.

- [ ] **Step 5: Commit style preparation**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  git add client/styles/antdTheme.js client/styles/antd-overrides.scss
  git commit -m "chore: prepare yapi styles for antd token theme"
  ```

## Task 6: Install Antd 6 And Migrate Breaking APIs

**Files:**

- Modify: `yapi/package.json`
- Modify: `yapi/package-lock.json`
- Modify: `yapi/client/index.jsx`
- Modify: `yapi/client/shims/LocaleProvider.js`
- Modify: `yapi/client/styles/theme.less`
- Create: `yapi/client/shims/antdIcon.js`
- Modify: every file from `rg -l "Form\\.create|getFieldDecorator|<Icon\\b|Icon\\s*\\(" yapi/client yapi/exts --glob '!node_modules/**'`
- Modify: files that fail build because of antd prop/API changes

- [ ] **Step 1: Install antd 6 and icons**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  npm install antd@6.4.3 @ant-design/icons@6.2.3 --save-dev --legacy-peer-deps
  ```

  Expected:

  - `antd@6.4.3` is installed.
  - `@ant-design/icons@6.2.3` is installed.
  - Do not commit after this step; continue the API migration in this task and commit only after the final build passes.

- [ ] **Step 2: Replace locale provider with ConfigProvider and token theme**

  Update `yapi/client/shims/LocaleProvider.js` to:

  ```js
  import React from 'react';
  import PropTypes from 'prop-types';
  import { ConfigProvider } from 'antd';
  import antdTheme from 'client/styles/antdTheme';

  export default function LocaleProvider({ locale, children }) {
    return (
      <ConfigProvider locale={locale} theme={antdTheme}>
        {children}
      </ConfigProvider>
    );
  }

  LocaleProvider.propTypes = {
    locale: PropTypes.object,
    children: PropTypes.node
  };
  ```

- [ ] **Step 3: Update global antd CSS and locale imports**

  In `yapi/client/index.jsx`, replace:

  ```js
  import zhCN from 'antd/lib/locale-provider/zh_CN';
  ```

  with:

  ```js
  import zhCN from 'antd/locale/zh_CN';
  ```

  Add:

  ```js
  import 'antd/dist/reset.css';
  import './styles/antd-overrides.scss';
  ```

- [ ] **Step 4: Remove antd 3 Less import in the same antd 6 commit**

  In `yapi/client/styles/theme.less`, replace:

  ```less
  @import 'antd/dist/antd.less';
  ```

  with:

  ```less
  // Antd 6 styles are loaded from `antd/dist/reset.css` in `client/index.jsx`.
  // This file keeps only YApi local Less variables and legacy app-level overrides.
  ```

  Expected:

  - The antd 3 Less import is removed only after `antd/dist/reset.css` has been added to `client/index.jsx`.
  - There is no committed state where antd components have neither antd 3 Less nor antd 6 reset styles.

- [ ] **Step 5: Generate the complete icon type list**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  rg -o "<Icon[^>]*type=\\{?['\\\"][^'\\\"]+['\\\"]\\}?|Icon type=\\{?['\\\"][^'\\\"]+['\\\"]\\}?" yapi/client yapi/exts --glob '!node_modules/**' \
    | sed -E "s/.*type=\\{?['\\\"]([^'\\\"]+)['\\\"]\\}?.*/\\1/" \
    | sort -u
  ```

  Expected current baseline:

  ```text
  api
  appstore-o
  bars
  check
  close
  copy
  database
  delete
  down
  edit
  ellipsis
  exclamation-circle-o
  eye-o
  file
  folder
  folder-add
  folder-open
  inbox
  lock
  logout
  mail
  plus
  plus-circle
  question-circle
  question-circle-o
  reload
  search
  star
  team
  unlock
  user
  ```

- [ ] **Step 6: Add icon mapper for all old YApi icon names**

  Create `yapi/client/shims/antdIcon.js`:

  ```js
  import React from 'react';
  import PropTypes from 'prop-types';
  import {
    ApiOutlined,
    AppstoreOutlined,
    QuestionCircleOutlined,
    ExclamationCircleOutlined,
    UserOutlined,
    MailOutlined,
    LockOutlined,
    SearchOutlined,
    StarOutlined,
    PlusCircleOutlined,
    LogoutOutlined,
    DownOutlined,
    UpOutlined,
    CopyOutlined,
    EditOutlined,
    CloseOutlined,
    DeleteOutlined,
    BarsOutlined,
    CheckOutlined,
    DatabaseOutlined,
    EllipsisOutlined,
    EyeOutlined,
    FileOutlined,
    FolderOutlined,
    FolderAddOutlined,
    FolderOpenOutlined,
    InboxOutlined,
    PlusOutlined,
    ReloadOutlined,
    TeamOutlined,
    UnlockOutlined
  } from '@ant-design/icons';

  const icons = {
    api: ApiOutlined,
    'appstore-o': AppstoreOutlined,
    'question-circle-o': QuestionCircleOutlined,
    'exclamation-circle-o': ExclamationCircleOutlined,
    'question-circle': QuestionCircleOutlined,
    user: UserOutlined,
    mail: MailOutlined,
    lock: LockOutlined,
    search: SearchOutlined,
    star: StarOutlined,
    'plus-circle': PlusCircleOutlined,
    logout: LogoutOutlined,
    down: DownOutlined,
    up: UpOutlined,
    copy: CopyOutlined,
    edit: EditOutlined,
    close: CloseOutlined,
    delete: DeleteOutlined,
    bars: BarsOutlined,
    check: CheckOutlined,
    database: DatabaseOutlined,
    ellipsis: EllipsisOutlined,
    'eye-o': EyeOutlined,
    file: FileOutlined,
    folder: FolderOutlined,
    'folder-add': FolderAddOutlined,
    'folder-open': FolderOpenOutlined,
    inbox: InboxOutlined,
    plus: PlusOutlined,
    reload: ReloadOutlined,
    team: TeamOutlined,
    unlock: UnlockOutlined
  };

  export default function LegacyIcon({ type, ...props }) {
    const IconComponent = icons[type] || QuestionCircleOutlined;
    return <IconComponent {...props} />;
  }

  LegacyIcon.propTypes = {
    type: PropTypes.string
  };
  ```

- [ ] **Step 7: Verify icon mapper coverage**

  Run the icon type extraction command from Step 5 and compare it with the keys in `yapi/client/shims/antdIcon.js`.

  Expected:

  - Every extracted icon type is present in the `icons` map.
  - `LegacyIcon` fallback is only a defensive guard, not the expected rendering path for known YApi icons.

- [ ] **Step 8: Generate the exact form migration list**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  rg -l "Form\\.create|getFieldDecorator" yapi/client yapi/exts --glob '!node_modules/**' | sort
  ```

  Expected:

  - The output is the authoritative migration queue.
  - At the current baseline it contains 15 files.

- [ ] **Step 9: Migrate each form file to controlled antd 6 forms**

  For each file, apply this pattern:

  ```js
  import { Form } from 'antd';
  ```

  Replace class export wrappers:

  ```js
  export default Form.create()(Login);
  ```

  with a functional wrapper that injects `form`:

  ```js
  function LoginFormWrapper(props) {
    const [form] = Form.useForm();
    return <Login {...props} form={form} />;
  }

  export default LoginFormWrapper;
  ```

  Then update the class render output so the actual antd `<Form>` element receives the injected instance:

  ```jsx
  <Form form={this.props.form}>
    ...
  </Form>
  ```

  If the old component did not render a `<Form>` wrapper, add one around the existing `Form.Item` controls. Do not wrap a component with an extra outer `<Form>` if it already renders one; nested forms will break submission and validation.

  For files that previously used `Form.create({ onValuesChange })`, move that behavior to the actual `<Form>`:

  ```jsx
  <Form
    form={this.props.form}
    onValuesChange={() => {
      if (this.props.changeEditStatus) {
        this.props.changeEditStatus(true);
      }
      this.forceUpdate();
    }}
  >
    ...
  </Form>
  ```

  Use this `forceUpdate()` only for legacy class forms that read `this.props.form.getFieldValue(...)` during render to drive conditional UI, such as `InterfaceEditForm`. Simpler login or modal forms should not force-update unless they also render from `getFieldValue`.

  Replace `this.props.form.validateFields((err, values) => { ... })` with promise validation:

  ```js
  this.props.form
    .validateFields()
    .then(values => {
      // keep the existing success branch here
    })
    .catch(info => {
      if (info && info.errorFields && info.errorFields.length) {
        return;
      }
      throw info;
    });
  ```

  Replace simple field decorators:

  ```jsx
  {getFieldDecorator('email', { rules: [emailRule] })(<Input />)}
  ```

  with:

  ```jsx
  <Form.Item name="email" rules={[emailRule]}>
    <Input />
  </Form.Item>
  ```

  Replace decorated switches and checkboxes:

  ```jsx
  {getFieldDecorator('api_opened', {
    valuePropName: 'checked',
    initialValue: this.state.api_opened
  })(<Switch />)}
  ```

  with:

  ```jsx
  <Form.Item name="api_opened" valuePropName="checked" initialValue={this.state.api_opened}>
    <Switch />
  </Form.Item>
  ```

  Replace dynamic array names:

  ```jsx
  {getFieldDecorator('req_query[' + index + '].name', {
    initialValue: item.name
  })(<Input />)}
  ```

  with:

  ```jsx
  <Form.Item name={['req_query', index, 'name']} initialValue={item.name}>
    <Input />
  </Form.Item>
  ```

  Keep field names unchanged to preserve backend request shapes.

- [ ] **Step 10: Replace antd 3 icon imports**

  Replace:

  ```js
  import { Icon, Button } from 'antd';
  ```

  with:

  ```js
  import { Button } from 'antd';
  import Icon from 'client/shims/antdIcon';
  ```

  For files with only `Icon` from antd, replace:

  ```js
  import { Icon } from 'antd';
  ```

  with:

  ```js
  import Icon from 'client/shims/antdIcon';
  ```

- [ ] **Step 11: Fix antd 6 prop and API renames surfaced by build**

  Apply these concrete replacements where they appear:

  ```jsx
  <Modal visible={visible} />
  ```

  becomes:

  ```jsx
  <Modal open={visible} />
  ```

  ```jsx
  <TextArea autosize={true} />
  ```

  becomes:

  ```jsx
  <TextArea autoSize={true} />
  ```

  ```jsx
  <TextArea autosize={{ minRows: 8 }} />
  ```

  becomes:

  ```jsx
  <TextArea autoSize={{ minRows: 8 }} />
  ```

  For Tabs, keep the old `TabPane` form only if antd 6 still builds it through compatibility. If build rejects `Tabs.TabPane`, replace:

  ```jsx
  <Tabs defaultActiveKey="tpl" onChange={this.handleJsonType}>
    <TabPane tab="模板" key="tpl" />
    <TabPane tab="预览" key="preview" />
  </Tabs>
  ```

  with:

  ```jsx
  <Tabs
    defaultActiveKey="tpl"
    onChange={this.handleJsonType}
    items={[
      { key: 'tpl', label: '模板' },
      { key: 'preview', label: '预览' }
    ]}
  />
  ```

- [ ] **Step 12: Verify no legacy form or Icon API remains**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  rg -n "Form\\.create|getFieldDecorator" yapi/client yapi/exts --glob '!node_modules/**'
  rg -n "import \\{[^}]*Icon|from 'antd'.*Icon|from \\\"antd\\\".*Icon" yapi/client yapi/exts --glob '!node_modules/**'
  rg -n "antd/dist/antd\\.less|antd/lib/locale-provider" yapi/client yapi/exts --glob '!node_modules/**'
  ```

  Expected:

  - No matches for legacy form API.
  - No direct `Icon` imports from `antd`.
  - No antd 3 Less or locale-provider imports remain.

- [ ] **Step 13: Build after antd 6 migration**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  npm test
  npx vite build --outDir /tmp/yapi-vite-build --emptyOutDir true
  ```

  Expected:

  - Build completes with antd 6 installed.
  - No intermediate commit is made while the build is failing.

- [ ] **Step 14: Commit antd 6 migration**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  git add client exts package.json package-lock.json vite.config.mjs
  git commit -m "refactor: migrate yapi web to antd 6"
  ```

## Task 7: Tighten Antd 6 Regression Coverage

**Files:**

- Modify: `yapi/scripts/smoke/dependency-smoke.mjs`
- Modify later in root repo: `apimind/docs/test-reports/yapi-web-dependency-modernization.md`

- [ ] **Step 1: Add dependency smoke assertions for antd 6**

  Extend the dependency smoke required map with:

  ```js
  const required = {
    antd: '6.4.3',
    '@ant-design/icons': '6.2.3'
  };
  ```

- [ ] **Step 2: Run antd-focused route smoke**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  npm run smoke:deps
  npm test
  npx vite build --outDir /tmp/yapi-vite-build --emptyOutDir true
  ```

  Expected:

  - Dependency smoke verifies antd 6 and icon package versions.
  - Build and tests still pass.

- [ ] **Step 3: Record antd manual verification scope for the root report**

  In the root repository, add this checklist to `apimind/docs/test-reports/yapi-web-dependency-modernization.md` and commit it during Task 10:

  ```markdown
  ### Antd 6 Manual UI Smoke

  - Login form:
  - Registration form:
  - Add project modal:
  - Project update modal:
  - Interface edit form:
  - Interface run page:
  - Member management:
  - Test collection:
  - Advanced mock plugin:
  - Swagger auto-sync plugin:
  ```

- [ ] **Step 4: Commit regression coverage**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  git add scripts/smoke/dependency-smoke.mjs
  git commit -m "test: add yapi antd 6 dependency smoke"
  ```

  Expected:

  - Only the YApi submodule smoke script is committed here.
  - The root report update remains staged or unstaged for Task 10 root integration.

## Task 8: Prove No React 16-Era Dependencies Remain

**Files:**

- Modify: `yapi/package.json`
- Modify: `yapi/package-lock.json`
- Modify: `yapi/scripts/smoke/dependency-smoke.mjs`
- Modify: `apimind/docs/test-reports/yapi-web-dependency-modernization.md`

- [ ] **Step 1: Check direct dependency tree**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  npm ls react react-dom antd @ant-design/icons redux react-redux react-router-dom recharts jsoneditor ajv --depth=0
  ```

  Expected:

  ```text
  react@18.3.1
  react-dom@18.3.1
  antd@6.4.3
  @ant-design/icons@6.2.3
  redux@4.2.1
  react-redux@8.1.3
  react-router-dom@5.3.4
  recharts@2.15.4
  jsoneditor@10.4.3
  ajv@8.20.0
  ```

- [ ] **Step 2: Check old packages are gone**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  npm ls json-schema-editor-visual reactabular-table reactabular-dnd table-resolver react-dnd react-dnd-html5-backend redux-devtools redux-devtools-dock-monitor redux-devtools-log-monitor --depth=0 || true
  ```

  Expected:

  - None of the removed packages are listed as direct dependencies.

- [ ] **Step 3: Check full peer dependency tree**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  npm ls react react-dom antd --all
  ```

  Expected:

  - No `invalid` React 16 peer dependencies remain from direct YApi Web dependencies.
  - If a transitive package still reports a permissive older peer range, document it only if it does not install React 16.

- [ ] **Step 4: Update dependency smoke**

  Add assertions to `yapi/scripts/smoke/dependency-smoke.mjs` for:

  ```js
  const required = {
    react: '18.3.1',
    'react-dom': '18.3.1',
    antd: '6.4.3',
    '@ant-design/icons': '6.2.3',
    redux: '4.2.1',
    'react-redux': '8.1.3'
  };
  ```

  Expected:

  - `npm run smoke:deps` fails if any target dependency drifts backward.

## Task 9: Live Smoke Verification

**Files:**

- Modify: `apimind/docs/test-reports/yapi-web-dependency-modernization.md`

- [ ] **Step 1: Start the local dev stack**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  make dev
  make web-dev
  ```

  Expected:

  - MongoDB and apimind backend are running.
  - YApi Web local Vite dev server is running with HMR.

- [ ] **Step 2: Run automatic verification**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  npm test
  npx vite build --outDir /tmp/yapi-vite-build --emptyOutDir true
  YAPI_WEB_BASE_URL=http://127.0.0.1:4001 npm run smoke:dev
  YAPI_WEB_BASE_URL=http://127.0.0.1:4001 APIMIND_API_BASE_URL=http://127.0.0.1:8889 npm run smoke:deps
  YAPI_WEB_BASE_URL=http://127.0.0.1:4001 npm run smoke:editor-module
  ```

  Expected:

  - All commands pass.

- [ ] **Step 3: Run full browser smoke**

  Verify in Chrome:

  - Login with `admin/admin`.
  - Create a group if needed.
  - Create a new project.
  - Enter the project.
  - Create an interface category.
  - Create a new interface with query, header, body, and response schema.
  - Save the interface and reload the page.
  - Open the interface `运行` page and send a request.
  - Open `成员管理`.
  - Open `测试集合`.
  - Create a test collection and add the interface.
  - Run the test collection as mock client coverage.
  - Call the generated mock server URL with `curl`.
  - Edit one frontend source file and confirm Vite HMR updates without restarting.

- [ ] **Step 4: Record evidence**

  Update `apimind/docs/test-reports/yapi-web-dependency-modernization.md` with:

  ```markdown
  ## React 18 And Antd Upgrade Verification

  - Date:
  - YApi commit:
  - Root commit:
  - React:
  - React DOM:
  - antd:
  - @ant-design/icons:
  - Automatic checks:
  - Browser smoke result:
  - Known warnings:
  - Blocking issues:
  ```

## Task 10: Root Repository Integration

**Files:**

- Modify: root submodule gitlink `yapi`
- Modify: `apimind/docs/superpowers/plans/2026-05-20-yapi-react18-antd-upgrade.md`
- Modify: `apimind/docs/test-reports/yapi-web-dependency-modernization.md`
- Modify: `apimind/docs/designs/yapi-react-antd-upgrade-gates.md`

- [ ] **Step 1: Commit the root plan before implementation**

  Run before starting Task 1 implementation:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  git add apimind/docs/superpowers/plans/2026-05-20-yapi-react18-antd-upgrade.md apimind/docs/designs/yapi-react-antd-upgrade-gates.md
  git commit -m "docs: plan yapi react18 antd upgrade"
  ```

  Expected:

  - The implementation plan is recorded independently from the later YApi submodule gitlink update.

- [ ] **Step 2: Confirm final YApi submodule state after implementation**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  git status --short
  git log --oneline -5
  ```

  Expected:

  - No unstaged YApi changes remain.
  - Upgrade commits are visible.

- [ ] **Step 3: Commit root verification report and gitlink after implementation**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  git status --short
  git add yapi apimind/docs/test-reports/yapi-web-dependency-modernization.md apimind/docs/designs/yapi-react-antd-upgrade-gates.md
  git commit -m "chore: update yapi web react18 antd upgrade"
  ```

  Expected:

  - Root repo records the YApi submodule pointer and final verification report.
  - The commit message reflects that the submodule implementation pointer changed, not just docs.

---

## Rollback Strategy

Rollback one gate at a time:

1. If React 18 entry migration fails, revert Task 2 only and keep Task 1 cleanup.
2. If Redux 4 or react-redux 8 fails, revert Task 3 and temporarily keep `react-redux@7.2.9`.
3. If schema editor replacement fails, revert Task 4 and block antd upgrade until a React18-compatible schema editor is available.
4. If antd 6 migration blocks critical YApi pages, downgrade the antd target to `antd@4.24.16` for an intermediate release, but keep React 18 and continue the antd 6 migration plan.

## Acceptance Criteria

- `ReactDOM.render` no longer exists.
- Direct React packages are `react@18.3.1` and `react-dom@18.3.1`.
- antd is upgraded to a React-18-native version, target `antd@6.4.3`.
- `json-schema-editor-visual` is removed.
- `reactabular-*`, `react-dnd*`, `table-resolver`, and old `redux-devtools*` packages are removed.
- Vite dev mode runs locally with HMR through `make web-dev`.
- `npm test`, Vite build, dependency smoke, editor smoke, and browser live smoke pass.
- Project creation, interface creation, interface save, interface run, member management, test collection/mock client, and mock server URL are verified after the upgrade.
