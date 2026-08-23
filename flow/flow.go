package flow

import "fmt"

type Unit string

const (
	MilliliterPerHour   Unit = "mL/hr"
	MilliliterPerMinute Unit = "mL/min"
	LiterPerHour        Unit = "L/hr"
	LiterPerMinute      Unit = "L/min"
)

func Convert(value float64, from, to Unit) (float64, error) {
	milliliterPerMinute, err := toMilliliterPerMinute(value, from)
	if err != nil {
		return 0, err
	}

	result, err := fromMilliliterPerMinute(milliliterPerMinute, to)
	if err != nil {
		return 0, err
	}

	return result, nil
}

func toMilliliterPerMinute(value float64, unit Unit) (float64, error) {
	switch unit {
	case MilliliterPerHour:
		return value / 60, nil
	case MilliliterPerMinute:
		return value, nil
	case LiterPerHour:
		return value * 1000 / 60, nil
	case LiterPerMinute:
		return value * 1000, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}

func fromMilliliterPerMinute(value float64, unit Unit) (float64, error) {
	switch unit {
	case MilliliterPerHour:
		return value * 60, nil
	case MilliliterPerMinute:
		return value, nil
	case LiterPerHour:
		return value * 60 / 1000, nil
	case LiterPerMinute:
		return value / 1000, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}
