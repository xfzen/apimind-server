# Codex MCP Contract Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `superpowers:subagent-driven-development` (recommended) or `superpowers:executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Let Codex connect to a running ApiMind Go service through MCP over HTTP, read Space/Project/Group/Interface contract data, and create or update InterfaceCategory/Interface records with source and change metadata.

**Architecture:** Add `apimind/internal/contract` as the single usecase boundary for contract reads, writes, upsert, scope checks, and audit logging. Existing Web HTTP handlers and the new MCP HTTP transport adapter both call the same `contract.Service`; MCP handlers must not call `/api/*` with an HTTP client. Use the official MCP Go SDK streamable HTTP handler for `/mcp`, mounted inside the existing go-zero HTTP server process.

**Tech Stack:** Go 1.25.x, go-zero 1.9.2, MongoDB Go driver, existing YApi-compatible domain/repository models, `github.com/modelcontextprotocol/go-sdk/mcp` for MCP Streamable HTTP.

---

## Source Spec

- Primary spec: `apimind/docs/designs/ai-contract-mcp-spec.md`
- MCP SDK reference checked on 2026-05-20:
  - Official MCP SDK list marks Go as a Tier 1 SDK: https://modelcontextprotocol.io/docs/sdk
  - Official Go SDK package is `github.com/modelcontextprotocol/go-sdk/mcp`: https://go.sdk.modelcontextprotocol.io/
  - MCP Streamable HTTP is a single HTTP endpoint such as `/mcp`, supports POST and optional GET/SSE, and requires auth/origin safeguards: https://modelcontextprotocol.io/specification/2025-06-18/basic/transports

## Non-Negotiable Boundaries

- Do not add CLI.
- Do not add `/api/open/ai/*` or any AI REST/Open API.
- Do not implement delete for Space, Project, Group, or Interface.
- Do not let MCP tool handlers call existing HTTP routes.
- Do not put contract business rules in HTTP handler or MCP handler packages.
- Do not reuse existing `domain.Token` / `token` collection for MCP auth; it only maps project tokens to a project.
- Do not change existing Web request/response envelopes.

## File Map

Create:

- `apimind/internal/contract/types.go`: public DTOs for contract service inputs/results.
- `apimind/internal/contract/errors.go`: typed service errors and helpers for HTTP/MCP mapping.
- `apimind/internal/contract/audit.go`: `ChangeMeta` validation and `domain.Log` creation.
- `apimind/internal/contract/auth.go`: actor/scope structs and scope validation helpers.
- `apimind/internal/contract/service.go`: read/write/upsert implementation.
- `apimind/internal/contract/service_test.go`: service tests using fake stores.
- `apimind/internal/contract/audit_test.go`: change metadata and log tests.
- `apimind/internal/contract/auth_test.go`: scope validation tests.
- `apimind/internal/domain/contract_token.go`: MCP token document model.
- `apimind/internal/infra/persistence/mongo/contract_token_repo.go`: token lookup by hash and indexes.
- `apimind/internal/infra/persistence/mongo/contract_token_repo_test.go`: lightweight repository compile/behavior tests with fake or optional Mongo integration.
- `apimind/internal/mcp/server.go`: MCP server construction and HTTP route handler creation.
- `apimind/internal/mcp/tools.go`: tool registration and typed handlers.
- `apimind/internal/mcp/schema.go`: tool input/output DTOs for MCP only.
- `apimind/internal/mcp/server_test.go`: tool registration and handler tests with fake contract service.
- `apimind/internal/mcp/auth.go`: HTTP bearer token extraction, origin allowlist checks, context injection.
- `apimind/internal/mcp/auth_test.go`: auth middleware tests.
- `apimind/docs/test-reports/codex-mcp-contract-smoke.md`: final dogfooding evidence.

Modify:

- `apimind/go.mod`, `apimind/go.sum`: add official MCP Go SDK dependency.
- `apimind/config/config.go`: add minimal MCP config.
- `apimind/etc/apimind.yaml`: add disabled-by-default MCP config with local defaults.
- `apimind/api/internal/svc/servicecontext.go`: create and expose one `ContractService`.
- `apimind/api/apimind.go`: register `/mcp` with the existing go-zero server.
- `apimind/internal/infra/persistence/mongo/interface_cat_repo.go`: add `FindByProjectAndName`.
- `apimind/internal/infra/persistence/mongo/interface_repo.go`: add project-scoped search if current `Search` is not scoped.
- `apimind/internal/infra/persistence/mongo/log_repo.go`: keep `Create` as the audit write target; add indexes only if tests show query gaps.
- `apimind/internal/domain/interface_cat.go`: add optional contract change metadata fields.
- `apimind/internal/domain/interface.go`: add optional contract change metadata fields.
- `apimind/api/internal/logic/apimind/addinterfacecatlogic.go`: call `contract.Service.CreateGroup`.
- `apimind/api/internal/logic/apimind/updateinterfacecatlogic.go`: call `contract.Service.UpdateGroup`.
- `apimind/api/internal/logic/apimind/addinterfacelogic.go`: call `contract.Service.CreateInterface`.
- `apimind/api/internal/logic/apimind/updateinterfacelogic.go`: call `contract.Service.UpdateInterface`.
- `apimind/api/internal/logic/apimind/saveimportdatalogic.go`: keep import parsing, route final writes through `contract.Service.UpsertInterface` or a contract writer.

## Shared Types To Implement First

Use these names consistently across tasks.

```go
package contract

type Source string

const (
    SourceManual Source = "manual"
    SourceCodex  Source = "codex"
    SourceClaude Source = "claude"
)

type Actor struct {
    UID      int64
    Username string
    Source   Source
}

type Scope struct {
    ProjectIDs map[int64]struct{}
    SpaceIDs   map[int64]struct{}
    TrustedAllProjects bool
}

type RequestContext struct {
    Actor Actor
    Scope Scope
}

type ChangeMeta struct {
    Source        Source
    ChangeReason  string
    ChangeSummary string
}

type PageInput struct {
    Page  int64
    Limit int64
}

type Service struct {
    deps Deps
}
```

Write methods should accept a `RequestContext` and `ChangeMeta`. Read methods should accept `RequestContext` when they need scope checks.

Scope semantics:

- MCP/Codex requests must never use `TrustedAllProjects`; they are always constrained by `ProjectIDs` and optional `SpaceIDs` from `contract_token`.
- Existing Web HTTP writes may use `TrustedAllProjects=true` only after existing session/cookie handling has accepted the request. This preserves current Web behavior without letting request bodies spoof actor or project scope.
- `Scope.RequireProject` must allow a project when `TrustedAllProjects=true`; otherwise it must require an explicit project allowlist entry.
- Manual scope is a compatibility bridge for Web UI only. Do not reuse it in MCP handlers, tests, or token-derived contexts.

---

## Task 0: Baseline And Dependency Check

**Files:**

- Read: `apimind/docs/designs/ai-contract-mcp-spec.md`
- Read: `apimind/go.mod`
- Read: `apimind/api/internal/svc/servicecontext.go`
- Read: `apimind/api/apimind.go`
- Read: `apimind/internal/service/interface/service.go`

- [ ] **Step 1: Verify the worktree before implementation**

Run:

```bash
cd /Users/xguo/jsgroup/apimind-dev
git status --short
```

Expected: only the spec and this plan are untracked or modified unless the user has intentionally added other work. Do not stage unrelated files.

- [ ] **Step 2: Run backend baseline tests**

Run:

```bash
cd /Users/xguo/jsgroup/apimind-dev
make api-test
```

Expected: existing backend tests pass before contract/MCP implementation starts. If they fail, record the failing package and fix only if the failure blocks this plan.

- [ ] **Step 3: Add MCP SDK dependency**

Run:

```bash
cd /Users/xguo/jsgroup/apimind-dev/apimind
go get github.com/modelcontextprotocol/go-sdk
go mod tidy
```

Expected: `go.mod` uses Go 1.25.x and includes `github.com/modelcontextprotocol/go-sdk` once MCP adapter code imports it. Keep `docker-compose.yml` on `golang:1.25` so local Compose dev uses the same runtime. Do not add `mark3labs/mcp-go` unless the official SDK cannot compile with this repository.

- [ ] **Step 4: Commit dependency baseline**

Run:

```bash
cd /Users/xguo/jsgroup/apimind-dev
git add apimind/go.mod apimind/go.sum
git commit -m "chore(apimind): add official mcp go sdk"
```

Expected: dependency-only commit.

---

## Task 1: Contract Package Skeleton, Errors, Auth, And Audit

**Files:**

- Create: `apimind/internal/contract/types.go`
- Create: `apimind/internal/contract/errors.go`
- Create: `apimind/internal/contract/auth.go`
- Create: `apimind/internal/contract/audit.go`
- Create: `apimind/internal/contract/auth_test.go`
- Create: `apimind/internal/contract/audit_test.go`

- [ ] **Step 1: Write auth and audit tests**

Create tests with these cases:

```go
func TestValidateChangeMeta(t *testing.T) {
    valid := ChangeMeta{Source: SourceCodex, ChangeReason: "implement order api", ChangeSummary: "add POST /orders contract"}
    if err := valid.Validate(); err != nil {
        t.Fatalf("valid meta rejected: %v", err)
    }

    cases := []ChangeMeta{
        {Source: "", ChangeReason: "reason", ChangeSummary: "summary"},
        {Source: SourceCodex, ChangeReason: "", ChangeSummary: "summary"},
        {Source: SourceCodex, ChangeReason: "reason", ChangeSummary: ""},
        {Source: Source("bot"), ChangeReason: "reason", ChangeSummary: "summary"},
    }
    for _, tc := range cases {
        if err := tc.Validate(); err == nil {
            t.Fatalf("invalid meta accepted: %+v", tc)
        }
    }
}

func TestScopeAllowsProject(t *testing.T) {
    scope := Scope{ProjectIDs: map[int64]struct{}{1001: {}}}
    if err := scope.RequireProject(1001); err != nil {
        t.Fatalf("allowed project rejected: %v", err)
    }
    if err := scope.RequireProject(2002); !IsPermissionDenied(err) {
        t.Fatalf("expected permission denied, got %v", err)
    }
}
```

- [ ] **Step 2: Run tests and verify they fail**

Run:

```bash
cd /Users/xguo/jsgroup/apimind-dev/apimind
go test ./internal/contract -run 'TestValidateChangeMeta|TestScopeAllowsProject' -count=1
```

Expected: compile failure because `internal/contract` does not exist yet.

- [ ] **Step 3: Implement minimal types, errors, auth, and audit helpers**

Implement:

```go
type ErrorCode string

const (
    ErrInvalidArgument ErrorCode = "invalid_argument"
    ErrNotFound        ErrorCode = "not_found"
    ErrPermissionDenied ErrorCode = "permission_denied"
)

type Error struct {
    Code    ErrorCode
    Message string
}

func (e *Error) Error() string { return string(e.Code) + ": " + e.Message }
func InvalidArgument(msg string) error { return &Error{Code: ErrInvalidArgument, Message: msg} }
func NotFound(msg string) error { return &Error{Code: ErrNotFound, Message: msg} }
func PermissionDenied(msg string) error { return &Error{Code: ErrPermissionDenied, Message: msg} }
func IsPermissionDenied(err error) bool { var e *Error; return errors.As(err, &e) && e.Code == ErrPermissionDenied }
```

Implement `ChangeMeta.Validate()`:

```go
func (m ChangeMeta) Validate() error {
    switch m.Source {
    case SourceManual, SourceCodex, SourceClaude:
    default:
        return InvalidArgument("source must be manual, codex, or claude")
    }
    if strings.TrimSpace(m.ChangeReason) == "" {
        return InvalidArgument("change_reason is required")
    }
    if strings.TrimSpace(m.ChangeSummary) == "" {
        return InvalidArgument("change_summary is required")
    }
    return nil
}
```

Implement `Scope.RequireProject(projectID int64)`:

```go
func (s Scope) RequireProject(projectID int64) error {
    if projectID <= 0 {
        return InvalidArgument("project_id is required")
    }
    if s.TrustedAllProjects {
        return nil
    }
    if len(s.ProjectIDs) == 0 {
        return PermissionDenied("project scope is empty")
    }
    if _, ok := s.ProjectIDs[projectID]; !ok {
        return PermissionDenied("project is outside token scope")
    }
    return nil
}
```

Implement explicit context constructors:

```go
func ManualRequestContext(uid int64, username string) RequestContext {
    if strings.TrimSpace(username) == "" {
        username = "manual"
    }
    return RequestContext{
        Actor: Actor{UID: uid, Username: username, Source: SourceManual},
        Scope: Scope{TrustedAllProjects: true},
    }
}

func TokenRequestContext(tok domain.ContractToken) (RequestContext, error) {
    source := Source(tok.Source)
    if source == "" {
        source = SourceCodex
    }
    actorName := strings.TrimSpace(tok.ActorName)
    if actorName == "" {
        actorName = "codex"
    }
    projectIDs := make(map[int64]struct{}, len(tok.ProjectIDs))
    for _, id := range tok.ProjectIDs {
        if id > 0 {
            projectIDs[id] = struct{}{}
        }
    }
    if len(projectIDs) == 0 {
        return RequestContext{}, PermissionDenied("contract token project scope is empty")
    }
    spaceIDs := make(map[int64]struct{}, len(tok.SpaceIDs))
    for _, id := range tok.SpaceIDs {
        if id > 0 {
            spaceIDs[id] = struct{}{}
        }
    }
    return RequestContext{
        Actor: Actor{UID: tok.ActorUID, Username: actorName, Source: source},
        Scope: Scope{ProjectIDs: projectIDs, SpaceIDs: spaceIDs},
    }, nil
}
```

- [ ] **Step 4: Run tests and commit**

Run:

```bash
cd /Users/xguo/jsgroup/apimind-dev/apimind
go test ./internal/contract -count=1
```

Expected: pass.

Commit:

```bash
cd /Users/xguo/jsgroup/apimind-dev
git add apimind/internal/contract
git commit -m "feat(apimind): add contract service primitives"
```

---

## Task 2: Repository Gaps And MCP Token Store

**Files:**

- Create: `apimind/internal/domain/contract_token.go`
- Create: `apimind/internal/infra/persistence/mongo/contract_token_repo.go`
- Create: `apimind/internal/infra/persistence/mongo/contract_token_repo_test.go`
- Modify: `apimind/internal/infra/persistence/mongo/interface_cat_repo.go`
- Modify: `apimind/internal/infra/persistence/mongo/interface_repo.go`

- [ ] **Step 1: Write repository tests**

This repository currently has no `apimind/internal/infra/persistence/mongo/*_test.go` helpers. Do not invent a Docker/testcontainer harness inside this MVP. Use two layers instead:

- Unit-level tests in `internal/contract` with fake stores to prove the contract service calls the needed store methods.
- Lightweight repository tests in `internal/infra/persistence/mongo` only for pure helpers such as token hashing and filter builders. If a Mongo-backed integration helper is added, put it in a separate later task and keep it out of the MCP MVP.

Add tests covering:

```go
func TestInterfaceCategoryRepositoryFindByProjectAndName(t *testing.T) {
    filter := interfaceCategoryByProjectAndNameFilter(101, " Default ")
    if filter["project_id"] != int64(101) || filter["name"] != "Default" {
        t.Fatalf("unexpected filter: %#v", filter)
    }
}

func TestInterfaceRepositorySearchByProject(t *testing.T) {
    filter := interfaceSearchByProjectFilter(101, "order")
    if filter["project_id"] != int64(101) {
        t.Fatalf("missing project scope: %#v", filter)
    }
    if _, ok := filter["$or"]; !ok {
        t.Fatalf("missing title/path search: %#v", filter)
    }
}

func TestContractTokenHash(t *testing.T) {
    got := HashContractToken(" raw-token ")
    want := "34d328009b123fbbb0dc93f18b3e6de1ecf7b1a5783c33dff7ffe1926f09e943"
    if got != want {
        t.Fatalf("unexpected hash: %s", got)
    }
}

func TestContractTokenLookupFilter(t *testing.T) {
    filter := enabledContractTokenFilter("abc")
    if filter["token_hash"] != "abc" || filter["enabled"] != true {
        t.Fatalf("unexpected filter: %#v", filter)
    }
}
```

Implement the filter helpers as unexported functions next to each repository method so tests can verify query shape without depending on a running MongoDB.

- [ ] **Step 2: Run tests and verify they fail**

Run:

```bash
cd /Users/xguo/jsgroup/apimind-dev/apimind
go test ./internal/infra/persistence/mongo -run 'InterfaceCategoryRepositoryFindByProjectAndName|InterfaceRepositorySearchByProject|ContractTokenRepository' -count=1
```

Expected: compile failure for missing helper functions, methods, and token repository.

- [ ] **Step 3: Implement category lookup**

Add to `InterfaceCategoryRepository`:

```go
func (r *InterfaceCategoryRepository) FindByProjectAndName(ctx context.Context, projectID int64, name string) (*domain.InterfaceCategory, error) {
    filter := interfaceCategoryByProjectAndNameFilter(projectID, name)
    var cat domain.InterfaceCategory
    err := r.coll.FindOne(ctx, filter).Decode(&cat)
    if err == mongo.ErrNoDocuments {
        return nil, nil
    }
    if err != nil {
        return nil, err
    }
    return &cat, nil
}

func interfaceCategoryByProjectAndNameFilter(projectID int64, name string) bson.M {
    return bson.M{"project_id": projectID, "name": strings.TrimSpace(name)}
}
```

Add an index:

```go
{Keys: bson.D{{Key: "project_id", Value: 1}, {Key: "name", Value: 1}}},
```

- [ ] **Step 4: Implement project-scoped interface search**

Add to `InterfaceRepository`:

```go
func (r *InterfaceRepository) SearchByProject(ctx context.Context, projectID int64, keyword string, limit int64) ([]domain.Interface, error) {
    if limit <= 0 {
        limit = 20
    }
    filter := interfaceSearchByProjectFilter(projectID, keyword)
    opts := options.Find().SetSort(bson.D{{Key: "up_time", Value: -1}}).SetLimit(limit)
    return r.findMany(ctx, filter, opts)
}

func interfaceSearchByProjectFilter(projectID int64, keyword string) bson.M {
    regex := bson.M{"$regex": strings.TrimSpace(keyword), "$options": "i"}
    return bson.M{
        "project_id": projectID,
        "$or": []bson.M{{"title": regex}, {"path": regex}},
    }
}
```

- [ ] **Step 5: Implement contract token model and repo**

Create:

```go
package domain

type ContractToken struct {
    ID         int64   `bson:"_id" json:"id"`
    Name       string  `bson:"name" json:"name"`
    TokenHash  string  `bson:"token_hash" json:"-"`
    ActorUID   int64   `bson:"actor_uid" json:"actor_uid"`
    ActorName  string  `bson:"actor_name" json:"actor_name"`
    Source     string  `bson:"source" json:"source"`
    ProjectIDs []int64 `bson:"project_ids" json:"project_ids"`
    SpaceIDs   []int64 `bson:"space_ids,omitempty" json:"space_ids,omitempty"`
    Enabled    bool    `bson:"enabled" json:"enabled"`
    CreatedAt  int64   `bson:"created_at" json:"created_at"`
    UpdatedAt  int64   `bson:"updated_at" json:"updated_at"`
}
```

Repository minimum:

```go
type ContractTokenRepository struct {
    coll *mongo.Collection
    seq  *SequenceStore
}

func (r *ContractTokenRepository) FindEnabledByHash(ctx context.Context, tokenHash string) (*domain.ContractToken, error) {
    filter := enabledContractTokenFilter(tokenHash)
    var tok domain.ContractToken
    err := r.coll.FindOne(ctx, filter).Decode(&tok)
    if err == mongo.ErrNoDocuments {
        return nil, nil
    }
    if err != nil {
        return nil, err
    }
    return &tok, nil
}

func enabledContractTokenFilter(tokenHash string) bson.M {
    return bson.M{"token_hash": strings.TrimSpace(tokenHash), "enabled": true}
}
```

Hash raw bearer tokens with SHA-256 before lookup:

```go
func HashContractToken(raw string) string {
    sum := sha256.Sum256([]byte(strings.TrimSpace(raw)))
    return hex.EncodeToString(sum[:])
}
```

- [ ] **Step 6: Run tests and commit**

Run:

```bash
cd /Users/xguo/jsgroup/apimind-dev/apimind
go test ./internal/infra/persistence/mongo -count=1
go test ./...
```

Expected: pass.

Commit:

```bash
cd /Users/xguo/jsgroup/apimind-dev
git add apimind/internal/domain/contract_token.go apimind/internal/infra/persistence/mongo
git commit -m "feat(apimind): add contract repository support"
```

---

## Task 3: Contract Read Usecases

**Files:**

- Modify: `apimind/internal/contract/types.go`
- Modify: `apimind/internal/contract/service.go`
- Modify: `apimind/internal/contract/service_test.go`

- [ ] **Step 1: Write read usecase tests**

Add tests for:

```go
func TestServiceListSpacesReadOnly(t *testing.T) {
    svc := newServiceWithFakes()
    got, err := svc.ListSpaces(context.Background(), RequestContext{}, ListSpacesInput{Keyword: "core"})
    if err != nil { t.Fatal(err) }
    if len(got.Items) != 1 || got.Items[0].Name != "core" { t.Fatalf("unexpected spaces: %+v", got.Items) }
}

func TestServiceListProjectsEnforcesScope(t *testing.T) {
    svc := newServiceWithFakes()
    ctx := RequestContext{Scope: Scope{ProjectIDs: map[int64]struct{}{101: {}}}}
    got, err := svc.ListProjects(context.Background(), ctx, ListProjectsInput{SpaceID: 1})
    if err != nil { t.Fatal(err) }
    if len(got.Items) != 1 || got.Items[0].ID != 101 { t.Fatalf("unexpected projects: %+v", got.Items) }
}

func TestServiceSearchInterfacesEnforcesProjectScope(t *testing.T) {
    svc := newServiceWithFakes()
    ctx := RequestContext{Scope: Scope{ProjectIDs: map[int64]struct{}{101: {}}}}
    _, err := svc.SearchInterfaces(context.Background(), ctx, SearchInterfacesInput{ProjectID: 202, Keyword: "order"})
    if !IsPermissionDenied(err) { t.Fatalf("expected permission denied, got %v", err) }
}
```

- [ ] **Step 2: Run tests and verify they fail**

Run:

```bash
cd /Users/xguo/jsgroup/apimind-dev/apimind
go test ./internal/contract -run 'ListSpaces|ListProjects|SearchInterfaces' -count=1
```

Expected: compile failure for missing service methods.

- [ ] **Step 3: Implement DTOs**

Define DTOs that do not expose raw Mongo structs as the MCP-facing contract:

```go
type Space struct {
    ID          int64  `json:"id"`
    Name        string `json:"name"`
    Description string `json:"description,omitempty"`
    UpdatedAt   int64  `json:"updated_at"`
}

type Project struct {
    ID        int64  `json:"id"`
    SpaceID   int64  `json:"space_id"`
    Name      string `json:"name"`
    BasePath  string `json:"base_path,omitempty"`
    Desc      string `json:"desc,omitempty"`
    UpdatedAt int64  `json:"updated_at"`
}

type Group struct {
    ID        int64  `json:"id"`
    ProjectID int64  `json:"project_id"`
    Name      string `json:"name"`
    Desc      string `json:"desc,omitempty"`
    UpdatedAt int64  `json:"updated_at"`
}

type Interface struct {
    ID        int64  `json:"id"`
    ProjectID int64  `json:"project_id"`
    GroupID   int64  `json:"group_id"`
    Title     string `json:"title"`
    Path      string `json:"path"`
    Method    string `json:"method"`
    Status    string `json:"status"`
    UpdatedAt int64  `json:"updated_at"`
}
```

- [ ] **Step 4: Implement read methods**

Methods to implement:

```go
func (s *Service) ListSpaces(ctx context.Context, rc RequestContext, in ListSpacesInput) (ListSpacesResult, error)
func (s *Service) GetSpace(ctx context.Context, rc RequestContext, in GetSpaceInput) (Space, error)
func (s *Service) SearchSpaces(ctx context.Context, rc RequestContext, in SearchSpacesInput) (ListSpacesResult, error)
func (s *Service) ListProjects(ctx context.Context, rc RequestContext, in ListProjectsInput) (ListProjectsResult, error)
func (s *Service) GetProject(ctx context.Context, rc RequestContext, in GetProjectInput) (Project, error)
func (s *Service) SearchProjects(ctx context.Context, rc RequestContext, in SearchProjectsInput) (ListProjectsResult, error)
func (s *Service) ListGroups(ctx context.Context, rc RequestContext, in ListGroupsInput) (ListGroupsResult, error)
func (s *Service) GetGroup(ctx context.Context, rc RequestContext, in GetGroupInput) (Group, error)
func (s *Service) ListInterfaces(ctx context.Context, rc RequestContext, in ListInterfacesInput) (ListInterfacesResult, error)
func (s *Service) GetInterface(ctx context.Context, rc RequestContext, in GetInterfaceInput) (InterfaceDetail, error)
func (s *Service) SearchInterfaces(ctx context.Context, rc RequestContext, in SearchInterfacesInput) (ListInterfacesResult, error)
```

Rules:

- Space reads map `domain.Group`.
- Project reads map `domain.Project`.
- Group reads map `domain.InterfaceCategory`.
- Interface reads map `domain.Interface`.
- Project and interface reads must enforce `Scope.ProjectIDs` when a project id is known.
- Space reads can apply `Scope.SpaceIDs` if non-empty, otherwise derive visible spaces from scoped projects.

- [ ] **Step 5: Run tests and commit**

Run:

```bash
cd /Users/xguo/jsgroup/apimind-dev/apimind
go test ./internal/contract -count=1
```

Expected: contract package passes.

Commit:

```bash
cd /Users/xguo/jsgroup/apimind-dev
git add apimind/internal/contract
git commit -m "feat(apimind): add contract read usecases"
```

---

## Task 4: Contract Write And Upsert Usecases With Audit

**Files:**

- Modify: `apimind/internal/contract/types.go`
- Modify: `apimind/internal/contract/service.go`
- Modify: `apimind/internal/contract/audit.go`
- Modify: `apimind/internal/contract/service_test.go`
- Modify: `apimind/internal/domain/interface_cat.go`
- Modify: `apimind/internal/domain/interface.go`

- [ ] **Step 1: Write write and audit tests**

Add tests for:

```go
func TestServiceUpsertGroupCreatesAndAudits(t *testing.T) {
    svc, stores := newServiceWithObservableFakes()
    rc := RequestContext{Actor: Actor{UID: 7, Username: "codex", Source: SourceCodex}, Scope: Scope{ProjectIDs: map[int64]struct{}{101: {}}}}
    meta := ChangeMeta{Source: SourceCodex, ChangeReason: "new resource", ChangeSummary: "add order group"}

    got, err := svc.UpsertGroup(context.Background(), rc, UpsertGroupInput{ProjectID: 101, Name: "Orders"}, meta)
    if err != nil { t.Fatal(err) }
    if got.Action != "create" { t.Fatalf("expected create, got %s", got.Action) }
    created := stores.Categories.Created[0]
    if created.Source != "codex" || created.LastChangeReason != "new resource" || created.LastChangeSummary != "add order group" || created.LastChangedBy != int64(7) {
        t.Fatalf("category change metadata not persisted: %+v", created)
    }
    if len(stores.Logs.Created) != 1 { t.Fatalf("expected one audit log") }
}

func TestServiceUpsertInterfaceUpdatesByPathMethod(t *testing.T) {
    svc, stores := newServiceWithObservableFakes()
    stores.Interfaces.Items = append(stores.Interfaces.Items, domain.Interface{ID: 33, ProjectID: 101, Path: "/orders", Method: "GET", Title: "Old"})
    rc := RequestContext{Actor: Actor{UID: 7, Username: "codex", Source: SourceCodex}, Scope: Scope{ProjectIDs: map[int64]struct{}{101: {}}}}
    meta := ChangeMeta{Source: SourceCodex, ChangeReason: "sync implementation", ChangeSummary: "update response schema"}

    got, err := svc.UpsertInterface(context.Background(), rc, UpsertInterfaceInput{ProjectID: 101, Path: "/orders", Method: "GET", Title: "List orders"}, meta)
    if err != nil { t.Fatal(err) }
    if got.Action != "update" || got.Interface.ID != 33 { t.Fatalf("unexpected result: %+v", got) }
    if stores.Interfaces.Updated[33]["edit_uid"] != int64(7) { t.Fatalf("edit_uid not set") }
    if stores.Interfaces.Updated[33]["source"] != "codex" || stores.Interfaces.Updated[33]["last_change_reason"] != "sync implementation" || stores.Interfaces.Updated[33]["last_change_summary"] != "update response schema" || stores.Interfaces.Updated[33]["last_changed_by"] != int64(7) {
        t.Fatalf("interface change metadata not persisted: %#v", stores.Interfaces.Updated[33])
    }
}

func TestServiceCreateInterfaceRejectsMissingChangeSummary(t *testing.T) {
    svc, _ := newServiceWithObservableFakes()
    rc := RequestContext{Actor: Actor{UID: 7, Username: "codex", Source: SourceCodex}, Scope: Scope{ProjectIDs: map[int64]struct{}{101: {}}}}
    _, err := svc.CreateInterface(context.Background(), rc, CreateInterfaceInput{ProjectID: 101, Title: "x", Path: "/x", Method: "GET"}, ChangeMeta{Source: SourceCodex, ChangeReason: "reason"})
    if err == nil { t.Fatalf("expected validation error") }
}
```

- [ ] **Step 2: Run tests and verify they fail**

Run:

```bash
cd /Users/xguo/jsgroup/apimind-dev/apimind
go test ./internal/contract -run 'UpsertGroup|UpsertInterface|CreateInterfaceRejects' -count=1
```

Expected: compile failure or failing assertions.

- [ ] **Step 3: Implement group writes**

Methods:

```go
func (s *Service) CreateGroup(ctx context.Context, rc RequestContext, in CreateGroupInput, meta ChangeMeta) (Group, error)
func (s *Service) UpdateGroup(ctx context.Context, rc RequestContext, in UpdateGroupInput, meta ChangeMeta) (Group, error)
func (s *Service) UpsertGroup(ctx context.Context, rc RequestContext, in UpsertGroupInput, meta ChangeMeta) (UpsertGroupResult, error)
```

Rules:

- `CreateGroup`: require `project_id`, `name`, valid `ChangeMeta`, and project scope.
- `UpdateGroup`: require existing id, valid `ChangeMeta`, and scope for existing category project.
- `UpsertGroup`: match id first, then `(project_id, name)`.
- Set `uid` from `rc.Actor.UID` on create.
- Persist `source`, `last_change_reason`, `last_change_summary`, and `last_changed_by` on create and update. The current `domain.InterfaceCategory` struct does not have these fields yet; add them with `omitempty` BSON/JSON tags so old documents and Web UI compatibility are preserved.
- Do not delete or call repository `SoftDelete`.

- [ ] **Step 4: Implement interface writes**

Methods:

```go
func (s *Service) CreateInterface(ctx context.Context, rc RequestContext, in CreateInterfaceInput, meta ChangeMeta) (InterfaceDetail, error)
func (s *Service) UpdateInterface(ctx context.Context, rc RequestContext, in UpdateInterfaceInput, meta ChangeMeta) (InterfaceDetail, error)
func (s *Service) UpsertInterface(ctx context.Context, rc RequestContext, in UpsertInterfaceInput, meta ChangeMeta) (UpsertInterfaceResult, error)
```

Rules:

- `CreateInterface`: require `project_id`, `title`, `path`, valid `ChangeMeta`, and project scope.
- `UpdateInterface`: require existing id, valid `ChangeMeta`, and scope for existing interface project.
- `UpsertInterface`: match id first, then `(project_id, path, method)`.
- Reuse `internal/service/interface.Service` path normalization and duplicate validation by injecting that service or a narrow interface into `contract.Deps`.
- Set `uid` on create and `edit_uid` on update.
- Preserve `up_time` through existing repository update behavior.
- If `catid` is empty, use first project category; if none exists, create default category through contract group create path with the same audit meta.
- Persist `source`, `last_change_reason`, `last_change_summary`, and `last_changed_by` on create and update. The current `domain.Interface` struct does not have these fields yet; add them with `omitempty` BSON/JSON tags so old documents and Web UI compatibility are preserved.

- [ ] **Step 5: Implement audit log creation**

Create logs through existing `LogRepository.Create`:

```go
log := &domain.Log{
    UID:      rc.Actor.UID,
    Username: rc.Actor.Username,
    Type:     "project",
    TypeID:   projectID,
    Content:  meta.ChangeSummary,
    Data: bson.M{
        "source": meta.Source,
        "change_reason": meta.ChangeReason,
        "change_summary": meta.ChangeSummary,
        "action": action,
        "resource_type": resourceType,
        "resource_id": resourceID,
        "project_id": projectID,
        "before": before,
        "after": after,
    },
}
```

Use `resource_type=interface_category` for API groups and `resource_type=interface` for interfaces.

Audit log is not a substitute for resource-level metadata. Both must be written:

- Resource fields support quick inspection and future conflict/draft workflows.
- `domain.Log.Data.before/after` supports rollback and human review.

- [ ] **Step 6: Run tests and commit**

Run:

```bash
cd /Users/xguo/jsgroup/apimind-dev/apimind
go test ./internal/contract -count=1
go test ./internal/service/interface -count=1
```

Expected: pass.

Commit:

```bash
cd /Users/xguo/jsgroup/apimind-dev
git add apimind/internal/contract
git commit -m "feat(apimind): add audited contract writes"
```

---

## Task 5: Wire ContractService And Refactor Existing Web Writes

**Files:**

- Modify: `apimind/api/internal/svc/servicecontext.go`
- Modify: `apimind/api/internal/logic/apimind/addinterfacecatlogic.go`
- Modify: `apimind/api/internal/logic/apimind/updateinterfacecatlogic.go`
- Modify: `apimind/api/internal/logic/apimind/addinterfacelogic.go`
- Modify: `apimind/api/internal/logic/apimind/updateinterfacelogic.go`
- Modify: `apimind/api/internal/logic/apimind/saveimportdatalogic.go`
- Create or modify: `apimind/api/internal/logic/apimind/interface_contract_write_test.go`

- [ ] **Step 1: Add Web write regression tests**

Cover these existing route semantics:

```go
func TestAddInterfaceStillReturnsYApiEnvelope(t *testing.T) {
    // Call AddInterfaceLogic.AddInterface with existing request shape.
    // Assert Errcode == 0 and Data contains id/title/path/method.
    // Assert one domain.Log is created with data.source == "manual".
}

func TestSaveImportDataRoutesFinalWriteThroughContract(t *testing.T) {
    // Seed an existing interface with project_id/path/method.
    // Call SaveImportDataLogic.SaveImportData.
    // Assert repository update happened and audit log contains source=manual.
}
```

- [ ] **Step 2: Run tests and verify they fail**

Run:

```bash
cd /Users/xguo/jsgroup/apimind-dev/apimind
go test ./api/internal/logic/apimind -run 'InterfaceStillReturnsYApiEnvelope|SaveImportDataRoutesFinalWriteThroughContract' -count=1
```

Expected: tests fail because Web write logic still calls old service/repository paths directly.

- [ ] **Step 3: Add `ContractService` to `ServiceContext`**

Modify `ServiceContext`:

```go
ContractService *contract.Service
ContractTokens   *persist.ContractTokenRepository
```

Construct the token repo in `NewServiceContext` alongside the existing `TokenRepository`:

```go
contractTokenRepo, err := persist.NewContractTokenRepository(db, sequences)
if err != nil {
    _ = client.Disconnect(context.Background())
    panic(fmt.Sprintf("initialize contract token repository: %v", err))
}
```

In `NewServiceContext`, after all repositories and `InterfaceService` exist:

```go
contractSvc := contract.NewService(contract.Deps{
    Groups: groupsRepo,
    Projects: projectRepo,
    Categories: categoryRepo,
    Interfaces: interfaceRepo,
    InterfaceService: interfaceService,
    Logs: logRepo,
    Clock: contract.SystemClock{},
})
```

Return it in the context. Do not build another `contract.Service` in HTTP logic or MCP logic.

- [ ] **Step 4: Refactor category write logic**

Replace direct category service calls with:

```go
rc := contract.ManualRequestContext(uid, username)
meta := contract.ChangeMeta{
    Source: contract.SourceManual,
    ChangeReason: "web_ui",
    ChangeSummary: "create interface category " + req.Name,
}
group, err := l.svcCtx.ContractService.CreateGroup(l.ctx, rc, contract.CreateGroupInput{
    ProjectID: projectID,
    Name: req.Name,
    Desc: req.Desc,
}, meta)
```

Keep the YApi response shape exactly as it is today.

- [ ] **Step 5: Refactor interface add/update logic**

Map existing `types.InterfaceCreateReq` and `types.InterfaceUpdateReq` into contract inputs. Keep helper functions such as `domainInterfaceKeyValues`, `domainInterfaceParams`, `interfaceDetail`, and `okResp`.

Manual meta:

```go
meta := contract.ChangeMeta{
    Source: contract.SourceManual,
    ChangeReason: "web_ui",
    ChangeSummary: "update interface " + titleOrPath,
}
```

Actor:

```go
rc := contract.ManualRequestContext(currentUID, currentUsername)
```

If current logic cannot reliably resolve a user from session in a specific handler, use `UID=0` and `Username="manual"` explicitly; do not accept actor fields from the request body.

- [ ] **Step 6: Refactor `interface/save` final writes**

Keep request parsing and import compatibility, but replace direct repository calls:

```go
result, err := l.svcCtx.ContractService.UpsertInterface(l.ctx, rc, contract.UpsertInterfaceInput{
    ProjectID: req.ProjectId,
    GroupID: req.Catid,
    Title: req.Title,
    Path: req.Path,
    Method: req.Method,
    // map request/response fields exactly from InterfaceImportReq
}, meta)
```

The handler may still return `interfaceLite(result.Interface)` or `interfaceList(...)` to preserve Web compatibility.

- [ ] **Step 7: Run regression tests and commit**

Run:

```bash
cd /Users/xguo/jsgroup/apimind-dev/apimind
go test ./api/internal/logic/apimind -run 'Interface|Category|SaveImport' -count=1
go test ./...
```

Expected: pass.

Commit:

```bash
cd /Users/xguo/jsgroup/apimind-dev
git add apimind/api/internal/svc/servicecontext.go apimind/api/internal/logic/apimind apimind/internal/contract
git commit -m "feat(apimind): route web contract writes through shared service"
```

---

## Task 6: MCP HTTP Transport Adapter

**Files:**

- Create: `apimind/internal/mcp/server.go`
- Create: `apimind/internal/mcp/tools.go`
- Create: `apimind/internal/mcp/schema.go`
- Create: `apimind/internal/mcp/auth.go`
- Create: `apimind/internal/mcp/server_test.go`
- Create: `apimind/internal/mcp/auth_test.go`
- Modify: `apimind/config/config.go`
- Modify: `apimind/etc/apimind.yaml`
- Modify: `apimind/api/apimind.go`

- [ ] **Step 1: Add MCP config**

Add:

```go
type MCPConf struct {
    Enabled        bool     `json:",default=false"`
    Path           string   `json:",default=/mcp"`
    AllowedOrigins []string `json:",optional"`
}

type Config struct {
    rest.RestConf
    Mongo MongoConf
    Yapi  YapiConf
    MCP   MCPConf
}
```

In `etc/apimind.yaml`, set:

```yaml
MCP:
  Enabled: false
  Path: /mcp
  AllowedOrigins:
    - http://127.0.0.1
    - http://localhost
```

- [ ] **Step 2: Write MCP auth tests**

Tests:

```go
func TestResolveBearerTokenToContractContext(t *testing.T) {
    raw := "local-secret"
    repo := &fakeContractTokenStore{
        byHash: map[string]domain.ContractToken{
            persist.HashContractToken(raw): {
                ActorUID: 42,
                ActorName: "codex",
                Source: "codex",
                ProjectIDs: []int64{1001},
                Enabled: true,
            },
        },
    }
    req := httptest.NewRequest(http.MethodPost, "/mcp", nil)
    req.Header.Set("Authorization", "Bearer "+raw)

    rc, err := ResolveRequestContext(req.Context(), req, repo)
    if err != nil { t.Fatal(err) }
    if rc.Actor.UID != 42 || rc.Actor.Source != contract.SourceCodex {
        t.Fatalf("unexpected actor: %+v", rc.Actor)
    }
    if err := rc.Scope.RequireProject(1001); err != nil {
        t.Fatalf("scope not applied: %v", err)
    }
    if rc.Scope.TrustedAllProjects {
        t.Fatalf("MCP token context must not use TrustedAllProjects")
    }
}

func TestBearerTokenRequired(t *testing.T) {
    req := httptest.NewRequest(http.MethodPost, "/mcp", nil)
    _, err := ExtractBearerToken(req)
    if err == nil { t.Fatalf("expected missing token error") }
}

func TestOriginAllowlist(t *testing.T) {
    cfg := Config{AllowedOrigins: []string{"http://127.0.0.1", "http://localhost"}}
    req := httptest.NewRequest(http.MethodPost, "/mcp", nil)
    req.Header.Set("Origin", "http://evil.example")
    if err := ValidateOrigin(req, cfg); err == nil { t.Fatalf("expected origin rejection") }
}
```

`ResolveRequestContext` must:

1. Extract the bearer token value from the incoming MCP HTTP request's `Authorization` header.
2. Hash the raw token with `persist.HashContractToken`.
3. Load an enabled `domain.ContractToken` via `ContractTokenRepository.FindEnabledByHash`.
4. Convert it with `contract.TokenRequestContext`.
5. Return permission denied when the token is missing, disabled, unknown, or has an empty project allowlist.

- [ ] **Step 3: Write MCP tool registration test**

Assert every first-stage tool is registered:

```go
want := []string{
    "ping",
    "list_spaces", "get_space", "search_spaces",
    "list_projects", "get_project", "search_projects",
    "list_groups", "get_group", "create_group", "update_group", "upsert_group",
    "list_interfaces", "get_interface", "search_interfaces", "create_interface", "update_interface", "upsert_interface",
}
```

Use a fake contract service interface if needed. The test must not create an HTTP client to call `/api/*`.

- [ ] **Step 4: Implement MCP server construction**

Use the official SDK pattern and wrap it with bearer-token auth. The SDK exposes `mcp.NewStreamableHTTPHandler`; the SDK docs also describe `RequireBearerToken`, `TokenVerifier`, and request `Extra.TokenInfo`. For this MVP either of these is acceptable:

- Preferred: use the SDK auth middleware if it cleanly supports repository-backed API tokens.
- Acceptable: use a local middleware before the streamable handler that validates bearer token, stores `contract.RequestContext` in the HTTP request context, and rejects unauthorized requests before the MCP handler runs.

In both cases, the result must be that tool handlers can retrieve a fully resolved `contract.RequestContext` without re-reading HTTP headers.

```go
server := mcp.NewServer(&mcp.Implementation{
    Name: "apimind-contract",
    Version: "v0.1.0",
}, nil)

mcp.AddTool(server, &mcp.Tool{
    Name: "ping",
    Description: "Check ApiMind contract MCP availability.",
}, handlePing)

handler := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
    if err := validateOrigin(r, cfg); err != nil {
        return nil
    }
    return server
}, &mcp.StreamableHTTPOptions{
    Stateless: true,
})
```

If the SDK version uses a slightly different options struct, adapt only inside `internal/mcp/server.go`; keep `tools.go` independent of transport details.

The final HTTP handler registered on `/mcp` must be auth-wrapped:

```go
streamable := mcp.NewStreamableHTTPHandler(serverForRequest, opts)
handler := WithContractAuth(streamable, tokenRepo, cfg)
```

- [ ] **Step 5: Implement tool handlers**

Handler pattern:

```go
func (s *Server) listProjects(ctx context.Context, req *mcp.CallToolRequest, in ListProjectsParams) (*mcp.CallToolResult, ListProjectsResult, error) {
    rc, err := RequestContextFromToolRequest(ctx, req)
    if err != nil {
        return nil, ListProjectsResult{}, err
    }
    out, err := s.contracts.ListProjects(ctx, rc, contract.ListProjectsInput{
        SpaceID: in.SpaceID,
        Keyword: in.Keyword,
        PageInput: contract.PageInput{Page: in.Page, Limit: in.Limit},
    })
    return nil, ListProjectsResult{Items: out.Items}, err
}
```

`RequestContextFromToolRequest` should first check SDK request metadata such as `req.Extra.TokenInfo` when SDK auth middleware is used. If local middleware is used, it should read the request context value propagated by the streamable handler. It must not parse `Authorization` again inside each tool.

Write handlers must pass `ChangeMeta`:

```go
meta := contract.ChangeMeta{
    Source: contract.SourceCodex,
    ChangeReason: in.ChangeReason,
    ChangeSummary: in.ChangeSummary,
}
```

Do not accept `source=manual` from MCP. For first-stage Codex endpoint, MCP write source is `codex`.

- [ ] **Step 6: Register `/mcp` in the existing server process**

In `api/apimind.go`, after `ctx := svc.NewServiceContext(c)` and before `server.Start()`:

```go
if c.MCP.Enabled {
    mcpserver.RegisterRoutes(server, mcpserver.Config{
        Path: c.MCP.Path,
        AllowedOrigins: c.MCP.AllowedOrigins,
    }, ctx.ContractService, ctx.ContractTokens)
}
```

Use an alias such as `mcpserver` to avoid colliding with the SDK package name.

- [ ] **Step 7: Run MCP tests and commit**

Run:

```bash
cd /Users/xguo/jsgroup/apimind-dev/apimind
go test ./internal/mcp -count=1
go test ./...
```

Expected: pass.

Commit:

```bash
cd /Users/xguo/jsgroup/apimind-dev
git add apimind/internal/mcp apimind/config/config.go apimind/etc/apimind.yaml apimind/api/apimind.go
git commit -m "feat(apimind): expose contract tools over mcp http"
```

---

## Task 7: Integration Verification And Dogfooding

**Files:**

- Create: `apimind/docs/test-reports/codex-mcp-contract-smoke.md`
- Modify only if needed: `apimind/docs/designs/ai-contract-mcp-spec.md`
- Modify only if needed: `apimind/docs/superpowers/plans/2026-05-20-codex-mcp-contract.md`

- [ ] **Step 1: Run full backend verification**

Run:

```bash
cd /Users/xguo/jsgroup/apimind-dev
make verify
```

Expected: compose config and `go test ./...` pass.

- [ ] **Step 2: Start ApiMind locally with MCP enabled**

Use a local config copy or environment-supported config path that sets:

```yaml
MCP:
  Enabled: true
  Path: /mcp
  AllowedOrigins:
    - http://127.0.0.1
    - http://localhost
```

Run:

```bash
cd /Users/xguo/jsgroup/apimind-dev
make dev
```

Expected: ApiMind service is running and `/mcp` is mounted. The endpoint is MCP protocol, so plain browser GET behavior may be 405 or SSE depending on SDK behavior.

- [ ] **Step 3: Seed or create a scoped MCP token for a test project**

Use the running dev Mongo container to create one scoped `contract_token` document. This is not a CLI product feature; it is a dogfooding seed command for local verification.

First get a real project id:

```bash
cd /Users/xguo/jsgroup/apimind-dev
PROJECT_ID=$(docker exec apimind-mongo-dev mongo yapi --quiet --eval 'var p=db.project.findOne({}, {_id:1}); p ? p._id : "";')
printf "PROJECT_ID=%s\n" "$PROJECT_ID"
```

Expected: `PROJECT_ID` prints a non-empty numeric id. If it is empty, create a project once through the existing Web UI, then rerun the command.

Seed the token:

```bash
cd /Users/xguo/jsgroup/apimind-dev
RAW_TOKEN="codex-local-dogfood"
TOKEN_HASH=$(printf "%s" "$RAW_TOKEN" | shasum -a 256 | awk '{print $1}')
docker exec apimind-mongo-dev mongo yapi --quiet --eval "var now=Math.floor(Date.now()/1000); db.contract_token.updateOne({name:'codex local dogfood'}, {\$set: {name:'codex local dogfood', token_hash:'$TOKEN_HASH', actor_uid:0, actor_name:'codex', source:'codex', project_ids:[$PROJECT_ID], enabled:true, updated_at:now}, \$setOnInsert: {_id: NumberLong(Date.now()), created_at: now}}, {upsert:true});"
printf "RAW_TOKEN=%s\nTOKEN_HASH=%s\nPROJECT_ID=%s\n" "$RAW_TOKEN" "$TOKEN_HASH" "$PROJECT_ID"
```

The inserted document must have `token_hash` equal to the printed `TOKEN_HASH`, `project_ids` equal to the printed numeric `PROJECT_ID`, and this shape. The values below show the expected document if `PROJECT_ID=1001`:

```json
{
  "name": "codex local dogfood",
  "token_hash": "b7003907c693b78ee0ca742e3cbec412890230020ed1487682d8afe33bf00a73",
  "actor_uid": 0,
  "actor_name": "codex",
  "source": "codex",
  "project_ids": [1001],
  "enabled": true
}
```

Use a real project id from the local database. Do not give the token an empty project allowlist.

- [ ] **Step 4: Verify MCP initialize and tool flow**

Use Codex MCP client configuration pointing at:

```text
http://127.0.0.1:8888/mcp
Authorization: Bearer codex-local-dogfood
```

Run this tool flow:

```text
ping
list_spaces
list_projects
list_groups(project_id=1001)
upsert_group(project_id=1001, name="Codex Smoke", change_reason="dogfood", change_summary="create smoke group")
upsert_interface(project_id=1001, group_id=the id returned by upsert_group, method="GET", path="/codex/smoke", title="Codex smoke interface", change_reason="dogfood", change_summary="create smoke interface")
get_interface(id=the id returned by upsert_interface)
```

Expected:

- All reads are scoped to allowed projects.
- `upsert_group` returns `action=create` or `action=update`.
- `upsert_interface` returns `action=create` or `action=update`.
- The created interface is visible through existing Web UI or `GET /api/interface/get`.
- `log` contains `data.source=codex`, `data.change_reason`, `data.change_summary`, `before`, and `after`.

- [ ] **Step 5: Verify negative cases**

Run:

```text
upsert_interface(project_id=999999, path="/blocked", method="GET", title="Blocked", change_reason="dogfood", change_summary="blocked scope")
upsert_interface(project_id=1001, path="/missing-summary", method="GET", title="Missing summary", change_reason="dogfood")
```

Expected:

- Unauthorized project returns permission denied.
- Missing summary returns invalid argument.
- No interface or category is created for failed writes.

- [ ] **Step 6: Write smoke report**

Create `apimind/docs/test-reports/codex-mcp-contract-smoke.md`:

```markdown
# Codex MCP Contract Smoke Report

Date: 2026-05-20

## Environment

- ApiMind URL: http://127.0.0.1:8888
- MCP endpoint: http://127.0.0.1:8888/mcp
- Token scope: project_ids=[1001]

## Commands

- make verify
- make dev
- Codex MCP flow: ping -> list_spaces -> list_projects -> list_groups -> upsert_group -> upsert_interface -> get_interface

## Results

- Read flow: pass
- Group upsert: pass
- Interface upsert: pass
- Unauthorized project rejection: pass
- Missing change_summary rejection: pass
- Web UI visibility: pass
- Audit log source/change metadata: pass

## Evidence

Record the concrete created group id, created interface id, and audit log id from the successful dogfooding run in prose. Do not commit the report while any evidence value is missing.
```

- [ ] **Step 7: Commit verification report**

Run:

```bash
cd /Users/xguo/jsgroup/apimind-dev
git add apimind/docs/test-reports/codex-mcp-contract-smoke.md apimind/docs/designs/ai-contract-mcp-spec.md apimind/docs/superpowers/plans/2026-05-20-codex-mcp-contract.md
git commit -m "docs(apimind): record codex mcp contract smoke"
```

Expected: final docs commit includes the implementation evidence.

---

## Final Verification Gate

Before declaring the feature complete:

```bash
cd /Users/xguo/jsgroup/apimind-dev
git status --short
make verify
rg -n "/api/open/ai|StdioTransport|mark3labs|http\\.Client|resty|/api/interface|/api/project" apimind/internal/mcp apimind/api/apimind.go
```

Expected:

- Worktree contains only intentional files.
- `make verify` passes.
- `rg` finds no MCP implementation path that adds an AI REST API, stdio transport, non-official MCP SDK, or HTTP-client calls into existing `/api/*` routes.

## Rollback Strategy

- If MCP SDK integration fails but contract service and Web writes pass, keep contract commits and revert only the `internal/mcp`, config, and `/mcp` registration commit.
- If Web write refactor breaks compatibility, revert Task 5 only; contract read/write tests should remain useful.
- If audit log shape is wrong, fix `internal/contract/audit.go` and rerun contract plus Web write tests; do not patch audit separately inside HTTP or MCP adapters.

## Expected Commit Sequence

1. `chore(apimind): add official mcp go sdk`
2. `feat(apimind): add contract service primitives`
3. `feat(apimind): add contract repository support`
4. `feat(apimind): add contract read usecases`
5. `feat(apimind): add audited contract writes`
6. `feat(apimind): route web contract writes through shared service`
7. `feat(apimind): expose contract tools over mcp http`
8. `docs(apimind): record codex mcp contract smoke`
