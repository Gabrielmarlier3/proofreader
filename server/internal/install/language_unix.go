//go:build unix

package install

import (
	"os"
	"strings"
)

// SystemLanguage returns "pt" when the session speaks Portuguese and "en" otherwise.
func SystemLanguage() string {
	for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if value := os.Getenv(name); value != "" {
			if strings.HasPrefix(strings.ToLower(value), "pt") {
				return "pt"
			}
			return "en"
		}
	}
	return "en"
}
