# API 说明

所有接口均为只读 `GET`，响应为 JSON（SSE 除外）。

| 路径 | 说明 |
| --- | --- |
| `GET /api/health` | 健康检查，返回 `{"status":"ok"}`（不检查上游状态） |
| `GET /api/beszel` | 全部节点的最新快照（带缓存与实时指标叠加） |
| `GET /api/beszel/events` | 公开 SSE 实时流（支持 gzip 压缩） |
| `GET /api/beszel/systems/{id}/stats` | 单节点历史系统指标 |
| `GET /api/beszel/systems/{id}/monitors/stats` | 单节点历史网络监控延迟与丢包 |

## 历史接口参数

- `type`：采样粒度，可选 `1m`（默认）、`10m`、`20m`、`120m`、`480m`
- `limit`：返回条数（`stats` 默认 `60`、上限 `500`；`monitors/stats` 默认 `240`、上限 `1000`）
- 两个历史接口共享最多 16 个并发上游查询；超限时返回 `503` 和 `Retry-After: 1`。相同参数的并发请求可复用查询结果。

## SSE 事件格式（`/api/beszel/events`）

- `event: snapshot`：全量快照，含 `version`、`generatedAt`、`nodes`（首次建连及每 5 分钟下发一次）
- `event: patch`：增量补丁，含 `baseVersion`、`version`、`upsert`、`removed`、`order`（默认 1s 轮询，可通过 `BESZEL_EVENT_INTERVAL` 调整，仅在变化时下发）
- `event: unavailable`：上游不可用时下发并断开连接
- `: heartbeat`：无变化时每 15 秒发送保活注释

## 环境变量

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `BESZEL_BASE_URL` | — | Beszel Hub 地址（非回环地址必须为 `https://`） |
| `BESZEL_EMAIL` | — | 登录邮箱 |
| `BESZEL_PASSWORD` | — | 登录密码 |
| `BESZEL_API_LISTEN` | `127.0.0.1:9110` | 监听地址 |
| `BESZEL_CORS_ORIGINS` | 空（不启用 CORS） | 允许访问 API 的完整前端来源，多个用逗号分隔，例如 `https://status.example.com`；不包含路径或末尾斜杠 |
| `BESZEL_EVENT_INTERVAL` | `1s` | SSE 增量推送间隔（Go 时长格式，范围 `200ms`–`60s`，如 `500ms`、`1s`） |
