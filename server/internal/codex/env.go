package codex

import "strings"

// dropped lists the variables that would make codex bill an API key or another endpoint instead of the ChatGPT plan.
var dropped = []string{"OPENAI_API_KEY", "CODEX_API_KEY", "CODEX_ACCESS_TOKEN", "OPENAI_BASE_URL", "OPENAI_ORG_ID", "OPENAI_PROJECT_ID"}

// SessionEnv is the person's environment without any variable that would sign codex in another way than their ChatGPT login.
func SessionEnv(environ []string) []string {
	kept := make([]string, 0, len(environ))
	for _, kv := range environ {
		name, _, _ := strings.Cut(kv, "=")
		drop := false
		for _, d := range dropped {
			if strings.EqualFold(name, d) {
				drop = true
				break
			}
		}
		if !drop {
			kept = append(kept, kv)
		}
	}
	return kept
}
