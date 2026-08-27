package policy

import "strings"

type SitePolicy struct {
	MinimumLength int
	MaximumLength int
	Prefixes      []string
}

func DefaultSitePolicy() SitePolicy {
	return SitePolicy{MinimumLength: 2, MaximumLength: 32, Prefixes: []string{"N", "S", "E", "W"}}
}
func (p SitePolicy) Accepts(site string) bool {
	s := strings.ToUpper(strings.TrimSpace(site))
	if len(s) < p.MinimumLength || len(s) > p.MaximumLength {
		return false
	}
	for _, prefix := range p.Prefixes {
		if strings.HasPrefix(s, prefix) {
			return true
		}
	}
	return false
}
func (p SitePolicy) Canonical(site string) string { return strings.ToUpper(strings.TrimSpace(site)) }
func (p SitePolicy) Prefix(site string) string {
	s := p.Canonical(site)
	if len(s) == 0 {
		return ""
	}
	return s[:1]
}
func (p SitePolicy) IsDirectional(site string) bool { return p.Accepts(site) && p.Prefix(site) != "" }
