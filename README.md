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

## 环境要求

- Go 1.25.12；
- Docker，仅用于运行官方 MongoDB 8.0.26 镜像；
- MongoDB 8.0.26；
- `goctl` 仅在重新生成契约时需要，启动 Server 不需要安装。

MongoDB 官方目前警告 MongoDB 8.0 与 Linux 6.19 及以上内核不兼容。在官方
修复版本发布前，请使用 Linux 6.18 或更早的 Docker VM/宿主机内核；不要绕过
MongoDB 的启动保护。该限制同样适用于 Docker 镜像。

## Quick Start

在第一个终端启动固定摘要的官方 MongoDB 8.0.26 镜像：

```bash
docker run --name apimind-mongo -d \
  -p 127.0.0.1:27017:27017 \
  mongo@sha256:3ce3de7f40e914034b03b7dec654005ab54f7dc8306937e44ec6760d9e9409a1 \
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

> 发布阻塞：源码权利确认和独立法律审核尚未完成。

当前 `LICENSE-BUSL-1.1.template.md`、`LICENSING.md`、
`COMMERCIAL-LICENSE.md` 和 `CLA.md` 均为未生效审阅草案，不授予新的仓库级
权利。不得在法律审核完成前声称本仓库已经按 BUSL-1.1 发布。现有文件声明和
第三方条款继续有效。
