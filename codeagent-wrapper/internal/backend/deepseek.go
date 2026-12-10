package backend

import (
	"strings"

	config "codeagent-wrapper/internal/config"
)

// DeepseekWorkerRules is appended to the system prompt so the nested worker
// implements directly instead of delegating again.
const DeepseekWorkerRules = "You are a delegated worker. Implement and test the assigned work directly. Do not invoke codeagent, Claude, Codex or other agents. Preserve unrelated changes and report verification results."

// DeepseekBackend drives DeepSeek models through the Claude Code CLI against an
// Anthropic-compatible endpoint (base_url/api_key from ~/.codeagent/models.json
// backends.deepseek). It reuses Claude's stream-json output and session resume.
type DeepseekBackend struct{}

func (DeepseekBackend) Name() string    { return "deepseek" }
func (DeepseekBackend) Command() string { return "claude" }

// Env points Claude Code at the DeepSeek endpoint. Small/fast background calls
// use the configured small model so no request falls back to Claude model names.
func (DeepseekBackend) Env(baseURL, apiKey string) map[string]string {
	return buildDeepseekEnv(baseURL, apiKey, "")
}

// EnvWithModel is Env with an explicit main model so small_model can fall back
// to a CLI or agent model that is not stored in the environment or models file.
func (DeepseekBackend) EnvWithModel(baseURL, apiKey, model string) map[string]string {
	return buildDeepseekEnv(baseURL, apiKey, model)
}

func buildDeepseekEnv(baseURL, apiKey, explicitModel string) map[string]string {
	baseURL = strings.TrimSpace(baseURL)
	apiKey = strings.TrimSpace(apiKey)
	env := map[string]string{
		"CODEAGENT_WORKER":                         "1",
		"CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC": "1",
	}
	main, _, _ := ResolveModelConfig("deepseek", explicitModel, "")
	if small := ResolveDeepseekSmallModel(main); small != "" {
		env["ANTHROPIC_DEFAULT_HAIKU_MODEL"] = small
		env["ANTHROPIC_SMALL_FAST_MODEL"] = small
	}
	if baseURL != "" {
		env["ANTHROPIC_BASE_URL"] = baseURL
	}
	if apiKey != "" {
		env["ANTHROPIC_API_KEY"] = apiKey
	}
	return env
}

func (DeepseekBackend) BuildArgs(cfg *config.Config, targetArg string) []string {
	return buildDeepseekArgs(cfg, targetArg)
}

// buildDeepseekArgs runs claude in --bare mode (no user CLAUDE.md, hooks or
// keychain/OAuth; auth strictly ANTHROPIC_API_KEY) and skips user settings so a
// user-level ANTHROPIC_BASE_URL/token cannot redirect the worker.
func buildDeepseekArgs(cfg *config.Config, targetArg string) []string {
	if cfg == nil {
		return nil
	}
	args := []string{"-p", "--bare", "--setting-sources", "project,local"}
	if cfg.SkipPermissions || cfg.Yolo || config.EnvFlagDefaultTrue("CODEAGENT_SKIP_PERMISSIONS") {
		args = append(args, "--dangerously-skip-permissions")
	}

	model, effort, err := modelAndEffort("deepseek", cfg)
	if err != nil {
		logErrorFn(err.Error())
		return nil
	}
	if model != "" {
		args = append(args, "--model", model)
	}
	if effort != "" {
		args = append(args, "--effort", effort)
	}
	args = append(args, "--append-system-prompt", DeepseekWorkerRules)

	if cfg.Mode == "resume" && cfg.SessionID != "" {
		args = append(args, "-r", cfg.SessionID)
	}
	if len(cfg.AllowedTools) > 0 {
		args = append(args, "--allowedTools")
		args = append(args, cfg.AllowedTools...)
	}
	if len(cfg.DisallowedTools) > 0 {
		args = append(args, "--disallowedTools")
		args = append(args, cfg.DisallowedTools...)
	}

	return append(args, "--output-format", "stream-json", "--verbose", targetArg)
}
