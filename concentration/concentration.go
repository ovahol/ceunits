package concentration

import "fmt"

type Unit string

const (
	Fraction Unit = "frac"
	Percent  Unit = "%"
	PPM      Unit = "ppm"
	PPB      Unit = "ppb"
)

func Convert(value float64, from, to Unit) (float64, error) {
	fraction, err := toFraction(value, from)
	if err != nil {
		return 0, err
	}

	result, err := fromFraction(fraction, to)
	if err != nil {
		return 0, err
	}

	return result, nil
}

func toFraction(value float64, unit Unit) (float64, error) {
	switch unit {
	case Fraction:
		return value, nil
	case Percent:
		return value / 100, nil
	case PPM:
		return value / 1000000, nil
	case PPB:
		return value / 1000000000, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}

func fromFraction(value float64, unit Unit) (float64, error) {
	switch unit {
	case Fraction:
		return value, nil
	case Percent:
		return value * 100, nil
	case PPM:
		return value * 1000000, nil
	case PPB:
		return value * 1000000000, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}
