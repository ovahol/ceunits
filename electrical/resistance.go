package electrical

import "fmt"

type ResistanceUnit string

const (
	Milliohm ResistanceUnit = "mOhm"
	Ohm      ResistanceUnit = "Ohm"
	Kiloohm  ResistanceUnit = "kOhm"
)

func ConvertResistance(value float64, from, to ResistanceUnit) (float64, error) {
	ohm, err := toOhm(value, from)
	if err != nil {
		return 0, err
	}

	result, err := fromOhm(ohm, to)
	if err != nil {
		return 0, err
	}

	return result, nil
}

func toOhm(value float64, unit ResistanceUnit) (float64, error) {
	switch unit {
	case Milliohm:
		return value / 1000, nil
	case Ohm:
		return value, nil
	case Kiloohm:
		return value * 1000, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}

func fromOhm(value float64, unit ResistanceUnit) (float64, error) {
	switch unit {
	case Milliohm:
		return value * 1000, nil
	case Ohm:
		return value, nil
	case Kiloohm:
		return value / 1000, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}
