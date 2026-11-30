package chat

import "testing"

func TestEffectiveReasoning(t *testing.T) {
	t.Setenv("FREE_AUTO_REASONING", "")
	cases := []struct{ setting, model, want string }{
		{"disabled", "openrouter-ae88/free-auto", "low"},
		{"", "x/FREE-AUTO", "low"},
		{"high", "openrouter-ae88/free-auto", "high"},
		{"none", "openrouter-ae88/free-auto", "none"},
		{"disabled", "openai/gpt-5", "disabled"},
		{"medium", "openai/gpt-5", "medium"},
		{"disabled", "x/free-auto-pro", "disabled"},
	}
	for _, c := range cases {
		if got := effectiveReasoning(c.setting, c.model); got != c.want {
			t.Errorf("(%q,%q) = %q, want %q", c.setting, c.model, got, c.want)
		}
	}
	t.Setenv("FREE_AUTO_REASONING", "none")
	if got := effectiveReasoning("disabled", "a/free-auto"); got != "none" {
		t.Errorf("env override: got %q", got)
	}
}
