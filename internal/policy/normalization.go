package policy

import "strings"

func NormalizeToken(value string) string {
	return strings.ToLower(strings.Join(strings.Fields(value), " "))
}
func NormalizeList(values []string) []string {
	out := make([]string, 0, len(values))
	for _, v := range values {
		if n := NormalizeToken(v); n != "" {
			out = append(out, n)
		}
	}
	return out
}
func ContainsToken(values []string, target string) bool {
	target = NormalizeToken(target)
	for _, v := range values {
		if NormalizeToken(v) == target {
			return true
		}
	}
	return false
}
func UniqueTokens(values []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, v := range values {
		n := NormalizeToken(v)
		if n != "" && !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
}
func JoinTokens(values []string) string { return strings.Join(UniqueTokens(values), ",") }
