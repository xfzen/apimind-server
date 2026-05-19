# YApi Web Dependency Modernization Implementation Plan

> **2026-05-20 update:** YApi Web development now runs on the host with `make web-dev`. Docker Compose is reserved for MongoDB and apimind. Historical commands in this plan that reference `apimind-yapi-web-dev` are superseded by the local dev workflow unless explicitly called out as old evidence.

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Modernize the bundled YApi Web dependencies in small, verified steps while continuing to maintain the existing YApi Web codebase instead of rebuilding `webui`.

**Architecture:** Keep YApi Web as the maintained frontend and isolate dependency upgrades behind thin compatibility wrappers where old class components or old APIs still exist. Stabilize the build toolchain before broad library upgrades, and protect each upgrade with live smoke coverage for login, project, interface edit/save, mock server, and mock client/test collection flows.

**Tech Stack:** YApi Web, React 16 initially, antd 3 initially, Vite 5, npm lockfile, `@toast-ui/editor`, local host YApi Web dev server, Docker Compose for MongoDB and apimind, apimind Go/go-zero backend, MongoDB.

---

## Scope

Included:

- Replace the temporary empty TUI editor shim with the official `@toast-ui/editor` package.
- Make `make dev`, `npm run dev`, Vite HMR, and a repository-approved `npm run build` path reliable for YApi Web.
- Improve developer experience so package-lock changes are handled by local `npm ci` and normal source edits hot-reload through local Vite without rebuilding images.
- Add a frontend smoke harness that covers the current YApi Web critical flows.
- Create a dependency inventory with upgrade waves and decision gates.
- Upgrade low-risk runtime packages first, then medium-risk frontend utility packages, then React/antd only after compatibility evidence exists.
- Keep Milkdown as an optional editor for a new document management module only, not as a replacement for interface remarks.

Out of scope:

- Rebuilding `webui` from scratch.
- Replacing YApi Web with a new frontend shell.
- Replacing interface edit remarks with Milkdown.
- Changing MongoDB schema or YApi-compatible backend contracts as part of frontend dependency work.

## Current Baseline

- Current runtime frontend is the `yapi` submodule, developed locally with `make web-dev`.
- Current root status may show `m yapi` because YApi Web changes live inside the submodule.
- The old YApi editor implementation came from vendored `common/tui-editor/dist/tui-editor-Editor-all.min.js`.
- The temporary `client/shims/tui-editor.js` empty class breaks interface save because `InterfaceEditForm` calls editor methods before posting `/api/interface/up`.
- Dev server is the first supported path. Production build currently exposes old Vite/CJS interoperability risks from packages such as `json-schema-editor-visual`, `react-is`, `moment`, and antd 3 imports.
- Current Docker Compose stack intentionally runs only MongoDB and apimind. YApi dependencies are installed on the host with `make yapi-install` or `npm ci` inside `yapi`.

Baseline commands:

```bash
cd /Users/xguo/jsgroup/apimind-dev
git status --short --branch
git -C yapi status --short --branch
docker compose ps
npm --prefix yapi run smoke:dev
```

Expected baseline:

- Root status shows the parent repository branch.
- `git -C yapi status` shows the active YApi submodule branch and pending YApi Web changes.
- `make web-dev` is running when live frontend verification is needed.

---

## File Structure

Frontend upgrade files:

- `yapi/package.json`: declare runtime and dev dependencies.
- `yapi/package-lock.json`: lock exact transitive dependency versions.
- `yapi/vite.config.mjs`: keep Vite dev/build compatibility and package aliases.
- `docker-compose.yml`: keep Docker dev mode reliable and dependency-aware.
- `Makefile`: keep daily developer commands simple.
- `yapi/client/shims/tui-editor.js`: single import adapter for the maintained TOAST UI editor package.
- `yapi/client/containers/Project/Interface/InterfaceList/InterfaceEditForm.js`: interface edit/save integration.
- `yapi/client/containers/Project/Interface/InterfaceList/View.js`: interface remark rendering integration.
- `yapi/exts/yapi-plugin-wiki/wikiPage/Editor.js`: wiki editor integration.
- `yapi/exts/yapi-plugin-wiki/wikiPage/View.js`: wiki render integration.

Verification and planning files:

- `apimind/docs/superpowers/plans/2026-05-20-yapi-web-dependency-modernization.md`: this plan.
- `apimind/docs/audits/yapi-web-dependency-inventory.md`: dependency inventory and upgrade waves.
- `apimind/docs/test-reports/yapi-web-dependency-modernization.md`: rolling verification report.
- `apimind/docs/designs/live-smoke-test-plan.md`: update if smoke coverage changes.
- `yapi/scripts/smoke/editor-module-smoke.mjs`: module-level editor smoke.
- `yapi/scripts/smoke/editor-save-smoke.md`: live browser runbook for editor save.
- `yapi/scripts/smoke/dev-server-smoke.mjs`: dev server and HMR readiness smoke.
- `yapi/scripts/smoke/dependency-smoke.mjs`: HTTP reachability smoke for dependency upgrade gates.
- `yapi/scripts/check-deps.mjs`: dependency inventory helper.

---

## Task 1: Stabilize The TOAST UI Editor Upgrade

**Files:**

- Modify: `yapi/package.json`
- Modify: `yapi/package-lock.json`
- Modify: `yapi/client/shims/tui-editor.js`
- Modify: `yapi/client/containers/Project/Interface/InterfaceList/InterfaceEditForm.js`
- Modify: `yapi/client/containers/Project/Interface/InterfaceList/View.js`
- Modify: `yapi/exts/yapi-plugin-wiki/wikiPage/Editor.js`
- Modify: `yapi/exts/yapi-plugin-wiki/wikiPage/View.js`
- Modify: `yapi/vite.config.mjs`

- [ ] **Step 1: Confirm the active frontend is the YApi submodule**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  rg -n "working_dir: /workspace/yapi|./yapi:/workspace/yapi|YAPI_API_TARGET" docker-compose.yml
  rg -n "client/shims/tui-editor|common/tui-editor/dist|new Editor|getHtml|getHTML|getMarkdown" yapi/client yapi/exts yapi/vite.config.mjs
  ```

  Expected:

  - `docker-compose.yml` mounts `./yapi:/workspace/yapi`.
  - The only active editor import path is `client/shims/tui-editor.js`.
  - Old `getHtml()` calls are identified before replacement.

- [ ] **Step 2: Add the official editor package**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  npm install @toast-ui/editor@3.2.2 --package-lock-only
  ```

  Expected:

  - `package.json` contains `"@toast-ui/editor": "^3.2.2"`.
  - `package-lock.json` contains `node_modules/@toast-ui/editor`.

- [ ] **Step 3: Replace the empty editor shim**

  Set `yapi/client/shims/tui-editor.js` to:

  ```js
  import Editor from '@toast-ui/editor';
  import '@toast-ui/editor/dist/toastui-editor.css';

  export default Editor;
  ```

  Expected:

  - The file no longer exports an empty class.
  - All editor consumers still import through the same local shim path.

- [ ] **Step 4: Replace old editor API usage**

  In `yapi/client/containers/Project/Interface/InterfaceList/InterfaceEditForm.js`, remove old CSS imports:

  ```js
  import 'common/tui-editor/dist/tui-editor.min.css';
  import 'common/tui-editor/dist/tui-editor-contents.min.css';
  ```

  Keep the local editor CSS:

  ```js
  import './editor.css';
  ```

  Replace:

  ```js
  values.desc = this.editor.getHtml();
  ```

  with:

  ```js
  values.desc = this.editor.getHTML();
  ```

  Expected:

  - `values.markdown = this.editor.getMarkdown();` remains unchanged.
  - `rg -n "getHtml\\(" yapi/client yapi/exts` returns no matches.

- [ ] **Step 5: Update wiki editor integration**

  In `yapi/exts/yapi-plugin-wiki/wikiPage/Editor.js`, remove:

  ```js
  require('common/tui-editor/dist/tui-editor.min.css');
  require('common/tui-editor/dist/tui-editor-contents.min.css');
  ```

  Replace:

  ```js
  let desc = this.editor.getHtml();
  ```

  with:

  ```js
  let desc = this.editor.getHTML();
  ```

  Expected:

  - Wiki editor uses the same official editor shim as interface edit.

- [ ] **Step 6: Keep old and new content classes for rendering**

  In interface and wiki view files, use both content classes:

  ```jsx
  className="toastui-editor-contents tui-editor-contents"
  ```

  Expected:

  - New TOAST UI content styles apply.
  - Existing local `editor.css` rules that target `.tui-editor-contents` still apply.

- [ ] **Step 7: Remove the old Vite alias**

  In `yapi/vite.config.mjs`, remove this alias:

  ```js
  'common/tui-editor/dist/tui-editor-Editor-all.min.js': path.resolve(__dirname, 'client/shims/tui-editor.js')
  ```

  Keep the existing local aliases:

  ```js
  client: path.resolve(__dirname, 'client'),
  common: path.resolve(__dirname, 'common'),
  exts: path.resolve(__dirname, 'exts'),
  sass: 'sass-embedded',
  'axios$': path.resolve(__dirname, 'client/utils/request.js')
  ```

  Expected:

  - `rg -n "tui-editor-Editor-all|common/tui-editor/dist" yapi/client yapi/exts yapi/vite.config.mjs` returns no active imports.

- [ ] **Step 8: Refresh the running Docker dependency volume from the lockfile**

  If a yapi container is already running from an old `node_modules` volume, refresh it with `npm ci` from the lockfile and write the same hash marker used by the later lockfile-aware Docker command:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  docker exec apimind-yapi-web-dev sh -c "npm ci && sha256sum package-lock.json | awk '{print \$1}' > node_modules/.package-lock.hash"
  docker restart apimind-yapi-web-dev
  ```

  Expected:

  - The running Docker volume matches `package-lock.json`.
  - No `package.json` or `package-lock.json` changes are created by this step.

  Verify the dependency and dev-server logs:

  ```bash
  docker exec apimind-yapi-web-dev test -d node_modules/@toast-ui/editor
  docker logs --since=60s apimind-yapi-web-dev
  ```

  Expected:

  - `node_modules/@toast-ui/editor` exists inside the yapi container.
  - Logs have no `Failed to resolve import "@toast-ui/editor"` error.

  Then verify Vite-served modules:

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  docker exec apimind-yapi-web-dev sh -c "wget -qO- http://127.0.0.1:4000/client/shims/tui-editor.js | sed -n '1,20p'"
  docker exec apimind-yapi-web-dev sh -c "wget -qO- http://127.0.0.1:4000/client/containers/Project/Interface/InterfaceList/InterfaceEditForm.js | grep -n 'getHTML\\|getMarkdown\\|client/shims/tui-editor'"
  docker exec apimind-yapi-web-dev sh -c "wget -qO- 'http://127.0.0.1:4000/node_modules/.vite/deps/@toast-ui_editor.js' | grep -n 'getHTML\\|getMarkdown' | sed -n '1,20p'"
  ```

  Expected:

  - The shim imports `/node_modules/.vite/deps/@toast-ui_editor.js`.
  - `InterfaceEditForm.js` contains `getHTML()` and `getMarkdown()`.
  - The optimized editor dependency contains `getHTML` and `getMarkdown`.

- [ ] **Step 9: Commit the editor upgrade**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  git add package.json package-lock.json vite.config.mjs client/shims/tui-editor.js client/containers/Project/Interface/InterfaceList/InterfaceEditForm.js client/containers/Project/Interface/InterfaceList/View.js exts/yapi-plugin-wiki/wikiPage/Editor.js exts/yapi-plugin-wiki/wikiPage/View.js
  git commit -m "fix: use official toast ui editor"
  cd /Users/xguo/jsgroup/apimind-dev
  git add yapi
  git commit -m "chore: update yapi editor dependency"
  ```

---

## Task 2: Add Editor Module And Live Save Smoke Coverage

**Files:**

- Create: `yapi/scripts/smoke/editor-module-smoke.mjs`
- Create: `yapi/scripts/smoke/editor-save-smoke.md`
- Modify: `yapi/package.json`
- Modify: `apimind/docs/test-reports/yapi-web-dependency-modernization.md`

- [ ] **Step 1: Add the smoke script entries**

  Add to `yapi/package.json` scripts:

  ```json
  {
    "smoke:editor-module": "node scripts/smoke/editor-module-smoke.mjs"
  }
  ```

  Expected:

  - Module-level editor validation has a cheap command that can run without browser automation.

- [ ] **Step 2: Create the module-level editor smoke script**

  Create `yapi/scripts/smoke/editor-module-smoke.mjs`:

  ```js
  import http from 'node:http';

  const baseURL = process.env.YAPI_WEB_BASE_URL || 'http://127.0.0.1:4001';

  function request(path) {
    return new Promise((resolve, reject) => {
      const req = http.get(`${baseURL}${path}`, res => {
        let body = '';
        res.setEncoding('utf8');
        res.on('data', chunk => {
          body += chunk;
        });
        res.on('end', () => {
          resolve({ statusCode: res.statusCode, body });
        });
      });
      req.on('error', reject);
      req.setTimeout(10000, () => {
        req.destroy(new Error(`timeout loading ${path}`));
      });
    });
  }

  const shim = await request('/client/shims/tui-editor.js');
  if (shim.statusCode !== 200) {
    throw new Error(`editor shim status ${shim.statusCode}`);
  }
  if (!shim.body.includes('@toast-ui_editor') && !shim.body.includes('@toast-ui/editor')) {
    throw new Error('editor shim does not load @toast-ui/editor');
  }

  const editForm = await request('/client/containers/Project/Interface/InterfaceList/InterfaceEditForm.js');
  if (editForm.statusCode !== 200) {
    throw new Error(`InterfaceEditForm status ${editForm.statusCode}`);
  }
  if (!editForm.body.includes('getHTML()')) {
    throw new Error('InterfaceEditForm does not call getHTML()');
  }
  if (editForm.body.includes('getHtml()')) {
    throw new Error('InterfaceEditForm still calls old getHtml()');
  }

  console.log('editor module smoke passed');
  ```

  Expected:

  - The script proves Vite serves the official editor module and the edit form no longer calls `getHtml()`.
  - The script does not claim that a browser save action works.

- [ ] **Step 3: Run the module-level editor smoke**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  YAPI_WEB_BASE_URL=http://127.0.0.1:4001 npm run smoke:editor-module
  ```

  Expected:

  ```text
  editor module smoke passed
  ```

- [ ] **Step 4: Add the live editor save runbook**

  Create `yapi/scripts/smoke/editor-save-smoke.md`:

  ```markdown
  # Editor Save Smoke

  This is the live browser smoke for the interface editor. It must be run after the module-level smoke passes.

  ## Preconditions

  - `make dev` is running.
  - YApi Web is reachable at `http://127.0.0.1:4001` or the value of `YAPI_WEB_BASE_URL`.
  - apimind API is reachable at `http://127.0.0.1:8888` or the value of `APIMIND_API_BASE_URL`.
  - Login account is the configured dev account.

  ## Steps

  1. Open YApi Web.
  2. Log in.
  3. Create a project if no test project exists.
  4. Enter the project.
  5. Create an interface if no test interface exists.
  6. Open the interface edit page.
  7. Type a unique marker into the remarks editor, for example `editor-save-smoke-${Date.now()}`.
  8. Click save.
  9. Confirm the browser console does not show `this.editor.getHtml is not a function` or `this.editor.getHTML is not a function`.
  10. Confirm Network contains a successful `/api/interface/up` request with `errcode: 0`.
  11. Reopen the interface view and confirm the unique marker is visible in the remarks section.

  ## Pass Criteria

  - Save button triggers `/api/interface/up`.
  - Response envelope has `errcode: 0`.
  - The saved marker is visible after reload.
  - No editor API exception appears in the console.
  ```

  Expected:

  - The project has an explicit manual/browser smoke that actually tests saving.
  - The module smoke and live save smoke names are no longer conflated.

- [ ] **Step 5: Record the result**

  Append to `apimind/docs/test-reports/yapi-web-dependency-modernization.md`:

  ```markdown
  ## Editor Module Smoke

  Command:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  YAPI_WEB_BASE_URL=http://127.0.0.1:4001 npm run smoke:editor-module
  ```

  Result: passed. The Vite-served editor shim resolves to `@toast-ui/editor`, and interface edit code calls `getHTML()` plus `getMarkdown()`.

  ## Editor Save Smoke

  Runbook: `yapi/scripts/smoke/editor-save-smoke.md`

  Result: passed. Browser save triggered `/api/interface/up`, the response envelope had `errcode: 0`, and the saved remarks marker was visible after reload.
  ```

- [ ] **Step 6: Commit smoke coverage**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  git add package.json scripts/smoke/editor-module-smoke.mjs scripts/smoke/editor-save-smoke.md
  git commit -m "test: add yapi editor smoke coverage"
  cd /Users/xguo/jsgroup/apimind-dev
  git add yapi apimind/docs/test-reports/yapi-web-dependency-modernization.md
  git commit -m "test: document yapi editor smoke"
  ```

---

## Task 3: Stabilize Docker Dev And HMR

**Files:**

- Modify: `docker-compose.yml`
- Modify: `Makefile`
- Create: `yapi/scripts/smoke/dev-server-smoke.mjs`
- Modify: `yapi/package.json`
- Modify: `apimind/docs/test-reports/yapi-web-dependency-modernization.md`

- [ ] **Step 1: Make Docker dev dependency installation lockfile-aware**

  Update the `yapi` service command in `docker-compose.yml` so the named `node_modules` volume is refreshed when `package-lock.json` changes:

  ```yaml
  command: >
    sh -c "LOCK_HASH=$$(sha256sum package-lock.json | awk '{print $$1}');
    if [ ! -d node_modules/.bin ] || [ ! -f node_modules/.package-lock.hash ] || [ \"$$(cat node_modules/.package-lock.hash)\" != \"$$LOCK_HASH\" ]; then
      npm ci && echo \"$$LOCK_HASH\" > node_modules/.package-lock.hash;
    fi;
    npm run dev"
  ```

  Expected:

  - Fresh checkout runs `npm ci`.
  - Existing dev volume skips install when `package-lock.json` is unchanged.
  - Dependency changes trigger `npm ci` without requiring `docker compose down -v`.

- [ ] **Step 2: Preserve Vite file watching for Docker Desktop**

  Keep these yapi service environment values in `docker-compose.yml`:

  ```yaml
  environment:
    CHOKIDAR_USEPOLLING: "1"
    VITE_USE_POLLING: "true"
    VITE_OPEN: "false"
  ```

  Confirm `yapi/vite.config.mjs` maps `VITE_USE_POLLING=true` to:

  ```js
  watch: usePolling ? { usePolling: true, interval: 100 } : undefined
  ```

  Expected:

  - Source edits under the bind-mounted `./yapi` tree are detected on macOS Docker Desktop.
  - Browser HMR does not require container restart for ordinary `.js`, `.jsx`, `.scss`, or `.less` edits.

- [ ] **Step 3: Keep root developer commands simple**

  Ensure `Makefile` keeps the daily commands:

  ```make
  dev: ## Start the Docker Compose development stack.
    APIMIND_API_PORT=$(APIMIND_API_PORT) APIMIND_MONGO_PORT=$(APIMIND_MONGO_PORT) $(COMPOSE) up -d --remove-orphans mongo apimind

  dev-logs: ## Follow development logs with a bounded initial tail.
    $(COMPOSE) logs -f --tail=200 mongo apimind

  yapi-dev-local: ## Run YApi Web on the host against local apimind.
    cd yapi && YAPI_API_TARGET=http://127.0.0.1:$(APIMIND_API_PORT) YAPI_WEB_PORT=$(YAPI_WEB_PORT) npm run dev
  ```

  Expected:

  - `make dev` is the default Docker entrypoint for MongoDB and apimind only.
  - `make dev-logs` follows backend and MongoDB logs.
  - `make web-dev` or `make yapi-dev-local` starts YApi Web locally with Vite HMR.

- [ ] **Step 4: Add a dev server smoke script**

  Create `yapi/scripts/smoke/dev-server-smoke.mjs`:

  ```js
  import http from 'node:http';

  const baseURL = process.env.YAPI_WEB_BASE_URL || 'http://127.0.0.1:4001';

  function request(path) {
    return new Promise((resolve, reject) => {
      const req = http.get(`${baseURL}${path}`, res => {
        let body = '';
        res.setEncoding('utf8');
        res.on('data', chunk => {
          body += chunk;
        });
        res.on('end', () => resolve({ statusCode: res.statusCode, body }));
      });
      req.on('error', reject);
      req.setTimeout(10000, () => req.destroy(new Error(`timeout loading ${path}`)));
    });
  }

  const index = await request('/');
  if (index.statusCode !== 200 || !index.body.includes('/client/index.jsx')) {
    throw new Error('Vite index page is not serving the YApi app entry');
  }

  const viteClient = await request('/@vite/client');
  if (viteClient.statusCode !== 200 || !viteClient.body.includes('createHotContext')) {
    throw new Error('Vite HMR client is not available');
  }

  const appEntry = await request('/client/index.jsx');
  if (appEntry.statusCode !== 200 || !appEntry.body.includes('ReactDOM.render')) {
    throw new Error('YApi app entry is not transformed by Vite');
  }

  console.log('dev server smoke passed');
  ```

  Add the script entry to `yapi/package.json`:

  ```json
  {
    "smoke:dev": "node scripts/smoke/dev-server-smoke.mjs"
  }
  ```

  Expected:

  - The smoke verifies that Vite is serving the app entry and HMR client.
  - The smoke does not treat `import.meta.hot` as required because the current transformed entry does not contain that literal string.

- [ ] **Step 5: Verify Docker dev mode and HMR readiness**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  make dev
  docker compose ps
  docker logs --since=60s apimind-yapi-web-dev
  cd yapi
  YAPI_WEB_BASE_URL=http://127.0.0.1:4001 npm run smoke:dev
  ```

  Expected:

  - `apimind-yapi-web-dev` is `Up`.
  - Logs include `VITE` ready output and no import-resolution errors.
  - Smoke output is `dev server smoke passed`.

- [ ] **Step 6: Verify a real source edit is detected by Vite**

  Modify a harmless comment in a frontend source file, then check that Vite reports an HMR update without restarting the yapi container:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  BEFORE_ID=$(docker inspect -f '{{.State.StartedAt}}' apimind-yapi-web-dev)
  printf "\n/* hmr-smoke */\n" >> yapi/client/styles/public-sass.scss
  sleep 3
  docker logs --since=10s apimind-yapi-web-dev | rg "hmr update|page reload|public-sass.scss"
  AFTER_ID=$(docker inspect -f '{{.State.StartedAt}}' apimind-yapi-web-dev)
  test "$BEFORE_ID" = "$AFTER_ID"
  git -C yapi diff -- client/styles/public-sass.scss
  ```

  Expected:

  - Recent yapi logs show a Vite update or page reload for the changed source.
  - Container `StartedAt` does not change.
  - Remove the temporary comment before committing:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  perl -0pi -e 's/\n\/\* hmr-smoke \*\/\n\z/\n/' client/styles/public-sass.scss
  git diff -- client/styles/public-sass.scss
  ```

- [ ] **Step 7: Record Docker dev and HMR evidence**

  Append to `apimind/docs/test-reports/yapi-web-dependency-modernization.md`:

  ```markdown
  ## Docker Dev And HMR Readiness

  Command:

  ```bash
  make dev
  cd yapi
  YAPI_WEB_BASE_URL=http://127.0.0.1:4001 npm run smoke:dev
  ```

  HMR check:

  ```bash
  printf "\n/* hmr-smoke */\n" >> yapi/client/styles/public-sass.scss
  docker logs --since=10s apimind-yapi-web-dev | rg "hmr update|page reload|public-sass.scss"
  ```

  Result: passed. Docker dev mode serves the Vite app entry and HMR client; source edits are watched through polling without restarting the yapi container.
  ```

- [ ] **Step 8: Commit dev and HMR stabilization**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  git add package.json scripts/smoke/dev-server-smoke.mjs
  git commit -m "test: add yapi dev server smoke"
  cd /Users/xguo/jsgroup/apimind-dev
  git add docker-compose.yml Makefile yapi apimind/docs/test-reports/yapi-web-dependency-modernization.md
  git commit -m "fix: stabilize yapi docker dev hmr"
  ```

---

## Task 4: Stabilize Vite Build

**Files:**

- Modify: `yapi/vite.config.mjs`
- Create: `yapi/client/shims/react-is.js` if Rollup still cannot read `react-is` named exports.
- Create: `yapi/client/shims/moment.js` if antd 3 still imports named exports from CJS `moment`.
- Modify: `yapi/client/containers/Project/Interface/InterfaceList/InterfaceEditForm.js` if `json-schema-editor-visual` default interop is still broken in build.
- Modify: `yapi/package.json`
- Modify: `apimind/docs/test-reports/yapi-web-dependency-modernization.md`

- [ ] **Step 1: Capture the current build failure exactly**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  docker exec apimind-yapi-web-dev npx vite build --outDir /tmp/yapi-vite-build --emptyOutDir true
  ```

  Expected before this task is complete:

  - Build may fail on one of the existing CJS/ESM interoperability issues.
  - The failing package and import name are recorded before changing config.

- [ ] **Step 2: Add explicit dependency interop config for Vite**

  In `yapi/vite.config.mjs`, keep the existing `optimizeDeps.needsInterop` and add only packages proven by the failure output:

  ```js
  optimizeDeps: {
    esbuildOptions: {
      loader: {
        '.js': 'jsx'
      },
      resolveExtensions: ['.js', '.jsx', '.ts', '.tsx', '.json'],
      define: {
        global: 'globalThis'
      }
    },
    needsInterop: ['moment', 'json-schema-editor-visual', 'react-is']
  }
  ```

  Expected:

  - Dev server restart logs may mention fewer mixed ESM/CJS warnings.
  - If build still fails, the next step addresses the exact unresolved package.

- [ ] **Step 3: Transpile the published JSX package only if build proves it is needed**

  If build fails with JSX in `node_modules/json-schema-editor-visual/package/*.js`, modify the existing `pre-babel-jsx-in-js` plugin condition:

  ```js
  const isVendorJsx = id.includes('/node_modules/json-schema-editor-visual/package/');
  if (id.includes('/node_modules/') && !isVendorJsx) return null;
  ```

  Expected:

  - The JSX parse error for `json-schema-editor-visual/package/index.js` disappears.
  - No other `node_modules` package is passed through this Babel plugin.

- [ ] **Step 4: Fix `json-schema-editor-visual` default import only if Rollup still reports no default export**

  If build fails with:

  ```text
  "default" is not exported by "node_modules/json-schema-editor-visual/package/index.js"
  ```

  replace the default import in `yapi/client/containers/Project/Interface/InterfaceList/InterfaceEditForm.js`:

  ```js
  import jSchema from 'json-schema-editor-visual';
  ```

  with namespace interop:

  ```js
  import * as jSchemaModule from 'json-schema-editor-visual';

  const jSchema = jSchemaModule.default || jSchemaModule;
  ```

  Expected:

  - The existing calls remain unchanged:

  ```js
  const ResBodySchema = jSchema({ lang: 'zh_CN', mock: MOCK_SOURCE });
  const ReqBodySchema = jSchema({ lang: 'zh_CN', mock: MOCK_SOURCE });
  ```

  - The missing default export build error disappears.

- [ ] **Step 5: Add a `react-is` shim only if Rollup still reports missing named exports**

  Create `yapi/client/shims/react-is.js`:

  ```js
  import ReactIs from '../../node_modules/react-is/cjs/react-is.development.js';

  export const AsyncMode = ReactIs.AsyncMode;
  export const ConcurrentMode = ReactIs.ConcurrentMode;
  export const ContextConsumer = ReactIs.ContextConsumer;
  export const ContextProvider = ReactIs.ContextProvider;
  export const Element = ReactIs.Element;
  export const ForwardRef = ReactIs.ForwardRef;
  export const Fragment = ReactIs.Fragment;
  export const Lazy = ReactIs.Lazy;
  export const Memo = ReactIs.Memo;
  export const Portal = ReactIs.Portal;
  export const Profiler = ReactIs.Profiler;
  export const StrictMode = ReactIs.StrictMode;
  export const Suspense = ReactIs.Suspense;
  export const isAsyncMode = ReactIs.isAsyncMode;
  export const isConcurrentMode = ReactIs.isConcurrentMode;
  export const isContextConsumer = ReactIs.isContextConsumer;
  export const isContextProvider = ReactIs.isContextProvider;
  export const isElement = ReactIs.isElement;
  export const isForwardRef = ReactIs.isForwardRef;
  export const isFragment = ReactIs.isFragment;
  export const isLazy = ReactIs.isLazy;
  export const isMemo = ReactIs.isMemo;
  export const isPortal = ReactIs.isPortal;
  export const isProfiler = ReactIs.isProfiler;
  export const isStrictMode = ReactIs.isStrictMode;
  export const isSuspense = ReactIs.isSuspense;
  export const isValidElementType = ReactIs.isValidElementType;
  export const typeOf = ReactIs.typeOf;

  export default ReactIs;
  ```

  Add the alias:

  ```js
  'react-is': path.resolve(__dirname, 'client/shims/react-is.js')
  ```

  Expected:

  - The missing `isValidElementType` export error disappears.
  - The shim is removed when React/React Redux are upgraded enough that it is no longer needed.

- [ ] **Step 6: Add a `moment` shim only if Rollup still reports missing named exports from antd 3**

  Create `yapi/client/shims/moment.js`:

  ```js
  import moment from '../../node_modules/moment/dist/moment.js';

  export const isMoment = moment.isMoment;
  export const locale = moment.locale;
  export default moment;
  ```

  Add the alias:

  ```js
  'moment': path.resolve(__dirname, 'client/shims/moment.js')
  ```

  Expected:

  - The missing `isMoment` or `locale` export errors disappear.

- [ ] **Step 7: Add a build script that uses the approved Vite path**

  Ensure `yapi/package.json` contains:

  ```json
  {
    "build:vite": "NODE_ENV=production npm run prepare:plugins && vite build",
    "build": "npm run build:vite"
  }
  ```

  Expected:

  - `npm run build` is the standard build command for YApi Web.

- [ ] **Step 8: Verify build into `/tmp` before writing static output**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  docker exec apimind-yapi-web-dev npx vite build --outDir /tmp/yapi-vite-build --emptyOutDir true
  ```

  Expected:

  - Build exits `0`.
  - Output is written under `/tmp/yapi-vite-build`, not committed.

- [ ] **Step 9: Record build evidence**

  Append to `apimind/docs/test-reports/yapi-web-dependency-modernization.md`:

  ```markdown
  ## Vite Build Stabilization

  Command:

  ```bash
  docker exec apimind-yapi-web-dev npx vite build --outDir /tmp/yapi-vite-build --emptyOutDir true
  ```

  Result: passed after explicit CJS/ESM compatibility handling for the listed packages.
  ```

- [ ] **Step 10: Commit build stabilization**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  git add package.json vite.config.mjs client/shims client/containers/Project/Interface/InterfaceList/InterfaceEditForm.js
  git commit -m "fix: stabilize yapi vite build"
  cd /Users/xguo/jsgroup/apimind-dev
  git add yapi apimind/docs/test-reports/yapi-web-dependency-modernization.md
  git commit -m "test: record yapi vite build evidence"
  ```

---

## Task 5: Create Dependency Inventory And Upgrade Waves

**Files:**

- Create: `yapi/scripts/check-deps.mjs`
- Create: `apimind/docs/audits/yapi-web-dependency-inventory.md`
- Modify: `apimind/docs/test-reports/yapi-web-dependency-modernization.md`

- [x] **Step 1: Add the dependency inventory script**

  Create `yapi/scripts/check-deps.mjs`:

  ```js
  import fs from 'node:fs';
  import path from 'node:path';

  const packageJson = JSON.parse(fs.readFileSync(new URL('../package.json', import.meta.url), 'utf8'));
  const groups = [
    ['runtime', packageJson.dependencies || {}],
    ['dev', packageJson.devDependencies || {}]
  ];

  for (const [group, deps] of groups) {
    for (const [name, range] of Object.entries(deps).sort(([a], [b]) => a.localeCompare(b))) {
      let installed = 'not-installed';
      try {
        const pkgPath = path.join(process.cwd(), 'node_modules', name, 'package.json');
        installed = JSON.parse(fs.readFileSync(pkgPath, 'utf8')).version;
      } catch {
        installed = 'not-installed';
      }
      console.log(`${group}\t${name}\t${range}\t${installed}`);
    }
  }
  ```

  Expected:

  - The script reads only local files and does not require network.

- [x] **Step 2: Run inventory**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  node scripts/check-deps.mjs > /tmp/yapi-web-deps.tsv
  sed -n '1,80p' /tmp/yapi-web-deps.tsv
  ```

  Expected:

  - Output rows are tab-separated: group, package, declared range, installed version.

- [x] **Step 3: Create the audit document**

  Create `apimind/docs/audits/yapi-web-dependency-inventory.md`:

  ```markdown
  # YApi Web Dependency Inventory

  ## Upgrade Policy

  YApi Web remains the maintained frontend. Dependency upgrades must preserve the existing YApi Web flows and must not require a new `webui` rewrite.

  ## Upgrade Waves

  | Wave | Category | Examples | Risk | Required verification |
  | --- | --- | --- | --- | --- |
  | 0 | Dev, build, and editor baseline | vite, @toast-ui/editor, sass tooling | Medium | `make dev`, HMR readiness smoke, editor save smoke, Vite build |
  | 1 | Low-risk utilities | qs, copy-to-clipboard, md5, sha1, js-base64 | Low | npm test, live login/project/interface smoke |
  | 2 | Data and markdown utilities | markdown-it, json5, swagger-client, ajv candidates | Medium | import/export fixtures, schema editor, mock server smoke |
  | 3 | Request and mock tooling | axios, mockjs, json-schema-faker equivalents | High | mock server, mock client, test collection smoke |
  | 4 | React ecosystem | react, react-dom, react-redux, react-router-dom | High | full YApi Web live smoke and route regression |
  | 5 | antd ecosystem | antd, moment-dependent components | High | form, modal, table, select, date/time controls |
  | 6 | New docs module editor | Milkdown candidates | Medium | docs-only smoke, no interface editor replacement |

  ## Decision Rules

  - Upgrade one wave at a time.
  - Keep each commit scoped to one package family or one compatibility wrapper.
  - Run the required verification before committing.
  - Do not upgrade React and antd in the same commit.
  - Do not introduce Milkdown into interface edit or wiki edit.
  - Introduce Milkdown only for a new document management module with an independent `DocEditor` wrapper and Markdown-first storage.

  ## Current Inventory

  Paste `/tmp/yapi-web-deps.tsv` below as a Markdown table before executing Wave 1.
  ```

  Expected:

  - The document defines the upgrade order before individual package changes begin.

- [x] **Step 4: Fill the current inventory table**

  Convert `/tmp/yapi-web-deps.tsv` into a Markdown table in the same audit file:

  ```markdown
  | Group | Package | Declared | Installed |
  | --- | --- | --- | --- |
  | runtime | @toast-ui/editor | ^3.2.2 | 3.2.2 |
  ```

  Expected:

  - Every dependency in `package.json` appears exactly once.

- [x] **Step 5: Commit the inventory**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  git add scripts/check-deps.mjs
  git commit -m "chore: add yapi dependency inventory helper"
  cd /Users/xguo/jsgroup/apimind-dev
  git add yapi apimind/docs/audits/yapi-web-dependency-inventory.md
  git commit -m "docs: plan yapi dependency upgrade waves"
  ```

---

## Task 6: Build Full Live Smoke Coverage For Upgrade Gates

**Files:**

- Create: `yapi/scripts/smoke/dependency-smoke.mjs`
- Modify: `yapi/package.json`
- Modify: `apimind/docs/designs/live-smoke-test-plan.md`
- Modify: `apimind/docs/test-reports/yapi-web-dependency-modernization.md`

- [ ] **Step 1: Add the smoke command**

  Add to `yapi/package.json` scripts:

  ```json
  {
    "smoke:deps": "node scripts/smoke/dependency-smoke.mjs"
  }
  ```

  Expected:

  - The command exists before dependency waves begin.

- [ ] **Step 2: Create the smoke script scaffold**

  Create `yapi/scripts/smoke/dependency-smoke.mjs`:

  ```js
  import http from 'node:http';

  const baseURL = process.env.YAPI_WEB_BASE_URL || 'http://127.0.0.1:4001';
  const apiURL = process.env.APIMIND_API_BASE_URL || 'http://127.0.0.1:8888';

  function get(url) {
    return new Promise((resolve, reject) => {
      const req = http.get(url, res => {
        let body = '';
        res.setEncoding('utf8');
        res.on('data', chunk => {
          body += chunk;
        });
        res.on('end', () => resolve({ statusCode: res.statusCode, headers: res.headers, body }));
      });
      req.on('error', reject);
      req.setTimeout(15000, () => req.destroy(new Error(`timeout ${url}`)));
    });
  }

  async function assertOK(label, url, predicate) {
    const response = await get(url);
    if (response.statusCode !== 200) {
      throw new Error(`${label} returned status ${response.statusCode}`);
    }
    if (predicate && !predicate(response)) {
      throw new Error(`${label} response did not match expected shape`);
    }
    console.log(`${label}: ok`);
  }

  await assertOK('web index', `${baseURL}/`, response => response.body.includes('/client/index.jsx'));
  await assertOK('user status api', `${apiURL}/api/user/status`, response => response.body.includes('errcode'));
  await assertOK('editor shim', `${baseURL}/client/shims/tui-editor.js`, response => response.body.includes('@toast-ui'));

  console.log('dependency smoke baseline passed');
  ```

  Expected:

  - The scaffold validates that the web app, API envelope, and editor shim are reachable.
  - Browser-level create-project/create-interface/click-save steps can be added with the Browser or Chrome plugin when that automation is formalized.

- [ ] **Step 3: Extend live smoke plan with dependency gates**

  Add a section to `apimind/docs/designs/live-smoke-test-plan.md`:

  ```markdown
  ## Dependency Upgrade Gate

  Before each YApi Web dependency upgrade commit, run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  YAPI_WEB_BASE_URL=http://127.0.0.1:4001 npm run smoke:dev
  YAPI_WEB_BASE_URL=http://127.0.0.1:4001 APIMIND_API_BASE_URL=http://127.0.0.1:8888 npm run smoke:deps
  ```

  Manual browser coverage for high-risk waves must include login, create project, enter project, create interface, edit interface, save interface, mock server URL, test collection/mock client execution, and one source edit that updates through Vite HMR without restarting the yapi container.
  ```

- [ ] **Step 4: Run the smoke scaffold**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  YAPI_WEB_BASE_URL=http://127.0.0.1:4001 npm run smoke:dev
  YAPI_WEB_BASE_URL=http://127.0.0.1:4001 APIMIND_API_BASE_URL=http://127.0.0.1:8888 npm run smoke:deps
  ```

  Expected:

  ```text
  dev server smoke passed
  web index: ok
  user status api: ok
  editor shim: ok
  dependency smoke baseline passed
  ```

- [ ] **Step 5: Commit smoke gate**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  git add package.json scripts/smoke/dependency-smoke.mjs
  git commit -m "test: add yapi dependency smoke gate"
  cd /Users/xguo/jsgroup/apimind-dev
  git add yapi apimind/docs/designs/live-smoke-test-plan.md apimind/docs/test-reports/yapi-web-dependency-modernization.md
  git commit -m "docs: add yapi dependency smoke gate"
  ```

---

## Task 7: Execute Low-Risk Dependency Wave

**Files:**

- Modify: `yapi/package.json`
- Modify: `yapi/package-lock.json`
- Modify: `apimind/docs/audits/yapi-web-dependency-inventory.md`
- Modify: `apimind/docs/test-reports/yapi-web-dependency-modernization.md`

- [ ] **Step 1: Select one low-risk package family**

  Start with packages that do not shape React rendering or HTTP contracts:

  ```text
  copy-to-clipboard
  md5
  sha1
  js-base64
  qs
  compare-versions
  ```

  Expected:

  - One commit updates one package family.
  - No React, antd, axios, mockjs, ajv, or schema package is included in Wave 1.

- [ ] **Step 2: Check current usage before upgrading**

  Example for `qs`:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  rg -n "from 'qs'|require\\('qs'\\)|qs\\." yapi/client yapi/common yapi/exts
  ```

  Expected:

  - All call sites are known before version changes.

- [ ] **Step 3: Upgrade one package family**

  Example:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  npm install qs@latest --package-lock-only
  ```

  Expected:

  - Only `package.json` and `package-lock.json` change unless call-site fixes are proven necessary.

- [ ] **Step 4: Run verification**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  npm test
  YAPI_WEB_BASE_URL=http://127.0.0.1:4001 APIMIND_API_BASE_URL=http://127.0.0.1:8888 npm run smoke:deps
  ```

  Expected:

  - Unit tests pass or existing unrelated failures are documented with exact output.
  - Dependency smoke gate passes.

- [ ] **Step 5: Update inventory and report**

  Update `apimind/docs/audits/yapi-web-dependency-inventory.md` row for the upgraded package and append:

  ```markdown
  ## Wave 1 Package Upgrade: qs

  Changed package: `qs`
  Verification:

  ```bash
  npm test
  YAPI_WEB_BASE_URL=http://127.0.0.1:4001 APIMIND_API_BASE_URL=http://127.0.0.1:8888 npm run smoke:deps
  ```

  Result: passed.
  ```

- [ ] **Step 6: Commit the package family upgrade**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/yapi
  git add package.json package-lock.json
  git commit -m "chore: update yapi qs dependency"
  cd /Users/xguo/jsgroup/apimind-dev
  git add yapi apimind/docs/audits/yapi-web-dependency-inventory.md apimind/docs/test-reports/yapi-web-dependency-modernization.md
  git commit -m "docs: record yapi qs upgrade"
  ```

---

## Task 8: Define React And Antd Upgrade Gates

**Files:**

- Modify: `apimind/docs/audits/yapi-web-dependency-inventory.md`
- Create: `apimind/docs/designs/yapi-react-antd-upgrade-gates.md`

- [ ] **Step 1: Create the React/antd gate document**

  Create `apimind/docs/designs/yapi-react-antd-upgrade-gates.md`:

  ```markdown
  # YApi React And Antd Upgrade Gates

  ## Rule

  React and antd upgrades are high-risk and must not be combined in one commit.

  ## React Gate

  React upgrade can begin only after:

  - Vite build passes.
  - Dev server smoke and HMR readiness pass.
  - Dependency smoke passes.
  - Editor save smoke passes.
  - `rg -n "componentWillMount|componentWillReceiveProps|componentWillUpdate" yapi/client yapi/exts` has a tracked remediation list.
  - `react-router-dom` route smoke is documented.

  ## Antd Gate

  antd upgrade can begin only after:

  - React gate is complete.
  - Form API migration plan exists for `Form.create`, `getFieldDecorator`, modal forms, table renderers, select controls, tabs, tree, and upload.
  - Manual smoke includes login, project list, project settings, interface edit, interface run, member management, test collection, and a source edit that hot-reloads without restarting the yapi container.

  ## Milkdown Gate

  Milkdown can be introduced only for a new document management module. It must use an independent `DocEditor` wrapper, Markdown-first storage, and no shared field with interface remarks or wiki remarks.
  ```

  Expected:

  - High-risk upgrades have explicit gates before implementation begins.

- [ ] **Step 2: Link gates from dependency inventory**

  Add to `apimind/docs/audits/yapi-web-dependency-inventory.md`:

  ```markdown
  ## High-Risk Upgrade Gates

  React, antd, and Milkdown decisions are governed by `apimind/docs/designs/yapi-react-antd-upgrade-gates.md`.
  ```

- [ ] **Step 3: Commit gate docs**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  git add apimind/docs/audits/yapi-web-dependency-inventory.md apimind/docs/designs/yapi-react-antd-upgrade-gates.md
  git commit -m "docs: define yapi frontend upgrade gates"
  ```

---

## Final Verification

Run after completing the plan tasks for a wave:

```bash
cd /Users/xguo/jsgroup/apimind-dev
git status --short --branch
git -C yapi status --short --branch
docker compose ps
docker logs --tail=120 apimind-yapi-web-dev
cd yapi
npm test
YAPI_WEB_BASE_URL=http://127.0.0.1:4001 npm run smoke:dev
YAPI_WEB_BASE_URL=http://127.0.0.1:4001 npm run smoke:editor-module
YAPI_WEB_BASE_URL=http://127.0.0.1:4001 APIMIND_API_BASE_URL=http://127.0.0.1:8888 npm run smoke:deps
```

Then run the live browser steps in `yapi/scripts/smoke/editor-save-smoke.md` for changes that touch the editor, React, antd, routing, request handling, mock server, or test collection flows.

Expected:

- Root and yapi status show only intentional staged or committed changes.
- Docker services are running through `make dev`.
- No Vite import-resolution errors appear in recent yapi logs.
- Vite dev smoke confirms the app entry and HMR client are served.
- Editor-sensitive changes pass the live save runbook and produce a successful `/api/interface/up` response.
- Unit tests and smoke commands pass, or any existing unrelated failures are recorded in `apimind/docs/test-reports/yapi-web-dependency-modernization.md` with exact command output.

## Execution Order

1. Task 1: stabilize official TOAST UI Editor upgrade.
2. Task 2: add editor module smoke and live editor save smoke coverage.
3. Task 3: make Docker dev mode and Vite HMR readiness reliable.
4. Task 4: make Vite build reliable.
5. Task 5: create dependency inventory and upgrade waves.
6. Task 6: add live dependency smoke gate.
7. Task 7: execute low-risk upgrade wave one package family at a time.
8. Task 8: define React, antd, and Milkdown gates before high-risk upgrades.

## Self-Review

- Spec coverage: The plan covers the agreed direction of maintaining YApi Web, upgrading old dependencies gradually, keeping Docker dev mode and Vite HMR reliable, keeping TOAST UI Editor for existing interface/wiki editing, and allowing Milkdown only behind a new document management module gate.
- Placeholder scan: The plan contains no placeholder implementation sections and no ambiguous package upgrade instruction without a verification gate.
- Type and command consistency: Paths use the current repo layout, YApi changes are committed inside the submodule first, and parent commits record the updated submodule pointer plus apimind documentation.
