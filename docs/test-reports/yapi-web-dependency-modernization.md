# YApi Web Dependency Modernization Test Report

## Editor Module Smoke

Command:

```bash
cd /Users/xguo/jsgroup/apimind-dev/yapi
YAPI_WEB_BASE_URL=http://127.0.0.1:4001 npm run smoke:editor-module
```

Result: passed. The Vite-served editor shim resolves to `@toast-ui/editor`, and interface edit code calls `getHTML()`.

## Editor Save Smoke

Runbook: `yapi/scripts/smoke/editor-save-smoke.md`

Result: pending manual browser verification. The module-level smoke has passed; this live runbook still needs an interactive browser pass before high-risk editor or React/antd upgrade waves.

## Local YApi Dev And HMR Readiness

Command:

```bash
make dev APIMIND_API_PORT=8889 YAPI_WEB_PORT=4001
make web-dev APIMIND_API_PORT=8889 YAPI_WEB_PORT=4001
cd /Users/xguo/jsgroup/apimind-dev/yapi
YAPI_WEB_BASE_URL=http://127.0.0.1:4001 npm run smoke:dev
curl -sS http://127.0.0.1:4001/api/user/status
```

HMR check:

Apply a temporary `/* hmr-smoke-local */` comment to `yapi/client/styles/public-sass.scss`, then verify:

```bash
curl -sS 'http://127.0.0.1:4001/client/styles/public-sass.scss' | rg 'hmr-smoke-local|updateStyle|sourceMappingURL'
git -C yapi diff -- client/styles/public-sass.scss
```

Result: passed. This supersedes the older Docker Web dev path. `make dev` now starts only MongoDB and apimind, `make web-dev` starts YApi Web locally with Vite on `127.0.0.1:4001`, and `docker compose ps` lists only `mongo` and `apimind`. The dev smoke passed, `/api/user/status` returned the backend unauthenticated response `{"errcode":40011,...}`, and the temporary Sass edit was served as a Vite hot module containing `updateStyle`.

## Vite Build Stabilization

Command:

```bash
cd /Users/xguo/jsgroup/apimind-dev/yapi
npx vite build --outDir /tmp/yapi-vite-build --emptyOutDir true
```

Result: passed. Build output was written under `/tmp/yapi-vite-build`.

Compatibility decisions:

- Upgraded `json-schema-editor-visual` from `1.0.23` to `1.1.1`.
- Evaluated `json-schema-editor-visual@2.0.0`, but did not keep it because it introduces nested `antd@4.24.16` while its own code still imports the removed `Icon` API.
- Upgraded `antd` within the current major line from `3.2.2` to `3.26.20`.
- Evaluated antd4 feasibility. It requires React `>=16.9.0`, which the lockfile can satisfy with React `16.14.0`, but YApi Web still uses antd3 APIs such as `Form.create`, `Icon type`, and `LocaleProvider`; antd4 should be handled as a separate UI migration gate rather than a build stabilization patch.
- Upgraded `react-redux` from `5.1.2` to `6.0.1`, which is still compatible with React16.
- Added explicit build interop for legacy mixed modules that still combine ESM imports with `module.exports`: `json-schema-editor-visual/package/*.js` and `exts/yapi-plugin-advanced-mock/AdvMock.js`.
- Kept `react-is` and `moment` shims because React Redux and antd3 still import named exports from CommonJS packages during Rollup production build.

## Dependency Inventory

Command:

```bash
cd /Users/xguo/jsgroup/apimind-dev/yapi
node scripts/check-deps.mjs > /tmp/yapi-web-deps.tsv
sed -n '1,80p' /tmp/yapi-web-deps.tsv
```

Result: passed. The generated TSV contains every direct YApi Web dependency from `dependencies` and `devDependencies`, with the declared range and locally installed version. The snapshot and upgrade waves were recorded in `apimind/docs/audits/yapi-web-dependency-inventory.md`.

## Dependency Smoke Gate

Command:

```bash
cd /Users/xguo/jsgroup/apimind-dev/yapi
YAPI_WEB_BASE_URL=http://127.0.0.1:4001 npm run smoke:dev
YAPI_WEB_BASE_URL=http://127.0.0.1:4001 APIMIND_API_BASE_URL=http://127.0.0.1:8889 npm run smoke:deps
```

Result: passed. The gate passed through the default Vite proxy path and with explicit `APIMIND_API_BASE_URL=http://127.0.0.1:8889`. It checks local Vite Web readiness, backend YApi response envelope compatibility, and the maintained TOAST UI editor shim before each dependency upgrade wave.

## Wave 1 Package Upgrade: copy-to-clipboard

Changed package: `copy-to-clipboard` from `3.0.8` to `4.0.2`.

Usage checked:

- `client/containers/Project/Setting/ProjectToken/ProjectToken.js`
- `client/containers/Project/Interface/InterfaceCol/InterfaceColContent.js`
- `client/containers/Project/Interface/InterfaceList/View.js`

All call sites use the existing default function API: `copy(value)`.

Verification:

```bash
npm test
npx vite build --outDir /tmp/yapi-vite-build --emptyOutDir true
npm run smoke:dev
APIMIND_API_BASE_URL=http://127.0.0.1:8889 npm run smoke:deps
```

Result: Vite build, dev smoke, and dependency smoke passed. `npm test` still fails before assertions on the existing AVA/Babel baseline: AVA loads `babel-core@6.26.3`, while current Babel 7 plugins require `@babel/core` `^7.0.0-0`.

## Wave 1 Package Upgrade: md5

Changed package: `md5` from `2.2.1` to `2.3.0`.

Usage checked:

- `common/power-string.js`
- `exts/yapi-plugin-swagger-auto-sync/interfaceSyncUtils.js`

Both call sites use the existing function API: `md5(value)`. A direct Node check confirmed `md5('abc')` still returns `900150983cd24fb0d6963f7d28e17f72`.

Verification:

```bash
npm test
npx vite build --outDir /tmp/yapi-vite-build --emptyOutDir true
npm run smoke:dev
APIMIND_API_BASE_URL=http://127.0.0.1:8889 npm run smoke:deps
```

Result: Vite build, dev smoke, and dependency smoke passed. `npm test` still fails before assertions on the existing AVA/Babel baseline: AVA loads `babel-core@6.26.3`, while current Babel 7 plugins require `@babel/core` `^7.0.0-0`.

## Wave 1 Package Upgrade: js-base64

Changed package: `js-base64` from `2.6.4` to `3.7.8`.

Usage checked:

- `common/power-string.js`

The call site uses the named `Base64` export. A direct Node check confirmed `Base64.encode('abc')` returns `YWJj` and `Base64.decode('YWJj')` returns `abc`.

Verification:

```bash
npx vite build --outDir /tmp/yapi-vite-build --emptyOutDir true
npm run smoke:dev
APIMIND_API_BASE_URL=http://127.0.0.1:8889 npm run smoke:deps
```

Result: Vite build, dev smoke, and dependency smoke passed.

## YApi AVA Test Baseline

Command:

```bash
cd /Users/xguo/jsgroup/apimind-dev/yapi
npm test
```

Result: passed after upgrading the YApi web test runner from `ava@0.22.0` to `ava@2.4.0` and replacing the Babel 6 `babel-register` hook with Babel 7 `@babel/register`.

Notes:

- `test/server/**/*.js` is excluded from the YApi web test baseline because this submodule no longer carries the old YApi Node server implementation; the backend is provided by `apimind`.
- The remaining YApi web/common baseline passed with `23 tests passed`.
