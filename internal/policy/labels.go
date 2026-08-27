package policy

import (
	"example.com/canopy-call/internal/domain"
	"sort"
)

type LabelSet map[string]string

func LabelsForObservation(o domain.Observation) LabelSet {
	b := BandForConfidence(o.Confidence)
	return LabelSet{"site": o.Site, "species": o.Species, "status": string(o.Status), "quality": QualityLabel(b)}
}
func (l LabelSet) Get(key string) string { return l[key] }
func (l LabelSet) Keys() []string {
	out := make([]string, 0, len(l))
	for k := range l {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
func (l LabelSet) Merge(other LabelSet) LabelSet {
	out := LabelSet{}
	for k, v := range l {
		out[k] = v
	}
	for k, v := range other {
		out[k] = v
	}
	return out
}
func (l LabelSet) Empty() bool { return len(l) == 0 }
