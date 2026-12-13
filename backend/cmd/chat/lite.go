package chat

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Bajahaw/ai-ui/cmd/providers"
)

// 本机 CPU 小模型（providers.IsLiteModel，名单见 LITE_MODELS）的请求精简：
// 完整请求带着平台说明、技能列表和 33 个工具定义，一万多 token，3 核 CPU 上
// 光读输入就要好几分钟。轻量模型只发：简短系统提示 + 最近几条纯文本对话，
// 不带工具，关闭思考（Qwen3 的 /no_think）。

const liteSystemPrompt = "You are a helpful assistant. Reply concisely in the user's language."

// liteMaxMessages：带上的最近对话条数（环境变量 LITE_MAX_MESSAGES，默认 6）。
func liteMaxMessages() int {
	if n, err := strconv.Atoi(strings.TrimSpace(os.Getenv("LITE_MAX_MESSAGES"))); err == nil && n > 0 {
		return n
	}
	return 6
}

func applyLiteModel(p providers.RequestParams) providers.RequestParams {
	if !providers.IsLiteModel(p.Model) {
		return p
	}
	var hist []providers.SimpleMessage
	for _, m := range p.Messages {
		if m.Role != "user" && m.Role != "assistant" {
			continue // system / tool
		}
		if m.ToolCall.Name != "" || strings.TrimSpace(m.Content) == "" {
			continue // 工具调用记录、空消息
		}
		hist = append(hist, providers.SimpleMessage{Role: m.Role, Content: m.Content})
	}
	if n := liteMaxMessages(); len(hist) > n {
		hist = hist[len(hist)-n:]
	}
	for len(hist) > 0 && hist[0].Role != "user" {
		hist = hist[1:]
	}
	sys := "Current date: " + time.Now().Format("2006-01-02") + "\n" + liteSystemPrompt + "\n/no_think"
	p.Messages = append([]providers.SimpleMessage{{Role: "system", Content: sys}}, hist...)
	p.Tools = nil
	p.ReasoningEffort = providers.ReasoningEffort("none")
	return p
}
