package electrical

import "fmt"

type CurrentUnit string

const (
	Microampere CurrentUnit = "uA"
	Milliampere CurrentUnit = "mA"
	Ampere      CurrentUnit = "A"
)

func ConvertCurrent(value float64, from, to CurrentUnit) (float64, error) {
	ampere, err := toAmpere(value, from)
	if err != nil {
		return 0, err
	}

	result, err := fromAmpere(ampere, to)
	if err != nil {
		return 0, err
	}

	return result, nil
}

func toAmpere(value float64, unit CurrentUnit) (float64, error) {
	switch unit {
	case Microampere:
		return value / 1000000, nil
	case Milliampere:
		return value / 1000, nil
	case Ampere:
		return value, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}

func fromAmpere(value float64, unit CurrentUnit) (float64, error) {
	switch unit {
	case Microampere:
		return value * 1000000, nil
	case Milliampere:
		return value * 1000, nil
	case Ampere:
		return value, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}
