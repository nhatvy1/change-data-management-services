package utils

import (
	"strings"
	"unicode"
)

// CamelToSnake converts a Go/JSON field name such as "UserID" to "user_id".
// It is used to build validation error keys that match the request JSON.
func CamelToSnake(s string) string {
	runes := []rune(s)
	var result strings.Builder

	for i, r := range runes {
		if !unicode.IsUpper(r) {
			result.WriteRune(r)
			continue
		}

		if i > 0 {
			prev := runes[i-1]
			nextIsLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
			if unicode.IsLower(prev) || unicode.IsDigit(prev) || (unicode.IsUpper(prev) && nextIsLower) {
				result.WriteRune('_')
			}
		}

		result.WriteRune(unicode.ToLower(r))
	}

	return result.String()
}

func NormalizeString(text string) string {
	return strings.ToLower(strings.TrimSpace(text))
}
