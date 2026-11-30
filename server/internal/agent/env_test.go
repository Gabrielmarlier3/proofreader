package agent

import (
	"slices"
	"strings"
	"testing"
)

func TestSessionEnvDropsEverySignInThatIsNotTheLogin(t *testing.T) {
	session := []string{
		"PATH=/usr/bin:/bin",
		"HOME=/home/someone",
		"ANTHROPIC_API_KEY=sk-ant-api",
		"anthropic_auth_token=lowercase-on-windows",
		"ANTHROPIC_DEFAULT_HAIKU_MODEL=claude-opus-x",
		"CLAUDE_CODE_OAUTH_TOKEN=sk-ant-oat",
		"CLAUDE_CODE_USE_BEDROCK=1",
		"CLAUDE_CODE_SIMPLE=1",
		"CLAUDE_CONFIG_DIR=/home/someone/.claude-work",
		"DISABLE_AUTOUPDATER=0",
		"=C:=C:\\Users\\someone",
	}
	env := SessionEnv(session, "/home/someone/.claude-personal")
	for _, kept := range []string{"PATH=/usr/bin:/bin", "HOME=/home/someone", "=C:=C:\\Users\\someone", "CLAUDE_CONFIG_DIR=/home/someone/.claude-personal", "DISABLE_AUTOUPDATER=1"} {
		if !slices.Contains(env, kept) {
			t.Errorf("environment lacks %q: %v", kept, env)
		}
	}
	for _, pair := range env {
		upper := strings.ToUpper(pair)
		if strings.HasPrefix(upper, "ANTHROPIC_") || strings.HasPrefix(upper, "CLAUDE_CODE_OAUTH_TOKEN") || strings.HasPrefix(upper, "CLAUDE_CODE_USE_") || strings.HasPrefix(upper, "CLAUDE_CODE_SIMPLE") || pair == "DISABLE_AUTOUPDATER=0" || pair == "CLAUDE_CONFIG_DIR=/home/someone/.claude-work" {
			t.Errorf("environment keeps %q", pair)
		}
	}
}

func TestSessionEnvLeavesTheConfigDirectoryToClaudeWhenNoneIsGiven(t *testing.T) {
	env := SessionEnv([]string{"HOME=/home/someone", "CLAUDE_CONFIG_DIR=/elsewhere"}, "")
	for _, pair := range env {
		if strings.HasPrefix(pair, "CLAUDE_CONFIG_DIR=") {
			t.Fatalf("environment sets %q, want claude's own default", pair)
		}
	}
}
