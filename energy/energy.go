package energy

import "fmt"

type Unit string

const (
	Millijoule Unit = "mJ"
	Joule      Unit = "J"
	Kilojoule  Unit = "kJ"
	Calorie    Unit = "cal"
	WattHour   Unit = "Wh"
)

func Convert(value float64, from, to Unit) (float64, error) {
	joule, err := toJoule(value, from)
	if err != nil {
		return 0, err
	}

	result, err := fromJoule(joule, to)
	if err != nil {
		return 0, err
	}

	return result, nil
}

func toJoule(value float64, unit Unit) (float64, error) {
	switch unit {
	case Millijoule:
		return value / 1000, nil
	case Joule:
		return value, nil
	case Kilojoule:
		return value * 1000, nil
	case Calorie:
		return value * 4.184, nil
	case WattHour:
		return value * 3600, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}

func fromJoule(value float64, unit Unit) (float64, error) {
	switch unit {
	case Millijoule:
		return value * 1000, nil
	case Joule:
		return value, nil
	case Kilojoule:
		return value / 1000, nil
	case Calorie:
		return value / 4.184, nil
	case WattHour:
		return value / 3600, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}
