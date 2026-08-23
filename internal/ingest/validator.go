package ingest

import (
	"errors"
	"example.com/canopy-call/internal/catalog"
	"example.com/canopy-call/internal/policy"
)

func ValidateInput(in Input) error {
	o := in.ToObservation()
	if err := o.Validate(); err != nil {
		return err
	}
	if !catalog.ValidSite(in.Site) {
		return errors.New("site must be 2-32 characters")
	}
	if !policy.DefaultLimits().AcceptDuration(in.DurationSeconds) {
		return errors.New("duration_seconds must not exceed 3600")
	}
	return nil
}
