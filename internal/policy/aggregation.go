package policy

import "sort"

func AddCount(counts map[string]int, key string) { counts[key]++ }
func SortedKeys(counts map[string]int) []string {
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
func TopKey(counts map[string]int) string {
	keys := SortedKeys(counts)
	best := ""
	for _, k := range keys {
		if best == "" || counts[k] > counts[best] {
			best = k
		}
	}
	return best
}
func TotalCount(counts map[string]int) int {
	total := 0
	for _, n := range counts {
		total += n
	}
	return total
}
func CopyCounts(counts map[string]int) map[string]int {
	out := map[string]int{}
	for k, v := range counts {
		out[k] = v
	}
	return out
}
