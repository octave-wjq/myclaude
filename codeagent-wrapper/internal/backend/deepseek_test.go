package backend

import (
	"reflect"
	"testing"

	"codeagent-wrapper/internal/config"
)

func TestDeepseekBackendRegistration(t *testing.T) {
	b, err := Select(" DeepSeek ")
	if err != nil || b.Name() != "deepseek" {
		t.Fatalf("deepseek registration: %v, %v", b, err)
	}
	if b.Command() != "claude" {
		t.Fatalf("deepseek must run through the claude CLI, got %q", b.Command())
	}
	if b.BuildArgs(nil, "task") != nil {
		t.Fatal("nil config should produce no args")
	}
}

func TestDeepseekBackendEnv(t *testing.T) {
	b := DeepseekBackend{}
	base := map[string]string{
		"CODEAGENT_WORKER":                         "1",
		"CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC": "1",
		"ANTHROPIC_DEFAULT_HAIKU_MODEL":            DeepseekSmallModel,
		"ANTHROPIC_SMALL_FAST_MODEL":               DeepseekSmallModel,
	}
	if got := b.Env("", ""); !reflect.DeepEqual(got, base) {
		t.Fatalf("empty config env: %v", got)
	}
	got := b.Env(" https://example.invalid ", " sk-test ")
	if got["ANTHROPIC_BASE_URL"] != "https://example.invalid" || got["ANTHROPIC_API_KEY"] != "sk-test" {
		t.Fatalf("base url / api key not normalized: %v", got)
	}
	if _, ok := got["ANTHROPIC_AUTH_TOKEN"]; ok {
		t.Fatal("deepseek must authenticate via ANTHROPIC_API_KEY only")
	}
}

func TestDeepseekBuildArgs(t *testing.T) {
	t.Setenv("CODEAGENT_SKIP_PERMISSIONS", "false")
	cfg := &config.Config{Mode: "new", WorkDir: "/repo"}
	want := []string{"-p", "--bare", "--setting-sources", "project,local",
		"--model", DeepseekDefaultModel, "--append-system-prompt", DeepseekWorkerRules,
		"--output-format", "stream-json", "--verbose", "-"}
	if got := buildDeepseekArgs(cfg, "-"); !reflect.DeepEqual(got, want) {
		t.Fatalf("default args:\n got %v\nwant %v", got, want)
	}

	t.Setenv("CODEAGENT_SKIP_PERMISSIONS", "")
	cfg = &config.Config{
		Mode: "resume", SessionID: "sid-1", Model: " deepseek-v4-flash ",
		AllowedTools: []string{"Read"}, DisallowedTools: []string{"Bash"},
	}
	want = []string{"-p", "--bare", "--setting-sources", "project,local", "--dangerously-skip-permissions",
		"--model", "deepseek-v4-flash", "--append-system-prompt", DeepseekWorkerRules,
		"-r", "sid-1", "--allowedTools", "Read", "--disallowedTools", "Bash",
		"--output-format", "stream-json", "--verbose", "task"}
	if got := (DeepseekBackend{}).BuildArgs(cfg, "task"); !reflect.DeepEqual(got, want) {
		t.Fatalf("resume args:\n got %v\nwant %v", got, want)
	}
}
