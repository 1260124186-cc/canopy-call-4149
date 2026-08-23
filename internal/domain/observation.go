package domain

import "time"

type ReviewStatus string

const (
	StatusPending  ReviewStatus = "pending"
	StatusApproved ReviewStatus = "approved"
	StatusRejected ReviewStatus = "rejected"
)

type Observation struct {
	ID              string       `json:"id"`
	Site            string       `json:"site"`
	Species         string       `json:"species"`
	ObservedAt      time.Time    `json:"observed_at"`
	Confidence      float64      `json:"confidence"`
	DurationSeconds int          `json:"duration_seconds"`
	Status          ReviewStatus `json:"status"`
	ReviewNote      string       `json:"review_note,omitempty"`
	Revision        int          `json:"revision"`
}

type Review struct {
	Status ReviewStatus `json:"status"`
	Note   string       `json:"note"`
}

type SiteSummary struct {
	Site                 string         `json:"site"`
	From                 time.Time      `json:"from"`
	To                   time.Time      `json:"to"`
	Total                int            `json:"total"`
	Approved             int            `json:"approved"`
	SpeciesCounts        map[string]int `json:"species_counts"`
	AverageConfidence    float64        `json:"average_confidence"`
	TotalDurationSeconds int            `json:"total_duration_seconds"`
}
