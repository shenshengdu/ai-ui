package chat

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Bajahaw/ai-ui/cmd/providers"
	"github.com/Bajahaw/ai-ui/cmd/tools"
)

// 本机 CPU 小模型（providers.IsLiteModel，名单见 LITE_MODELS）的请求精简：
// 完整请求带着平台说明、技能列表和 33 个工具定义，一万多 token，3 核 CPU 上
// 光读输入就要好几分钟。轻量模型只发：简短系统提示 + 最近几条纯文本对话，
// 只挂 LITE_TOOLS 里的工具（默认只有 web_search），关闭思考（Qwen3 的 /no_think）。

const liteSystemPrompt = "You are a helpful assistant. Reply concisely in the user's language."

const liteSearchHint = "For current or real-time information (news, weather, prices, recent events), call web_search first, " +
	"then answer from the results and list the source links at the end. Otherwise answer directly without tools."

// liteMaxMessages：带上的最近对话条数（环境变量 LITE_MAX_MESSAGES，默认 6）。
func liteMaxMessages() int {
	if n, err := strconv.Atoi(strings.TrimSpace(os.Getenv("LITE_MAX_MESSAGES"))); err == nil && n > 0 {
		return n
	}
	return 6
}

// liteToolOutputChars：每条工具结果最多带给轻量模型的字符数（LITE_TOOL_OUTPUT_CHARS，默认 3000）。
func liteToolOutputChars() int {
	if n, err := strconv.Atoi(strings.TrimSpace(os.Getenv("LITE_TOOL_OUTPUT_CHARS"))); err == nil && n > 0 {
		return n
	}
	return 3000
}

// liteToolNames：轻量模型可用的工具（LITE_TOOLS，逗号分隔，默认 web_search；设为空则不带工具）。
func liteToolNames() map[string]bool {
	v, ok := os.LookupEnv("LITE_TOOLS")
	if !ok {
		v = "web_search"
	}
	out := map[string]bool{}
	for _, s := range strings.Split(v, ",") {
		if s = strings.TrimSpace(s); s != "" {
			out[s] = true
		}
	}
	return out
}

func liteTools(available []*tools.Tool) []*tools.Tool {
	allow := liteToolNames()
	var out []*tools.Tool
	for _, t := range available {
		if t != nil && allow[t.Name] {
			out = append(out, t)
		}
	}
	return out
}

// liteTimeNote：小模型不会自己换算时区，直接给出北京、东京和 UTC 时间。
func liteTimeNote(now time.Time) string {
	f := "2006-01-02 15:04"
	return "(Current time: Beijing " + now.In(time.FixedZone("UTC+8", 8*3600)).Format(f) + " UTC+8 / Tokyo " +
		now.In(time.FixedZone("UTC+9", 9*3600)).Format(f) + " UTC+9 / UTC " + now.UTC().Format(f) +
		". Use this for any question about the current time or date.)"
}

// applyLiteModel 只处理轻量模型；available 是用户当前启用的工具。
func applyLiteModel(p providers.RequestParams, available []*tools.Tool) providers.RequestParams {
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
	// 当前时间加在最后一条用户消息末尾（只改发给模型的副本），而不是系统提示里：
	// 系统提示和历史保持不变，Ollama 才能复用已读过的前缀，CPU 上不用每次重读。
	if n := len(hist); n > 0 && hist[n-1].Role == "user" {
		hist[n-1].Content += "\n\n" + liteTimeNote(time.Now())
	}
	lt := liteTools(available)
	sys := "Current date: " + time.Now().Format("2006-01-02") + "\n" + liteSystemPrompt
	for _, t := range lt {
		if t.Name == "web_search" {
			sys += "\n" + liteSearchHint
		}
	}
	sys += "\n/no_think"
	p.Messages = append([]providers.SimpleMessage{{Role: "system", Content: sys}}, hist...)
	p.Tools = nil
	if len(lt) > 0 {
		p.Tools = toOpenAITools(lt)
	}
	p.ReasoningEffort = providers.ReasoningEffort("none")
	return p
}

// liteTrimToolOutputs 在工具调用后、再次请求轻量模型前截短工具结果，免得 CPU 读太久。
// 只改本次请求的副本，不影响已保存的工具结果。
func liteTrimToolOutputs(p providers.RequestParams) providers.RequestParams {
	if !providers.IsLiteModel(p.Model) {
		return p
	}
	limit := liteToolOutputChars()
	msgs := make([]providers.SimpleMessage, len(p.Messages))
	copy(msgs, p.Messages)
	for i, m := range msgs {
		if m.Role != "tool" {
			continue
		}
		if r := []rune(m.ToolCall.Output); len(r) > limit {
			msgs[i].ToolCall.Output = string(r[:limit]) + "\n…(truncated)"
		}
	}
	p.Messages = msgs
	return p
}
