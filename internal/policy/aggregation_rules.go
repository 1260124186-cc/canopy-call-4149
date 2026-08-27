package policy

import (
	"math"
	"sort"
)

type Aggregate struct {
	Count   int
	Sum     float64
	Minimum float64
	Maximum float64
}

func NewAggregate() Aggregate { return Aggregate{Minimum: math.Inf(1), Maximum: math.Inf(-1)} }
func (a *Aggregate) Add(value float64) {
	a.Count++
	a.Sum += value
	if value < a.Minimum {
		a.Minimum = value
	}
	if value > a.Maximum {
		a.Maximum = value
	}
}
func (a Aggregate) Average() float64 {
	if a.Count == 0 {
		return 0
	}
	return a.Sum / float64(a.Count)
}
func (a Aggregate) Range() float64 {
	if a.Count == 0 {
		return 0
	}
	return a.Maximum - a.Minimum
}
func (a Aggregate) Valid() bool { return a.Count >= 0 && a.Minimum <= a.Maximum }
func AggregateValues(values []float64) Aggregate {
	a := NewAggregate()
	for _, value := range values {
		a.Add(value)
	}
	return a
}
func Median(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	copyValues := append([]float64(nil), values...)
	sort.Float64s(copyValues)
	middle := len(copyValues) / 2
	if len(copyValues)%2 == 1 {
		return copyValues[middle]
	}
	return (copyValues[middle-1] + copyValues[middle]) / 2
}
func Percentile(values []float64, ratio float64) float64 {
	if len(values) == 0 {
		return 0
	}
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	copyValues := append([]float64(nil), values...)
	sort.Float64s(copyValues)
	index := int(ratio * float64(len(copyValues)-1))
	return copyValues[index]
}
