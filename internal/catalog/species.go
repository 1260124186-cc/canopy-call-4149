package catalog

import "strings"

var aliases = map[string]string{"great tit": "Parus major", "parus major": "Parus major", "blue tit": "Cyanistes caeruleus", "cyanistes caeruleus": "Cyanistes caeruleus", "coal tit": "Periparus ater"}

func NormalizeSpecies(value string) string {
	key := strings.ToLower(strings.Join(strings.Fields(value), " "))
	if canonical, ok := aliases[key]; ok {
		return canonical
	}
	words := strings.Fields(value)
	for i, w := range words {
		if len(w) > 0 {
			words[i] = strings.ToUpper(w[:1]) + strings.ToLower(w[1:])
		}
	}
	normalized := strings.Join(words, " ")
	if KnownSpecies(normalized) {
		return aliases[strings.ToLower(normalized)]
	}
	return normalized
}

func KnownSpecies(value string) bool {
	_, ok := aliases[strings.ToLower(strings.Join(strings.Fields(value), " "))]
	return ok
}
