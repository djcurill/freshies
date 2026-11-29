package parsers

import "strings"

func sanitizeString(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}
