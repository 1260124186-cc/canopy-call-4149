package policy

import "strings"

func FallbackSpecies(value string) string {
	if strings.TrimSpace(value) == "" {
		return "unidentified"
	}
	return value
}
