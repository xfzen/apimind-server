# ApiMind Codex MCP Contract Spec

## 背景

ApiMind 当前已经用 Go/go-zero 重写 YApi 后端，并继续服务现有 Web 前端。下一阶段目标是先让 Codex 通过 MCP 在开发过程中读取 ApiMind 的空间、项目、接口分组和接口信息，并能提交或更新接口分组与接口，使 ApiMind 成为 API Contract Source of Truth。

本 spec 定义第一阶段最小可用设计。它不实现代码，不引入 CLI，不做删除、Proxy、Mock Runtime、Baseline、复杂 Contract Version、完整权限体系改造或 UI 重构。

## 当前仓库事实

- Go 服务入口是 `apimind/api/apimind.go`，通过 `svc.NewServiceContext` 初始化 Mongo repository、service、session、mock dependencies，再注册 `/api/*` go-zero 路由和少量手写兼容路由。
- go-zero 合同入口是 `apimind/docs/apimind.api`，生成脚本是 `apimind/scripts/genapi.sh`，生成文件在 `apimind/api/internal/{handler,logic,types}`。
- 现有 service/repository 注入点在 `apimind/api/internal/svc/servicecontext.go`，其中已经持有 `Groups`、`Projects`、`Categories`、`Interfaces`、`Logs` 等 repository，以及 `GroupService`、`ProjectService`、`InterfaceService`。
- 顶层空间在当前代码中没有独立 `Space` 模型。现有 YApi 顶层分组由 `apimind/internal/domain/group.go` 的 `domain.Group` 表示，集合名是 `group`。
- 项目由 `apimind/internal/domain/project.go` 的 `domain.Project` 表示，集合名是 `project`，通过 `group_id` 归属到顶层 `group`。
- 接口分组由 `apimind/internal/domain/interface_cat.go` 的 `domain.InterfaceCategory` 表示，集合名是 `interface_cat`，通过 `project_id` 归属项目。
- 接口由 `apimind/internal/domain/interface.go` 的 `domain.Interface` 表示，集合名是 `interface`，已有 `uid`、`edit_uid`、`add_time`、`up_time`、`path`、`method`、`project_id`、`catid` 等 YApi 字段。
- 审计日志由 `apimind/internal/domain/log.go` 的 `domain.Log` 表示，集合名是 `log`。当前 wiki 更新已使用 log，接口和接口分组写入还没有统一写入 change summary。
- Web 前端通过 axios 调用 `/api/*` HTTP handler。例如 `yapi/client/reducer/modules/project.js` 调 `/api/project/list`、`/api/project/get`，`yapi/client/reducer/modules/interface.js` 调 `/api/interface/list`、`/api/interface/get`、`/api/interface/save`。
- 当前已有 Web/YApi 兼容读写路由：
  - Space 读：`GET /api/group/list`、`GET /api/group/get`。
  - Project 读：`GET /api/project/list`、`GET /api/project/get`、`GET /api/project/search`。
  - InterfaceCategory 读写：`GET /api/interface/getCatMenu`、`GET /api/interface/list_menu`、`POST /api/interface/add_cat`、`POST /api/interface/up_cat`。
  - Interface 读写：`GET /api/interface/list`、`GET /api/interface/get`、`GET /api/interface/list_cat`、`POST /api/interface/add`、`POST /api/interface/up`、`POST /api/interface/save`。
- `apimind/api/internal/logic/apimind/saveimportdatalogic.go` 已有按 `(project_id, path, method)` 更新或创建接口的 upsert 雏形，但它面向 YApi 导入兼容，不记录 `source`、`change_reason`、`change_summary`，也不应直接作为 Codex MCP 的业务边界。

## 名词映射

| AI Contract 名称 | 当前仓库模型 | Mongo collection | 第一阶段权限 |
| --- | --- | --- | --- |
| Space | `domain.Group` | `group` | 只读 |
| Project | `domain.Project` | `project` | 只读 |
| Group | `domain.InterfaceCategory` | `interface_cat` | 可写，不删除 |
| Interface | `domain.Interface` | `interface` | 可写，不删除 |

说明：第一阶段对外文档可以继续使用 `Group` 表示 API/interface group，但实现和代码注释必须明确它映射的是 `InterfaceCategory`，不能和 YApi 顶层 `group` 混用。

## 目标

1. Space / Project 对 Codex 只读，支持 list / get / search。
2. Group / Interface 对 Codex 可写，支持 list / get / create / update / upsert，不支持 delete。
3. Web UI 继续使用现有 YApi 兼容 HTTP routes，但这些 HTTP handler/logic 应复用同一套业务 usecase，不在 HTTP handler 和 MCP tool handler 中重复业务规则。
4. MCP Server 不是 HTTP Backend API 的二次封装；它在同一 Go 代码仓库内作为 transport adapter，直接调用共享 service/usecase/repository 层。
5. 所有写入必须记录 `source`、`change_reason`、`change_summary`。
6. 写入必须更新或保留接口现有 `edit_uid` / `up_time` 语义，并写入最小 change log，便于后续扩展 draft/proposal/version。
7. 第一阶段以 Codex MCP 接入为验收目标；Claude 等其他 MCP client 只作为后续兼容方向，不进入本阶段验收。
8. 第一阶段不做 CLI。

## 非目标

- 不做 delete。
- 不做 CLI。
- 不做 Proxy。
- 不做 Mock Runtime。
- 不做 Baseline。
- 不做复杂 Contract Version。
- 不做 draft/proposal 审批流。
- 不做完整权限体系改造。
- 不做复杂 UI 重构。
- 不新增 AI/Open HTTP API。Codex 第一阶段只通过 MCP 接入。
- 不把 Claude 或其他 MCP client 作为第一阶段验收目标。
- 不改变现有 Web/YApi 兼容接口语义。

## 架构设计

### 总体结构

```text
Web UI / HTTP Client
        |
        v
existing go-zero HTTP handler / logic
        |
        v
apimind/internal/contract.Service
        |
        v
existing service / repository / Mongo


Codex
        |
        v
MCP Server tool handler
        |
        v
apimind/internal/contract.Service
        |
        v
existing service / repository / Mongo
```

现有 HTTP handler 和 MCP 是并列 adapter。MCP 不调用 HTTP；HTTP 也不调用 MCP。第一阶段不新增 `/api/open/ai/*` 或其他 AI 专用 HTTP 路由。

### 目录布局

```text
apimind/
  internal/
    contract/
      service.go      # Space/Project 只读，Group/Interface 可写的统一 usecase
      types.go        # HTTP/MCP 共用 DTO，不包含 http.Request 或 MCP schema 类型
      audit.go        # source/change_reason/change_summary 校验与 domain.Log 写入
      auth.go         # MCP token、project scope、actor 解析；第一阶段最小实现
      errors.go       # 统一业务错误码和错误映射

    mcp/
      server.go       # MCP Server 启动、transport 绑定、tool 注册
      tools.go        # MCP tool 参数解析，调用 internal/contract.Service
      schema.go       # MCP tool 输入输出 schema，保持 adapter-only

  api/
    internal/
      logic/apimind/
        addinterfacecatlogic.go     # 现有 Web route adapter，逐步改为调用 contract.Service
        updateinterfacecatlogic.go  # 现有 Web route adapter，逐步改为调用 contract.Service
        addinterfacelogic.go        # 现有 Web route adapter，逐步改为调用 contract.Service
        updateinterfacelogic.go     # 现有 Web route adapter，逐步改为调用 contract.Service
        saveimportdatalogic.go      # 现有导入/upsert route，保留导入解析但最终写入走 contract.Service
```

选择 `apimind/internal/contract` 的原因：

- `contract` 是 ApiMind 内部核心业务 usecase，不是通用库，不应放到 `pkg`。
- 它不是 HTTP 的内部细节，也不是 MCP 的内部细节，因此不应放在 `api/internal` 或 `internal/mcp` 下。
- 路径足够短，同时符合 Go `internal` 包边界。
- `api/internal/logic/apimind` 和 `internal/mcp` 都在同一 module 内，可以 import `apimind/internal/contract`。

### 依赖方向

允许：

- `api/internal/logic/apimind` -> `internal/contract`
- `internal/mcp` -> `internal/contract`
- `internal/contract` -> `internal/domain`
- `internal/contract` -> repository interfaces 或现有 service interfaces

禁止：

- `internal/contract` import `api/internal/logic`。
- `internal/contract` import MCP SDK 类型。
- `internal/mcp` 通过 HTTP client 调用 `/api/*` HTTP URL。
- HTTP logic 中实现 upsert、审计、source 校验等业务规则。
- MCP tool handler 中实现 upsert、审计、source 校验等业务规则。
- 为 Codex 新增 AI HTTP API 后再让 MCP 调用它。

## Contract Service 设计

### Service 依赖

`internal/contract.Service` 不直接依赖 go-zero 的 `svc.ServiceContext`，避免把 HTTP runtime 泄漏到业务层。它通过依赖结构接收所需 repository/service：

```go
type Deps struct {
    Groups     GroupStore
    Projects   ProjectStore
    Categories CategoryStore
    Interfaces InterfaceStore
    Logs       LogStore
    Clock      Clock
}

type Service struct {
    deps Deps
}
```

第一阶段不单独启动 MCP 进程，也不为 MCP 复制一套 repository 初始化逻辑。`svc.NewServiceContext` 在初始化 Mongo repository、现有 service、session 等依赖后，构造一次 `contract.Service` 并挂到 `ServiceContext`：

```go
type ServiceContext struct {
    // existing fields...
    ContractService *contract.Service
}
```

示意：

```go
func NewServiceContext(c config.Config) *ServiceContext {
    // existing repository/service initialization...

    contractSvc := contract.NewService(contract.Deps{
        Groups:     groupsRepo,
        Projects:   projectsRepo,
        Categories: interfaceCategoryRepo,
        Interfaces: interfaceRepo,
        Logs:       logRepo,
        Clock:      systemClock{},
    })

    return &ServiceContext{
        // existing fields...
        ContractService: contractSvc,
    }
}
```

`api/apimind.go` 负责把同一个 `ctx.ContractService` 传给现有 HTTP logic 和 MCP route 注册：

```go
server := rest.MustNewServer(c.RestConf)
ctx := svc.NewServiceContext(c)
handler.RegisterHandlers(server, ctx)
mcp.RegisterRoutes(server, ctx.ContractService, c)
```

`internal/mcp` 接收已经构造好的 `*contract.Service`，不 import `api/internal/svc`，也不自己初始化 repository。现有 HTTP 写 logic 也从 `svcCtx.ContractService` 取得同一个实例，不在每个 handler 内临时组装。

### 核心方法

```go
func (s *Service) Ping(ctx context.Context) PingResult

func (s *Service) ListSpaces(ctx context.Context, in ListSpacesInput) (ListSpacesResult, error)
func (s *Service) GetSpace(ctx context.Context, in GetSpaceInput) (Space, error)
func (s *Service) SearchSpaces(ctx context.Context, in SearchSpacesInput) (ListSpacesResult, error)

func (s *Service) ListProjects(ctx context.Context, in ListProjectsInput) (ListProjectsResult, error)
func (s *Service) GetProject(ctx context.Context, in GetProjectInput) (Project, error)
func (s *Service) SearchProjects(ctx context.Context, in SearchProjectsInput) (ListProjectsResult, error)

func (s *Service) ListGroups(ctx context.Context, in ListGroupsInput) (ListGroupsResult, error)
func (s *Service) GetGroup(ctx context.Context, in GetGroupInput) (Group, error)
func (s *Service) CreateGroup(ctx context.Context, in CreateGroupInput) (Group, error)
func (s *Service) UpdateGroup(ctx context.Context, in UpdateGroupInput) (Group, error)
func (s *Service) UpsertGroup(ctx context.Context, in UpsertGroupInput) (UpsertGroupResult, error)

func (s *Service) ListInterfaces(ctx context.Context, in ListInterfacesInput) (ListInterfacesResult, error)
func (s *Service) GetInterface(ctx context.Context, in GetInterfaceInput) (Interface, error)
func (s *Service) SearchInterfaces(ctx context.Context, in SearchInterfacesInput) (ListInterfacesResult, error)
func (s *Service) CreateInterface(ctx context.Context, in CreateInterfaceInput) (Interface, error)
func (s *Service) UpdateInterface(ctx context.Context, in UpdateInterfaceInput) (Interface, error)
func (s *Service) UpsertInterface(ctx context.Context, in UpsertInterfaceInput) (UpsertInterfaceResult, error)
```

### 写入上下文

所有 create / update / upsert 输入必须包含：

```go
type ChangeMeta struct {
    Source        string
    ChangeReason  string
    ChangeSummary string
    ActorUID      int64
    ActorName     string
}
```

规则：

- `Source` 只能是 `codex`、`claude`、`manual`。
- `ChangeReason` 必填，说明为什么变更。
- `ChangeSummary` 必填，说明变更了什么。
- `ActorUID` 第一阶段可以来自 MCP token 绑定用户或系统用户；不能随请求体任意伪造。
- `manual` 主要保留给现有 HTTP/Web 或内部脚本，不表示 MCP 默认来源。
- 现有 Web UI 请求体不要求新增 `change_reason` / `change_summary` 字段；HTTP logic 调用 `contract.Service` 时应生成 `source=manual`、`change_reason=web_ui`，并根据操作生成简短 `change_summary`，避免改 Web UI。

## 数据模型扩展

第一阶段不做强迁移。新增字段必须 optional，旧数据缺字段时能正常 decode。

建议在 `domain.InterfaceCategory` 增加：

```go
Source            string `bson:"source,omitempty" json:"source,omitempty"`
LastChangeReason  string `bson:"last_change_reason,omitempty" json:"last_change_reason,omitempty"`
LastChangeSummary string `bson:"last_change_summary,omitempty" json:"last_change_summary,omitempty"`
LastChangedBy     string `bson:"last_changed_by,omitempty" json:"last_changed_by,omitempty"`
```

建议在 `domain.Interface` 增加同样字段：

```go
Source            string `bson:"source,omitempty" json:"source,omitempty"`
LastChangeReason  string `bson:"last_change_reason,omitempty" json:"last_change_reason,omitempty"`
LastChangeSummary string `bson:"last_change_summary,omitempty" json:"last_change_summary,omitempty"`
LastChangedBy     string `bson:"last_changed_by,omitempty" json:"last_changed_by,omitempty"`
```

保留现有 YApi 字段：

- `up_time` 由 repository update 自动维护。
- `edit_uid` 在 Interface 更新时应设置为 actor uid。
- `uid` 在创建时应设置为 actor uid。

## 审计与 Change Log

每次 Group / Interface 写入都必须写 `domain.Log`。

Group change log：

```go
domain.Log{
    UID:      actorUID,
    TypeID:   projectID,
    Type:     "interface_cat",
    Username: actorName,
    Content:  "...",
    Data: bson.M{
        "action": "create|update|upsert_create|upsert_update",
        "source": source,
        "change_reason": changeReason,
        "change_summary": changeSummary,
        "category_id": categoryID,
        "project_id": projectID,
        "before": beforeSnapshot,
        "after": afterSnapshot,
    },
}
```

Interface change log：

```go
domain.Log{
    UID:      actorUID,
    TypeID:   projectID,
    Type:     "interface",
    Username: actorName,
    Content:  "...",
    Data: bson.M{
        "action": "create|update|upsert_create|upsert_update",
        "source": source,
        "change_reason": changeReason,
        "change_summary": changeSummary,
        "interface_id": interfaceID,
        "project_id": projectID,
        "catid": catID,
        "before": beforeSnapshot,
        "after": afterSnapshot,
    },
}
```

第一阶段不做完整版本系统，但 log 的 `before` / `after` 应能支持人工回溯。

## Upsert 规则

### Group upsert

Group 映射 `InterfaceCategory`。

匹配键：

- 优先 `id`。
- 其次 `(project_id, name)`。

行为：

- 传入 `id` 且存在：更新。
- 未传 `id`，但同一 `project_id` 下同名分类存在：更新。
- 不存在：创建。
- 不支持 delete。

字段规则：

- `project_id` 创建必填。
- `name` 创建必填。
- `desc` 可选。
- 更新时空 `name` 不覆盖现有名称。
- 写入 `source/last_change_reason/last_change_summary/last_changed_by`。

### Interface upsert

匹配键：

- 优先 `id`。
- 其次 `(project_id, path, method)`。

行为：

- 传入 `id` 且存在：更新。
- 未传 `id`，但同一项目下同 path + method 存在：更新。
- 不存在：创建。
- 不支持 delete。

字段规则：

- `project_id`、`title`、`path` 创建必填。
- `method` 默认 `GET`，写入前统一大写。
- `path` 复用现有 `internal/service/interface` 的路径规范化和重复校验逻辑。
- `catid` 为空时取项目第一个分类；如果项目没有分类，创建默认分类。
- 更新时只覆盖请求显式提供字段。
- 写入 `uid/edit_uid/source/last_change_reason/last_change_summary/last_changed_by`。

## Existing HTTP Handler 适配

第一阶段不新增 AI/Open HTTP API。现有 Web/YApi 兼容 HTTP routes 继续存在，路径、请求字段、响应 envelope 不变。

需要改造的 HTTP 写路径优先级：

| Existing route | Current logic | Contract Service |
| --- | --- | --- |
| `POST /api/interface/add_cat` | `AddInterfaceCatLogic` | `CreateGroup` |
| `POST /api/interface/up_cat` | `UpdateInterfaceCatLogic` | `UpdateGroup` |
| `POST /api/interface/add` | `AddInterfaceLogic` | `CreateInterface` |
| `POST /api/interface/up` | `UpdateInterfaceLogic` | `UpdateInterface` |
| `POST /api/interface/save` | `SaveImportDataLogic` | 保留导入解析兼容，最终 create/update 必须走 `UpsertInterface` 或 contract 层共享 writer |

HTTP logic 只负责：

- 解析 query/path/body。
- 解析现有 session/cookie 为 actor；没有可靠用户时使用明确的 system/manual actor。
- 调用 `contract.Service`。
- 把 `contract.Error` 映射为现有 YApi envelope。
- 为现有 Web 写入生成 `source=manual`、`change_reason=web_ui`、`change_summary`。

HTTP logic 不负责：

- upsert 匹配。
- source 校验。
- change log 写入。
- default category 创建。
- 权限范围判断。

现有 HTTP 读路径可暂不迁移到 `contract.Service`，只要不影响 MCP 的只读能力。写路径必须优先迁移，因为写路径需要统一审计和 change meta。

## MCP Server 设计

### 运行形态

第一阶段 MCP Server 与 Go 后端在同一代码仓库、同一 Go 服务进程中实现。第一目标是 Codex 通过 MCP over HTTP 接入。

推荐第一阶段只实现 MCP HTTP transport，优先采用 `streamable_http`。如果最终选用的 Go MCP SDK 只稳定支持 SSE，则可以用 SSE 作为第一阶段 HTTP transport，但仍必须满足同一边界：Codex 连接的是 MCP endpoint，MCP tool handler 直接调用 `contract.Service`，不调用 `/api/*` HTTP API。

建议 endpoint 使用 `/mcp`。不要新增 REST/Open API 路由；`/mcp` 是 MCP 协议入口，不是业务 HTTP API。package 结构不要把具体 HTTP transport 写死，避免后续增加其他 transport 时重写 tool handler。

### MCP Server 构造

`internal/mcp` 不应依赖现有 `/api/*` HTTP API。它接收已经构造好的 `contract.Service`，并向 Go HTTP server 注册 MCP endpoint：

```go
type Server struct {
    contracts *contract.Service
}
```

tool handler 只做：

- MCP 参数 decode。
- MCP actor/source 上下文解析。
- 调用 `contract.Service`。
- MCP result encode。

HTTP transport handler 只负责 MCP 协议收发、连接/session 管理、鉴权上下文提取。它不能把 tool 调用转发到 `/api/interface/*`、`/api/project/*` 或其他现有 HTTP route。

### 最小 tools

| Tool | 写入 | Contract Service |
| --- | --- | --- |
| `ping` | 否 | `Ping` |
| `list_spaces` | 否 | `ListSpaces` |
| `get_space` | 否 | `GetSpace` |
| `search_spaces` | 否 | `SearchSpaces` |
| `list_projects` | 否 | `ListProjects` |
| `get_project` | 否 | `GetProject` |
| `search_projects` | 否 | `SearchProjects` |
| `list_groups` | 否 | `ListGroups` |
| `get_group` | 否 | `GetGroup` |
| `create_group` | 是 | `CreateGroup` |
| `update_group` | 是 | `UpdateGroup` |
| `upsert_group` | 是 | `UpsertGroup` |
| `list_interfaces` | 否 | `ListInterfaces` |
| `get_interface` | 否 | `GetInterface` |
| `search_interfaces` | 否 | `SearchInterfaces` |
| `create_interface` | 是 | `CreateInterface` |
| `update_interface` | 是 | `UpdateInterface` |
| `upsert_interface` | 是 | `UpsertInterface` |

### Tool 入参约束

写入 tool 必须包含：

```json
{
  "source": "codex",
  "change_reason": "implement order contract",
  "change_summary": "add POST /orders request and response schema"
}
```

MCP tool handler 第一阶段默认 `source=codex`。`source=claude` 可以保留在 `contract.Service` 的枚举中用于后续兼容，但不作为本阶段 tool 默认值或验收项。传到 `contract.Service` 前 `source` 必须是明确值；`change_reason` 和 `change_summary` 不允许默认填充成空。

### Tool 输出原则

输出应面向 AI coding 使用：

- 返回稳定字段名，不直接暴露所有 YApi 历史兼容字段。
- 保留 `id`、`project_id`、`space_id`、`group_id`、`title`、`path`、`method`、`status`、`updated_at`。
- 对 Interface 详情返回 request/response schema、headers、query、params、body、markdown。
- create/update/upsert 返回 `action=create|update` 和目标资源最新快照。

## 权限与安全

第一阶段采用最小安全模型：

1. 不允许 delete。
2. Space / Project 只读。
3. Group / Interface 可写。
4. 写入必须记录 `source`、`change_reason`、`change_summary`。
5. Interface 更新必须设置 `edit_uid`，并保留 `up_time` 自动更新时间。
6. MCP token 必须绑定 actor 和 scope。
7. scope 至少支持 project allowlist。未授权 project_id 的读写都拒绝。
8. MCP HTTP transport 可以从 HTTP header 或 MCP 初始化上下文读取 token，但不能绕过 `contract.Service` 的 scope 校验。
9. 现有 Web/YApi 接口继续使用现有 session/cookie 语义，不因 MCP 增加而改变。

### Contract Token

第一阶段不复用现有 YApi `token` collection。当前 `domain.Token` 只表达 `project_id/token`，服务于既有 Open API/project token 语义，不能可靠表达 Codex actor、source、project allowlist 和启停状态。

推荐新增独立 `contract_token` collection；如果第一阶段只面向内部 dogfooding，也可以先用配置文件 token，但 `contract.Service` 看到的仍应是解析后的 actor/scope 对象。

最小字段：

```go
type ContractToken struct {
    ID        int64    `bson:"_id"`
    Name      string   `bson:"name"`
    TokenHash string   `bson:"token_hash"`
    ActorUID  int64    `bson:"actor_uid"`
    ActorName string   `bson:"actor_name"`
    Source    string   `bson:"source"` // codex by default
    ProjectIDs []int64 `bson:"project_ids"`
    SpaceIDs   []int64 `bson:"space_ids,omitempty"`
    Enabled   bool     `bson:"enabled"`
    CreatedAt int64    `bson:"created_at"`
    UpdatedAt int64    `bson:"updated_at"`
}
```

MCP HTTP endpoint 使用 `Authorization: Bearer <token>`。HTTP transport handler 只负责解析 token、得到 actor/scope，并把它传入 `contract.Service`。读写范围必须在 `contract.Service` 再校验一次，避免绕过 HTTP middleware 或未来 transport 时出现权限漂移。

第一阶段不做 draft/proposal。风险用以下方式降低：

- 不开放 delete。
- 写入前做 before snapshot。
- 写入后做 after snapshot。
- 所有写入进入 `log`。
- project allowlist 限制 AI 可写范围。

## 最小实现步骤

1. 新增 `internal/contract`。
   - 定义 DTO、Store interfaces、`Service`。
   - 实现 Space / Project 只读。
   - 实现 Group / Interface create/update/upsert。
   - 实现 `ChangeMeta` 校验和 log 写入。

2. 补齐 repository 能力。
   - `InterfaceCategoryRepository` 增加按 `(project_id, name)` 查找。
   - `InterfaceRepository` 已有 `FindByPath(projectID,path,method,projection)`，优先复用。
   - 如需要 search 按 project 限定，增加 repository 方法或在 filter 中增加 `project_id`。

3. 改造现有 Web HTTP 写路径。
   - 不新增 `/api/open/ai/*` 路由。
   - 不修改现有 Web 请求和响应语义。
   - 将 `add_cat`、`up_cat`、`interface/add`、`interface/up` 优先改为调用 `contract.Service`。
   - `interface/save` 可以保留导入解析、字段兼容和批量处理逻辑，但最终 create/update 必须调用 `contract.Service.UpsertInterface`，或调用 contract 层共享的 `UpsertInterfaceWithAudit` / `InterfaceWriter`；不能保留绕过 contract 审计规则的独立写入路径。
   - Web 写入统一使用 `source=manual`、`change_reason=web_ui` 和自动生成的 `change_summary`。

4. 新增 MCP Server。
   - 在 `internal/mcp` 注册最小 tools。
   - tool handler 直接调用 `contract.Service`。
   - 在现有 Go HTTP server 中挂载 `/mcp` MCP endpoint。
   - 不增加独立 MCP CLI 入口；Codex 通过 HTTP 连接正在运行的 ApiMind 服务。

5. 增加测试与 dogfooding。
   - 单元测试覆盖 contract service。
   - 现有 HTTP 写路径回归测试覆盖 Web 兼容 route。
   - MCP tool handler 测试覆盖参数校验和 service 调用。
   - 真实 dogfooding：用 Codex 通过 MCP 创建测试 category 和 interface，再从 Web UI 查看。

## 测试计划

### 单元测试

- `ChangeMeta` 校验：
  - source 为空失败。
  - source 非 `codex|claude|manual` 失败。
  - change_reason 为空失败。
  - change_summary 为空失败。
- Group upsert：
  - 不存在时创建。
  - 同 project 同 name 时更新。
  - 不同 project 同 name 不互相覆盖。
- Interface upsert：
  - 不存在时创建。
  - 同 project 同 path/method 时更新。
  - 不同 method 不互相覆盖。
  - path 规范化失败时返回业务错误。
- Audit：
  - create 记录 action、source、reason、summary、after。
  - update 记录 before 和 after。
  - Interface update 设置 `edit_uid`。

### Existing HTTP 回归测试

- `POST /api/interface/add_cat` 保持现有请求/响应兼容，并写入 `source=manual` log。
- `POST /api/interface/up_cat` 保持现有请求/响应兼容，并写入 before/after log。
- `POST /api/interface/add` 保持现有请求/响应兼容，并写入 `source=manual` log。
- `POST /api/interface/up` 保持现有请求/响应兼容，并设置 `edit_uid` 与 change log。
- `POST /api/interface/save` 继续支持现有导入/upsert 语义，但最终写入必须经过 `contract.Service` 或 contract 层共享 writer，并补齐审计。

### MCP 测试

- Codex MCP 配置可连接 ApiMind 的 MCP HTTP endpoint。
- `ping` 可返回服务状态。
- Codex 通过 `list_spaces -> list_projects -> list_groups -> upsert_group -> upsert_interface -> get_interface` 完整链路成功。
- 写入 tool 未带 `change_reason` 失败。
- 未授权 project_id 失败。
- MCP handler 测试中禁止 mock HTTP client；应 mock `contract.Service` 或使用 fake repository。

### E2E / Dogfooding

1. 启动 Mongo 和 Go 服务。
2. 配置 Codex 连接 ApiMind MCP HTTP endpoint。
3. 使用 Codex MCP `list_spaces` 找到空间。
4. 使用 Codex MCP `list_projects` 找到目标项目。
5. 使用 Codex MCP `upsert_group` 创建 `AI Contracts` 分类。
6. 使用 Codex MCP `upsert_interface` 创建 `GET /ai-contract-smoke`。
7. 使用 Web UI 或 `GET /api/interface/get` 验证接口可见。
8. 查询 `log` 验证 source、change_reason、change_summary、before/after。

## 风险与取舍

### Space 与 Group 命名冲突

当前 YApi 顶层 `group` 更接近 Space，接口分组是 `interface_cat`。MCP tool 对外叫 `group` 时必须在描述中写明它是 API group/interface category。代码里建议用 `Category` 作为内部变量名，避免误写顶层 `group`。

### 是否破坏 YApi 数据结构

只新增 optional 字段，不改原字段名，不迁移旧数据，不改变旧 Web 接口响应。Mongo 旧文档缺新字段时必须可读。

### 是否影响现有 Web

新增 `internal/contract` 和 `internal/mcp`，不新增 AI HTTP API，不改变现有 `/api/group/*`、`/api/project/*`、`/api/interface/*` 路由语义。Web 前端仍走现有 HTTP handler。

### 权限绕过

MCP HTTP endpoint 容易被误认为只要通过 HTTP 鉴权就可信。第一阶段仍必须在 `contract.Service` 做 scope 校验，不能只在 HTTP middleware 中校验。

### 不做 draft/proposal 的风险

第一阶段直接写正式数据，有误写风险。缓解措施是不做 delete、限制 project allowlist、强制 change log、记录 before/after。draft/proposal 可作为第二阶段基于 log 扩展。

### MCP endpoint 形式

第一阶段 MCP Server 挂载在现有 Go HTTP 服务中，推荐路径 `/mcp`。它是 MCP transport endpoint，不是 REST/Open API。不要做面向用户的命令行操作集合，不要把 CLI 作为第一阶段交付物。

## 第一阶段验收标准

- `internal/contract.Service` 是唯一承载 Space/Project/Group/Interface AI contract 业务规则的位置。
- 现有 Web HTTP 写 handler 和 MCP adapter 都调用同一个 `contract.Service` 或 contract 层共享 writer。
- MCP tool handler 不通过 HTTP client 调用 `/api/*`，而是在同一进程内调用 `contract.Service`。
- 不新增 `/api/open/ai/*` 或其他 AI HTTP API。
- Codex 能通过 MCP HTTP endpoint 完成读取空间/项目、创建或更新接口分组、创建或更新接口的完整链路。
- Space / Project 只读。
- Group / Interface 支持 create / update / upsert，不支持 delete。
- 所有写入记录 `source`、`change_reason`、`change_summary`。
- 所有写入写入 `domain.Log`。
- 现有 Web UI 仍可正常读取和展示被 MCP 创建或更新的接口分类与接口。
