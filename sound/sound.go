package sound

import (
	"fmt"
	"math"
)

type Unit string

const (
	Pascal  Unit = "Pa"
	Decibel Unit = "dB"
	Bel     Unit = "B"
)

// referencePressure is the standard reference sound pressure for dB SPL in
// air, 20 uPa (0.00002 Pa) per ANSI S1.1 / IEC 61672. This is the airborne
// acoustics reference, not the 1 uPa reference used underwater.
const referencePressure = 0.00002

func Convert(value float64, from, to Unit) (float64, error) {
	pascal, err := toPascal(value, from)
	if err != nil {
		return 0, err
	}

	result, err := fromPascal(pascal, to)
	if err != nil {
		return 0, err
	}

	return result, nil
}

func toPascal(value float64, unit Unit) (float64, error) {
	switch unit {
	case Pascal:
		return value, nil
	case Decibel:
		return referencePressure * math.Pow(10, value/20), nil
	case Bel:
		return referencePressure * math.Pow(10, value/2), nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}

func fromPascal(value float64, unit Unit) (float64, error) {
	if unit == Decibel || unit == Bel {
		if value <= 0 {
			return 0, fmt.Errorf("sound pressure must be positive to convert to %s", unit)
		}
	}

	switch unit {
	case Pascal:
		return value, nil
	case Decibel:
		return 20 * math.Log10(value/referencePressure), nil
	case Bel:
		return 2 * math.Log10(value/referencePressure), nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}
