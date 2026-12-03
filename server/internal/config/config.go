package config

import (
	"fmt"
	"os"
	"strconv"

	"proofreader/internal/backend"
)

const defaultCodexModel = "gpt-6-luna"

type Config struct {
	Port            string
	AccessKeyFile   string
	Backend         string
	ClaudeBinary    string
	ClaudeModel     string
	ClaudeTokenFile string
	ClaudeHome      string
	CodexBinary     string
	CodexModel      string
	CodexHome       string
	ChecksPerHour   int
	WarmProcesses   int
	DataDir         string
}

type key struct {
	name   string
	target *string
}

// Load reads the configuration from the environment and fails on a missing or invalid key; AI_BACKEND picks the backend, Claude when unset.
func Load() (Config, error) {
	var cfg Config
	cfg.Backend = os.Getenv("AI_BACKEND")
	if cfg.Backend == "" {
		cfg.Backend = backend.Claude
	}
	required := []key{{"PORT", &cfg.Port}, {"ACCESS_KEY_FILE", &cfg.AccessKeyFile}}
	switch cfg.Backend {
	case backend.Claude:
		required = append(required, key{"CLAUDE_BINARY", &cfg.ClaudeBinary}, key{"CLAUDE_MODEL", &cfg.ClaudeModel}, key{"CLAUDE_TOKEN_FILE", &cfg.ClaudeTokenFile}, key{"CLAUDE_HOME", &cfg.ClaudeHome})
	case backend.Codex:
		required = append(required, key{"CODEX_BINARY", &cfg.CodexBinary}, key{"CODEX_HOME", &cfg.CodexHome})
		cfg.CodexModel = os.Getenv("CODEX_MODEL")
		if cfg.CodexModel == "" {
			cfg.CodexModel = defaultCodexModel
		}
	default:
		return Config{}, fmt.Errorf("config: AI_BACKEND must be %s or %s on a server", backend.Claude, backend.Codex)
	}
	for _, r := range required {
		*r.target = os.Getenv(r.name)
		if *r.target == "" {
			return Config{}, fmt.Errorf("config: %s is required", r.name)
		}
	}
	if cfg.Backend == backend.Claude && cfg.ClaudeModel != "haiku" && cfg.ClaudeModel != "sonnet" {
		return Config{}, fmt.Errorf("config: CLAUDE_MODEL must be haiku or sonnet, the models the subscription covers in print mode")
	}
	perHour, err := strconv.Atoi(os.Getenv("CHECKS_PER_HOUR"))
	if err != nil || perHour < 1 {
		return Config{}, fmt.Errorf("config: CHECKS_PER_HOUR must be a positive number")
	}
	cfg.ChecksPerHour = perHour
	warm, err := strconv.Atoi(os.Getenv("WARM_PROCESSES"))
	if err != nil || warm < 0 || warm > 4 {
		return Config{}, fmt.Errorf("config: WARM_PROCESSES must be a number from 0 to 4")
	}
	cfg.WarmProcesses = warm
	cfg.DataDir = os.Getenv("DATA_DIR")
	return cfg, nil
}
