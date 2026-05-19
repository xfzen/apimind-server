# YApi Web Dependency Inventory

## Upgrade Policy

YApi Web remains the maintained frontend. Dependency upgrades must preserve the existing YApi Web flows and must not require a new `webui` rewrite.

Upgrade work must prioritize compatibility with:

- the existing YApi Web routes, class components, and antd 3 component APIs;
- the apimind Go backend's YApi-compatible HTTP contract;
- the original MongoDB collection shape used by YApi;
- mock server and mock client/test collection runtime behavior.

## Upgrade Waves

| Wave | Category | Examples | Risk | Required verification |
| --- | --- | --- | --- | --- |
| 0 | Dev, build, and editor baseline | vite, @toast-ui/editor, sass tooling | Medium | `make dev`, `make web-dev`, HMR readiness smoke, editor save smoke, Vite build |
| 1 | Low-risk utilities | qs, copy-to-clipboard, md5, sha1, js-base64 | Low | dependency inventory diff, Vite build, live login/project/interface smoke |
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
- Prefer current major-line upgrades before cross-major rewrites when the current YApi Web APIs still depend on old React or antd behavior.
- If a cross-major upgrade requires broad component rewrites, first add a smoke gate that covers login, project creation, interface creation, interface edit/save, interface run, member management, test collection, mock server, and mock client.

## High-Risk Upgrade Gates

React, antd, and Milkdown decisions are governed by `apimind/docs/designs/yapi-react-antd-upgrade-gates.md`.

## Current Inventory

Generated with:

```bash
cd /Users/xguo/jsgroup/apimind-dev/yapi
node scripts/check-deps.mjs > /tmp/yapi-web-deps.tsv
```

| Group | Package | Declared | Installed |
| --- | --- | --- | --- |
| runtime | @toast-ui/editor | ^3.2.2 | 3.2.2 |
| runtime | ajv | ^5.5.1 | 5.5.2 |
| runtime | ajv-i18n | ^2.2.0 | 2.2.0 |
| runtime | axios | 0.18.1 | 0.18.1 |
| runtime | compare-versions | ^3.4.0 | 3.6.0 |
| runtime | copy-to-clipboard | ^4.0.2 | 4.0.2 |
| runtime | crypto-js | ^3.1.9-1 | 3.3.0 |
| runtime | deep-extend | ^0.5.0 | 0.5.1 |
| runtime | deref | ^0.7.3 | 0.7.6 |
| runtime | easy-json-schema | 0.0.2-beta | 0.0.2-beta |
| runtime | generate-schema | ^2.6.0 | 2.6.0 |
| runtime | immer | ^1.1.1 | 1.12.1 |
| runtime | js-base64 | ^3.7.8 | 3.7.8 |
| runtime | json-schema-faker | 0.5.0-rc16 | 0.5.0-rc16 |
| runtime | json-schema-ref-parser | 4.0.0 | 4.0.0 |
| runtime | json5 | 0.5.1 | 0.5.1 |
| runtime | jsondiffpatch | 0.3.11 | 0.3.11 |
| runtime | jsrsasign | ^8.0.12 | 8.0.24 |
| runtime | markdown-it | ^8.4.2 | 8.4.2 |
| runtime | markdown-it-anchor | 4.0.0 | 4.0.0 |
| runtime | markdown-it-table-of-contents | 0.3.2 | 0.3.2 |
| runtime | md5 | ^2.3.0 | 2.3.0 |
| runtime | mockjs | 1.0.1-beta3 | 1.0.1-beta3 |
| runtime | moment | ^2.19.3 | 2.30.1 |
| runtime | qs | ^6.7.0 | 6.14.0 |
| runtime | sha.js | 2.4.9 | 2.4.9 |
| runtime | sha1 | 1.1.1 | 1.1.1 |
| runtime | swagger-client | ^3.5.1 | 3.36.0 |
| runtime | tslib | 1.8.0 | 1.8.0 |
| runtime | underscore | 1.8.3 | 1.8.3 |
| runtime | url | 0.11.0 | 0.11.0 |
| runtime | vm2 | ^3.8.4 | 3.10.0 |
| dev | @babel/core | ^7.24.0 | 7.28.5 |
| dev | @babel/plugin-proposal-class-properties | ^7.18.6 | 7.18.6 |
| dev | @babel/plugin-proposal-decorators | ^7.24.0 | 7.28.0 |
| dev | @babel/plugin-transform-runtime | ^7.24.0 | 7.28.5 |
| dev | @babel/preset-env | ^7.24.0 | 7.28.5 |
| dev | @babel/preset-react | ^7.24.0 | 7.28.5 |
| dev | @babel/runtime | ^7.24.0 | 7.28.4 |
| dev | @rollup/plugin-commonjs | ^25.0.7 | 25.0.8 |
| dev | @vitejs/plugin-react | ^4.2.0 | 4.7.0 |
| dev | antd | ^3.26.20 | 3.26.20 |
| dev | anujs | ^1.2.6 | 1.7.5 |
| dev | assets-webpack-plugin | ^7.1.1 | 7.1.1 |
| dev | ava | ^0.22.0 | 0.22.0 |
| dev | babel-eslint | ^7.2.3 | 7.2.3 |
| dev | babel-loader | ^9.1.3 | 9.2.1 |
| dev | babel-plugin-import | ^1.13.8 | 1.13.8 |
| dev | brace | ^0.10.0 | 0.10.0 |
| dev | buffer | ^6.0.3 | 6.0.3 |
| dev | compression-webpack-plugin | ^10.0.0 | 10.0.0 |
| dev | conventional-changelog-cli | ^2.1.1 | 2.2.2 |
| dev | copy-webpack-plugin | ^11.0.0 | 11.0.0 |
| dev | core-decorators | ^0.17.0 | 0.17.0 |
| dev | css-loader | ^6.10.0 | 6.11.0 |
| dev | eslint | ^3.19.0 | 3.19.0 |
| dev | eslint-plugin-import | ^2.2.0 | 2.32.0 |
| dev | eslint-plugin-react | ^7.1.0 | 7.37.5 |
| dev | ghooks | ^2.0.0 | 2.0.4 |
| dev | json-schema-editor-visual | ^1.1.1 | 1.1.1 |
| dev | less | ^4.2.0 | 4.4.2 |
| dev | less-loader | ^11.1.0 | 11.1.4 |
| dev | markdown-it-include | ^1.0.0 | 1.1.1 |
| dev | mini-css-extract-plugin | ^2.9.0 | 2.9.4 |
| dev | nodemon | ^1.11.0 | 1.19.4 |
| dev | prop-types | ^15.5.10 | 15.8.1 |
| dev | rc-queue-anim | ^1.2.0 | 1.8.5 |
| dev | rc-scroll-anim | ^1.0.7 | 1.0.7 |
| dev | rc-tween-one | ^1.5.5 | 1.8.1 |
| dev | react | ^16.2.0 | 16.14.0 |
| dev | react-dnd | ^2.5.1 | 2.6.0 |
| dev | react-dnd-html5-backend | ^2.5.1 | 2.6.0 |
| dev | react-dom | ^16.2.0 | 16.14.0 |
| dev | react-redux | ^6.0.1 | 6.0.1 |
| dev | react-router-dom | ^4.1.1 | 4.3.1 |
| dev | reactabular-dnd | ^8.9.0 | 8.16.0 |
| dev | reactabular-table | ^8.9.0 | 8.14.0 |
| dev | recharts | ^1.0.0-beta.0 | 1.8.6 |
| dev | redux | 3.7.2 | 3.7.2 |
| dev | redux-devtools | ^3.4.0 | 3.7.0 |
| dev | redux-devtools-dock-monitor | ^1.1.2 | 1.2.0 |
| dev | redux-devtools-log-monitor | ^1.3.0 | 1.4.0 |
| dev | redux-promise | ^0.5.3 | 0.5.3 |
| dev | rewire | ^2.5.2 | 2.5.2 |
| dev | sass-embedded | ^1.77.5 | 1.93.2 |
| dev | sass-loader | ^13.3.3 | 13.3.3 |
| dev | string-replace-webpack-plugin | ^0.1.3 | 0.1.3 |
| dev | table-resolver | ^3.2.0 | 3.3.0 |
| dev | validate-commit-msg | ^2.12.2 | 2.14.0 |
| dev | vite | ^5.2.0 | 5.4.21 |
| dev | webpack | ^5.91.0 | 5.102.1 |
| dev | webpack-cli | ^5.1.4 | 5.1.4 |
| dev | webpack-dev-middleware | ^6.1.3 | 6.1.3 |
| dev | webpack-node-externals | ^3.0.0 | 3.0.0 |
| dev | ydoc-plugin-img-view | ^1.0.1 | 1.0.3 |
