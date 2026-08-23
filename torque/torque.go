package torque

import "fmt"

type Unit string

const (
	NewtonMeter     Unit = "N*m"
	InchPound       Unit = "in*lb"
	FootPound       Unit = "ft*lb"
	KilogramForceCm Unit = "kgf*cm"
)

func Convert(value float64, from, to Unit) (float64, error) {
	newtonMeter, err := toNewtonMeter(value, from)
	if err != nil {
		return 0, err
	}

	result, err := fromNewtonMeter(newtonMeter, to)
	if err != nil {
		return 0, err
	}

	return result, nil
}

func toNewtonMeter(value float64, unit Unit) (float64, error) {
	switch unit {
	case NewtonMeter:
		return value, nil
	case InchPound:
		return value * 0.112985, nil
	case FootPound:
		return value * 1.35582, nil
	case KilogramForceCm:
		return value * 0.0980665, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}

func fromNewtonMeter(value float64, unit Unit) (float64, error) {
	switch unit {
	case NewtonMeter:
		return value, nil
	case InchPound:
		return value / 0.112985, nil
	case FootPound:
		return value / 1.35582, nil
	case KilogramForceCm:
		return value / 0.0980665, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}
