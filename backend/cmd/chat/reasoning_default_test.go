package chat

import (
	"testing"

	"github.com/Bajahaw/ai-ui/cmd/providers"
)

func TestEffectiveReasoning(t *testing.T) {
	t.Setenv("FREE_AUTO_REASONING", "")
	cases := []struct {
		setting, model string
		stock          bool
		want           string
	}{
		{"disabled", "openrouter-ae88/free-auto", false, "none"},
		{"", "x/FREE-AUTO", false, "none"},
		{"none", "openrouter-ae88/free-auto", false, "none"},
		{"disabled", "openrouter-ae88/free-auto", true, "low"},
		{"none", "openrouter-ae88/free-auto", true, "low"},
		{"low", "openrouter-ae88/free-auto", false, "low"},
		{"high", "openrouter-ae88/free-auto", false, "low"},
		{"high", "openrouter-ae88/free-auto", true, "low"},
		{"disabled", "openai/gpt-5", true, "disabled"},
		{"high", "openai/gpt-5", false, "high"},
	}
	for _, c := range cases {
		if got := effectiveReasoning(c.setting, c.model, c.stock); got != c.want {
			t.Errorf("(%q,%q,%v) = %q, want %q", c.setting, c.model, c.stock, got, c.want)
		}
	}
	t.Setenv("FREE_AUTO_REASONING", "low")
	if got := effectiveReasoning("disabled", "a/free-auto", false); got != "low" {
		t.Errorf("env low default: got %q", got)
	}
}

func TestReasoningAfterTools(t *testing.T) {
	p := reasoningAfterTools(providers.RequestParams{Model: "a/free-auto", ReasoningEffort: "none"})
	if p.ReasoningEffort != "low" {
		t.Fatalf("free-auto none after tools: got %q", p.ReasoningEffort)
	}
	p = reasoningAfterTools(providers.RequestParams{Model: "a/free-auto", ReasoningEffort: ""})
	if p.ReasoningEffort != "low" {
		t.Fatalf("free-auto unset after tools: got %q", p.ReasoningEffort)
	}
	p = reasoningAfterTools(providers.RequestParams{Model: "openai/gpt-5", ReasoningEffort: "none"})
	if p.ReasoningEffort != "none" {
		t.Fatalf("other models untouched: got %q", p.ReasoningEffort)
	}
}

func TestLooksStockRelated(t *testing.T) {
	yes := []string{"茅台股价怎么样", "帮我看下600519", "腾讯 0700.HK 走势", "AAPL earnings", "$NVDA 怎么看", "今天大盘复盘", "这只ETF值得买吗", "sz000001"}
	no := []string{"今天成都天气怎么样", "帮我规划一下成都旅游行程", "写一首诗", "HYAKUICHI 101 手表质量如何", "1080p 显示器推荐"}
	for _, s := range yes {
		if !looksStockRelated(s) {
			t.Errorf("should be stock: %q", s)
		}
	}
	for _, s := range no {
		if looksStockRelated(s) {
			t.Errorf("should not be stock: %q", s)
		}
	}
}

func TestIsFreeModel(t *testing.T) {
	for _, m := range []string{"openrouter-ae88/free-auto", "or/meta-llama/llama-3.3-70b-instruct:free", "x/free-gemini"} {
		if !isFreeModel(m) {
			t.Errorf("should be free: %q", m)
		}
	}
	for _, m := range []string{"p/deepseek-v4-flash", "p/gpt-6-luna", "openai/gpt-5", "x/freedom-7b"} {
		if isFreeModel(m) {
			t.Errorf("should not be free: %q", m)
		}
	}
}
