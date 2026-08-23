package volume

import "fmt"

type Unit string

const (
	Microliter Unit = "uL"
	Milliliter Unit = "mL"
	Cc         Unit = "cc"
	Deciliter  Unit = "dL"
	Liter      Unit = "L"
	// FluidOunce is the US customary fluid ounce (29.5735 mL). Its unit
	// token "USfloz" is deliberately explicit: the Imperial fluid ounce
	// (28.4131 mL) is a different, unsupported unit, and a bare "floz"
	// token would be ambiguous between the two.
	FluidOunce Unit = "USfloz"
)

func Convert(value float64, from, to Unit) (float64, error) {
	milliliter, err := toMilliliter(value, from)
	if err != nil {
		return 0, err
	}

	result, err := fromMilliliter(milliliter, to)
	if err != nil {
		return 0, err
	}

	return result, nil
}

func toMilliliter(value float64, unit Unit) (float64, error) {
	switch unit {
	case Microliter:
		return value / 1000, nil
	case Milliliter:
		return value, nil
	case Cc:
		return value, nil
	case Deciliter:
		return value * 100, nil
	case Liter:
		return value * 1000, nil
	case FluidOunce:
		return value * 29.5735, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}

func fromMilliliter(value float64, unit Unit) (float64, error) {
	switch unit {
	case Microliter:
		return value * 1000, nil
	case Milliliter:
		return value, nil
	case Cc:
		return value, nil
	case Deciliter:
		return value / 100, nil
	case Liter:
		return value / 1000, nil
	case FluidOunce:
		return value / 29.5735, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}
