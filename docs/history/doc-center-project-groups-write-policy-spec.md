> Historical migration copy. Original path: `docs/specs/doc-center-project-groups-write-policy.md`. Parent source baseline: `19d6d428f544bb2da94337d6613a697e0c67819c`.

# Doc Center Project Groups And Write Policy Spec

## Background

ApiMind current hierarchy for API contracts remains:

```text
workspace / project / cat / interface
```

For Markdown documents, ApiMind now uses one default doc center per workspace. The doc center is implemented as a special project:

```text
workspace / 工作区文档 project(kind=docs) / doc group / doc
```

Current relevant implementation:

- `apimind/internal/service/doc/service.go`
  - `Service.EnsureWorkspaceProject` creates or returns the workspace docs project.
  - `Service.Create`, `Service.Update`, `Service.Move`, `Service.List`, `Service.Get` manage `domain.Doc`.
- `apimind/internal/service/doc/types.go`
  - `ProjectKindWorkspaceDocs = "docs"`
  - `WorkspaceDocsProjectName = "工作区文档"`
  - `DocItem.ParentID` already supports tree structure.
- `apimind/internal/domain/doc.go`
  - `Doc` has `WorkspaceID`, `ProjectID`, `ParentID`, `Title`, `Slug`, `ContentMD`, `DocType`, `Tags`, `Sort`.
- `apimind/internal/mcp/tools.go`
  - MCP already exposes doc-center oriented tools: `get_doc_center`, `list_docs`, `search_docs`, `get_doc`, `upsert_doc`.

Templates are no longer a separate `_system/_templates` project or interface-backed asset. A template is a Markdown doc under a workspace doc center, distinguished by doc group or tags.

## Goals

1. Each workspace has exactly one default doc center project.
2. The doc center automatically maintains first-level groups:
   - `Public`
   - `Templates`
   - one group for each normal business project in that workspace.
3. Agent writes are limited by the repository's local `apimind-contract.yaml` binding.
4. A bound project can write only into:
   - `Public`
   - `Templates`
   - the group named exactly as the local bound project.
5. Templates are represented by docs under `Templates`, not by template-specific API/MCP tools.
6. Existing API contract flow (`workspace / project / cat / interface`) is not changed.

## Non-goals

- Do not reintroduce `_system/_templates`.
- Do not add template-specific MCP tools such as `list_templates` or `update_template`.
- Do not add a new database collection for doc groups.
- Do not implement multi-level permission systems for docs.
- Do not change Web UI routing beyond what is required to display and create first-level doc groups.
- Do not change interface cat/interface write rules.
- Do not use MCP token `project_ids` as the write-bound project source.

## Data Model

Use first-level `domain.Doc` records as doc groups.

```text
Doc{
  WorkspaceID: <workspace_id>,
  ProjectID: <workspace_docs_project_id>,
  ParentID: 0,
  Title: "Public" | "Templates" | <project.name>,
  Slug: "public" | "templates" | "project-<project_id>",
  ContentMD: "",
  DocType: "group",
  Tags: [...]
}
```

Child Markdown docs remain normal docs:

```text
Doc{
  ParentID: <doc_group_id>,
  DocType: "markdown",
  ContentMD: "...",
}
```

### Reserved Groups

`Public` and `Templates` are reserved system group titles.

If a business project is named `Public` or `Templates`, the implementation must not silently merge it with the reserved system group. First phase should reject such project-group auto-creation and report a clear conflict.

### Slug Rules

Reserved group slugs are fixed and reserved:

- `Public` uses `public`
- `Templates` uses `templates`

Project group titles use the exact project name, but project group slugs should use `project-<project_id>` internally. This avoids collisions between normalized names such as `foo bar` and `foo-bar`.

MCP and Skill routing must use group titles for policy decisions. Slugs are allowed as lookup helpers, but they must not be used as the authorization source.

## Group Initialization

Extend doc center initialization with idempotent group ensure logic.

Trigger points:

- `DocService.EnsureWorkspaceProject`
- MCP `get_doc_center`
- Web workspace doc center entry

Behavior:

1. Ensure the workspace docs project exists.
2. Ensure first-level `Public` group exists.
3. Ensure first-level `Templates` group exists.
4. List normal business projects in the workspace.
5. For each normal business project, ensure one first-level group with title equal to `project.name`.
6. Exclude the docs project itself (`kind=docs`).
7. Exclude legacy template projects if any still exist (`kind=template`).

Normal business project definition:

- Include projects whose `kind` is empty or `api`.
- Exclude projects whose `kind` is `docs`, `template`, or any future system kind.
- Exclude deleted, archived, or otherwise hidden projects if the project model exposes such state.
- If the implementation cannot determine whether a project is normal, skip auto-creating the group and log/report the ambiguity instead of guessing.

Sort recommendation:

```text
Public      sort = 10
Templates   sort = 20
Projects    sort = 1000 + project sort/index
```

This keeps reserved groups stable at the top while preserving project group readability.

## Write Policy

The write source of truth is the local repository binding:

```yaml
apimind:
  workspace: "mydev"
  project: "apimind"
```

For MCP writes, the agent must read local `apimind-contract.yaml` and pass the bound project name to ApiMind MCP.

### Trust Boundary

The backend cannot directly read the agent's local `apimind-contract.yaml`.

Therefore:

- The local binding is enforced by the Skill/agent before calling MCP.
- `bound_project` is a declared write boundary supplied by the agent.
- The MCP server validates that the declared `bound_project` exists as a normal project in the workspace.
- The MCP server validates that the target group is one of `Public`, `Templates`, or the declared `bound_project`.
- The MCP server cannot prove that `bound_project` came from the caller's local repository config.

This is acceptable for the first phase because the goal is to prevent accidental agent misrouting. A later phase can add a server-verifiable repo binding if stronger trust is required.

### MCP `upsert_doc` Input

Add or require these fields:

```json
{
  "workspace": "mydev",
  "bound_project": "apimind",
  "parent_title": "apimind",
  "title": "...",
  "slug": "...",
  "content_md": "...",
  "change_reason": "...",
  "change_summary": "..."
}
```

Rules:

- `workspace` must resolve by name.
- `bound_project` must be provided for writes.
- `bound_project` must exist as a normal project in the workspace.
- `parent_title` must be provided for writes.
- `parent_title` must be one of:
  - `Public`
  - `Templates`
  - `<bound_project>`
- If the target group does not exist but is allowed, create it idempotently.
- If `parent_title` is missing or not allowed, reject the write.
- If `bound_project` does not match local config, Skill must stop before calling MCP.

`parent_slug` handling:

- `parent_title` is the preferred write target.
- If `parent_slug` is provided, it must resolve to a first-level doc group with `ParentID=0`.
- The resolved group title must still be one of `Public`, `Templates`, or `<bound_project>`.
- If both `parent_title` and `parent_slug` are provided, they must resolve to the same group.
- Child docs must never be accepted as write parent groups.

### Read Policy

Read operations can remain workspace-scoped:

- `get_doc_center`
- `list_docs`
- `search_docs`
- `get_doc`

Read tools do not need `bound_project` because browsing the workspace doc center is allowed.

## Skill Impact

Update `apimind-contract` skill:

- For doc writes, always read root `apimind-contract.yaml`.
- Use `apimind.workspace` as MCP `workspace`.
- Use `apimind.project` as MCP `bound_project`.
- Only write docs under `Public`, `Templates`, or the bound project group.
- If the user asks to write into another project group, stop and explain the mismatch.
- If `apimind-contract.yaml` is missing or project binding is missing, do not write; ask the user to initialize project config.

Update `apimind-project-config` skill:

- Explain that project config controls API contract project binding and doc-center write boundary.
- Do not store doc group mappings in `AGENTS.md`.
- Do not require manual config for `Public`, `Templates`, or project group creation.

## Web UI Impact

The docs project left navigation should show first-level groups:

```text
Public
Templates
apimind
eflogs
...
```

Expected behavior:

- New workspace doc center should show `Public` and `Templates` immediately.
- Business project groups are created automatically.
- Users can create docs under a group.
- Users should not need to manually create project groups.
- First phase applies the write-boundary policy only to MCP/agent writes.
- Human Web UI writes keep the existing product behavior and may allow manual group/doc management, subject to normal workspace/project permissions.

This means the first-phase enforcement should live in the MCP doc write path, not in generic `DocService.Create`, `DocService.Update`, or `DocService.Move`, unless those service methods receive an explicit policy input from the caller.

## Backend Implementation Plan

1. Add doc group constants.
   - `Public`
   - `Templates`
   - `DocTypeGroup = "group"`

2. Add `EnsureWorkspaceDocGroups`.
   - Input: `workspaceID`, docs project ID, actor.
   - Ensures reserved groups.
   - Lists workspace projects and ensures project groups.

3. Extend doc project store dependency if needed.
   - Existing `ProjectStore` has `Get`, `FindByGroupAndKind`, `Create`.
   - Group sync needs a way to list projects by workspace.
   - Reuse an existing project repository method if available; otherwise add a narrow method.

4. Update MCP `upsert_doc`.
   - Add `bound_project`.
   - Require `parent_title` or `parent_slug`.
   - Resolve allowed group and validate the resolved group title.
   - Reject writes outside `Public`, `Templates`, and `bound_project`.
   - Do not rely on slug alone for authorization.

5. Update skills.
   - Ensure Skill says local `apimind-contract.yaml` project name is the write-bound project.
   - Ensure Skill says no manual mapping is needed for doc groups.

## Testing Plan

Backend tests:

- `EnsureWorkspaceProject` creates docs project plus `Public` and `Templates`.
- `EnsureWorkspaceProject` creates one first-level group per normal project.
- Repeated ensure calls do not duplicate groups.
- Docs project itself is not converted into a project group.
- `kind=template` legacy project is ignored.
- Reserved group/project name conflict returns a clear error.

MCP tests:

- `upsert_doc` succeeds when `parent_title=Public`.
- `upsert_doc` succeeds when `parent_title=Templates`.
- `upsert_doc` succeeds when `parent_title=<bound_project>`.
- `upsert_doc` rejects missing `bound_project`.
- `upsert_doc` rejects missing target group.
- `upsert_doc` rejects another project group.
- `upsert_doc` rejects `parent_slug` that resolves to a disallowed group.
- `upsert_doc` rejects `parent_slug` that resolves to a child doc instead of a first-level group.
- `upsert_doc` rejects mismatched `parent_title` and `parent_slug`.
- `list_docs` and `get_doc` remain read-only and do not require `bound_project`.

Skill checks:

- Skill instructs agent to read `apimind-contract.yaml`.
- Skill forbids writing docs outside `Public`, `Templates`, and bound project group.
- Skill no longer references template-specific MCP tools.

## Risks And Tradeoffs

- The backend cannot directly read the agent's local `apimind-contract.yaml`. The agent must pass `bound_project` into MCP writes.
- First-level docs now carry both group and document concepts. This is acceptable for MVP because `ParentID=0` already represents group-like structure.
- Project rename requires doc group reconciliation. First phase can create the new group and leave old docs untouched; later phase can add a rename/migration workflow.
- A project named `Public` or `Templates` conflicts with reserved groups. First phase should reject this conflict rather than inventing hidden mappings.
- MCP write-boundary enforcement is caller-declared in the first phase. It prevents accidental writes by compliant agents but is not a hard security boundary against a malicious caller.

## Open Questions

1. On project rename, should ApiMind automatically rename the corresponding doc group or leave it as historical content?
2. Should `Templates` docs require a `template` tag automatically, or is group membership enough?
3. Should a later phase introduce server-verifiable repository binding for stricter MCP write authorization?
