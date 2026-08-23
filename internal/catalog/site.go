package catalog

import "strings"

func NormalizeSite(value string) string { return strings.ToUpper(strings.TrimSpace(value)) }
func CanonicalSite(value string) string { return NormalizeSite(value) }

func ValidSite(value string) bool { v := NormalizeSite(value); return len(v) >= 2 && len(v) <= 32 }
