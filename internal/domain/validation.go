package domain

import (
	"errors"
	"strings"
)

var (
	ErrEmptySite              = errors.New("site is required")
	ErrEmptySpecies           = errors.New("species is required")
	ErrConfidence             = errors.New("confidence must be between 0 and 1")
	ErrDuration               = errors.New("duration_seconds must be positive")
	ErrReviewStatus           = errors.New("review status must be approved or rejected")
	ErrRejectionNoteRequired  = errors.New("rejection note is required")
)

func (o Observation) Validate() error {
	if strings.TrimSpace(o.Site) == "" {
		return ErrEmptySite
	}
	if strings.TrimSpace(o.Species) == "" {
		return ErrEmptySpecies
	}
	if o.Confidence < 0 || o.Confidence > 1 {
		return ErrConfidence
	}
	if o.DurationSeconds <= 0 {
		return ErrDuration
	}
	if o.ObservedAt.IsZero() {
		return errors.New("observed_at is required")
	}
	return nil
}

func (r Review) HasNote() bool { return strings.TrimSpace(r.Note) != "" }

func (r Review) Validate() error {
	if r.Status != StatusApproved && r.Status != StatusRejected {
		return ErrReviewStatus
	}
	if r.Status == StatusRejected && !r.HasNote() {
		return ErrRejectionNoteRequired
	}
	return nil
}

var ErrReviewClosed = errors.New("observation review is already closed")

func (o Observation) ApplyReview(r Review) (Observation, error) {
	if err := r.Validate(); err != nil {
		return Observation{}, err
	}
	if o.Status != StatusPending {
		return Observation{}, ErrReviewClosed
	}
	o.Status = r.Status
	o.ReviewNote = r.Note
	o.Revision++
	return o, nil
}
