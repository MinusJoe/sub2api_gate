# 1.1.23

## 更新内容

- 同步上游 [Sub2API v0.2.30](https://github.com/Wei-Shaw/sub2api/releases/tag/v0.2.30)，新增 OpenAI OAuth `video_read` 工具桥接与 `/v1/files` 内存暂存接口（默认关闭），并同步 GPT-6.2/6.3 Codex 提示词缓存优化、模型目录能力元数据与客户端版本基线 0.177.3。
- 组合分组 API Key 导入 CC Switch 时支持选择 Claude Code、Codex（HTTP）或 Gemini CLI 配置。
- 修复 Anthropic 非流式请求在客户端断开后上游已扣费而网关漏记账的问题，可通过 `gateway.non_stream_client_disconnect_timeout` 调整等待上限。
- 修复 OpenAI WebSocket 首轮连接断开、旧调度路径覆盖 HTTP 粘性会话绑定、多轮原生压缩用量标签与空闲超时等稳定性问题。
- 修复 Anthropic Vertex 服务账号 `count_tokens` 误发上游、Claude Code 压缩提示缓存 TTL、Anthropic 服务端内置工具被透传为客户端函数，以及智谱 GLM/Kimi 429 限流识别等问题。
- 保留本分支的分组强制 service tier / 独立免费 Ultra Fast 计费、Kimi Code 设备 OAuth、BPS 绑定与 TLS 指纹等定制；在途预留与按轮计费沿用本分支的强制层级契约。
- 对齐官方 Codex CLI 0.170.0 出站指纹：WebSocket 建连独立使用实测匹配的 TLS 模板并逐连接随机化扩展顺序，HTTPS 继续使用原 Rustls 模板；账号绑定/随机模板仍优先。
- 对齐官方 Codex CLI 请求形态：统一 `session-id`/`thread-id`/`x-client-request-id`/`x-codex-window-id`/`x-codex-turn-metadata` 与请求体 `client_metadata` 的账号级会话身份；官方形态请求不再附加旧版 `session_id`/`conversation_id` 头，也不在首条指令位于 `input` 时重复生成顶层 `instructions`。

## 升级说明

- 拉取 `ghcr.io/minusjoe/sub2api_gate:1.1.23` 后重建应用容器，沿用现有配置和数据卷。
- `video_read` 桥接为可选能力，默认关闭；启用需配置全局开关并在账号或渠道打开，多副本部署需按 `Authorization` 保持会话亲和。
