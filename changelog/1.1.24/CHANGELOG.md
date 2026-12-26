# 1.1.24

## 更新内容

- 同步上游 [Sub2API v0.2.31](https://github.com/Wei-Shaw/sub2api/releases/tag/v0.2.31) 和 [v0.2.32](https://github.com/Wei-Shaw/sub2api/releases/tag/v0.2.32)。后台版本提示以 `v0.2.32` 为基准。
- 新增 Claude Opus 5.6、Sonnet 5.6 和 Gemini Nano Banana 3，支持 Gemini Interactions API 和分组 8K 图片定价。补齐 Kimi、智谱、MiniMax 的模型目录和兜底价格。
- 新增 Unix 进程级蓝绿热升级和重载。重载时，新进程就绪后接收新请求，旧进程等待已有请求和长连接结束。
- 支持自定义组合分组无可用账号时的错误响应，修复模型列表过滤、Codex 可选参数重试、账号连通性测试和用量分页显示问题。
- 修复额度查询或刷新意外触发重置卡兑换的问题。管理员主动刷新时，已确认被吊销的 OpenAI OAuth 凭据会触发账号停调。
- 更新前端依赖 `axios` 和 `es-toolkit`，修复本次生产依赖审计报告的两项高危问题。

## 升级说明

- Docker 部署可拉取 `ghcr.io/minusjoe/sub2api_gate:1.1.24` 后重建应用容器。首次启动会自动添加可选的 `groups.image_price_8k` 字段。
- Unix 默认启用 Supervisor。如需沿用单进程模式，可设置 `SUB2API_NO_SUPERVISOR=1`。
- 启用独立生图倍率后，按 token 计费的生图请求仅对图片 token 应用该倍率，文本和缓存使用分组基础倍率。使用 Kimi、智谱或 MiniMax 兜底计费的部署请核对新价格。
