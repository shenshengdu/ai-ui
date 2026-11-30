package chat

import (
	"os"
	"strings"
)

// 按模型给推理强度一个默认值：只在用户没选（设置为空或「关闭 disabled」）时生效，
// 用户在设置里明确选了 none/low/medium/high 就按用户的来。
//
// free-auto 默认 low：自动挑免费模型，不限思考时会想很久。
// 可用环境变量 FREE_AUTO_REASONING 覆盖（例如 none、medium；填 disabled 表示不设默认）。
func effectiveReasoning(setting, model string) string {
	s := strings.TrimSpace(setting)
	if s != "" && s != "disabled" {
		return s
	}
	if isFreeAutoModel(model) {
		if v := strings.TrimSpace(os.Getenv("FREE_AUTO_REASONING")); v != "" {
			return v
		}
		return "low"
	}
	return s
}

// model 形如 "provider/free-auto"
func isFreeAutoModel(model string) bool {
	m := strings.ToLower(strings.TrimSpace(model))
	if i := strings.LastIndex(m, "/"); i >= 0 {
		m = m[i+1:]
	}
	return m == "free-auto"
}
