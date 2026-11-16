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
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("CODEAGENT_DEEPSEEK_MODEL", "")
	t.Setenv("CODEAGENT_DEEPSEEK_SMALL_MODEL", "")
	config.ResetModelsConfigCacheForTest()
	t.Cleanup(config.ResetModelsConfigCacheForTest)

	b := DeepseekBackend{}
	base := map[string]string{
		"CODEAGENT_WORKER":                         "1",
		"CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC": "1",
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
	if _, ok := got["ANTHROPIC_DEFAULT_HAIKU_MODEL"]; ok {
		t.Fatal("unset small model must not invent a model name")
	}

	withModel := b.EnvWithModel("", "", "main-model")
	if withModel["ANTHROPIC_DEFAULT_HAIKU_MODEL"] != "main-model" || withModel["ANTHROPIC_SMALL_FAST_MODEL"] != "main-model" {
		t.Fatalf("small model should fall back to the explicit main model: %v", withModel)
	}
}

func TestDeepseekBuildArgs(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("CODEAGENT_DEEPSEEK_MODEL", "")
	t.Setenv("CODEAGENT_DEEPSEEK_SMALL_MODEL", "")
	config.ResetModelsConfigCacheForTest()
	t.Cleanup(config.ResetModelsConfigCacheForTest)

	t.Setenv("CODEAGENT_SKIP_PERMISSIONS", "false")
	cfg := &config.Config{Mode: "new", WorkDir: "/repo"}
	if _, _, err := ResolveModelConfig("deepseek", "", ""); err == nil || err.Error() != DeepseekModelRequiredError {
		t.Fatalf("missing model error = %v", err)
	}
	if got := buildDeepseekArgs(cfg, "-"); got != nil {
		t.Fatalf("unconfigured deepseek args = %v, want nil", got)
	}

	t.Setenv("CODEAGENT_SKIP_PERMISSIONS", "")
	cfg = &config.Config{
		Mode: "resume", SessionID: "sid-1", Model: " deepseek-flash ",
		AllowedTools: []string{"Read"}, DisallowedTools: []string{"Bash"},
	}
	want := []string{"-p", "--bare", "--setting-sources", "project,local", "--dangerously-skip-permissions",
		"--model", "deepseek-flash", "--append-system-prompt", DeepseekWorkerRules,
		"-r", "sid-1", "--allowedTools", "Read", "--disallowedTools", "Bash",
		"--output-format", "stream-json", "--verbose", "task"}
	if got := (DeepseekBackend{}).BuildArgs(cfg, "task"); !reflect.DeepEqual(got, want) {
		t.Fatalf("resume args:\n got %v\nwant %v", got, want)
	}
}
