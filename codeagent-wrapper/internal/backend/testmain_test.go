package backend

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	home, err := os.MkdirTemp("", "codeagent-backend-tests-")
	if err != nil {
		panic(err)
	}
	os.Setenv("HOME", home)
	os.Setenv("USERPROFILE", home)
	unsetBackendModelEnv()
	code := m.Run()
	os.RemoveAll(home)
	os.Exit(code)
}

func unsetBackendModelEnv() {
	for _, backendName := range []string{"CODEX", "CLAUDE", "DEEPSEEK", "GEMINI", "GROK", "OPENCODE"} {
		_ = os.Unsetenv("CODEAGENT_" + backendName + "_MODEL")
		_ = os.Unsetenv("CODEAGENT_" + backendName + "_REASONING_EFFORT")
	}
	_ = os.Unsetenv("CODEAGENT_DEEPSEEK_SMALL_MODEL")
	_ = os.Unsetenv("CODEAGENT_MODEL")
	_ = os.Unsetenv("CODEAGENT_REASONING_EFFORT")
}
