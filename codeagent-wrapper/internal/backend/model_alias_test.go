package backend

import (
	"strings"
	"testing"

	"codeagent-wrapper/internal/config"
)

func TestNormalizeModelID(t *testing.T) {
	cases := []struct {
		backend string
		in      string
		want    string
	}{
		{"codex", "gpt", "gpt-6.2-astra"},
		{"codex", " Astra ", "gpt-6.2-astra"},
		{"codex", "gpt-sol", "gpt-6.2-sol"},
		{"codex", "gpt-6.2-astra", "gpt-6.2-astra"},
		{"codex", "gpt-6.2-sol", "gpt-6.2-sol"},
		{"grok", "grok", "grok-4.7"},
		{"grok", "grok-4.7", "grok-4.7"},
		{"deepseek", "deepseek", "deepseek-v4-pro"},
		{"deepseek", "flash", "deepseek-flash"},
		{"deepseek", "deepseek-v4-pro", "deepseek-v4-pro"},
		{"claude", "opus", "opus"},
		{"codex", "", ""},
		{"codex", "some/qualified-model", "some/qualified-model"},
	}
	for _, tc := range cases {
		if got := NormalizeModelID(tc.backend, tc.in); got != tc.want {
			t.Errorf("NormalizeModelID(%q, %q) = %q, want %q", tc.backend, tc.in, got, tc.want)
		}
	}
}

func TestResolveModelConfigNormalizesAliases(t *testing.T) {
	useModelsJSON(t, "")
	clearBackendModelEnv(t, "codex")
	clearBackendModelEnv(t, "deepseek")

	model, _, err := ResolveModelConfig("codex", "gpt", "High")
	if err != nil {
		t.Fatal(err)
	}
	if model != "gpt-6.2-astra" {
		t.Fatalf("codex alias resolved to %q", model)
	}

	model, _, err = ResolveModelConfig("deepseek", "deepseek", "")
	if err != nil {
		t.Fatal(err)
	}
	if model != "deepseek-v4-pro" {
		t.Fatalf("deepseek alias resolved to %q", model)
	}
}

func TestDeepseekArgsCarryEffort(t *testing.T) {
	useModelsJSON(t, "")
	clearBackendModelEnv(t, "deepseek")
	cfg := &config.Config{Backend: "deepseek", Model: "deepseek-v4-pro", ReasoningEffort: "high", Task: "work"}
	args := strings.Join(DeepseekBackend{}.BuildArgs(cfg, "task"), " ")
	if !strings.Contains(args, "--effort high") {
		t.Fatalf("deepseek args missing effort: %s", args)
	}
}
