# API 版本与兼容政策

[English](API-VERSIONING.en.md)

## 当前契约

ApiMind Server 当前提供 YApi 兼容的 `/api/*` HTTP 路由。以下目录中的 `v1`
表示契约制品的主版本，不是 URL 前缀：

- `api/openapi/v1/openapi.yaml`：OpenAPI 3.0.3 快照；
- `api/mcp/v1/transport.yaml`：MCP HTTP transport；
- `api/mcp/v1/tools.json`：MCP 工具清单；
- `api/compatibility/v1/routes.yaml`：YApi HTTP 兼容路由清单。

本仓库当前没有 `/api/v1/*`、`/internal/*` 或 `/admin/internal/*` 接口分层。

## 兼容变更

在同一契约主版本内，优先采用不会破坏现有客户端的变更，例如新增可选字段、
新增接口或扩展枚举处理。客户端应能忽略未知响应字段。

删除或改名字段、改变字段含义、收紧既有输入、改变认证方式、修改状态码语义，
或删除已有接口，均视为潜在破坏性变更。

## 弃用与破坏性变更

潜在破坏性变更必须先在契约和迁移说明中标记弃用，并提供替代方式。真正的
破坏性变更需要新的契约主版本，不能静默覆盖当前 `v1` 制品。

本次发布不承诺固定弃用周期或长期支持期限。正式时限需要在发布节奏和支持政策
确定后另行公布。

## 后续项目

OpenAPI 3.1/3.2、SDK 自动生成、Arazzo 导入导出，以及公共、内部和管理 API
分层，都需要独立设计、实现、迁移说明和兼容性测试。它们不是当前能力，也不因
本政策存在而获得发布时间承诺。
