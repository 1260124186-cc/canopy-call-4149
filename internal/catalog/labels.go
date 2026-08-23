package catalog

func SiteLabel(site string) string {
	if site == "" {
		return "unknown"
	}
	return NormalizeSite(site)
}
