package electrical

import "fmt"

type VoltageUnit string

const (
	Millivolt VoltageUnit = "mV"
	Volt      VoltageUnit = "V"
	Kilovolt  VoltageUnit = "kV"
)

func ConvertVoltage(value float64, from, to VoltageUnit) (float64, error) {
	volt, err := toVolt(value, from)
	if err != nil {
		return 0, err
	}

	result, err := fromVolt(volt, to)
	if err != nil {
		return 0, err
	}

	return result, nil
}

func toVolt(value float64, unit VoltageUnit) (float64, error) {
	switch unit {
	case Millivolt:
		return value / 1000, nil
	case Volt:
		return value, nil
	case Kilovolt:
		return value * 1000, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}

func fromVolt(value float64, unit VoltageUnit) (float64, error) {
	switch unit {
	case Millivolt:
		return value * 1000, nil
	case Volt:
		return value, nil
	case Kilovolt:
		return value / 1000, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}
