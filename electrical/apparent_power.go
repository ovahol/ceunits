package electrical

import "fmt"

// ApparentPowerUnit represents units of apparent power (voltage x current),
// as used on isolation transformer and UPS nameplates. Not directly
// convertible to PowerUnit (real power) without the load's power factor.
type ApparentPowerUnit string

const (
	VoltAmpere     ApparentPowerUnit = "VA"
	KilovoltAmpere ApparentPowerUnit = "kVA"
)

func ConvertApparentPower(value float64, from, to ApparentPowerUnit) (float64, error) {
	voltAmpere, err := toVoltAmpere(value, from)
	if err != nil {
		return 0, err
	}

	result, err := fromVoltAmpere(voltAmpere, to)
	if err != nil {
		return 0, err
	}

	return result, nil
}

func toVoltAmpere(value float64, unit ApparentPowerUnit) (float64, error) {
	switch unit {
	case VoltAmpere:
		return value, nil
	case KilovoltAmpere:
		return value * 1000, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}

func fromVoltAmpere(value float64, unit ApparentPowerUnit) (float64, error) {
	switch unit {
	case VoltAmpere:
		return value, nil
	case KilovoltAmpere:
		return value / 1000, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}
