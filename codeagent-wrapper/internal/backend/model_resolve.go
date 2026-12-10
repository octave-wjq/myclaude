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
	return NormalizeModelID(name, model), effort, nil
}

// modelAliases maps short, stable names to the latest model id per backend so
// callers do not have to track version numbers by hand.
var modelAliases = map[string]map[string]string{
	"codex": {
		"gpt":       "gpt-6.2-astra",
		"astra":     "gpt-6.2-astra",
		"gpt-astra": "gpt-6.2-astra",
		"sol":       "gpt-6.2-sol",
		"gpt-sol":   "gpt-6.2-sol",
	},
	"grok": {
		"grok": "grok-4.7",
	},
	"deepseek": {
		"deepseek": "deepseek-v4-pro",
		"flash":    "deepseek-flash",
	},
}

// NormalizeModelID expands a short alias into the current model id. Unknown
// names, empty values and provider-qualified ids are returned unchanged.
func NormalizeModelID(backendName, model string) string {
	model = strings.TrimSpace(model)
	if model == "" {
		return ""
	}
	name := strings.ToLower(strings.TrimSpace(backendName))
	table, ok := modelAliases[name]
	if !ok || strings.Contains(model, "/") {
		return model
	}
	if id, ok := table[strings.ToLower(model)]; ok {
		return id
	}
	return model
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
