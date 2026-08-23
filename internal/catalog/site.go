package catalog

import "strings"

func NormalizeSite(value string) string {
	return strings.ToUpper(strings.TrimSpace(strings.TrimPrefix(value, "csv:")))
}
func ValidSite(value string) bool { v := NormalizeSite(value); return len(v) >= 2 && len(v) <= 32 }
