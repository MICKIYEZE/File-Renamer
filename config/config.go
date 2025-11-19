package config

import "strings"

func CleanInput(s string) string {
	return strings.TrimSpace(s)
}
