package agent

import "strings"

// Quiet holds the variables every claude process gets: no updates, telemetry, memory, CLAUDE.md files or titles.
var Quiet = []string{
	"DISABLE_AUTOUPDATER=1",
	"CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1",
	"CLAUDE_CODE_DISABLE_AUTO_MEMORY=1",
	"CLAUDE_CODE_DISABLE_CLAUDE_MDS=1",
	"CLAUDE_CODE_DISABLE_TERMINAL_TITLE=1",
	"CLAUDE_CODE_SKIP_PROMPT_HISTORY=1",
	"ENABLE_CLAUDEAI_MCP_SERVERS=false",
	"CLAUDE_CODE_MAX_RETRIES=2",
}

var signInOverrides = []string{"CLAUDE_CODE_OAUTH_TOKEN", "CLAUDE_CODE_SIMPLE", "CLAUDE_CONFIG_DIR"}

// SessionEnv keeps the user's session variables for claude, minus every one that signs in or bills another way than the login.
func SessionEnv(session []string, configDir string) []string {
	dropped := map[string]bool{}
	for _, name := range signInOverrides {
		dropped[name] = true
	}
	for _, pair := range Quiet {
		dropped[name(pair)] = true
	}
	env := make([]string, 0, len(session)+len(Quiet)+1)
	for _, pair := range session {
		upper := strings.ToUpper(name(pair))
		if dropped[upper] || strings.HasPrefix(upper, "ANTHROPIC_") || strings.HasPrefix(upper, "CLAUDE_CODE_USE_") {
			continue
		}
		env = append(env, pair)
	}
	if configDir != "" {
		env = append(env, "CLAUDE_CONFIG_DIR="+configDir)
	}
	return append(env, Quiet...)
}

func name(pair string) string {
	if pair == "" {
		return ""
	}
	if at := strings.IndexByte(pair[1:], '='); at >= 0 {
		return pair[:at+1]
	}
	return pair
}
