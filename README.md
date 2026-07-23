# ApiMind Server

[English](README.en.md)

## 项目介绍

ApiMind Server 是 ApiMind 的 Headless、API-first Runtime Core。它以独立 Go
服务提供 YApi 兼容 HTTP API、HTTP Mock、测试集合执行以及 MCP HTTP 工具，
供 Web、Skills、自动化程序和第三方客户端通过公开契约接入。

当前唯一实现的持久化后端是 MongoDB。PostgreSQL，以及 TCP、WebSocket、
MQTT、gRPC、通用 Proxy、Scenario、E2E、Replay 和 External Handler，均为
Roadmap 方向，不是当前运行能力。

## 当前能力

- YApi 兼容的项目、接口、文档和集合 HTTP API；
- HTTP Mock 与集合执行链路；
- MCP HTTP transport 与版本化工具清单；
- OpenAPI 3.0.3 契约快照；
- MongoDB 持久化。

当前 HTTP 兼容路由位于 `/api/*`。`api/openapi/v1/` 和 `api/mcp/v1/` 中的
`v1` 表示契约制品版本，不代表已经实现 `/api/v1/*` 路由。详见
[API 版本与兼容政策](API-VERSIONING.md)。

## YApi 兼容性

ApiMind Server 不是 YApi Node.js 后端的移植版本，而是独立实现的 Go 服务。
它面向 YApi Web 使用的主要协议和数据模型提供兼容层，使 ApiMind Web、现有
YApi 风格客户端及数据能够逐步迁移到 ApiMind。

| 兼容层面 | 当前方式 |
| --- | --- |
| HTTP 路由 | 保留主要 `/api/*` 与 `/mock/*` 路径、HTTP 方法、参数和响应约定 |
| 响应结构 | 保留 `errcode`、`errmsg`、`data`；Mock 成功响应直接返回 Mock 内容 |
| 登录会话 | 保留 `_yapi_token` 与 `_yapi_uid` Cookie，以及相关密码和会话约定 |
| MongoDB 数据 | 沿用主要集合、BSON 字段、数字 ID、索引和 `identitycounters` |
| Web 与 Mock | 支持当前 ApiMind Web 使用的主要业务链路，以及主要 MockJS 和 JSON Schema 使用方式 |

“YApi 兼容”不表示覆盖所有历史接口、任意 Node.js 第三方插件或全部部署配置，
也不承诺任何 YApi 实例都可以无迁移替换。当前实际支持范围以
[兼容路由清单](api/compatibility/v1/routes.yaml)、
[API 版本与兼容政策](API-VERSIONING.md)和
[YApi API 完整性矩阵](docs/audits/yapi-api-completeness-matrix.md)为准。

## 环境要求

- Go 1.25.12；
- Docker，仅用于运行官方 MongoDB 7.0.37 镜像；
- MongoDB 7.0.37；
- `goctl` 仅在重新生成契约时需要，启动 Server 不需要安装。

## Quick Start

在第一个终端启动固定摘要的官方 MongoDB 7.0.37 镜像：

```bash
docker run --name apimind-mongo -d \
  -p 127.0.0.1:27017:27017 \
  mongo@sha256:340c1c56fb10e95cf79ff547f8664b96bc6ead9909bc355238cbf865a9695a6f \
  --bind_ip_all
```

在第二个终端从源码启动 Server：

```bash
go run ./api -f etc/apimind.local.yaml
```

验证服务：

```bash
curl http://127.0.0.1:8888/api/ping
```

本地配置仅监听 `127.0.0.1:8888`，允许注册，关闭 MCP，且不包含默认账号或密码。

### 首次登录与默认用户

独立运行 Server 时没有内置的通用默认账号或密码。上述源码 Quick Start 使用
[`etc/apimind.local.yaml`](etc/apimind.local.yaml)，请从 Web 注册第一个账号。

如果部署流程需要预置账号，可通过环境变量显式启用：

```bash
export APIMIND_DEFAULT_USER_ENABLED=true
export APIMIND_DEFAULT_USERNAME=admin@example.com
export APIMIND_DEFAULT_PASSWORD='<set-a-strong-password>'
```

启用后用户名和密码均为必填项。不要把真实密码写入配置文件或提交到仓库。统一
`xfzen/apimind` 仓库的 Compose Quick Start 会从根目录 `.env` 读取这三个配置，
其本地示例值见该仓库的 `.env.example`。

## 配置

- 本地源码 Quick Start：[`etc/apimind.local.yaml`](etc/apimind.local.yaml)
- 通用示例：[`etc/apimind.yaml`](etc/apimind.yaml)
- 容器运行配置：[`etc/apimind.docker.yaml`](etc/apimind.docker.yaml)
- 环境变量覆盖规则：[`config/load.go`](config/load.go)

生产模式下启用 MCP 时必须配置 bearer-token 认证。不要把 MongoDB、MCP 或默认
用户凭据提交到仓库。

## 文档列表

- [文档索引](docs/README.md)
- [API 版本与兼容政策](API-VERSIONING.md)
- [go-zero API 契约源](docs/apimind.api)
- [OpenAPI 3.0.3 快照](api/openapi/v1/openapi.yaml)
- [MCP transport](api/mcp/v1/transport.yaml)
- [MCP tools](api/mcp/v1/tools.json)
- [安全政策](SECURITY.md)
- [来源说明](PROVENANCE.md)
- [许可证状态](LICENSING.md)

## 开发与验证

```bash
make generate
make test
make build
make verify
```

`make build` 和 Go 测试均在宿主机执行。Dockerfile 只打包宿主机预编译的
`dist/apimind-server`，不会在 Docker 中下载依赖、运行测试或编译。

## 安全

请通过仓库的 GitHub Security Advisories 私下报告漏洞，不要在公开 Issue 中
提交凭据、利用细节、客户数据或生产地址。详见 [SECURITY.md](SECURITY.md)。

## 许可证

ApiMind Server 0.1.0 采用
[Business Source License 1.1](LICENSE)，并提供商业授权。BUSL-1.1 是源码
可用许可证，不是 OSI 定义的开源许可证。

个人、学习、研究、评估、开发和测试用途，以及个人非商业自托管生产使用，可
按 BUSL 免费使用。组织生产、客户交付、托管服务、SaaS、OEM、嵌入和白标
使用需要商业授权。完整边界、Apache-2.0 契约例外和第三方条款见
[LICENSING.md](LICENSING.md)。
