package chat

import (
	"os"
	"strings"
)

// 按模型调整推理强度。
//
// free-auto 只允许 none 或 low，默认 none：
//   - 关闭 / 未设置 / none → none（可用环境变量 FREE_AUTO_REASONING=low 把默认改成 low）
//   - minimal / low / medium / high … → low（封顶）
//
// 其他模型按用户设置原样使用。
func effectiveReasoning(setting, model string) string {
	s := strings.ToLower(strings.TrimSpace(setting))
	if !isFreeAutoModel(model) {
		return s
	}
	switch s {
	case "", "disabled", "none":
		if v := strings.ToLower(strings.TrimSpace(os.Getenv("FREE_AUTO_REASONING"))); v == "low" && s != "none" {
			return "low"
		}
		return "none"
	default:
		return "low"
	}
}

// model 形如 "provider/free-auto"
func isFreeAutoModel(model string) bool {
	m := strings.ToLower(strings.TrimSpace(model))
	if i := strings.LastIndex(m, "/"); i >= 0 {
		m = m[i+1:]
	}
	return m == "free-auto"
}
