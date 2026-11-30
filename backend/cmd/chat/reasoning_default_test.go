package chat

import "testing"

func TestEffectiveReasoning(t *testing.T) {
	t.Setenv("FREE_AUTO_REASONING", "")
	cases := []struct{ setting, model, want string }{
		{"disabled", "openrouter-ae88/free-auto", "none"},
		{"", "x/FREE-AUTO", "none"},
		{"none", "openrouter-ae88/free-auto", "none"},
		{"low", "openrouter-ae88/free-auto", "low"},
		{"minimal", "openrouter-ae88/free-auto", "low"},
		{"medium", "openrouter-ae88/free-auto", "low"},
		{"high", "openrouter-ae88/free-auto", "low"},
		{"disabled", "openai/gpt-5", "disabled"},
		{"high", "openai/gpt-5", "high"},
		{"disabled", "x/free-auto-pro", "disabled"},
	}
	for _, c := range cases {
		if got := effectiveReasoning(c.setting, c.model); got != c.want {
			t.Errorf("(%q,%q) = %q, want %q", c.setting, c.model, got, c.want)
		}
	}
	t.Setenv("FREE_AUTO_REASONING", "low")
	if got := effectiveReasoning("disabled", "a/free-auto"); got != "low" {
		t.Errorf("env low default: got %q", got)
	}
	if got := effectiveReasoning("none", "a/free-auto"); got != "none" {
		t.Errorf("explicit none must stay none: got %q", got)
	}
	t.Setenv("FREE_AUTO_REASONING", "high")
	if got := effectiveReasoning("disabled", "a/free-auto"); got != "none" {
		t.Errorf("env high must be ignored: got %q", got)
	}
}
