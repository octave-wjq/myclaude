package backend

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"codeagent-wrapper/internal/config"
)

func useModelsJSON(t *testing.T, body string) {
	t.Helper()
	home := t.TempDir()
	dir := filepath.Join(home, ".codeagent")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(body) != "" {
		if err := os.WriteFile(filepath.Join(dir, "models.json"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	config.ResetModelsConfigCacheForTest()
	t.Cleanup(config.ResetModelsConfigCacheForTest)
}

func clearBackendModelEnv(t *testing.T, backendName string) {
	t.Helper()
	prefix := "CODEAGENT_" + strings.ToUpper(backendName) + "_"
	t.Setenv(prefix+"MODEL", "")
	t.Setenv(prefix+"REASONING_EFFORT", "")
	t.Setenv("CODEAGENT_DEEPSEEK_SMALL_MODEL", "")
}

func TestResolveModelConfigPriority(t *testing.T) {
	const fileBody = `{
	  "backends": {
	    "Grok": {"model": "from-file", "reasoning_effort": "file-effort"},
	    "codex": {"model": "from-file", "reasoning_effort": "file-effort"},
	    "claude": {"model": "from-file", "reasoning_effort": "file-effort"},
	    "gemini": {"model": "from-file", "reasoning_effort": "file-effort"},
	    "opencode": {"model": "from-file", "reasoning_effort": "file-effort"},
	    "deepseek": {"model": "from-file", "reasoning_effort": "file-effort", "small_model": "file-small"}
	  }
	}`

	for _, name := range []string{"codex", "claude", "gemini", "grok", "opencode", "deepseek"} {
		t.Run(name, func(t *testing.T) {
			useModelsJSON(t, fileBody)
			clearBackendModelEnv(t, name)
			prefix := "CODEAGENT_" + strings.ToUpper(name) + "_"

			model, effort, err := ResolveModelConfig(name, " from-flag ", " flag-effort ")
			if err != nil {
				t.Fatalf("explicit resolve: %v", err)
			}
			if model != "from-flag" || effort != "flag-effort" {
				t.Fatalf("explicit = %q %q", model, effort)
			}

			t.Setenv(prefix+"MODEL", " from-env ")
			t.Setenv(prefix+"REASONING_EFFORT", " env-effort ")
			model, effort, err = ResolveModelConfig(strings.ToUpper(name), "", "")
			if err != nil {
				t.Fatalf("env resolve: %v", err)
			}
			if model != "from-env" || effort != "env-effort" {
				t.Fatalf("env should beat file, got %q %q", model, effort)
			}

			t.Setenv(prefix+"MODEL", "")
			t.Setenv(prefix+"REASONING_EFFORT", "")
			model, effort, err = ResolveModelConfig(name, "", "")
			if err != nil {
				t.Fatalf("file resolve: %v", err)
			}
			if model != "from-file" || effort != "file-effort" {
				t.Fatalf("file = %q %q", model, effort)
			}
		})
	}
}

func TestResolveModelConfigUnsetOmitsValues(t *testing.T) {
	useModelsJSON(t, `{"backends":{"codex":{"base_url":"https://example.invalid"}}}`)
	for _, name := range []string{"codex", "claude", "gemini", "grok", "opencode"} {
		clearBackendModelEnv(t, name)
		model, effort, err := ResolveModelConfig(name, "", "")
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if model != "" || effort != "" {
			t.Fatalf("%s resolved %q %q, want empty", name, model, effort)
		}
	}
}

func TestDeepseekSmallModelFallback(t *testing.T) {
	useModelsJSON(t, `{
	  "backends": {"deepseek": {"model": "file-main", "small_model": "file-small", "base_url": "https://example.invalid", "api_key": "not-a-secret"}}
	}`)
	clearBackendModelEnv(t, "deepseek")

	model, _, err := ResolveModelConfig("deepseek", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if model != "file-main" {
		t.Fatalf("model = %q", model)
	}
	if got := ResolveDeepseekSmallModel(model); got != "file-small" {
		t.Fatalf("json small = %q", got)
	}

	t.Setenv("CODEAGENT_DEEPSEEK_SMALL_MODEL", " env-small ")
	if got := ResolveDeepseekSmallModel("flag-main"); got != "env-small" {
		t.Fatalf("env small should beat the main model, got %q", got)
	}

	t.Setenv("CODEAGENT_DEEPSEEK_SMALL_MODEL", "")
	useModelsJSON(t, `{"backends":{"deepseek":{"model":"file-main"}}}`)
	if got := ResolveDeepseekSmallModel("flag-main"); got != "flag-main" {
		t.Fatalf("missing small_model should fall back to the main model, got %q", got)
	}

	t.Setenv("CODEAGENT_DEEPSEEK_MODEL", "")
	useModelsJSON(t, `{"backends":{"deepseek":{}}}`)
	if _, _, err := ResolveModelConfig("deepseek", "", ""); err == nil || err.Error() != DeepseekModelRequiredError {
		t.Fatalf("both unset error = %v", err)
	}

	t.Setenv("CODEAGENT_DEEPSEEK_SMALL_MODEL", "only-small")
	model, _, err = ResolveModelConfig("deepseek", "", "")
	if err != nil {
		t.Fatalf("small_model alone should satisfy the requirement: %v", err)
	}
	if model != "" {
		t.Fatalf("main model = %q, want empty when only small_model is set", model)
	}
	if got := ResolveDeepseekSmallModel(model); got != "only-small" {
		t.Fatalf("small = %q", got)
	}
}

func TestBuildArgsUseResolvedModel(t *testing.T) {
	useModelsJSON(t, `{
	  "backends": {
	    "grok": {"model": "file-grok", "reasoning_effort": "file-effort"},
	    "codex": {"model": "file-codex", "reasoning_effort": "file-effort"},
	    "deepseek": {"model": "file-deepseek", "small_model": "file-small"}
	  }
	}`)
	clearBackendModelEnv(t, "grok")
	clearBackendModelEnv(t, "codex")
	clearBackendModelEnv(t, "deepseek")
	t.Setenv("CODEAGENT_SKIP_PERMISSIONS", "false")
	t.Setenv("CODEX_BYPASS_SANDBOX", "false")

	grokArgs := strings.Join((GrokBackend{}).BuildArgs(&config.Config{}, "task"), " ")
	if !strings.Contains(grokArgs, "--model file-grok") || !strings.Contains(grokArgs, "--reasoning-effort file-effort") {
		t.Fatalf("grok file config args: %s", grokArgs)
	}

	t.Setenv("CODEAGENT_GROK_MODEL", "env-grok")
	t.Setenv("CODEAGENT_GROK_REASONING_EFFORT", "env-effort")
	grokArgs = strings.Join((GrokBackend{}).BuildArgs(&config.Config{Model: "flag-grok", ReasoningEffort: "flag-effort"}, "task"), " ")
	if !strings.Contains(grokArgs, "--model flag-grok") || !strings.Contains(grokArgs, "--reasoning-effort flag-effort") || strings.Contains(grokArgs, "env-grok") || strings.Contains(grokArgs, "file-grok") {
		t.Fatalf("grok explicit args: %s", grokArgs)
	}
	grokArgs = strings.Join((GrokBackend{}).BuildArgs(&config.Config{}, "task"), " ")
	if !strings.Contains(grokArgs, "--model env-grok") || !strings.Contains(grokArgs, "--reasoning-effort env-effort") || strings.Contains(grokArgs, "file-grok") {
		t.Fatalf("grok env args: %s", grokArgs)
	}

	codexArgs := (CodexBackend{}).BuildArgs(&config.Config{Mode: "new", WorkDir: "/tmp"}, "task")
	joined := strings.Join(codexArgs, " ")
	if !strings.Contains(joined, "--model file-codex") || !strings.Contains(joined, "model_reasoning_effort=file-effort") {
		t.Fatalf("codex file config args: %v", codexArgs)
	}

	t.Setenv("CODEAGENT_DEEPSEEK_MODEL", "env-deepseek")
	deepseekArgs := strings.Join((DeepseekBackend{}).BuildArgs(&config.Config{}, "task"), " ")
	if !strings.Contains(deepseekArgs, "--model env-deepseek") || strings.Contains(deepseekArgs, "file-deepseek") {
		t.Fatalf("deepseek env args: %s", deepseekArgs)
	}
	env := (DeepseekBackend{}).EnvWithModel("", "", "flag-main")
	if env["ANTHROPIC_DEFAULT_HAIKU_MODEL"] != "file-small" || env["ANTHROPIC_SMALL_FAST_MODEL"] != "file-small" {
		t.Fatalf("configured small_model should beat main-model fallback: %v", env)
	}
	t.Setenv("CODEAGENT_DEEPSEEK_SMALL_MODEL", "")
	useModelsJSON(t, `{"backends":{"deepseek":{"model":"file-deepseek"}}}`)
	env = (DeepseekBackend{}).EnvWithModel("", "", "flag-main")
	if env["ANTHROPIC_DEFAULT_HAIKU_MODEL"] != "flag-main" {
		t.Fatalf("small_model fallback = %q", env["ANTHROPIC_DEFAULT_HAIKU_MODEL"])
	}
}
