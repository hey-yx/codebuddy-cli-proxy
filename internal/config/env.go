package config

import (
	"os"
	"strings"
)

// Env returns the trimmed value of primary, falling back to legacy when primary is unset or empty.
func Env(primary, legacy string) string {
	if v := strings.TrimSpace(os.Getenv(primary)); v != "" {
		return v
	}
	if legacy != "" {
		return strings.TrimSpace(os.Getenv(legacy))
	}
	return ""
}
