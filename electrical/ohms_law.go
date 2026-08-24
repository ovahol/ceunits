package electrical

import "fmt"

// The functions in this file assume a purely resistive (ohmic) load in a
// DC or resistive circuit. They don't hold for reactive/inductive loads at
// AC, where impedance and phase angle replace simple resistance — that's
// out of scope here.
//
// All values are in base units: volts, amperes, ohms, watts. Convert to/from
// mV/kV, uA/mA, mOhm/kOhm, mW/kW with the Convert* functions in this package.

// Voltage returns voltage, in volts, given current (A) and resistance
// (ohms): V = I x R.
func Voltage(current, resistance float64) (float64, error) {
	if resistance < 0 {
		return 0, fmt.Errorf("resistance must be non-negative, got %g", resistance)
	}

	return current * resistance, nil
}

// Current returns current, in amperes, given voltage (V) and resistance
// (ohms): I = V / R.
func Current(voltage, resistance float64) (float64, error) {
	if resistance <= 0 {
		return 0, fmt.Errorf("resistance must be greater than zero, got %g", resistance)
	}

	return voltage / resistance, nil
}

// Resistance returns resistance, in ohms, given voltage (V) and current
// (A): R = V / I.
func Resistance(voltage, current float64) (float64, error) {
	if current <= 0 {
		return 0, fmt.Errorf("current must be greater than zero, got %g", current)
	}

	return voltage / current, nil
}

// PowerFromVI returns power, in watts, given voltage (V) and current (A):
// P = V x I.
func PowerFromVI(voltage, current float64) (float64, error) {
	if voltage < 0 || current < 0 {
		return 0, fmt.Errorf("voltage and current must be non-negative, got %g V, %g A", voltage, current)
	}

	return voltage * current, nil
}

// PowerFromIR returns power, in watts, given current (A) and resistance
// (ohms): P = I^2 x R.
func PowerFromIR(current, resistance float64) (float64, error) {
	if current < 0 || resistance < 0 {
		return 0, fmt.Errorf("current and resistance must be non-negative, got %g A, %g Ohm", current, resistance)
	}

	return current * current * resistance, nil
}

// PowerFromVR returns power, in watts, given voltage (V) and resistance
// (ohms): P = V^2 / R.
func PowerFromVR(voltage, resistance float64) (float64, error) {
	if resistance <= 0 {
		return 0, fmt.Errorf("resistance must be greater than zero, got %g", resistance)
	}

	if voltage < 0 {
		return 0, fmt.Errorf("voltage must be non-negative, got %g", voltage)
	}

	return voltage * voltage / resistance, nil
}
