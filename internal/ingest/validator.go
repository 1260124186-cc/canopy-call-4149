package ingest

import (
	"errors"
	"example.com/canopy-call/internal/catalog"
)

func ValidateInput(in Input) error {
	o := in.ToObservation()
	if err := o.Validate(); err != nil {
		return err
	}
	if !catalog.ValidSite(in.Site) {
		return errors.New("site must be 2-32 characters")
	}
	return nil
}
