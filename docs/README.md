# ApiMind Server 文档

[English](README.en.md) · [返回项目](../README.md)

## Quick Start 与配置

- [中文 README 与 Quick Start](../README.md)
- [安全本地配置](../etc/apimind.local.yaml)
- [环境变量配置实现](../config/load.go)
- [本地开发与验证](../CONTRIBUTING.md)

## API 与契约

- [API 版本与兼容政策](../API-VERSIONING.md)
- [go-zero API 契约源](apimind.api)
- [分组 API 源文件](apis/)
- [OpenAPI 3.0.3 快照](../api/openapi/v1/openapi.yaml)
- [YApi HTTP 兼容路由](../api/compatibility/v1/routes.yaml)
- [MCP transport](../api/mcp/v1/transport.yaml)
- [MCP tools](../api/mcp/v1/tools.json)

## 当前开发与验证

- [安全政策](../SECURITY.md)
- [贡献与验证](../CONTRIBUTING.md)
- [完整性检查脚本](../scripts/verify.sh)
- [YApi API 完整性矩阵](audits/yapi-api-completeness-matrix.md)
- [YApi 插件盘点](audits/yapi-plugin-inventory.md)

## 来源与许可

- [当前文件快照迁移说明](../MIGRATION.md)
- [来源说明](../PROVENANCE.md)
- [许可证状态](../LICENSING.md)
- [商业许可草案](../COMMERCIAL-LICENSE.md)
- [贡献者协议草案](../CLA.md)
- [第三方声明](../THIRD_PARTY_NOTICES.md)

以上法律文件目前均受 README 中的发布阻塞说明约束。

## 历史与证据

`designs/`、`history/` 和 `test-reports/` 保存按日期记录的设计、计划和测试证据。
它们说明当时的实现状态，不替代当前 README、契约和运行配置。
