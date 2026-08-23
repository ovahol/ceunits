package radiation

import "fmt"

// EquivalentDoseUnit represents units of equivalent (biological) radiation dose:
// absorbed dose weighted by radiation type. Not directly convertible to
// AbsorbedDoseUnit without a radiation weighting factor.
type EquivalentDoseUnit string

const (
	Millisievert EquivalentDoseUnit = "mSv"
	Sievert      EquivalentDoseUnit = "Sv"
	Rem          EquivalentDoseUnit = "rem"
)

func ConvertEquivalentDose(value float64, from, to EquivalentDoseUnit) (float64, error) {
	sievert, err := toSievert(value, from)
	if err != nil {
		return 0, err
	}

	result, err := fromSievert(sievert, to)
	if err != nil {
		return 0, err
	}

	return result, nil
}

func toSievert(value float64, unit EquivalentDoseUnit) (float64, error) {
	switch unit {
	case Millisievert:
		return value / 1000, nil
	case Sievert:
		return value, nil
	case Rem:
		return value / 100, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}

func fromSievert(value float64, unit EquivalentDoseUnit) (float64, error) {
	switch unit {
	case Millisievert:
		return value * 1000, nil
	case Sievert:
		return value, nil
	case Rem:
		return value * 100, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}
