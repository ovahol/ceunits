package energy

import "fmt"

// Power and Delivered operate in base units: joules, watts, seconds.
// Convert to/from mJ/kJ/cal/Wh with the Convert function in this package,
// and to/from mW/kW with electrical.ConvertPower.

// Power returns the power, in watts, needed to deliver the given energy
// (in joules) over the given duration (in seconds): P = E / t.
func Power(joules, seconds float64) (float64, error) {
	if seconds <= 0 {
		return 0, fmt.Errorf("duration must be greater than zero, got %g", seconds)
	}

	if joules < 0 {
		return 0, fmt.Errorf("energy must be non-negative, got %g", joules)
	}

	return joules / seconds, nil
}

// Delivered returns the energy, in joules, delivered by the given power
// (in watts) sustained for the given duration (in seconds): E = P x t.
func Delivered(watts, seconds float64) (float64, error) {
	if watts < 0 || seconds < 0 {
		return 0, fmt.Errorf("power and duration must be non-negative, got %g W, %g s", watts, seconds)
	}

	return watts * seconds, nil
}
