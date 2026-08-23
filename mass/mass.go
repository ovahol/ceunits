package mass

import "fmt"

type Unit string

const (
	Milligram Unit = "mg"
	Gram      Unit = "g"
	Kilogram  Unit = "kg"
	Pound     Unit = "lb"
	Ounce     Unit = "oz"
)

func Convert(value float64, from, to Unit) (float64, error) {
	gram, err := toGram(value, from)
	if err != nil {
		return 0, err
	}

	result, err := fromGram(gram, to)
	if err != nil {
		return 0, err
	}

	return result, nil
}

func toGram(value float64, unit Unit) (float64, error) {
	switch unit {
	case Milligram:
		return value / 1000, nil
	case Gram:
		return value, nil
	case Kilogram:
		return value * 1000, nil
	case Pound:
		return value * 453.59237, nil
	case Ounce:
		return value * 28.349523125, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}

func fromGram(value float64, unit Unit) (float64, error) {
	switch unit {
	case Milligram:
		return value * 1000, nil
	case Gram:
		return value, nil
	case Kilogram:
		return value / 1000, nil
	case Pound:
		return value / 453.59237, nil
	case Ounce:
		return value / 28.349523125, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}
