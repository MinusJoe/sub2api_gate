# 1.1.21

## 更新内容

- 同步上游 [Sub2API v0.2.28](https://github.com/Wei-Shaw/sub2api/releases/tag/v0.2.28)。Composite 分组支持跨平台账号池，网关新增 Ollama Cloud 账号及用量支持。
- 接入可选的 Codex zstd 请求压缩、按上游主机配置的 gzip 压缩和 WebSocket 回退改进。
- 后台上游更新提示的基准更新为 `v0.2.28`。保留账号 TLS 三档设置及费用详情中的实际 TLS 状态。
- 兼容已有的 OpenAI BPS 渠道监控与模板记录。

## 升级说明

- 拉取 `ghcr.io/minusjoe/sub2api_gate:1.1.21` 后重建应用容器，沿用现有配置和数据卷。
- Simple 模式沿用上游的默认共享账号池行为。需要按分组隔离时，设置 `SIMPLE_MODE_GROUP_ISOLATION=true`。
