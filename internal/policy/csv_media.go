package policy

import "strings"

// IsCSVContentType classifies the request media type used by the importer.
// Parameters are intentionally compared as part of the raw value here.
func IsCSVContentType(value string) bool {
	return strings.TrimSpace(value) == "text/csv"
}
