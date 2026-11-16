package backend

import (
	"errors"
	"os"
	"strings"

	config "codeagent-wrapper/internal/config"
)

// DeepseekModelRequiredError is returned when neither a DeepSeek main model
// nor small_model is configured. The Claude CLI would otherwise request a
// Claude model name.
const DeepseekModelRequiredError = "deepseek backend requires model: set --model, CODEAGENT_DEEPSEEK_MODEL or backends.deepseek.model"

// ResolveModelConfig applies the shared backend model priority:
// explicit CLI or agent values, then CODEAGENT_<BACKEND>_* environment
// variables, then backends.<backend> in the models config. Empty results
// mean the caller should omit the corresponding flag.
func ResolveModelConfig(backendName, explicitModel, explicitEffort string) (model, effort string, err error) {
	name := strings.ToLower(strings.TrimSpace(backendName))
	if name == "" {
		name = "codex"
	}
	envPrefix := "CODEAGENT_" + strings.ToUpper(name) + "_"
	backendCfg := config.LookupBackendConfig(name)

	model = strings.TrimSpace(explicitModel)
	if model == "" {
		model = strings.TrimSpace(os.Getenv(envPrefix + "MODEL"))
	}
	if model == "" {
		model = backendCfg.Model
	}

	effort = strings.TrimSpace(explicitEffort)
	if effort == "" {
		effort = strings.TrimSpace(os.Getenv(envPrefix + "REASONING_EFFORT"))
	}
	if effort == "" {
		effort = backendCfg.ReasoningEffort
	}

	if name == "deepseek" && model == "" && deepseekSmallConfigured() == "" {
		return "", "", errors.New(DeepseekModelRequiredError)
	}
	return model, effort, nil
}

// ResolveDeepseekSmallModel returns the configured small/fast model, or the
// resolved main model when small_model is unset.
func ResolveDeepseekSmallModel(mainModel string) string {
	if small := deepseekSmallConfigured(); small != "" {
		return small
	}
	return strings.TrimSpace(mainModel)
}

func deepseekSmallConfigured() string {
	if small := strings.TrimSpace(os.Getenv("CODEAGENT_DEEPSEEK_SMALL_MODEL")); small != "" {
		return small
	}
	return config.LookupBackendConfig("deepseek").SmallModel
}

// ApplyModelConfig writes the resolved model and reasoning effort back onto cfg.
func ApplyModelConfig(cfg *config.Config) error {
	if cfg == nil {
		return nil
	}
	model, effort, err := ResolveModelConfig(cfg.Backend, cfg.Model, cfg.ReasoningEffort)
	if err != nil {
		return err
	}
	cfg.Model = model
	cfg.ReasoningEffort = effort
	return nil
}

func modelAndEffort(backendName string, cfg *config.Config) (string, string, error) {
	if cfg == nil {
		return "", "", nil
	}
	return ResolveModelConfig(backendName, cfg.Model, cfg.ReasoningEffort)
}
