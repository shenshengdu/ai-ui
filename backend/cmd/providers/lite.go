package providers

import (
	"os"
	"strings"
	"time"

	"github.com/Bajahaw/ai-ui/cmd/utils"
)

// 轻量模型：跑在本机 CPU 上的小模型（例如 Ollama 的 Qwen3-8B）。
// 名单来自环境变量 LITE_MODELS（逗号分隔的模型名，不含服务商前缀，忽略大小写），
// 默认 "qwen3-8b-ssd"。
//
// 轻量模型的请求由 chat 包精简（不带工具、短提示词、关闭思考）；这里让它们
// 不受免费网关的“太慢就中断”保护和自动重试影响——CPU 上首字本来就慢，
// 重试只会让用户等更久，而 LiteLLM 的备用模型会换成别的模型来回答。

func liteModelNames() []string {
	v, ok := os.LookupEnv("LITE_MODELS")
	if !ok {
		v = "qwen3-8b-ssd"
	}
	var out []string
	for _, s := range strings.Split(v, ",") {
		if s = strings.ToLower(strings.TrimSpace(s)); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// IsLiteModel 接受带服务商前缀（provider-1343/qwen3-8b-ssd）或不带前缀的模型名。
func IsLiteModel(model string) bool {
	name := model
	if _, n := utils.ExtractProviderID(model); n != "" {
		name = n
	}
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return false
	}
	for _, m := range liteModelNames() {
		if name == m {
			return true
		}
	}
	return false
}

// liteIdleTimeout：轻量模型允许的最长无数据时间。
const liteIdleTimeout = 5 * time.Minute
