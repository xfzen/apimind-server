# ApiMind Server 安全依赖修复设计

日期：2026-07-22

## 目标

消除 `apimind-server` 当前文件系统与运行镜像扫描中的全部 HIGH 和 CRITICAL 漏洞，同时保持现有 HTTP/MCP API、MongoDB 数据模型、配置格式和部署拓扑不变。

验收标准：

- Trivy Server 文件系统扫描结果为 `0 HIGH / 0 CRITICAL`。
- 使用修复后宿主机工具链编译的 Server 二进制所生成的运行镜像为 `0 HIGH / 0 CRITICAL`。
- Server 全量单元测试、`go vet`、契约生成一致性检查、MongoDB 兼容冒烟和容器冒烟全部通过。
- Dockerfile 继续只复制宿主机预构建的 Linux 二进制，不在 Docker 中下载依赖、测试或编译。

## 根因

当前文件系统扫描中的 `17 HIGH / 1 CRITICAL` 来自以下过旧 Go 模块：

- `go.opentelemetry.io/otel/sdk v1.24.0`
- `golang.org/x/crypto v0.41.0`
- `golang.org/x/net v0.43.0`
- `google.golang.org/grpc v1.65.0`

当前运行镜像还包含由 Go `1.25.5` 编译进二进制的标准库漏洞。distroless Debian 12 nonroot 运行层自身没有 HIGH 或 CRITICAL 漏洞，因此不更换运行镜像架构。

上层依赖的最新兼容版本仍没有带入全部安全版本：go-zero `v1.10.2` 依赖的 OTel、gRPC、`x/net` 和 `x/crypto` 均低于当前扫描器要求；MongoDB Driver v1 和 v2 的最新版也都没有带入足够新的 `x/crypto`。所以仅升级上层依赖无法完成清零，必须额外声明安全下限。

## 依赖方案

先升级仍保持现有 API 兼容的直接依赖：

| 模块 | 当前版本 | 目标版本 | 说明 |
| --- | --- | --- | --- |
| `github.com/zeromicro/go-zero` | `v1.9.2` | `v1.10.2` | 当前稳定版，保留 go-zero 架构 |
| `go.mongodb.org/mongo-driver` | `v1.16.0` | `v1.17.9` | v1 最新版，避免无安全收益的 v2 API 迁移 |
| `github.com/modelcontextprotocol/go-sdk` | `v1.6.0` | `v1.6.1` | 当前稳定修订版 |
| `github.com/go-resty/resty/v2` | `v2.17.2` | `v2.17.2` | 已是当前 v2 最新版 |

再显式设置扫描器要求的安全版本：

| 模块组 | 目标版本 |
| --- | --- |
| OpenTelemetry v1 同族模块 | `v1.44.0`，保持同族版本一致 |
| `golang.org/x/crypto` | 至少 `v0.52.0` |
| `golang.org/x/net` | 至少 `v0.55.0` |
| `google.golang.org/grpc` | 至少 `v1.82.1` |

Go 模块声明提升到 `go 1.25.12`。CI 的 `actions/setup-go` 继续读取 `go.mod`，从而选择安全补丁工具链；本地验证也必须实际使用 Go `1.25.12` 编译最终 Linux 二进制，不能仅修改声明后继续使用 Go `1.25.5` 构建。

依赖解析后运行 `go mod tidy`，仅保留实际构建图需要的模块。若模块求解器要求同族或协议模块同步升级，只接受为保持构建图一致所必需的调整，不顺带升级无关业务依赖。

## 兼容与边界

- 保留 MongoDB，不迁移 PostgreSQL；PostgreSQL 仍是规划目标。
- 不迁移到 MongoDB Driver v2，因为 v2 仍不能单独解决 `x/crypto` 漏洞，并会扩大 API 改造面。
- 不修改 ApiMind/YApi API 合约、路由、响应结构、认证语义或存储字段。
- 不修改 Web、Skills 或 PC App 源码。
- 不在 Docker 中编译；Dockerfile 保持 runtime-only。
- 不添加漏洞忽略、风险接受或扫描豁免。

## 回归门禁

新增 Server 自有的安全基线测试，至少验证：

1. `go.mod` 要求 Go `1.25.12` 或更高的同系列安全版本。
2. 最终模块构建图中的 OTel SDK、`x/crypto`、`x/net` 和 gRPC 不低于本设计的安全下限。
3. 宿主机生成的 Linux 二进制由 Go `1.25.12` 编译。

测试驱动顺序为：先加入基线测试并确认它在旧依赖上失败，再升级依赖使其通过。随后运行 Server 全量验证和容器冒烟。最终使用既有固定 Trivy `0.70.0` 与同一数据库重新生成文件系统和镜像报告；只有两类报告都达到 `0 HIGH / 0 CRITICAL` 才算完成。

## 交付

Server 仓库提交依赖、测试与必要文档变更；父集成仓库只更新 `server` gitlink 和安全结果摘要。未经用户另行要求，不推送、不合并、不创建 Tag、Release 或镜像。
