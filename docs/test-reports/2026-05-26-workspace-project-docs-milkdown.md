# Workspace / Project Docs Milkdown Test Report

## Scope

- Workspace Docs
- Project Wiki/Docs
- Milkdown Markdown editing
- Docs HTML export
- Old Wiki compatibility
- Existing interface data export regression

## Commands

- `go test ./internal/service/doc ./internal/service/wiki ./internal/service/export`: PASS
- `go test ./internal/service/doc ./api/internal/handler/apimind ./api/internal/...`: PASS
- `npm --prefix yapi run build`: PASS
- `make ps`: API and Mongo containers are running; Vite dev server is reachable on `127.0.0.1:4001`.

## HTTP Smoke

- Login as local default admin: PASS
- Workspace Docs special project resolve via `/api/docs/workspace_project?workspace_id=15`: PASS
- Workspace Docs create/read under the resolved `kind=docs` project via `/api/docs/create` and `/api/docs/list`: PASS
- Project Wiki create/read via `/api/docs/create` and `/api/docs/get`: PASS
- Docs HTML export via `/api/docs/export/html`: PASS
- Exported HTML contains `table-of-contents` and saved doc title: PASS

## Browser Smoke

- Open `http://127.0.0.1:4001/group`: PASS
- Workspace `文档` Tab removed from the group project list page after rollback: PASS
- Hidden/system template workspace is not shown in the group left navigation: PASS
- Workspace docs project behaves like a normal project entry and keeps the normal project top navigation: PASS
- Workspace docs project uses the original interface route shape; left side shows document navigation and right side shows Markdown preview/edit: PASS
- Workspace docs project auto-selects the first document after loading: PASS
- Workspace docs left navigation includes search, root create, drag tree, and per-document rename/copy/delete/new-child operation buttons: PASS
- Workspace docs raw Markdown editor is CodeMirror-based and Milkdown is not rendered: PASS
- Workspace docs mode switch supports `预览 / 编辑 / 分屏`: PASS
- Split mode shows raw editor and Markdown viewer side by side: PASS
- Floating outline renders headings and is hidden when no headings exist: PASS
- Dirty-state confirmation protects unsaved edits when switching documents: PASS
- Open `/project/26/wiki`: PASS
- Project Wiki uses the original `yapi-plugin-wiki` page and does not render the new docs tree: PASS
- Project Wiki shows the original single-page Wiki editor entry: PASS
- Docs workspace raw editor remains scoped to `kind=docs` projects under `/interface/api`: PASS
- Open `/project/26/interface/api`; interface list still loads: PASS
- Open `/project/26/data`; existing data export UI still renders: PASS

## Notes

- Existing `/api/plugin/export` behavior was not changed.
- Docs HTML export uses `/api/docs/export/*`.
- Workspace Docs is no longer verified as `project_id=0`; it is verified through a fixed project with `kind=docs`.
- Main Workspace Docs route is `/project/:id/interface/api`, not `/project/:id/wiki`.
- Smoke data created during this run:
  - Workspace doc: `Smoke Workspace Doc`
  - Workspace docs project: `工作区文档` (`kind=docs`, id `33` in the local dev DB)
  - Workspace docs page doc: `工作区规范`
  - Project Wiki doc: `Smoke Project Wiki`
