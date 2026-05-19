# YApi Compatible Go-Zero Backend Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a Go/go-zero backend that can replace the original YApi Node backend while serving the existing YApi Web and reading/writing the original MongoDB schema.

**Architecture:** Keep go-zero as the HTTP contract, handler, logic, and config shell. Put reusable YApi compatibility primitives in `pkg/yapi` and `pkg/mongocompat`, keep repositories and business services in `internal`, and implement mock runtime in P2 behind dedicated packages so P0/P1 can ship without pulling the whole mock dependency set.

**Tech Stack:** Go 1.24, go-zero 1.9, MongoDB official Go driver, original YApi Mongo collections, YApi Web response/cookie/password contracts, and P2 open-source libraries selected in `docs/designs/yapi-compatible-gozero-spec.md`.

---

## Source Contracts

- Primary spec: `docs/designs/yapi-compatible-gozero-spec.md`.
- Original backend reference: `js-server/controllers`, `js-server/models`, `js-server/middleware/mockServer.js`, `js-server/utils/commons.js`.
- Original shared runtime reference: `../yapi/common/postmanLib.js`, `../yapi/common/mock-extra.js`, `../yapi/common/schema2json.js`.
- Original Web expectations: `../yapi/client`, especially `../yapi/client/constants/variable.js` for `MOCK_SOURCE`.
- Generated Go API entry: `docs/apimind.api` with `scripts/genapi.sh`.
- Existing Go layers: `api/internal`, `config`, `internal/domain`, `internal/infra/persistence/mongo`.

## File Structure

Create these compatibility packages:

- `pkg/yapi/response`: YApi JSON envelope and HTTP writer helpers.
- `pkg/yapi/password`: `sha1(password + sha1(passsalt))` and salts.
- `pkg/yapi/session`: `_yapi_token` / `_yapi_uid` cookie issue and verify.
- `pkg/yapi/timeutil`: YApi Unix-second timestamp helpers.
- `pkg/yapi/jsoncompat`: strict JSON and JSON5 parsing facade.
- `pkg/yapi/mockjs`: MockJS token and template compatibility.
- `pkg/yapi/mockschema`: JSON Schema validation and mock generation.
- `pkg/yapi/mockscript`: goja sandbox for project mock scripts and request scripts.
- `pkg/yapi/mockclient`: server-side request runner.
- `pkg/mongocompat`: Mongo connection, index setup, and `identitycounters` sequence.

Create or modify these internal packages:

- `config/config.go`: add Mongo and YApi compatibility config.
- Root `../docker-compose.yml`: add a development MongoDB service before `ServiceContext` requires Mongo.
- `api/internal/svc/servicecontext.go`: initialize Mongo, repositories, services, and session codec.
- `internal/domain/*.go`: remove compatibility-breaking `DeletedAt` fields from BSON models.
- `internal/infra/persistence/mongo/*.go`: remove soft-delete filters and implement physical delete.
- `internal/service/user`, `internal/service/group`, `internal/service/project`, `internal/service/interface`, `internal/service/log`: YApi-compatible business responses.
- `internal/auth`: login state, group/project permission checks, and open token checks.
- `internal/mock`: P2 mock HTTP pipeline, strict validator, runner orchestration, and `AfterMockHook`.
- `api/internal/logic/*`: thin go-zero logic adapters only.

Update these contracts:

- `docs/apis/common.api`: replace `BaseResp.code/msg` with YApi `errcode/errmsg/data` compatible types.
- `docs/apimind.api`: import or inline all current `docs/apis/*.api` contracts and expose `/api/*` routes.
- `docs/apis/*.api`: align route prefixes, request structs, response structs, and field names with old YApi Web.

## Commit Strategy

Use small commits that each leave `make verify` or the narrow target test green:

1. `feat: expose yapi compatible api contract`
2. `feat: add yapi response password session packages`
3. `feat: add mongo compatibility repositories`
4. `feat: expose yapi user and home routes`
5. `feat: implement yapi group project interface chain`
6. `feat: add yapi mock runtime packages`
7. `feat: wire yapi mock server and client runner`

---

## Task 1: API Contract Baseline

**Files:**

- Modify: `docs/apis/common.api`
- Modify: `docs/apimind.api`
- Modify: `docs/apis/user.api`
- Modify: `docs/apis/group.api`
- Modify: `docs/apis/project.api`
- Modify: `docs/apis/interface.api`
- Modify: `docs/apis/col.api`
- Modify: `docs/apis/log.api`
- Modify: `scripts/genapi.sh`
- Generated: `api/internal/handler/**`
- Generated: `api/internal/logic/**`
- Generated: `api/internal/types/types.go`

- [x] **Step 1: Replace common response contract**

  In `docs/apis/common.api`, replace `BaseResp` with:

  ```go
  type YapiResp {
    errcode int64       `json:"errcode"`
    errmsg  string      `json:"errmsg"`
    data    interface{} `json:"data"`
  }

  type YapiListResp {
    errcode int64       `json:"errcode"`
    errmsg  string      `json:"errmsg"`
    data    interface{} `json:"data"`
    total   int64       `json:"total,optional"`
  }

  type Empty {}
  ```

- [x] **Step 2: Normalize route paths before importing contracts**

  Use exactly one `/api` prefix rule. This plan uses root-level prefixing:

  - `docs/apimind.api` owns `prefix: /api`.
  - Every service route in `docs/apis/*.api` must remove the leading `/api`; for example `get /api/user/status` becomes `get /user/status`.
  - After generation, `api/internal/handler/routes.go` must still expose `/api/user/status`.

  Also remove contract defects that make goctl fail before implementation:

  - In `docs/apis/project.api`, merge the duplicate `post /api/project/up` declarations into one handler. Keep one route, one request type, and one response type; project settings, scripts, mock config, and normal project fields all flow through the same old YApi `/project/up` endpoint.
  - Resolve existing `TODO` comments in `docs/apis/*.api` by reading old controllers and Web usage. If a field is intentionally deferred, replace `TODO` with an explicit P3 note or remove the field from P0/P1 contracts.
  - Keep binary endpoints such as avatar out of JSON-envelope validation or model them with a dedicated non-JSON route note.

- [x] **Step 3: Make `docs/apimind.api` the single goctl entry**

  Replace the current `/ping`-only contract with imports and `/api` prefix. Do not leave `/api` inside imported route paths after Step 2:

  ```go
  import "apis/common.api"
  import "apis/user.api"
  import "apis/group.api"
  import "apis/project.api"
  import "apis/interface.api"
  import "apis/col.api"
  import "apis/log.api"
  import "apis/follow.api"
  import "apis/plugin.api"

  @server (
    group:  apimind
    prefix: /api
  )
  service apimind {
    @handler apimindPing
    get /ping returns (YapiResp)
  }
  ```

  If goctl rejects imported service fragments, inline the service route blocks into `docs/apimind.api` while leaving type definitions in imported files.

- [x] **Step 4: Verify individual contracts and regenerate route code**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/apimind
  goctl api go -api docs/apimind.api -dir /private/tmp/apimind-root-api-check
  rm -rf /private/tmp/apimind-root-api-check
  ./scripts/genapi.sh
  ```

  Expected: no `duplicate path expression`, no `multiple service names`, and no `missing service`; `api/internal/handler/routes.go` contains `rest.WithPrefix("/api")` plus generated paths such as `/user/status`, `/group/list`, `/project/list`, `/log/list`, and `/interface/list_menu`. It must not contain `/api/api/`.

- [x] **Step 5: Commit contract baseline**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/apimind
  git add docs/apimind.api docs/apis scripts/genapi.sh api/internal
  git commit -m "feat: expose yapi compatible api contract"
  ```

---

## Task 2: YApi Core Compatibility Packages

**Files:**

- Create: `pkg/yapi/response/response.go`
- Create: `pkg/yapi/response/response_test.go`
- Create: `pkg/yapi/password/password.go`
- Create: `pkg/yapi/password/password_test.go`
- Create: `pkg/yapi/session/session.go`
- Create: `pkg/yapi/session/session_test.go`
- Create: `pkg/yapi/timeutil/timeutil.go`
- Modify: `go.mod`

- [x] **Step 1: Write response tests**

  Create `pkg/yapi/response/response_test.go`:

  ```go
  package response

  import "testing"

  func TestSuccessEnvelope(t *testing.T) {
    got := Success(map[string]any{"uid": int64(11)})
    if got.ErrCode != 0 || got.ErrMsg != "成功！" {
      t.Fatalf("unexpected envelope: %+v", got)
    }
    if got.Data.(map[string]any)["uid"] != int64(11) {
      t.Fatalf("unexpected data: %+v", got.Data)
    }
  }

  func TestUnauthorizedEnvelope(t *testing.T) {
    got := Error(40011, "请登录...")
    if got.ErrCode != 40011 || got.ErrMsg == "" || got.Data != nil {
      t.Fatalf("unexpected error envelope: %+v", got)
    }
  }
  ```

- [x] **Step 2: Implement response envelope**

  Create `pkg/yapi/response/response.go`:

  ```go
  package response

  type Envelope struct {
    ErrCode int64 `json:"errcode"`
    ErrMsg  string `json:"errmsg"`
    Data    any    `json:"data"`
  }

  func Success(data any) Envelope {
    return Envelope{ErrCode: 0, ErrMsg: "成功！", Data: data}
  }

  func Error(code int64, msg string) Envelope {
    return Envelope{ErrCode: code, ErrMsg: msg, Data: nil}
  }
  ```

- [x] **Step 3: Write password tests**

  Create `pkg/yapi/password/password_test.go`:

  ```go
  package password

  import "testing"

  func TestHashMatchesYApiAlgorithm(t *testing.T) {
    got := Hash("password123", "abc123salt")
    want := "cd4080c675e789b98f44b72e51ac31a87c467d66"
    if got != want {
      t.Fatalf("Hash()=%s want %s", got, want)
    }
  }

  func TestVerify(t *testing.T) {
    hashed := Hash("secret", "salt")
    if !Verify("secret", "salt", hashed) {
      t.Fatal("expected password verification to pass")
    }
    if Verify("wrong", "salt", hashed) {
      t.Fatal("expected wrong password to fail")
    }
  }
  ```

- [x] **Step 4: Implement password hashing**

  Create `pkg/yapi/password/password.go`:

  ```go
  package password

  import (
    "crypto/rand"
    "crypto/sha1"
    "encoding/hex"
  )

  func Hash(raw, passsalt string) string {
    inner := sha1.Sum([]byte(passsalt))
    outer := sha1.Sum([]byte(raw + hex.EncodeToString(inner[:])))
    return hex.EncodeToString(outer[:])
  }

  func Verify(raw, passsalt, hashed string) bool {
    return Hash(raw, passsalt) == hashed
  }

  func NewSalt() (string, error) {
    buf := make([]byte, 16)
    if _, err := rand.Read(buf); err != nil {
      return "", err
    }
    return hex.EncodeToString(buf), nil
  }
  ```

- [x] **Step 5: Write and implement session tests**

  Add `github.com/golang-jwt/jwt/v4` as a direct dependency if it is still indirect, then create session tests for `_yapi_token` and `_yapi_uid`.

  Expected test behavior:

  ```go
  token, err := IssueToken(11, "passsalt", time.Hour)
  uid, err := VerifyToken(token, "passsalt")
  ```

  Expected: `uid == 11`; changing the passsalt fails verification.

- [x] **Step 6: Run core package tests**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/apimind
  go test ./pkg/yapi/...
  ```

  Expected: all tests pass.

- [x] **Step 7: Commit core packages**

  ```bash
  git add go.mod go.sum pkg/yapi
  git commit -m "feat: add yapi core compatibility packages"
  ```

---

## Task 3: Mongo Compatibility Layer

**Files:**

- Modify root repo: `../docker-compose.yml`
- Optional Modify root repo: `../Makefile`
- Create: `pkg/mongocompat/client.go`
- Create: `pkg/mongocompat/sequence.go`
- Create: `pkg/mongocompat/sequence_test.go`
- Create: `pkg/mongocompat/indexes.go`
- Modify: `config/config.go`
- Modify: `etc/apimind.yaml`
- Create: `etc/apimind.docker.yaml`
- Modify: `api/internal/svc/servicecontext.go`
- Modify: `internal/domain/*.go`
- Modify: `internal/infra/persistence/mongo/common.go`
- Modify: `internal/infra/persistence/mongo/*_repo.go`

- [x] **Step 1: Add Mongo to the root dev stack**

  The current root compose stack only starts `apimind` and `yapi`; once `ServiceContext` requires Mongo, `make dev` will fail unless a Mongo service or external Mongo config exists.

  In root `../docker-compose.yml`, add:

  ```yaml
  services:
    mongo:
      image: mongo:4.4
      container_name: apimind-mongo-dev
      ports:
        - "${APIMIND_MONGO_PORT:-27017}:27017"
      volumes:
        - apimind-mongo-data:/data/db
      restart: unless-stopped
  ```

  Then update the existing `apimind` service:

  ```yaml
  services:
    apimind:
      command: sh -c "go run api/apimind.go -f etc/apimind.docker.yaml"
      environment:
        GOFLAGS: -mod=mod
      depends_on:
        - mongo
  ```

  Add the named volume:

  ```yaml
  volumes:
    apimind-mongo-data:
  ```

  If the implementation chooses to use an existing YApi Mongo instead, document the exact config file and URI, and skip the compose Mongo service only after `make dev` can start the backend successfully.

- [x] **Step 2: Add config shape**

  Extend `config/config.go`:

  ```go
  type MongoConf struct {
    URI      string `json:",default=mongodb://127.0.0.1:27017"`
    Database string `json:",default=yapi"`
  }

  type YapiConf struct {
    RegisterEnabled bool   `json:",default=true"`
    LDAPEnabled     bool   `json:",default=false"`
    ScriptEnable    bool   `json:",default=false"`
    SequenceStep    int64  `json:",default=1"`
  }

  type Config struct {
    rest.RestConf
    Mongo MongoConf
    Yapi  YapiConf
  }
  ```

  Add matching keys to `etc/apimind.yaml` for host-local development:

  ```yaml
  Mongo:
    URI: mongodb://127.0.0.1:27017
    Database: yapi
  Yapi:
    RegisterEnabled: true
    LDAPEnabled: false
    ScriptEnable: false
    SequenceStep: 1
  ```

  Create `etc/apimind.docker.yaml` with the same fields, but use the compose service hostname:

  ```yaml
  Name: apimind
  Host: 0.0.0.0
  Port: 8888
  Mongo:
    URI: mongodb://mongo:27017
    Database: yapi
  Yapi:
    RegisterEnabled: true
    LDAPEnabled: false
    ScriptEnable: false
    SequenceStep: 1
  ```

- [x] **Step 3: Write sequence compatibility tests**

  In `pkg/mongocompat/sequence_test.go`, test:

  - Existing counter `{model:"user", field:"_id", count:20}` returns `21` with `SequenceStep=1`.
  - Existing collection max `_id=99` and counter `20` returns a value greater than `99`.
  - Explicit ID `200` promotes the counter so next ID is greater than `200`.
  - Parallel `Next` calls never duplicate IDs.

- [x] **Step 4: Implement `SequenceStore`**

  Move the sequence logic out of `internal/infra/persistence/mongo/common.go` into `pkg/mongocompat/sequence.go`.

  Required API:

  ```go
  type SequenceStore struct {
    db    *mongo.Database
    coll  *mongo.Collection
    step  int64
  }

  func NewSequenceStore(ctx context.Context, db *mongo.Database, step int64) (*SequenceStore, error)
  func (s *SequenceStore) Next(ctx context.Context, model string) (int64, error)
  func (s *SequenceStore) Promote(ctx context.Context, model string, id int64) error
  ```

  `Next` must atomically `$max` counter to the current collection max before `$inc`.

- [x] **Step 5: Remove soft-delete semantics**

  Remove `DeletedAt` from domain BSON structs, delete `withNotDeleted`, and replace repository delete operations with `DeleteOne` / `DeleteMany`.

  Search command:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/apimind
  rg -n "DeletedAt|deleted_at|withNotDeleted|nowPtr" internal pkg
  ```

  Expected after edit: no production code references `deleted_at`, except a test asserting it is absent.

- [x] **Step 6: Wire Mongo in `ServiceContext`**

  `api/internal/svc/servicecontext.go` must own:

  ```go
  type ServiceContext struct {
    Config config.Config
    MongoClient *mongo.Client
    MongoDB *mongo.Database
    Sequences *mongocompat.SequenceStore
  }
  ```

  `NewServiceContext` must connect Mongo and panic with a clear message if startup cannot connect, matching go-zero startup behavior. Before this step is complete, run `make dev` from `/Users/xguo/jsgroup/apimind-dev` once to confirm the root compose Mongo service starts and is reachable from the `apimind` container as `mongo:27017`.

- [x] **Step 7: Run repository tests**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/apimind
  go test ./pkg/mongocompat ./internal/infra/persistence/mongo
  ```

  Expected: all tests pass; no test creates or filters `deleted_at`.

- [x] **Step 8: Commit Mongo compatibility**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  git add docker-compose.yml Makefile
  git commit -m "chore: add apimind dev mongo"

  cd /Users/xguo/jsgroup/apimind-dev/apimind
  git add config etc api/internal/svc internal/domain internal/infra/persistence/mongo pkg/mongocompat
  git commit -m "feat: add mongo compatibility layer"
  ```

---

## Task 4: P0 User, Session, and Home Chain

**Files:**

- Create: `internal/auth/session.go`
- Create: `internal/service/user/service.go`
- Create: `internal/service/group/service.go`
- Create: `internal/service/project/service.go`
- Create: `internal/service/log/service.go`
- Modify: `api/internal/svc/servicecontext.go`
- Modify: generated logic files under `api/internal/logic/**`
- Test: `api/internal/logic/**`
- Test: `internal/service/**`

- [x] **Step 1: Write HTTP compatibility tests for user status**

  Create a real HTTP test that starts `api/apimind.go` or the go-zero engine with a temporary Mongo database.

  Required assertions:

  - `GET /api/user/status` when unauthenticated returns HTTP 200.
  - JSON contains `errcode=40011`.
  - Top-level JSON contains `ladp` and `canRegister`.
  - JSON does not use `code/msg`.

- [x] **Step 2: Implement user status, register, login, logout**

  Implement service methods:

  ```go
  type Service struct {
    Users UserRepository
    Sessions *session.Codec
    RegisterEnabled bool
    LDAPEnabled bool
  }

  func (s *Service) Status(r *http.Request) response.Envelope
  func (s *Service) Register(ctx context.Context, req RegisterReq) (response.Envelope, CookieSet, error)
  func (s *Service) Login(ctx context.Context, req LoginReq) (response.Envelope, CookieSet, error)
  func (s *Service) Logout() CookieSet
  ```

  The `Status` adapter must add top-level `ladp` and `canRegister` outside `data`.

- [x] **Step 3: Implement empty-state home chain**

  Implement enough of:

  - `group/get_mygroup`
  - `group/list`
  - `group/get`
  - `project/list`
  - `log/list`

  Empty data responses must match old YApi reducer expectations: list fields are arrays, totals are numeric, and missing data returns YApi error envelopes instead of 404.

- [x] **Step 4: Run P0 HTTP tests**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/apimind
  go test ./api/internal/... ./internal/service/...
  ```

  Expected: status/register/login/logout and home chain tests pass.

- [x] **Step 5: Verify with YApi Web**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  make dev
  curl -sS http://127.0.0.1:8888/api/user/status
  ```

  Expected: HTTP 200 with `errcode`, `errmsg`, `data`, top-level `ladp`, and top-level `canRegister`.

- [x] **Step 6: Commit P0**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/apimind
  git add api/internal internal/auth internal/service
  git commit -m "feat: implement yapi p0 user and home routes"
  ```

---

## Task 5: P1 Group, Project, Interface CRUD

**Files:**

- Modify: `internal/service/group/service.go`
- Modify: `internal/service/project/service.go`
- Create: `internal/service/interface/service.go`
- Modify: `internal/infra/persistence/mongo/*_repo.go`
- Modify: generated logic files under `api/internal/logic/**`
- Test: `internal/service/group/service_test.go`
- Test: `internal/service/project/service_test.go`
- Test: `internal/service/interface/service_test.go`

- [x] **Step 1: Lock old-controller behavior with fixture tests**

  For each endpoint, create tests using old Mongo-shaped documents:

  - `group/add`, `group/get`, `group/list`, `group/del`
  - `project/add`, `project/get`, `project/list`, `project/up`, `project/del`
  - `interface/add`, `interface/get`, `interface/list`, `interface/list_menu`, `interface/up`, `interface/del`
  - `interface_cat/add`, `interface_cat/list`, `interface_cat/up`, `interface_cat/del`

  Required assertions:

  - Numeric `_id` is preserved.
  - Response fields use old YApi names.
  - Permission failures return YApi envelopes and HTTP 200.
  - Delete physically removes documents.

- [x] **Step 2: Implement repositories where existing methods are insufficient**

  Repository methods must accept Mongo-compatible filters and return domain structs without adding fields.

  Required repository API shape:

  ```go
  Create(ctx context.Context, doc *domain.Project) error
  FindByID(ctx context.Context, id int64) (*domain.Project, error)
  FindByGroup(ctx context.Context, groupID int64) ([]domain.Project, error)
  UpdateByID(ctx context.Context, id int64, patch bson.M) error
  DeleteByID(ctx context.Context, id int64) error
  ```

  Use equivalent methods per collection.

- [x] **Step 3: Implement services and logic adapters**

  Keep generated logic thin:

  ```go
  func (l *ProjectListLogic) ProjectList(req *types.ProjectListReq) (resp *types.YapiResp, err error) {
    return l.svcCtx.ProjectService.List(l.ctx, req)
  }
  ```

  Services own compatibility details, permission checks, sequence allocation, and log insertion.

- [x] **Step 4: Run P1 tests**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/apimind
  go test ./internal/service/... ./internal/infra/persistence/mongo/... ./api/internal/...
  ```

  Expected: CRUD tests pass and no endpoint returns go-zero default errors for business failures.

- [x] **Step 5: Frontend smoke**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  make dev
  ```

  Open `http://127.0.0.1:4000`, register/login, create group, create project, create interface, refresh page.

  Expected: no 404 for `group/get`, `project/list`, `interface/list_menu`, or `log/list`; created data remains after refresh.

- [x] **Step 6: Commit P1**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/apimind
  git add api/internal internal/service internal/infra/persistence/mongo
  git commit -m "feat: implement yapi p1 project interface chain"
  ```

---

## Task 6: P2 Mock Runtime Packages

**Files:**

- Create: `pkg/yapi/jsoncompat/jsoncompat.go`
- Create: `pkg/yapi/jsoncompat/jsoncompat_test.go`
- Create: `pkg/yapi/mockjs/mockjs.go`
- Create: `pkg/yapi/mockjs/mockjs_test.go`
- Create: `pkg/yapi/mockschema/mockschema.go`
- Create: `pkg/yapi/mockschema/mockschema_test.go`
- Create: `pkg/yapi/mockscript/mockscript.go`
- Create: `pkg/yapi/mockscript/mockscript_test.go`
- Create: `pkg/yapi/mockclient/mockclient.go`
- Create: `pkg/yapi/mockclient/mockclient_test.go`
- Modify: `go.mod`

- [x] **Step 1: Add P2 dependencies**

  Run:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/apimind
  go get github.com/tidwall/gjson github.com/brianvoe/gofakeit/v7 github.com/dop251/goja github.com/dop251/goja_nodejs/eventloop github.com/go-resty/resty/v2 github.com/santhosh-tekuri/jsonschema/v6
  ```

  Add JSON5 and schema mock libraries only after a fixture proves the selected package parses/generates the required old YApi payloads.

- [x] **Step 2: Build MockJS fixture from old Web**

  Copy the `MOCK_SOURCE` token list from `../yapi/client/constants/variable.js` into `pkg/yapi/mockjs/mockjs_test.go` as a test table.

  Test expectation:

  ```go
  for _, token := range mockSourceTokens {
    got, err := GenerateToken(token)
    if err != nil {
      t.Fatalf("%s failed: %v", token, err)
    }
    if strings.Contains(got, token) {
      t.Fatalf("%s leaked unresolved token in %q", token, got)
    }
  }
  ```

- [x] **Step 3: Implement MockJS adapter**

  Required public API:

  ```go
  func GenerateToken(token string) (string, error)
  func MockTemplate(input any, seed int64) (any, error)
  ```

  The adapter maps faker primitives to gofakeit and implements template rules with standard library parsing. It must return deterministic output when a seed is provided so tests are stable.

- [x] **Step 4: Implement schema validation and mock**

  Required public API:

  ```go
  func ValidateDraft04(schemaJSON []byte, body any) error
  func MockDraft04(schemaJSON []byte, seed int64) (any, error)
  ```

  Tests must cover object, array, required, enum, default, format, min/max, oneOf, and anyOf.

- [x] **Step 5: Implement script sandbox**

  Required public API:

  ```go
  type Runner struct {
    Config SandboxConfig
  }

  type SandboxConfig struct {
    Enabled bool
    Timeout time.Duration
  }

  func NewRunner(cfg SandboxConfig) *Runner
  func Run(ctx context.Context, cfg SandboxConfig, vars map[string]any, script string) (map[string]any, error)
  func (r *Runner) Run(ctx context.Context, vars map[string]any, script string) (map[string]any, error)
  ```

  The package-level `Run` is a convenience wrapper; `pkg/yapi/mockclient` and `internal/mock` must depend on `*mockscript.Runner` so config, timeout, and future storage hooks are not passed around as globals.

  Tests must prove:

  - disabled scripts return input unchanged;
  - `context.promise = new Promise(resolve => setTimeout(resolve, 10))` waits;
  - script can modify `mockJson`, `resHeader`, `httpCode`, `delay`;
  - timeout returns an error;
  - file and network host capabilities are unavailable.

- [x] **Step 6: Implement request runner core**

  Required public API:

  ```go
  type RequestSpec struct {
    Method string
    URL string
    Headers map[string]string
    Query map[string]string
    Body any
    Files []FileSpec
    PreScript string
    AfterScript string
  }

  type ResponseSpec struct {
    Header map[string][]string
    Body any
    Status int
    StatusText string
    RunTime time.Duration
  }

  func Run(ctx context.Context, client *resty.Client, script *mockscript.Runner, spec RequestSpec) (ResponseSpec, error)
  ```

  Tests must use `httptest.Server` and assert pre-script request mutation and after-script response mutation.

- [x] **Step 7: Run P2 package tests**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/apimind
  go test ./pkg/yapi/jsoncompat ./pkg/yapi/mockjs ./pkg/yapi/mockschema ./pkg/yapi/mockscript ./pkg/yapi/mockclient
  ```

  Expected: all P2 package tests pass without requiring Mongo or YApi Web.

- [x] **Step 8: Commit P2 runtime packages**

  ```bash
  git add go.mod go.sum pkg/yapi
  git commit -m "feat: add yapi mock runtime packages"
  ```

---

## Task 7: P2 Mock Server and Collection Runner

**Files:**

- Create: `internal/mock/server.go`
- Create: `internal/mock/router.go`
- Create: `internal/mock/validator.go`
- Create: `internal/mock/hooks.go`
- Create: `internal/mock/runner.go`
- Create: `internal/mock/server_test.go`
- Modify: `api/apimind.go`
- Modify: `api/internal/svc/servicecontext.go`
- Modify: `internal/service/col/service.go`
- Modify: generated logic files for `col/run_script`, `col/run_auto_test`, and case routes.

- [x] **Step 1: Define mock pipeline types**

  Create `internal/mock/hooks.go`:

  ```go
  package mock

  import "context"

  type Context struct {
    ProjectData any
    InterfaceData any
    Request any
    MockJSON any
    ResHeader map[string]string
    HTTPCode int
    DelayMillis int
  }

  type AfterMockHook interface {
    AfterMock(ctx context.Context, mc *Context) error
  }

  type NoopAfterMockHook struct{}

  func (NoopAfterMockHook) AfterMock(ctx context.Context, mc *Context) error {
    return nil
  }
  ```

- [x] **Step 2: Write mock HTTP tests first**

  In `internal/mock/server_test.go`, create fixtures for:

  - exact path match;
  - dynamic path `GET /mock/11/api/users/{id}`;
  - `project.strice` required query failure;
  - JSON Schema mock response;
  - MockJS template response;
  - project script modifying header/status/cookie/delay;
  - not found old error body;
  - multiple matched APIs old error body;
  - CORS `OPTIONS` preflight.

- [x] **Step 3: Implement mock server**

  Required public constructor:

  ```go
  func NewServer(deps Dependencies) http.Handler
  ```

  `api/apimind.go` must mount this handler before or alongside go-zero routes so `/mock/*` is not wrapped in `errcode/errmsg/data` on success.

- [x] **Step 4: Implement strict validator**

  `internal/mock/validator.go` must validate required query/form/body fields and JSON schema. It returns old YApi error envelopes on validation failure, while successful mock responses stay raw.

- [x] **Step 5: Implement collection runner**

  `internal/mock/runner.go` and `internal/service/col/service.go` must support server-side `run_auto_test` and `col/run_script` using `pkg/yapi/mockclient`.

  Minimum output shape:

  ```go
  type RunResult struct {
    ID int64 `json:"id"`
    Name string `json:"name"`
    Code int64 `json:"code"`
    Valid bool `json:"valid"`
    Status int `json:"status"`
    StatusText string `json:"statusText"`
    RunTime int64 `json:"runTime"`
    Body any `json:"body"`
    Header map[string][]string `json:"header"`
  }
  ```

- [x] **Step 6: Run P2 integration tests**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/apimind
  go test ./internal/mock ./internal/service/col ./api/internal/...
  ```

  Expected: mock server and collection runner tests pass.

- [x] **Step 7: Compose smoke for mock route**

  Start dev stack and call one seeded mock route:

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  make dev
  curl -sS http://127.0.0.1:8888/mock/11/api/users/123
  ```

  Expected: response is the mock body, not a YApi envelope, unless the route intentionally returns an old error body.

- [x] **Step 8: Commit P2 server**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/apimind
  git add api internal/mock internal/service/col
  git commit -m "feat: wire yapi mock server and client runner"
  ```

---

## Task 8: Final Verification and Documentation Alignment

**Files:**

- Modify: `docs/designs/yapi-compatible-gozero-spec.md`
- Modify: `docs/superpowers/plans/2026-05-19-yapi-compatible-gozero.md`
- Optional Modify: root `Makefile` only if verification command names drift.

- [x] **Step 1: Run root verification**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  make verify
  ```

  Expected: Compose config validates and `cd apimind && go test ./...` passes.

- [x] **Step 2: Run generated API verification**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  make api-generate
  git -C apimind diff --exit-code api docs
  ```

  Expected: regeneration is deterministic; no unexpected diff remains.

- [x] **Step 3: Run frontend smoke**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev
  make dev
  make ps
  curl -sS http://127.0.0.1:8888/api/user/status
  ```

  Expected: YApi Web loads at `http://127.0.0.1:4000`; unauthenticated status returns YApi envelope with `errcode=40011`, `ladp`, and `canRegister`; register/login/project/interface flows work without frontend 404 crashes.

- [x] **Step 4: Search for compatibility regressions**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/apimind
  rg -n "code int64|msg string|deleted_at|DeletedAt|withNotDeleted" docs api internal pkg
  rg -n "TODO|TBD" docs/apis docs/apimind.api api internal pkg
  ```

  Expected: no `code/msg` API response contract, no production `deleted_at` compatibility fields, and no unfinished markers in executable contracts or implementation files. Do not scan `docs/superpowers/plans` with this command because the plan itself contains audit instructions.

- [x] **Step 5: Update spec status notes**

  Add a short implementation status section to `docs/designs/yapi-compatible-gozero-spec.md` listing the completed phase, verification commands, and any explicitly deferred P3 items: WebSocket, LDAP, plugin loading, and browser cross-request proxy.

- [x] **Step 6: Commit final alignment**

  ```bash
  cd /Users/xguo/jsgroup/apimind-dev/apimind
  git add docs
  git commit -m "docs: align yapi compatibility implementation plan"
  ```

---

## Self-Review

- Spec coverage: P0/P1/P2 goals in `docs/designs/yapi-compatible-gozero-spec.md` map to tasks above. API contract generation and prefix normalization map to Task 1. Dev Mongo and Mongo compatibility map to Task 3. User/session/home chain maps to Task 4. CRUD chain maps to Task 5. Mock Server, Mock Client, MockJS, JSON Schema, and script sandbox map to Tasks 6 and 7. Verification maps to Task 8.
- Boundary check: P3 WebSocket, LDAP, plugin loading, and browser proxy are intentionally outside this implementation plan, but Task 7 preserves `AfterMockHook` so P3 plugin compatibility does not require rewriting the mock pipeline.
- Placeholder scan: The plan contains no unfinished-marker placeholders. Every deferred item is named as P3 and excluded from this plan by scope, not left undefined.
- Type consistency: `pkg/yapi/*` public APIs are introduced before `internal/mock` and service tasks depend on them. `mockscript.Runner` is defined before `mockclient` uses it. Repository and service boundaries match the current repo layout.
