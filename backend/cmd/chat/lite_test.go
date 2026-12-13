package chat

import (
	"strings"
	"testing"

	"github.com/Bajahaw/ai-ui/cmd/providers"
)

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
	p := applyLiteModel(providers.RequestParams{Model: "provider-1343/qwen3-8b-ssd", Messages: msgs, ReasoningEffort: "medium"})
	if p.Tools != nil || p.ReasoningEffort != "none" {
		t.Fatalf("tools/reasoning not stripped: %v %q", p.Tools, p.ReasoningEffort)
	}
	if p.Messages[0].Role != "system" || len(p.Messages[0].Content) > 300 || !strings.Contains(p.Messages[0].Content, "/no_think") {
		t.Fatalf("bad system prompt: %q", p.Messages[0].Content)
	}
	var got []string
	for _, m := range p.Messages[1:] {
		got = append(got, m.Role+":"+m.Content)
		if m.Reasoning != "" {
			t.Fatal("reasoning kept")
		}
	}
	// 最近 3 条纯文本是 q2, a2, 你好
	if strings.Join(got, ",") != "user:q2,assistant:a2,user:你好" {
		t.Fatalf("history = %v", got)
	}

	other := applyLiteModel(providers.RequestParams{Model: "provider-bfcc/free-auto", Messages: msgs})
	if len(other.Messages) != len(msgs) {
		t.Fatal("non-lite model must be untouched")
	}
}
