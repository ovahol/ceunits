package frequency

import "fmt"

type Unit string

const (
	Hertz     Unit = "Hz"
	Kilohertz Unit = "kHz"
	Megahertz Unit = "MHz"
	PerMinute Unit = "1/min"
)

func Convert(value float64, from, to Unit) (float64, error) {
	hertz, err := toHertz(value, from)
	if err != nil {
		return 0, err
	}

	result, err := fromHertz(hertz, to)
	if err != nil {
		return 0, err
	}

	return result, nil
}

func toHertz(value float64, unit Unit) (float64, error) {
	switch unit {
	case Hertz:
		return value, nil
	case Kilohertz:
		return value * 1000, nil
	case Megahertz:
		return value * 1000000, nil
	case PerMinute:
		return value / 60, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}

func fromHertz(value float64, unit Unit) (float64, error) {
	switch unit {
	case Hertz:
		return value, nil
	case Kilohertz:
		return value / 1000, nil
	case Megahertz:
		return value / 1000000, nil
	case PerMinute:
		return value * 60, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}
