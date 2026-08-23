package pressure

import "fmt"

type Unit string

const (
	Pascal     Unit = "Pa"
	Kilopascal Unit = "kPa"
	Megapascal Unit = "MPa"
	Bar        Unit = "bar"
	Millibar   Unit = "mbar"
	PSI        Unit = "psi"
	Torr       Unit = "torr"
	Atm        Unit = "atm"
	MmHg       Unit = "mmHg"
	CmHg       Unit = "cmHg"
	MmH2O      Unit = "mmH2O"
	CmH2O      Unit = "cmH2O"
)

func Convert(value float64, from, to Unit) (float64, error) {
	pascal, err := toPascal(value, from)
	if err != nil {
		return 0, err
	}

	result, err := fromPascal(pascal, to)
	if err != nil {
		return 0, err
	}

	return result, nil
}

func toPascal(value float64, unit Unit) (float64, error) {
	switch unit {
	case Pascal:
		return value, nil
	case Kilopascal:
		return value * 1000, nil
	case Megapascal:
		return value * 1000000, nil
	case Bar:
		return value * 100000, nil
	case Millibar:
		return value * 100, nil
	case PSI:
		return value * 6894.76, nil
	case Torr:
		return value * 133.322, nil
	case Atm:
		return value * 101325, nil
	case MmHg:
		return value * 133.322, nil
	case CmHg:
		return value * 1333.22, nil
	case MmH2O:
		return value * 9.80665, nil
	case CmH2O:
		return value * 98.0665, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}

func fromPascal(value float64, unit Unit) (float64, error) {
	switch unit {
	case Pascal:
		return value, nil
	case Kilopascal:
		return value / 1000, nil
	case Megapascal:
		return value / 1000000, nil
	case Bar:
		return value / 100000, nil
	case Millibar:
		return value / 100, nil
	case PSI:
		return value / 6894.76, nil
	case Torr:
		return value / 133.322, nil
	case Atm:
		return value / 101325, nil
	case MmHg:
		return value / 133.322, nil
	case CmHg:
		return value / 1333.22, nil
	case MmH2O:
		return value / 9.80665, nil
	case CmH2O:
		return value / 98.0665, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}
