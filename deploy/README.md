# 部署指南

静态前端产物 `frontend/build`与后端二进制 `bin/beszel-api` 均通过反向代理同源对外暴露。

## 1. 构建与配置

```sh
make build   # 生成 bin/beszel-api 与 frontend/build
```

将 `.env.example` 复制到运行目录并限制权限（`chmod 600 .env`）：

```ini
BESZEL_BASE_URL=https://beszel.example.com
BESZEL_EMAIL=viewer@example.com
BESZEL_PASSWORD=changeme
BESZEL_API_LISTEN=127.0.0.1:9110
```

## 2. systemd

`/etc/systemd/system/beszel-pub.service`：

```ini
[Unit]
Description=beszel-pub API
After=network-online.target
Wants=network-online.target

[Service]
User=beszel
Group=beszel
WorkingDirectory=/opt/beszel-pub
ExecStart=/opt/beszel-pub/bin/beszel-api -env /opt/beszel-pub/.env
Restart=on-failure
RestartSec=5
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadOnlyPaths=/opt/beszel-pub

[Install]
WantedBy=multi-user.target
```

```sh
systemctl enable --now beszel-pub
```

## 3. 反向代理

### Nginx

```nginx
server {
    listen 443 ssl http2;
    server_name status.example.com;

    root /opt/beszel-pub/frontend/build;
    index index.html;

    location / {
        try_files $uri $uri/ /index.html;
    }

    location /api/ {
        proxy_pass http://127.0.0.1:9110;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    location = /api/beszel/events {
        proxy_pass http://127.0.0.1:9110;
        proxy_http_version 1.1;
        proxy_set_header Connection '';
        proxy_set_header Host $host;
        proxy_buffering off;
        proxy_cache off;
        gzip off;
        proxy_read_timeout 1h;
        proxy_send_timeout 1h;
    }
}
```

### Caddy

```caddy
status.example.com {
    handle /api/* {
        reverse_proxy 127.0.0.1:9110 {
            flush_interval -1
            transport http {
                read_timeout 1h
                write_timeout 1h
            }
        }
    }
    handle {
        root * /opt/beszel-pub/frontend/build
        try_files {path} /index.html
        file_server
    }
}
```

## 注意事项

- SSE 路由 `/api/beszel/events` 必须关闭代理缓冲（Nginx `proxy_buffering off` / Caddy `flush_interval -1`），否则实时帧无法及时送达。
- 后端默认限制并发 SSE 订阅数为 `500`（超限返回 `503`），公网暴露建议在反代层额外配置限流。
- 历史指标接口可触发上游查询；后端最多并发执行 16 个不同的历史查询，超限返回 `503` 和 `Retry-After`。生产环境仍应针对 `/api/beszel/systems/*` 配置请求速率和并发限制，SSE 应单独限制连接数。
- 公开接口包括节点名称、系统版本、监控目标和端口等信息；部署前请确认 Beszel 账户可访问的所有节点和字段均适合公开。前端隐藏不等于 API 隐藏。

## GitHub Actions 单机部署

`.github/workflows/deploy.yml` 在推送 `main` / `master` 或手动触发时先检查、测试并构建，再通过 SSH 部署到一台机器。部署不会上传或覆盖服务器上的 `.env`：

- `DEPLOY_FRONTEND_DIR`：静态前端目录。旧的 `_app/immutable/` 文件保留，避免已打开的页面引用旧资源时出现 404；需按需维护磁盘空间。
- `DEPLOY_BIN_DIR/beszel-api`：后端程序。

注意，工作流会删除 `frontend/build/` 中不属于最新构建的非 immutable 文件；不要将服务器本地文件放在该目录。工作流不安装服务、反向代理或运行环境，也不会自动回滚。

在仓库 Settings → Secrets and variables → Actions 中配置：

| 类型 | 名称 | 内容 |
| --- | --- | --- |
| Secret | `DEPLOY_HOST` | GitHub runner 可以连接的服务器 IP 或域名。 |
| Secret | `DEPLOY_SSH_KEY` | 用于部署的 SSH 私钥。 |
| Secret | `DEPLOY_USER` | SSH 登录用户。 |
| Variable | `DEPLOY_FRONTEND_DIR` | 服务器上的前端目录绝对路径。 |
| Variable | `DEPLOY_BIN_DIR` | 服务器上的后端程序目录绝对路径。 |
| Variable | `DEPLOY_SERVICE` | 需要重启的 systemd 服务名，如 `beszel-pub.service`。 |
| Variable | `DEPLOY_SSH_PORT` | 可选，默认 `22`。 |
| Variable | `DEPLOY_GOARCH` | 可选，默认 `amd64`；若服务器为 ARM64，设置为 `arm64`。 |

首次部署前，创建部署目录并确保 SSH 用户可写；在部署目录下的 `.env` 配置 Beszel 凭据并设置 `chmod 600`。事先安装并启用服务，将本文 systemd 示例中的 `WorkingDirectory`、`ExecStart` 和 `ReadOnlyPaths` 改为实际部署目录，确保服务运行用户能读取 `.env`。还需配置反向代理从 `frontend/build/` 提供静态文件并转发 `/api/`。

工作流使用 `sudo -n systemctl restart <服务名>` 和 `sudo -n systemctl is-active --quiet <服务名>`；请通过最小权限 sudoers 规则允许 SSH 用户无密码执行这两项操作。配置完成后可手动运行 Deploy；若服务重启或状态检查失败，工作流会报错，但已发布的文件不会自动回滚。

SSH 与 `smokeping.uk` 一样使用 `StrictHostKeyChecking=accept-new`。GitHub 托管 runner 每次运行都是新环境，因此首次连接会自动信任主机密钥，不能防范首次连接时的中间人攻击。
