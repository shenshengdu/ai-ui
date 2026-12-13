#!/usr/bin/env bash
# 后端部署脚本：只在线上机器上运行。
#
# 线上机器：Oracle ARM，主机名 instance-20261031-1404（aarch64），
#           Tailscale IP 100.83.20.37；api.ssd-ai.com 的后端就在这台。
# 旧的 AMD 机器（instance-20260523-1707）已停用，不要在那里部署。
#
# 用法：在线上机器上运行
#   /opt/ssd-ai/ai-ui/scripts/deploy-backend.sh
#
# 做的事：检查机器 → git pull → 备份旧程序 → 编译 → 跑测试 → 重启 → 确认线上流量进的是本机。
set -euo pipefail

EXPECTED_HOST="${DEPLOY_EXPECTED_HOST:-instance-20261031-1404}"
EXPECTED_ARCH="aarch64"
REPO="/opt/ssd-ai/ai-ui"
SERVICE="ssd-ai-ui-backend"
BIN="ssd-ai-ui-backend"
PUBLIC_API="https://api.ssd-ai.com"

red()   { printf '\033[31m%s\033[0m\n' "$*"; }
green() { printf '\033[32m%s\033[0m\n' "$*"; }
step()  { printf '\n\033[1m== %s\033[0m\n' "$*"; }

step "检查是不是线上机器"
host="$(hostname)"; arch="$(uname -m)"
echo "主机名: $host  架构: $arch"
if [[ "$host" != "$EXPECTED_HOST" || "$arch" != "$EXPECTED_ARCH" ]]; then
  red "这不是线上机器（应为 $EXPECTED_HOST / $EXPECTED_ARCH），已停止。"
  red "线上后端在 Oracle ARM 机器上；换了机器请设置 DEPLOY_EXPECTED_HOST 并更新本脚本。"
  exit 1
fi
if [[ "$(id -u)" == "0" ]]; then
  red "请用普通用户（ubuntu）运行，不要加 sudo：用 root 跑 git 会把 .git 的权限弄乱。"
  exit 1
fi

cd "$REPO"

step "检查 git 权限和本地改动"
if find .git -not -user "$(id -un)" -print -quit | grep -q .; then
  red ".git 里有不属于 $(id -un) 的文件，先运行：sudo chown -R $(id -un):$(id -un) $REPO/.git"
  exit 1
fi
if [[ -n "$(git status --porcelain --untracked-files=no)" ]]; then
  red "有未提交的本地改动，先处理（git status 查看）再部署："
  git status --short --untracked-files=no
  exit 1
fi

step "拉取最新代码"
before="$(git rev-parse --short HEAD)"
git pull --ff-only
after="$(git rev-parse --short HEAD)"
git log --oneline -1
[[ "$before" == "$after" ]] && echo "（代码没有变化，仍会重新编译并重启）"

step "备份旧程序并编译"
cd backend
if [[ -f "$BIN" ]]; then
  cp "$BIN" "$BIN.bak-$(date +%Y%m%d-%H%M%S)"
  # 只保留最近 5 个备份
  ls -1t "$BIN".bak-* 2>/dev/null | tail -n +6 | xargs -r rm -f
fi
CGO_ENABLED=1 go build -o "$BIN" ./cmd
green "编译完成"

step "运行聊天模块测试"
go test ./cmd/chat/ && go test ./cmd/providers/ -run 'Slow|Lite'

step "重启服务"
sudo systemctl restart "$SERVICE"
sleep 3
if [[ "$(systemctl is-active "$SERVICE")" != "active" ]]; then
  red "服务没有正常启动，最近的日志："
  journalctl -u "$SERVICE" -n 30 --no-pager
  red "回退：cp \$(ls -1t $BIN.bak-* | head -1) $BIN && sudo systemctl restart $SERVICE"
  exit 1
fi
green "服务运行中"

step "确认线上流量进的是本机"
marker="where-am-i-$host-$(date +%s)"
curl -s -o /dev/null "$PUBLIC_API/api/$marker" || true
sleep 2
if journalctl -u "$SERVICE" --since "1 min ago" --no-pager | grep -q "$marker"; then
  green "确认：$PUBLIC_API 的请求进的是这台机器"
else
  red "警告：$PUBLIC_API 的请求没有进到这台机器！线上可能指向别的服务器，请检查 Cloudflare / DNS。"
  exit 1
fi
curl -s "$PUBLIC_API/api/version"; echo
green "部署完成：$after"
