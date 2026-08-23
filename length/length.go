package length

import "fmt"

type Unit string

const (
	Millimeter Unit = "mm"
	Centimeter Unit = "cm"
	Meter      Unit = "m"
	Inch       Unit = "in"
	French     Unit = "Fr"
)

func Convert(value float64, from, to Unit) (float64, error) {
	millimeter, err := toMillimeter(value, from)
	if err != nil {
		return 0, err
	}

	result, err := fromMillimeter(millimeter, to)
	if err != nil {
		return 0, err
	}

	return result, nil
}

func toMillimeter(value float64, unit Unit) (float64, error) {
	switch unit {
	case Millimeter:
		return value, nil
	case Centimeter:
		return value * 10, nil
	case Meter:
		return value * 1000, nil
	case Inch:
		return value * 25.4, nil
	case French:
		return value / 3, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}

func fromMillimeter(value float64, unit Unit) (float64, error) {
	switch unit {
	case Millimeter:
		return value, nil
	case Centimeter:
		return value / 10, nil
	case Meter:
		return value / 1000, nil
	case Inch:
		return value / 25.4, nil
	case French:
		return value * 3, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}
