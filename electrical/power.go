package electrical

import "fmt"

type PowerUnit string

const (
	Milliwatt PowerUnit = "mW"
	Watt      PowerUnit = "W"
	Kilowatt  PowerUnit = "kW"
)

func ConvertPower(value float64, from, to PowerUnit) (float64, error) {
	watt, err := toWatt(value, from)
	if err != nil {
		return 0, err
	}

	result, err := fromWatt(watt, to)
	if err != nil {
		return 0, err
	}

	return result, nil
}

func toWatt(value float64, unit PowerUnit) (float64, error) {
	switch unit {
	case Milliwatt:
		return value / 1000, nil
	case Watt:
		return value, nil
	case Kilowatt:
		return value * 1000, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}

func fromWatt(value float64, unit PowerUnit) (float64, error) {
	switch unit {
	case Milliwatt:
		return value * 1000, nil
	case Watt:
		return value, nil
	case Kilowatt:
		return value / 1000, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}
