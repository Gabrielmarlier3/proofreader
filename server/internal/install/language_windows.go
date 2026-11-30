//go:build windows

package install

import (
	"strings"

	"golang.org/x/sys/windows"
)

// SystemLanguage returns "pt" when Windows shows Portuguese to this user and "en" otherwise.
func SystemLanguage() string {
	languages, err := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	if err == nil && len(languages) > 0 && strings.HasPrefix(strings.ToLower(languages[0]), "pt") {
		return "pt"
	}
	return "en"
}
