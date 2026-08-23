package battery

import "fmt"

// Unit represents units of electric charge capacity (as printed on battery
// nameplates). Converting to energy (Wh) requires the battery's nominal
// voltage and is out of scope here — see the energy package for Wh handling.
type Unit string

const (
	MilliampHour Unit = "mAh"
	AmpHour      Unit = "Ah"
)

func Convert(value float64, from, to Unit) (float64, error) {
	ampHour, err := toAmpHour(value, from)
	if err != nil {
		return 0, err
	}

	result, err := fromAmpHour(ampHour, to)
	if err != nil {
		return 0, err
	}

	return result, nil
}

func toAmpHour(value float64, unit Unit) (float64, error) {
	switch unit {
	case MilliampHour:
		return value / 1000, nil
	case AmpHour:
		return value, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}

func fromAmpHour(value float64, unit Unit) (float64, error) {
	switch unit {
	case MilliampHour:
		return value * 1000, nil
	case AmpHour:
		return value, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}
