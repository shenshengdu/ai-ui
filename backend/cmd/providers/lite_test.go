package providers

import "testing"

func TestIsLiteModel(t *testing.T) {
	t.Setenv("LITE_MODELS", "qwen3-8b-ssd, Local-X")
	for m, want := range map[string]bool{
		"provider-1343/qwen3-8b-ssd":     true,
		"qwen3-8b-ssd":                   true,
		"provider-1/local-x":             true,
		"provider-bfcc/free-auto":        false,
		"provider-bfcc/groq-qwen3.8-27b": false,
		"":                               false,
	} {
		if got := IsLiteModel(m); got != want {
			t.Errorf("IsLiteModel(%q) = %v, want %v", m, got, want)
		}
	}
	t.Setenv("LITE_MODELS", "")
	if IsLiteModel("qwen3-8b-ssd") {
		t.Error("empty LITE_MODELS must disable lite mode")
	}
}
