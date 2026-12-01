package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Port            string
	AccessKeyFile   string
	ClaudeBinary    string
	ClaudeModel     string
	ClaudeTokenFile string
	ClaudeHome      string
	ChecksPerHour   int
	WarmProcesses   int
	DataDir         string
}

// Load reads the configuration from the environment and fails on a missing or invalid key.
func Load() (Config, error) {
	var cfg Config
	required := []struct {
		key    string
		target *string
	}{
		{"PORT", &cfg.Port},
		{"ACCESS_KEY_FILE", &cfg.AccessKeyFile},
		{"CLAUDE_BINARY", &cfg.ClaudeBinary},
		{"CLAUDE_MODEL", &cfg.ClaudeModel},
		{"CLAUDE_TOKEN_FILE", &cfg.ClaudeTokenFile},
		{"CLAUDE_HOME", &cfg.ClaudeHome},
	}
	for _, r := range required {
		*r.target = os.Getenv(r.key)
		if *r.target == "" {
			return Config{}, fmt.Errorf("config: %s is required", r.key)
		}
	}
	if cfg.ClaudeModel != "haiku" && cfg.ClaudeModel != "sonnet" {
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
