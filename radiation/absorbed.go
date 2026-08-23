package radiation

import "fmt"

// AbsorbedDoseUnit represents units of absorbed radiation dose (energy deposited per
// unit mass), independent of radiation type.
type AbsorbedDoseUnit string

const (
	Milligray AbsorbedDoseUnit = "mGy"
	Gray      AbsorbedDoseUnit = "Gy"
	Rad       AbsorbedDoseUnit = "rad"
)

func ConvertAbsorbedDose(value float64, from, to AbsorbedDoseUnit) (float64, error) {
	gray, err := toGray(value, from)
	if err != nil {
		return 0, err
	}

	result, err := fromGray(gray, to)
	if err != nil {
		return 0, err
	}

	return result, nil
}

func toGray(value float64, unit AbsorbedDoseUnit) (float64, error) {
	switch unit {
	case Milligray:
		return value / 1000, nil
	case Gray:
		return value, nil
	case Rad:
		return value / 100, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}

func fromGray(value float64, unit AbsorbedDoseUnit) (float64, error) {
	switch unit {
	case Milligray:
		return value * 1000, nil
	case Gray:
		return value, nil
	case Rad:
		return value * 100, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}
