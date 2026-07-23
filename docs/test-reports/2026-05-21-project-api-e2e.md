# Project API Real-Service E2E Report

Date: 2026-05-21

API base:

```text
http://127.0.0.1:8889
```

Scope:

- ApiMind workspace/project from local config: `mydev/apimind`
- ApiMind cat used for selecting interfaces: `project`
- Selected interfaces:
  - `POST /api/project/add`
  - `GET /api/project/get`

This test calls the running Go backend over HTTP. It does not use `httptest`, fake repositories, mocked handlers, or direct database access.

## Command

```bash
bash scripts/project-api-e2e.sh
```

The command required normal host access to `127.0.0.1:8889` because the sandbox blocked direct local HTTP connections.

## Result

Pass.

Created project:

```text
project_id=27
name=codex-project-e2e-20260521135218
group_id=14
```

## Cases

| Case | Request | Expected | Actual |
| --- | --- | --- | --- |
| Success create project | `POST /api/project/add` with `name`, `basepath`, `group_id`, `project_type` | `errcode=0`, returns created project id | Pass |
| Success read project detail | `GET /api/project/get?id=27` | `errcode=0`, returns same project name and `cat` array | Pass |
| Error: missing name | `POST /api/project/add` without `name` | `errcode=400`, message contains `项目名称或分组不能为空` | Pass |
| Error: missing group | `POST /api/project/add` without `group_id` | `errcode=400`, message contains `项目名称或分组不能为空` | Pass |
| Error: duplicate name | `POST /api/project/add` with the same `name` and `group_id` | `errcode=400`, message contains `项目名已存在` | Pass |

## Captured Output

```text
ApiMind project API e2e base: http://127.0.0.1:8889
PASS project add success: project_id=27 name=codex-project-e2e-20260521135218 group_id=14
PASS project get detail: project_id=27 includes cat array
PASS abnormal missing name: errcode=400
PASS abnormal missing group: errcode=400
PASS abnormal duplicate name: errcode=400
```
