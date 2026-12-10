# beszel-pub

[Beszel](https://beszel.dev/) 的公开只读状态页，由 SvelteKit 静态前端与 Go 转发后端组成。后端负责 PocketBase 鉴权、快照缓存与增量 SSE 推送，前端直接消费 `/api/beszel/*`。

```text
browser → beszel-api (REST + SSE) → Beszel Hub (PocketBase)
```

- `frontend/`：SvelteKit + Svelte 5 + Tailwind CSS v4 静态前端
- `cmd/beszel-api/`：Go HTTP/SSE 服务入口（默认监听 `127.0.0.1:9110`）
- `internal/api/`：HTTP 路由与 SSE 处理
- `internal/beszel/`：Beszel 客户端、快照缓存、实时叠加与增量广播
- `deploy/`：部署示例（[deploy/README.md](deploy/README.md)）
- `docs/`：接口说明（[docs/README.md](docs/README.md)）

## 开发与构建

环境要求：Go 1.24+、Node.js、pnpm。先复制 `.env.example` 为 `.env` 并填入 Beszel 凭据：

```sh
cp .env.example .env
```

```sh
make install   # 安装前端依赖
make dev-go    # 启动 Go 后端（自动读取 .env）
make dev       # 启动前端开发服务器（/api 代理到 127.0.0.1:9110）
make build     # 构建前端静态产物与 bin/beszel-api
make test      # 运行 Go race 测试
make check     # prettier、svelte-check、gofmt、go vet
make ci        # check + test + build
```

## 安全与部署注意

- 建议在 Beszel 中创建只读账户给 `beszel-api` 使用，`.env` 权限设为 `600`。
- `beszel-api` 默认仅监听回环地址，对外请通过 Nginx / Caddy 反向代理，并对 `/api/beszel/events` 关闭缓冲（详见 [deploy/README.md](deploy/README.md)）。
