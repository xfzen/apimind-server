# YApi Compatible Go-Zero Backend Spec

## 背景

`apimind` 目标是用 Go/go-zero 替换原 YApi Node 后端，同时继续服务现有 YApi Web 前端和现有 MongoDB 数据。原 YApi 后端参考代码位于 `apimind/js-server`，前端参考代码位于 `apimind/js-client`；当前独立 `yapi` Web 已经能通过 Vite 启动，但访问 `/api/user/status` 时后端返回 404，因为当前 go-zero 只注册了 `/ping`。

本 spec 只定义兼容迁移设计，不实现代码。

## 当前仓库事实

- `apimind/js-server/router.js` 统一把路由挂载到 `/api` 前缀下，例如 `/api/user/status`、`/api/group/list`、`/api/project/get`、`/api/interface/list_menu`、`/api/col/case_list`。
- `apimind/js-server/controllers/base.js` 定义登录态、权限、开放 token 路由和 `_yapi_token` / `_yapi_uid` cookie 校验。
- `apimind/js-server/utils/commons.js` 定义 YApi 响应格式：`{ errcode, errmsg, data }`。成功默认 `errcode: 0`、`errmsg: "成功！"`。
- `apimind/js-server/models/*.js` 使用 MongoDB 集合名：`user`、`group`、`project`、`interface`、`interface_cat`、`interface_col`、`interface_case`、`log`、`follow`、`token`、`avatar`、`storage`。
- 原 YApi 使用 `identitycounters` 集合做数字 `_id` 自增，字段为 `{ model, field, count }`，默认主键字段是 `_id`，`startAt: 11`，`incrementBy` 是每个 model 初始化时随机的 `1..9`。
- 当前 Go 代码已经有 `internal/domain` 和 `internal/infra/persistence/mongo`，字段大多对齐 YApi Mongo 字段，但 repository 使用 `deleted_at` 软删除过滤，这与“旧 YApi 完全兼容”冲突。
- 当前 `apimind/docs/apis/*.api` 已经有接口草稿，但 `common.api` 的基础响应是 `code/msg`，不是 YApi 的 `errcode/errmsg/data`；`docs/apimind.api` 也没有导入这些分拆合同，`scripts/genapi.sh` 只会生成 `/ping`。

## 目标

优先级固定如下：

1. 第一优先级是兼容原 YApi 数据和 Web：`apimind` Go 后端能直接替换原 YApi Node 后端，继续服务现有 YApi Web，并直接读写旧 MongoDB。
2. MongoDB 数据必须与原 YApi 完全兼容：集合名、字段名、数字 `_id`、索引、删除语义、登录 cookie 和密码算法保持一致。
3. 在不破坏 1/2 的前提下，用 Go 开源库组合补齐旧 YApi 依赖包提供的基础运行时能力，尤其是 Mock Server、Mock Client、JSON Schema mock、脚本沙箱和请求校验。
4. go-zero 负责 HTTP 路由、handler、logic 和配置装载；业务兼容逻辑按 Go 分层落地。
5. 可复用兼容能力抽到 `pkg/`，业务仓库内聚的 repository、service、handler 留在 `internal/`。
6. 按前端可用路径分阶段交付，但阶段拆分不能改变最终兼容目标。

## 非目标

- 不修改 `yapi` Web 前端来适配 Go 后端。
- 不改变 MongoDB schema，不做字段重命名，不添加前端不可见的新语义。
- 不把原 `js-server` 代码迁移成一比一的 Go 文件布局；Go 端按 go-zero 和领域服务组织。
- P0 不实现插件系统、LDAP、WebSocket、Open API 导入导出。
- P0 不要求完整 Mock Server / Mock Client，但不能把 mock 能力排除在迁移范围外；完整 mock 能力属于 P2 核心交付，不是 P3 可选项。

## 兼容合同

### HTTP 响应

所有 JSON API 默认返回：

```json
{
  "errcode": 0,
  "errmsg": "成功！",
  "data": {}
}
```

错误也必须返回 HTTP 200 加 YApi 错误体，除非是静态文件、头像二进制或真正的协议级错误。前端 reducer 直接读取 `payload.data.errcode`，不能返回 go-zero 默认错误结构。

`GET /api/user/status` 是旧 YApi 的特殊响应：除标准 `errcode/errmsg/data` 外，还会在响应顶层追加 `ladp` 和 `canRegister`。`ladp` 是旧代码的原始拼写，Go 端必须保留该字段名，不能改成 `ldap`，也不能放进 `data` 内。

关键错误码必须保留：

- `0`: 成功。
- `400`: 参数错误。
- `40011`: 未登录。
- `401` / `402` / `403` / `404` / `405`: 保持原 controller 语义。
- `42014`: open token 无效。

### Cookie 与密码

- 登录 cookie 名称保持 `_yapi_token`、`_yapi_uid`。
- `_yapi_token` 是 JWT，payload 至少包含 `uid`，签名密钥是用户 `passsalt`，有效期 7 天。
- `_yapi_uid` 保存用户数字 `_id`。
- 密码算法保持 `sha1(password + sha1(passsalt))`。
- 注册、第三方登录或安装初始化生成的 `passsalt` 语义保持原 `randStr()` 风格。

### MongoDB

必须使用原集合名和字段名。Go struct 的 `json` tag 可以服务响应，但 `bson` tag 必须与 YApi 保持一致。

删除语义必须从当前 Go repository 的软删除改回 YApi 兼容删除：

- 原 YApi 的 `remove()` 会物理删除文档。
- 如果 Go 端写入 `deleted_at`，旧 YApi Node 后端不会过滤，数据会在旧系统里重新出现或污染唯一索引。
- 因此兼容模式下禁止新增 `deleted_at` 字段，repository 也不能默认带 `deleted_at` 过滤。

索引必须兼容 `install.js`：

- `user`: `username`，`email unique`。
- `project`: `uid`，`name`，`group_id`。
- `log`: `uid`，`typeid + type`。
- `interface_col`: `uid`，`project_id`。
- `interface_cat`: `uid`，`project_id`。
- `interface_case`: `uid`，`col_id`，`project_id`。
- `interface`: `uid`，`path + method`，`project_id`。
- `group`: `uid`，`group_name`。
- `avatar`: `uid`。
- `token`: `project_id`。
- `follow`: `uid`，`project_id`。
- `storage`: `key unique`。

### 数字 ID

继续使用 `identitycounters` 集合，文档字段为 `model`、`field`、`count`。Go 端应兼容已有计数器，不重置、不迁移、不改集合名。

因为原 YApi 每个 model 的 `incrementBy` 是进程初始化时随机 `1..9`，Go 端不能假设所有集合递增 1。为兼容已有数据，建议策略：

1. 启动或初始化索引时保证 `identitycounters` 上存在 `{ field: 1, model: 1 }` 唯一索引。
2. 创建前读取目标集合当前最大 `_id`，得到 `maxID`。
3. 对 `{ model, field: "_id" }` 执行原子 upsert，把 `count` 提升到至少 `max(maxID, 10)`；实现可用 `$max` 或带 `count < maxID` 条件的 `findOneAndUpdate`，不能用“先查后写”的非原子覆盖。
4. 再执行 `findOneAndUpdate({ model, field: "_id" }, { $inc: { count: incrementBy } }, returnDocument=after)`，返回后的 `count` 作为新 `_id`。
5. 若调用方显式指定数字 `_id`，Go 端必须像旧插件一样在保存前把计数器提升到该 `_id`，避免后续自增回撞。
6. 不要求复刻随机步长，只要求不冲突且不破坏旧计数器格式；`incrementBy` 默认 `1`，允许配置。

## 旧依赖能力基线

不能只按 HTTP controller 评估迁移范围。旧 YApi 的核心体验还来自 `js-server`、`js-client` 和 `common/` 共享包里的运行时能力，Go 端必须有等价实现。当前仓库里这些基线代码分布在 `apimind/js-server`、`yapi/client` 和 `yapi/common`，实现前要先回读这些源码，而不是只按本 spec 的摘要重写。

### Mock Server

旧 `js-server/middleware/mockServer.js` 挂在所有路由前，拦截 `/mock/{project_id}{basepath}{api_path}`。Go 端必须保留：

- `/mock/` 独立入口，不包 YApi `errcode/errmsg/data`，成功时直接返回 mock body。
- CORS 预检与跨域响应头。
- 按 `project_id` 和 `project.basepath` 定位项目，再按 `path/method` 定位接口。
- `query_path` 精确匹配。
- 动态路径匹配，支持 `:id`、`{id}`、`/foo-{id}` 这类旧规则，并把 path params 合并到 query 上下文。
- 多接口命中时返回旧错误；未命中时返回旧错误体。
- `project.strice` 严格模式：校验必填 query、form、JSON body schema。
- JSON 响应 mock：支持普通 MockJS 模板和 JSON Schema 两条路径。
- 项目级 `project_mock_script`：允许脚本修改 `mockJson`、`resHeader`、`httpCode`、`delay`。
- `Set-Cookie` 特殊处理、延迟返回、自定义 HTTP status。
- P2 不实现旧插件生态，但 Mock Server 内部要保留 `AfterMockHook` 扩展点并默认 no-op，对齐旧 `mock_after` 触发位置；真正的插件加载、插件配置和第三方插件兼容归 P3 单独评审。

### Mock Client / Request Runner

旧 `common/postmanLib.js` 和前端 `Postman`/测试集合页面提供的是请求运行器，不只是 UI 表单。Go 端必须保留服务端可执行的 mock client 能力：

- 从接口定义和环境 `env/case_env` 组装 URL、query、headers、body、files。
- 支持 `{{...}}`、`@mock`、`$.path`、`global.xxx` 变量求值。
- 支持 pre-script / after-script，且受 `scriptEnable` 配置控制。
- 发送真实 HTTP 请求，保留 header、body、status、statusText、runTime。
- 支持 response JSON Schema 校验和脚本断言。
- 支持测试集合 `run_auto_test`、`col/run_script` 等服务端执行路径。
- 浏览器端 `window.crossRequest` 插件能力可以继续由前端承担；Go 端必须实现服务端 runner，不能因为缺少旧 Node 依赖而删掉自动化测试能力。

### Mock DSL 与 Schema 能力

旧依赖包的语义要被 Go 端兼容：

- `mockjs`: 覆盖旧 Web `yapi/client/constants/variable.js` 的 `MOCK_SOURCE` 全量 token，最低包括 `@string`、`@natural`、`@float`、`@character`、`@boolean`、`@url`、`@domain`、`@ip`、`@id`、`@guid`、`@now`、`@timestamp`、`@date`、`@time`、`@datetime`、`@image`、`@imageData`、`@color`、`@hex`、`@rgba`、`@rgb`、`@hsl`、`@integer`、`@email`、`@paragraph`、`@sentence`、`@word`、`@cparagraph`、`@ctitle`、`@title`、`@name`、`@cname`、`@cfirst`、`@clast`、`@first`、`@last`、`@csentence`、`@cword`、`@region`、`@province`、`@city`、`@county`、`@upper`、`@lower`、`@pick`、`@shuffle`、`@protocol`，并支持 `name|1-10`、数组/对象规则、`Random`。无法等价生成的 token 必须有 fixture 证明降级结果不会破坏旧 Web 展示和已有 Mongo mock 模板。
- `mock-extra`: `${query.id}`、`${body.name}`、`${params.xxx}` 插值，以及 `|regexp` 过滤。
- `json-schema-faker`: JSON Schema 生成 mock 数据，至少覆盖 YApi Web 现有 schema 编辑器产出的 draft-04 常用结构。
- `ajv`: JSON Schema 请求/响应校验，错误信息可不逐字一致，但必须能定位字段并返回旧 YApi 错误结构。
- `vm2` / `vm`: 旧脚本沙箱语义，包括 `context`、`console`、`Promise`、`setTimeout`、`storage`、`utils`、`Random`；P2 必须支持 `context.promise` / thenable 等待语义，不能只支持同步脚本。

## Go 开源库组合选型

要求不是寻找一个全能 Go 库，而是优先用一系列开源库组合覆盖旧依赖能力。自研代码只负责 YApi 兼容胶水、旧 DSL 映射、数据结构适配和安全边界，不重复实现成熟库已经覆盖的标准能力。

选型顺序必须服从兼容优先级：

1. 先确认旧 YApi Web 和旧 MongoDB 数据需要的行为。
2. 再选择 Go 开源库组合实现该行为。
3. 如果某个库和旧 YApi 行为冲突，以兼容旧 YApi 为准，在 `pkg/yapi/*` 里做适配。
4. 只有找不到合适开源库组合时，才补最小自研适配层。

推荐组合矩阵：

| 能力 | 主选开源库组合 | 备选 / 延后 | 适配边界 |
| --- | --- | --- | --- |
| MongoDB 兼容存储 | `go.mongodb.org/mongo-driver`，沿用当前仓库已有官方 driver；不引入 ODM | `go.mongodb.org/mongo-driver/v2` 只在完成兼容测试后升级 | `pkg/mongocompat` 负责连接串、索引、`identitycounters`、BSON tag 和硬删除语义；业务层不能直接绕过 repository 写集合 |
| HTTP API 与 `/mock/*` 路由 | go-zero 主服务 + `net/http` handler | `github.com/go-chi/chi/v5` 仅在 go-zero wildcard 不足时承载 `/mock/*` 子路由 | `/api/*` 继续走 goctl 生成路由；`/mock/*` 可以绕过 YApi JSON 响应封装，直接返回 mock body |
| YApi JSON / JSON5 解析 | `encoding/json` 处理严格 JSON；`github.com/vayload/json5-go` 候选处理旧 Web 输入的 JSON5 | 若 JSON5 候选库 fixture 不通过，再评估 `github.com/alchemy/json5` 或把 JSON5 解析隔离到 goja 执行参考实现 | 所有解析入口收口到 `pkg/yapi/jsoncompat`，用旧 `res_body`、`req_body_other` fixture 验证注释、尾逗号、单引号、未加引号 key |
| JSON Path / 变量读取 | `github.com/tidwall/gjson` 处理旧 `$.a.b[0]` 简单路径 | `github.com/PaesslerAG/jsonpath` 仅在需要完整 Goessner JSONPath 时引入 | 旧 `common/utils.js` 的 `simpleJsonPathParse` 语义优先；不要把完整 JSONPath 行为反向暴露成新功能 |
| JSON Schema 校验 | `github.com/santhosh-tekuri/jsonschema/v6` | 无；除非 draft-04 fixture 不兼容才评估其他库 | 必须强制按旧 AJV draft-04 默认语义编译；错误信息不必逐字一致，但要返回字段定位和旧 YApi 错误结构 |
| JSON Schema mock 生成 | `github.com/ryanolee/go-chaff` + `github.com/brianvoe/gofakeit/v7` format fallback | schema 生成覆盖不足时，在 `pkg/yapi/mockschema` 补 adapter，不整体手写生成器 | 对齐旧 `json-schema-faker` 常用结构：object、array、required、enum、default、format、min/max、oneOf/anyOf 的可用子集 |
| MockJS fake primitives | `github.com/brianvoe/gofakeit/v7` | `github.com/jaswdr/faker` 只作为 gofakeit 覆盖不足时的补充 | `pkg/yapi/mockjs` 负责旧 Web `MOCK_SOURCE` 全量 token 到 Go fake provider 的映射；不重新实现 faker 数据源 |
| MockJS 模板规则 | 标准库 `regexp`/`strconv`/`math/rand` + gofakeit | 正则字符串生成可评估 `github.com/gebi/goregen` | 只实现旧 Web 已保存的 MockJS 规则：字段名规则、数组重复、对象选择、布尔/数字范围、正则生成和 `Random` 调用；fixture 必须覆盖 `MOCK_SOURCE` 常用组合 |
| mock-extra 插值 | `gjson` + 标准库模板替换 | 完整 JSONPath 需求才引入 `PaesslerAG/jsonpath` | 支持 `${query.id}`、`${body.name}`、`${params.xxx}` 和 `|regexp`；上下文必须来自旧 Mock Server 的 query/body/params 合并规则 |
| 脚本沙箱 | `github.com/dop251/goja` + `github.com/dop251/goja_nodejs/eventloop` | 不引入 Node/V8/CGO runtime | `pkg/yapi/mockscript` 只暴露白名单：`context`、`console`、`Promise`、`setTimeout`、`storage`、`utils`、`Random`；必须等待 `context.promise` / thenable，必须有超时、内存/输出限制和禁用文件/网络宿主能力 |
| Mock Client / 请求运行器 | `github.com/go-resty/resty/v2` | 简单路径可先用标准库 `net/http`；P3 代理才评估 `github.com/elazarl/goproxy` | `pkg/yapi/mockclient` 负责把 interface/case/env 组装成请求，保留 header、body、status、statusText、runTime、TLS 跳过校验和 multipart 行为 |
| WebSocket P3 | `github.com/coder/websocket` | 无 | 仅用于后续多人编辑/通知；不阻塞 P0-P2 兼容目标 |
| LDAP P3 | `github.com/go-ldap/ldap/v3` | 无 | 只复刻旧 `ldapLogin` 配置语义，不改变用户/密码/Mongo 兼容模型 |
| 真实 Mongo 集成测试 | `github.com/testcontainers/testcontainers-go/modules/mongodb` | 本地 docker compose Mongo fixture | 用旧 YApi Mongo fixture 验证索引、硬删除、`identitycounters`、登录和 P0/P1/P2 HTTP 行为 |

依赖引入策略：

1. P0 只允许引入 Mongo/session/response 必需依赖，避免 mock 选型影响首页兼容。
2. P1 允许补充接口 CRUD 所需的 JSON/JSON5 和 schema 校验基础库。
3. P2 再引入 mock runtime 组合库，并用旧 YApi fixture 锁定行为。
4. P3 的 websocket、LDAP、proxy 依赖必须独立评审，不进入 P0-P2 的 go.mod 变更。

框架选型原则：优先使用开源库组合承载标准能力，但所有 YApi 兼容语义都收口在 `pkg/yapi/mock*` 和 `internal/service/mock*`，业务层不能直接散落调用第三方库。新增自研逻辑前必须先确认没有合适开源库可以组合使用；若必须自研，只实现兼容适配层，不扩展一套新的 mock 语言。

## 架构设计

### 目录布局

```text
apimind/
  docs/
    apimind.api                 # goctl 入口合同，导入或合并全部 YApi 兼容接口
    apis/                       # 分组接口合同，必须使用 errcode/errmsg/data 语义
    designs/
      yapi-compatible-gozero-spec.md
  api/
    apimind.go                  # go-zero main
    internal/
      handler/                  # goctl 生成，不手写路由
      logic/                    # 薄逻辑，调用 internal/service
      svc/servicecontext.go     # Mongo、repo、service、session 依赖注入
  cmd/
    mockclient/                 # 可选 CLI：复用服务端 runner 做接口/集合调试
  config/
    config.go                   # rest + Mongo + YApi compatibility config
  internal/
    domain/                     # YApi Mongo BSON 结构，禁止新语义字段污染
    infra/persistence/mongo/    # 原集合兼容 repository
    service/                    # 用户、分组、项目、接口等业务服务
    auth/                       # 权限判断，依赖 domain/repository，不放 pkg
    mock/                       # Mock Server、Mock Client、脚本运行和测试集合编排
  pkg/
    yapi/                       # YApi 兼容公共协议：响应、密码、cookie、时间、参数、token crypto
    yapi/mockjs/                # MockJS 兼容 DSL、Random、mock-extra 插值
    yapi/mockscript/            # goja 沙箱封装和白名单宿主对象
    yapi/mockschema/            # JSON Schema mock 和校验适配
    yapi/mockclient/            # 请求参数组装、变量求值、HTTP runner 抽象
    mongocompat/                # Mongo 连接、索引、identitycounters 自增兼容
```

### `pkg/` 边界

`pkg/` 只放可被其他 Go 服务复用的公共兼容能力，不放业务流程：

- `pkg/yapi/response`: `Response{ErrCode, ErrMsg, Data}`、成功/错误 helper、HTTP 写入 helper。
- `pkg/yapi/password`: `GeneratePassword(password, passsalt)`，复刻 YApi SHA1。
- `pkg/yapi/session`: `_yapi_token` / `_yapi_uid` cookie 读写、JWT 签发与验证。
- `pkg/yapi/token`: project token 的 AES192 兼容加解密；配置项 `PassSalt` 默认 `abcde`。
- `pkg/yapi/params`: 字符串 trim、数字转换、搜索关键字校验。
- `pkg/yapi/time`: Unix 秒时间、7 天过期时间。
- `pkg/yapi/mockjs`: MockJS 兼容解析器，封装 `@xxx`、`name|rule`、Random 和 mock-extra 插值。
- `pkg/yapi/mockscript`: goja 运行时、执行超时、脚本白名单和上下文映射。
- `pkg/yapi/mockschema`: JSON Schema 校验和 mock 生成，封装 jsonschema/go-chaff 的差异。
- `pkg/yapi/mockclient`: 接口定义到 HTTP 请求的转换、变量求值和 runner 接口。
- `pkg/mongocompat`: Mongo URI 构造、连接、索引创建、`identitycounters` 兼容自增。

`internal/service` 负责用户注册、登录、分组创建、项目管理、接口管理等业务规则。`internal/mock` 负责把 project/interface/col 数据组织成 mock 运行时流程。不能把 `userService`、`projectService`、`mockServerService` 等业务对象放到 `pkg/`。

### 配置

`config.Config` 扩展为：

```yaml
Name: apimind
Host: 0.0.0.0
Port: 8888

Mongo:
  ConnectString: ""
  ServerName: "127.0.0.1"
  Port: 27017
  Database: "yapi"
  User: ""
  Pass: ""
  AuthSource: ""
  Options: {}

YApi:
  AdminAccount: "admin@admin.com"
  CloseRegister: false
  PassSalt: "abcde"
  CookieDomain: ""
  CookieSecure: false
  TokenExpireDays: 7
```

配置必须兼容原 `config_example.json` 的字段语义。`ConnectString` 优先；否则使用 `mongodb://servername:port/DATABASE`，带 `authSource`。

## API 范围

### P0：让 YApi Web 可登录和进入首页

必须实现：

- `GET /api/user/status`
- `POST /api/user/login`
- `POST /api/user/reg`
- `GET /api/user/logout`
- `GET /api/user/up_study`
- `GET /api/user/list`
- `GET /api/user/search`
- `GET /api/user/find`
- `POST /api/user/update`
- `POST /api/user/del`
- `POST /api/user/change_password`
- `POST /api/user/upload_avatar`
- `GET /api/user/avatar`
- `GET /api/group/get_mygroup`
- `GET /api/group/list`
- `GET /api/group/get`
- `GET /api/project/list`
- `GET /api/log/list`
- `GET /api/follow/list`

P0 的验收标准是：未登录访问 `/api/user/status` 返回 `{ errcode: 40011, errmsg: "请登录...", data: null, ladp: false, canRegister: true }` 这类旧 YApi 兼容结构，YApi Web 不再因为 `payload.data` 为空或响应不是 YApi 结构而崩溃；注册或登录后能完成首页真实请求链：

1. `/api/group/get_mygroup` 返回当前用户 private group；若旧数据缺失则按旧 YApi 行为补建。
2. `/api/group/list` 返回左侧分组列表。
3. `/api/group/get` 返回当前分组详情与当前用户在分组内的 `role`。
4. `/api/project/list` 返回 `{ list, total, userinfo }`，无项目时返回空列表而不是 404。
5. `/api/log/list` 返回 `{ list, total }`，无动态时返回空列表而不是 404。

### P1：分组、项目、接口基本 CRUD

实现前端核心工作流：

- `group`: `add`、`up`、`del`、`add_member`、`del_member`、`change_member_role`、`get_member_list`；`get` 在 P0 已有，P1 补齐编辑和权限分支。
- `project`: `get`、`add`、`up`、`del`、`copy`、`up_env`、`up_tag`、`token`、`update_token`、`check_project_name`、`search`、成员管理；`list` 在 P0 已有，P1 补齐筛选、关注状态和成员视角。
- `interface`: `add`、`get`、`list`、`list_cat`、`list_menu`、`add_cat`、`up_cat`、`del_cat`、`up`、`del`、`save`、`up_index`、`up_cat_index`、`schema2json`。
- `log`: `list_by_update`；`list` 在 P0 已有，P1 补齐接口/项目动态过滤和分页细节。
- `follow`: `add`、`del`。

P1 的验收标准是：在 YApi Web 中可以创建分组、创建项目、创建分类、创建接口、编辑接口、查看接口列表和详情，刷新页面后数据仍按旧 Mongo 集合读取。

### P2：集合、用例、Mock Runtime 和开放接口

实现：

- `col`: `add_col`、`up_col`、`del_col`、`list`、`case`、`case_list`、`case_env_list`、`case_list_by_var_params`、`add_case`、`up_case`、`del_case`、`add_case_list`、`clone_case_list`、排序接口。
- `open`: `project_interface_data`、`import_data`、`run_auto_test`。
- `mock server`: `/mock/{project_id}{basepath}{api_path}`、动态路径、query_path、严格模式、MockJS/JSON Schema 响应、项目 mock script、CORS、cookie、delay、HTTP status。
- `mock client`: 服务端 request runner、pre-script、after-script、storage、utils、response schema 校验、测试集合运行。
- `schema/mock`: `/api/interface/schema2json` 和接口编辑页 mock preview 所依赖的 JSON Schema mock 语义。
- `plugin/advmock/case/list`: 作为内置高级 Mock 兼容路由实现，读取 `interface_case` 中指定 `interface_id` 的用例。
- plugin/export/import 类动态接口按 P3 处理：旧 Web 插件机制允许插件注册任意 `/api/plugin/export/*` 路由，Go 核心不承载任意 Node 插件运行时，只保留显式建模的核心导入/导出能力。

P2 不要求重写 Node 插件生态，但必须保证 Web 端已有 mock、接口调试、测试集合和导入导出按钮不会因为 404 或缺少运行时能力而失效。

### P3：WebSocket、LDAP、插件

这些能力依赖更多旧 Node 运行时行为，单独拆 spec：

- websocket 通知。
- LDAP 登录。
- 插件 hook 与动态导入导出。
- 浏览器 `cross-request` 插件的 Go 原生替代代理。

## 服务设计

### 用户服务

用户服务必须复刻 `js-server/controllers/user.js`：

- 登录按 email 查询用户。
- 密码用 `GeneratePassword(password, passsalt)` 比较。
- 成功后设置 `_yapi_token`、`_yapi_uid`。
- 注册时若 username 为空，使用 email `@` 前缀。
- 注册后自动创建 private group：`group_name: "User-" + uid`，`type: "private"`。
- 用户更新后同步更新 `group.members` 和 `project.members` 内嵌用户名/邮箱。
- 头像接口返回二进制图片，不包 JSON。

### 权限服务

权限服务复刻 `baseController`：

- 非 ignore 路由先检查登录。
- ignore 路由包括登录、注册、状态、登出、头像、LDAP。
- `admin` 拥有全部权限。
- 项目/分组创建者是 `owner`。
- `members.role` 支持 `owner`、`dev`。
- 操作级别保持 `danger`、`edit`、`view`。
- open token 路由按 project token 查项目，并将用户设置为 token 用户或 system 用户。

### Mongo repository

repository 要从当前状态调整为兼容模式：

- `Delete` 使用 `DeleteOne/DeleteMany`，不使用 `deleted_at`。
- 查询不自动拼 `deleted_at`。
- index 不使用 partial filter。
- `domain` 不包含 `DeletedAt` 字段。
- `Project.Strict` 的 BSON 字段保持原拼写 `strice`。
- 输出给前端时，能保留 `_id` 的地方保留 `_id`，只有旧 controller 明确 alias 为 `uid`、`id`、`addTime`、`upTime` 的接口才做转换。

## go-zero 合同要求

`docs/apimind.api` 必须成为真正的 goctl 入口。可选方案：

1. 合并全部 `docs/apis/*.api` 到 `docs/apimind.api`。
2. 使用 goctl 支持的 import 方式，并验证 `scripts/genapi.sh` 能生成全部路由。

响应类型不能继续使用 `code/msg`。所有 JSON 响应必须能序列化为 `errcode/errmsg/data`，并且 handler 在错误时也要写入 YApi 结构。

头像等二进制接口不应通过 `httpx.OkJson` 输出。

## 测试策略

### 单元测试

- `pkg/yapi/password`: 使用固定 `password/passsalt` 与 Node 算法对照。
- `pkg/yapi/session`: 签发 cookie 后可用同一用户 passsalt 校验。
- `pkg/yapi/response`: 成功和错误 JSON 字段为 `errcode/errmsg/data`。
- `pkg/mongocompat/sequence`: 兼容已有 `identitycounters`，保证 `{ field, model }` 唯一索引存在；counter 落后于集合最大 `_id` 时，新 ID 必须大于当前最大 `_id`；显式指定 `_id` 时必须把 counter 提升到该值；并发创建不能产生重复 ID。
- `pkg/yapi/mockjs`: 用 `yapi/client/constants/variable.js` 的 `MOCK_SOURCE` 建 fixture，逐项验证 token 可解析、可生成、不会把原 token 原样泄漏到响应里；模板规则覆盖字段名规则、数组重复、对象选择、布尔/数字范围、正则生成和 `Random`。
- `pkg/yapi/mockschema`: 用旧 `res_body_is_json_schema=true` 的 draft-04 fixture 验证 object、array、required、enum、default、format、min/max、oneOf/anyOf 常用子集。
- `pkg/yapi/mockscript`: 验证 `scriptEnable` 开关、`context` 白名单、`Promise/setTimeout`、`context.promise` 等待、超时退出、错误包装和禁止文件/网络宿主能力。
- `pkg/yapi/mockclient`: 验证 env/case_env URL 组装、变量求值、pre-script 改写 request、after-script 改写 response、multipart、TLS 跳过校验和 runTime/statusText 字段。

### Repository 测试

使用临时 MongoDB 或 testcontainer，创建原 YApi 格式文档后：

- Go repository 能按原字段读出。
- 删除后文档物理消失。
- 不出现 `deleted_at` 字段。
- `email unique`、`storage.key unique` 与原索引行为一致。

### HTTP 兼容测试

每个阶段至少有真实 HTTP 测试：

- 未登录 `GET /api/user/status` 返回 `errcode=40011`，顶层含 `ladp` 和 `canRegister`。
- 注册后响应含用户 `uid/username/email/role/type/study`，并设置两个 cookie。
- 登录后 `GET /api/user/status` 返回 `errcode=0` 和用户信息。
- 登录后首页请求链 `group/get_mygroup -> group/list -> group/get -> project/list -> log/list` 全部返回旧 YApi 响应结构，空数据场景返回空列表和 `total: 0`。
- 未登录访问受保护接口返回 `errcode=40011`，HTTP status 仍为 200。
- 对 P1 关键接口，用旧 Mongo 文档 fixture 验证响应字段与 YApi Web 期望一致。
- P2 必须增加真实 HTTP mock 测试：`/mock/{project_id}{basepath}{api_path}` 不包 `errcode/errmsg/data`，支持精确路径、动态路径、path params 合并、CORS 预检、未命中旧错误体和多接口命中旧错误体。
- P2 必须增加严格模式测试：缺少必填 query/form/body 字段时返回旧错误结构，JSON body schema 校验错误能定位字段。
- P2 必须增加 mock 生成测试：普通 MockJS 模板、`mock-extra` 插值、JSON Schema mock、`project_mock_script` 修改 body/header/status/cookie/delay、`AfterMockHook` no-op 扩展点触发顺序。
- P2 必须增加 Mock Client 服务端执行测试：真实请求 runner 能执行 pre-script / after-script、返回 header/body/status/statusText/runTime，并覆盖测试集合 `run_auto_test` 与 `col/run_script` 主链路。

### 前端冒烟

使用当前 `make dev APIMIND_API_PORT=18888` 或默认 `make dev`：

1. 打开 YApi Web。
2. 未登录页面不应出现 `undefined.errcode` 崩溃。
3. 注册/登录后进入首页。
4. 创建分组、项目、接口，刷新后数据仍在。

## 实施顺序

1. 修正合同：把 `docs/apimind.api` 扩展为全部兼容路由入口，改 `BaseResp` 为 YApi 响应语义，删除 API 文件中的占位注释和未定字段。
2. 建立 `pkg/yapi` 与 `pkg/mongocompat`，先补密码、响应、cookie、Mongo 连接和序列号测试。
3. 调整 `config` 与 `ServiceContext`，注入 Mongo、repo、service。
4. 将 repository 改为硬兼容 Mongo：移除软删、移除 partial index、保留旧集合和字段。
5. 实现 P0 用户和基础列表接口，先让前端不崩溃并能登录。
6. 实现 P1 分组、项目、接口主链路。
7. 实现 P2 集合、Mock Runtime、Mock Client 和导入导出主链路，优先用开源库组合补齐标准能力。
8. 单独评审 P3，不与 P0-P2 混在一个变更里。

## 风险与约束

- 2026-05-19 实施状态：P0/P1/P2 主链路已落地到 Go/go-zero 后端。已完成合同生成、YApi envelope/session/password、Mongo `identitycounters` 与硬删除兼容、用户/首页链路、group/project/interface 主链路、`pkg/yapi/mock*` runtime、`/mock/{project_id}{basepath}{api_path}` mock server、`col/run_script` 和最小 `/api/open/run_auto_test?mode=json` 服务端 runner。
- 2026-05-19 开发账号：开发配置启用 `Yapi.DefaultUserEnabled=true`，启动时只在缺失时 seed 通用账号 `admin/admin`；登录表单可在原 `email` 字段直接输入 `admin`，已有用户不会被覆盖，非开发环境可关闭该开关。
- 2026-05-19 验证记录：`make verify APIMIND_API_PORT=8889 YAPI_WEB_PORT=4001` 通过；`make api-generate` 后 `git diff -- api docs` 无 diff；`go test ./internal/mock ./internal/service/col ./api/internal/... ./api` 与 `go test ./...` 通过；Compose smoke 使用 `POST http://127.0.0.1:8889/mock/11/p2/hello2` 返回原始 `{"ok":true}`，未包 YApi envelope；`GET http://127.0.0.1:8889/api/user/status` 返回 `errcode=40011`、`ladp=false`、`canRegister=true`。
- 2026-05-19 P3 延后项：WebSocket 多人协作/通知、LDAP 登录、旧插件加载与插件配置兼容、浏览器 cross-request 代理替代方案仍需单独评审，不进入本轮 P0/P1/P2 提交边界。

- 当前 Go repository 的软删除设计必须改掉，否则与旧 YApi 数据不兼容。
- 当前 API 草稿的 `code/msg` 响应必须改掉，否则 YApi Web reducer 会继续崩溃。
- 原 YApi controller 有大量隐式响应字段和权限分支，不能只按 `.api` 草稿实现；每个接口必须回读 `js-server/controllers/*.js`。
- 原 `identitycounters` 随机步长不可完全复刻，但 Go 端必须保证不产生重复 ID，并保持集合格式。
- Mock Server、Mock Client、JSON Schema mock、脚本沙箱属于 P2 核心兼容范围，不应被归为 P3 可选项。
- P3 能力涉及 WebSocket、LDAP、插件生态和浏览器 cross-request 替代代理，不应阻塞 P0/P1/P2。

## 验收定义

本 spec 的验收分阶段执行。第一轮 P0/P1 实现完成后，必须满足：

- `scripts/genapi.sh` 生成的路由包含 P0/P1 指定接口，不再只有 `/ping`。
- `make verify` 通过。
- Go 单元测试覆盖响应、密码、session、Mongo 序列号。
- 真实 HTTP 测试覆盖 `status/login/reg/logout` 和首页 P0 请求链。
- YApi Web 打开后不再因为 `/api/user/status` 的 404 或非 YApi 响应结构崩溃。
- 登录后进入 `/group` 页面不再因为 `group/get`、`project/list` 或 `log/list` 缺失而出现 404。

P2 交付完成后，还必须满足：

- `/mock/*` 真实 HTTP 测试覆盖精确路径、动态路径、严格模式、CORS、未命中、多命中和直接返回 mock body。
- MockJS fixture 覆盖旧 Web `MOCK_SOURCE` 全量 token；不支持等价生成的 token 必须有明确降级说明和测试。
- JSON Schema mock 和 JSON Schema 校验都使用旧 Mongo fixture 验证，至少覆盖 YApi Web schema 编辑器可产出的 draft-04 常用结构。
- 项目级 `project_mock_script` 能修改 `mockJson/resHeader/httpCode/delay`，能设置 cookie，能执行异步 `context.promise`。
- Mock Client 服务端 runner 能跑通接口执行、测试集合执行、pre-script、after-script、变量替换和响应断言。
- P2 仍不要求旧插件生态可加载，但 `AfterMockHook` 扩展点存在且有 no-op 测试，确保 P3 插件兼容不会重写 mock pipeline。
