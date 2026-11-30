

# AI UI

Lightweight AI chat interface built with React and Golang.

> [!WARNING]
> This may not be the most secure app in the world!, please use locally or in your own secure environment!

>[!NOTE]
> If you find any security issues please report. See [SECURITY.md](SECURITY.md).


<img width="2879" height="1482" alt="image (1)" src="https://github.com/user-attachments/assets/c1b0fa60-8144-43ea-a7be-5b2c358ae9da" />


## Features

- Conversations, history, edits, and branching
- Multi-provider AI support (OpenAI compatible ones)
- Sign in with ChatGPT — connect your ChatGPT account as a provider
- Multi-user support.
- Tools/MCP integration
- Agentic document retrieval.
- Advanced chat features.
- Dark/light themes
- Blazing fast UI.
- Minimal resource usage (~30MB)

Unlike OpenWebUI and similar heavy solutions, this is designed to be simple and fast.

## Usage

```bash
docker run -d -p 8080:8080 --name ai-ui ghcr.io/bajahaw/ai-ui:latest
```

Access at `http://localhost:8080`

For persistent storage you need to bind `/app/data` to your file system


## 部署（本项目实例）

- **前端**：推送到 `main` 后 Vercel 自动部署；`/api` 由 Vercel 转发到 `https://api.ssd-ai.com`。
- **后端（线上）**：Oracle **ARM** 机器 `instance-20261031-1404`（aarch64，Tailscale `100.83.20.37`），
  systemd 服务 `ssd-ai-ui-backend`，代码在 `/opt/ssd-ai/ai-ui`。SearXNG 也在这台（`127.0.0.1:8888`，nginx 缓存 `127.0.0.1:8891`）。
- 旧的 AMD 机器 `instance-20260523-1707` 已停用，**不要在那里部署**。

在线上机器上用普通用户（不要加 `sudo`）运行：

```bash
/opt/ssd-ai/ai-ui/scripts/deploy-backend.sh
```

脚本会先检查主机名和架构，不是线上机器就停止；然后拉代码、备份旧程序、编译、测试、重启，
最后发一个请求到 `api.ssd-ai.com` 确认线上流量确实进的是这台。

## License
MIT
