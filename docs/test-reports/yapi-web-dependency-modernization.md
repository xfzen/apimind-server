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

## Docker Dev And HMR Readiness

Command:

```bash
APIMIND_API_PORT=8889 YAPI_WEB_PORT=4001 make dev
cd yapi
YAPI_WEB_BASE_URL=http://127.0.0.1:4001 npm run smoke:dev
```

HMR check:

```bash
Apply a temporary `/* hmr-smoke */` comment to `yapi/client/styles/public-sass.scss`, then verify:

```bash
docker inspect -f '{{.State.StartedAt}}' apimind-yapi-web-dev
curl -sS 'http://127.0.0.1:4001/client/styles/public-sass.scss' | rg 'hmr-smoke|updateStyle|sourceMappingURL'
git -C yapi diff -- client/styles/public-sass.scss
```

Result: passed for dev server readiness. `npm ci` ran after the lockfile hash changed, `node_modules/.package-lock.hash` matches `package-lock.json`, `smoke:dev` passed, Vite served the changed Sass module with `import.meta.hot` and `updateStyle`, and the container `StartedAt` value stayed `2026-05-19T20:18:54.877467433Z`. With no attached browser WebSocket client, `docker logs --since=10s` did not emit an `hmr update` line, so the evidence is the served transformed module plus unchanged container start time.

## Existing YApi AVA Test Baseline

Command:

```bash
docker exec apimind-yapi-web-dev npm test
```

Result: failed before running assertions. AVA loads `babel-core@6.26.3`, while the current Babel 7 plugins require `@babel/core` version `^7.0.0-0`; the error is `Requires Babel "^7.0.0-0", but was loaded with "6.26.3"`. This is an existing test-toolchain compatibility issue and is not fixed by the dev/HMR smoke work.
