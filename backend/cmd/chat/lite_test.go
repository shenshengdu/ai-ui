package chat

import (
	"strings"
	"testing"
	"time"

	"github.com/Bajahaw/ai-ui/cmd/providers"
	"github.com/Bajahaw/ai-ui/cmd/tools"
)

var liteTestTools = []*tools.Tool{
	{Name: "http_request", InputSchema: `{"type":"object"}`},
	{Name: "web_search", InputSchema: `{"type":"object","properties":{"query":{"type":"string"}},"required":["query"]}`},
	{Name: "finance_quote", InputSchema: `{"type":"object"}`},
}

func TestApplyLiteModel(t *testing.T) {
	t.Setenv("LITE_MODELS", "qwen3-8b-ssd")
	t.Setenv("LITE_MAX_MESSAGES", "3")
	msgs := []providers.SimpleMessage{
		{Role: "system", Content: strings.Repeat("长系统提示", 1000)},
		{Role: "user", Content: "q1"},
		{Role: "assistant", Content: "a1"},
		{Role: "user", Content: "q2"},
		{Role: "assistant", ToolCall: providers.ToolCall{Name: "web_search"}},
		{Role: "tool", Content: "search output"},
		{Role: "assistant", Content: "a2", Reasoning: "think"},
		{Role: "user", Content: "你好"},
	}
	p := applyLiteModel(providers.RequestParams{Model: "provider-1343/qwen3-8b-ssd", Messages: msgs, ReasoningEffort: "medium"}, liteTestTools)
	if len(p.Tools) != 1 || p.ReasoningEffort != "none" {
		t.Fatalf("want only web_search and no reasoning: %d tools, %q", len(p.Tools), p.ReasoningEffort)
	}
	if !strings.Contains(p.Messages[0].Content, "web_search") {
		t.Fatal("search hint missing from system prompt")
	}
	if p.Messages[0].Role != "system" || len(p.Messages[0].Content) > 600 || !strings.Contains(p.Messages[0].Content, "/no_think") {
		t.Fatalf("bad system prompt: %q", p.Messages[0].Content)
	}
	var got []string
	for _, m := range p.Messages[1:] {
		got = append(got, m.Role+":"+m.Content)
		if m.Reasoning != "" {
			t.Fatal("reasoning kept")
		}
	}
	// 最近 3 条纯文本是 q2, a2, 你好；最后一条用户消息末尾带当前时间
	if len(got) != 3 || got[0] != "user:q2" || got[1] != "assistant:a2" || !strings.HasPrefix(got[2], "user:你好\n\n(Current time: Beijing ") {
		t.Fatalf("history = %q", got)
	}
	if msgs[len(msgs)-1].Content != "你好" {
		t.Fatal("original user message must not be modified")
	}

	other := applyLiteModel(providers.RequestParams{Model: "provider-bfcc/free-auto", Messages: msgs}, liteTestTools)
	if len(other.Messages) != len(msgs) {
		t.Fatal("non-lite model must be untouched")
	}

	t.Setenv("LITE_TOOLS", "")
	if p := applyLiteModel(providers.RequestParams{Model: "qwen3-8b-ssd", Messages: msgs}, liteTestTools); p.Tools != nil {
		t.Fatal("empty LITE_TOOLS must mean no tools")
	}
}

func TestLiteTrimToolOutputs(t *testing.T) {
	t.Setenv("LITE_MODELS", "qwen3-8b-ssd")
	t.Setenv("LITE_TOOL_OUTPUT_CHARS", "10")
	long := strings.Repeat("搜", 50)
	msgs := []providers.SimpleMessage{
		{Role: "user", Content: "天气"},
		{Role: "tool", ToolCall: providers.ToolCall{Name: "web_search", Output: long}},
	}
	p := liteTrimToolOutputs(providers.RequestParams{Model: "provider-1343/qwen3-8b-ssd", Messages: msgs})
	if got := []rune(p.Messages[1].ToolCall.Output); len(got) > 30 || !strings.HasPrefix(string(got), strings.Repeat("搜", 10)) {
		t.Fatalf("not trimmed: %q", string(got))
	}
	if msgs[1].ToolCall.Output != long {
		t.Fatal("original messages must not be modified")
	}
	q := liteTrimToolOutputs(providers.RequestParams{Model: "provider-bfcc/free-auto", Messages: msgs})
	if q.Messages[1].ToolCall.Output != long {
		t.Fatal("non-lite model must be untouched")
	}
}

func TestLiteTimeNote(t *testing.T) {
	now := time.Date(2026, 12, 18, 8, 49, 0, 0, time.UTC)
	got := liteTimeNote(now)
	for _, want := range []string{"Beijing 2026-12-18 16:49", "Tokyo 2026-12-18 17:49", "UTC 2026-12-18 08:49"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q missing %q", got, want)
		}
	}
}
