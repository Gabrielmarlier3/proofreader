package config

import (
	"strings"
	"testing"
)

func setAll(t *testing.T) {
	t.Helper()
	for key, value := range map[string]string{
		"PORT":              "8080",
		"ACCESS_KEY_FILE":   "/run/secrets/access_key",
		"CLAUDE_BINARY":     "/usr/local/bin/claude",
		"CLAUDE_MODEL":      "haiku",
		"CLAUDE_TOKEN_FILE": "/run/secrets/token",
		"CLAUDE_HOME":       "/home/app",
		"CHECKS_PER_HOUR":   "300",
		"WARM_PROCESSES":    "1",
	} {
		t.Setenv(key, value)
	}
}

func TestLoadReadsEveryKey(t *testing.T) {
	setAll(t)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	want := Config{Port: "8080", AccessKeyFile: "/run/secrets/access_key", ClaudeBinary: "/usr/local/bin/claude", ClaudeModel: "haiku", ClaudeTokenFile: "/run/secrets/token", ClaudeHome: "/home/app", ChecksPerHour: 300, WarmProcesses: 1}
	if cfg != want {
		t.Fatalf("config = %+v, want %+v", cfg, want)
	}
}

func TestLoadFailsOnAMissingOrInvalidKey(t *testing.T) {
	cases := []struct {
		name  string
		key   string
		value string
		want  string
	}{
		{name: "no port", key: "PORT", want: "PORT is required"},
		{name: "no access key file", key: "ACCESS_KEY_FILE", want: "ACCESS_KEY_FILE is required"},
		{name: "no token file", key: "CLAUDE_TOKEN_FILE", want: "CLAUDE_TOKEN_FILE is required"},
		{name: "a model that bills outside the subscription", key: "CLAUDE_MODEL", value: "fable", want: "CLAUDE_MODEL must be haiku or sonnet"},
		{name: "no hourly cap", key: "CHECKS_PER_HOUR", want: "CHECKS_PER_HOUR must be a positive number"},
		{name: "an hourly cap of zero", key: "CHECKS_PER_HOUR", value: "0", want: "CHECKS_PER_HOUR must be a positive number"},
		{name: "no warm processes key", key: "WARM_PROCESSES", want: "WARM_PROCESSES must be a number from 0 to 4"},
		{name: "too many warm processes", key: "WARM_PROCESSES", value: "9", want: "WARM_PROCESSES must be a number from 0 to 4"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			setAll(t)
			t.Setenv(c.key, c.value)
			_, err := Load()
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("Load returned %v, want an error about %q", err, c.want)
			}
		})
	}
}
