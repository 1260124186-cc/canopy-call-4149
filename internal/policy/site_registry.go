package policy

import "strings"

type SiteRecord struct {
	Code   string
	Region string
	Active bool
	Tags   []string
}
type SiteRegistry struct{ records map[string]SiteRecord }

func NewSiteRegistry(records []SiteRecord) *SiteRegistry {
	out := &SiteRegistry{records: map[string]SiteRecord{}}
	for _, record := range records {
		out.Add(record)
	}
	return out
}
func (r *SiteRegistry) Add(record SiteRecord) {
	if r.records == nil {
		r.records = map[string]SiteRecord{}
	}
	record.Code = strings.ToUpper(strings.TrimSpace(record.Code))
	r.records[record.Code] = record
}
func (r *SiteRegistry) Lookup(code string) (SiteRecord, bool) {
	record, ok := r.records[strings.ToUpper(strings.TrimSpace(code))]
	return record, ok
}
func (r *SiteRegistry) Active(code string) bool {
	record, ok := r.Lookup(code)
	return ok && record.Active
}
func (r *SiteRegistry) Region(code string) string {
	record, ok := r.Lookup(code)
	if !ok {
		return ""
	}
	return record.Region
}
func (r *SiteRegistry) Tags(code string) []string {
	record, ok := r.Lookup(code)
	if !ok {
		return nil
	}
	return append([]string(nil), record.Tags...)
}
func (r *SiteRegistry) Count() int { return len(r.records) }
func (r *SiteRegistry) Codes() []string {
	out := make([]string, 0, len(r.records))
	for code := range r.records {
		out = append(out, code)
	}
	return out
}
func (r *SiteRegistry) Remove(code string) bool {
	key := strings.ToUpper(strings.TrimSpace(code))
	if _, ok := r.records[key]; !ok {
		return false
	}
	delete(r.records, key)
	return true
}
func (r *SiteRegistry) SetActive(code string, active bool) bool {
	record, ok := r.Lookup(code)
	if !ok {
		return false
	}
	record.Active = active
	r.records[record.Code] = record
	return true
}
