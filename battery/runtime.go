package battery

import "fmt"

// Runtime and Capacity operate in base units: amp-hours and amperes.
// Convert to/from mAh with the Convert function in this package, and to/from
// mA/uA with electrical.ConvertCurrent.

// Runtime returns how long a battery will last, in hours, given its charge
// capacity (in amp-hours) and a constant current draw (in amperes):
// t = Ah / A.
func Runtime(ampHours, amperes float64) (float64, error) {
	if amperes <= 0 {
		return 0, fmt.Errorf("current draw must be greater than zero, got %g", amperes)
	}

	if ampHours < 0 {
		return 0, fmt.Errorf("charge capacity must be non-negative, got %g", ampHours)
	}

	return ampHours / amperes, nil
}

// Capacity returns the charge capacity, in amp-hours, needed to sustain a
// constant current draw (in amperes) for the given duration (in hours):
// Ah = A x t.
func Capacity(amperes, hours float64) (float64, error) {
	if amperes < 0 || hours < 0 {
		return 0, fmt.Errorf("current draw and duration must be non-negative, got %g A, %g hr", amperes, hours)
	}

	return amperes * hours, nil
}
