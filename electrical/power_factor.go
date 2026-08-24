package electrical

import "fmt"

// RealPower returns the real power, in watts, delivered by a load drawing
// the given apparent power (in volt-amperes) at the given power factor.
// Power factor must be in (0, 1]; use 1 only for a purely resistive load.
func RealPower(voltAmperes, powerFactor float64) (float64, error) {
	if powerFactor <= 0 || powerFactor > 1 {
		return 0, fmt.Errorf("power factor must be greater than 0 and at most 1, got %g", powerFactor)
	}

	return voltAmperes * powerFactor, nil
}

// ApparentPower returns the apparent power, in volt-amperes, required to
// deliver the given real power (in watts) at the given power factor.
// Power factor must be in (0, 1]; use 1 only for a purely resistive load.
func ApparentPower(watts, powerFactor float64) (float64, error) {
	if powerFactor <= 0 || powerFactor > 1 {
		return 0, fmt.Errorf("power factor must be greater than 0 and at most 1, got %g", powerFactor)
	}

	return watts / powerFactor, nil
}
