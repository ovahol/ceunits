package temperature

import "fmt"

type Unit string

const (
	Celsius    Unit = "C"
	Fahrenheit Unit = "F"
	Kelvin     Unit = "K"
)

func Convert(value float64, from, to Unit) (float64, error) {
	kelvin, err := toKelvin(value, from)
	if err != nil {
		return 0, err
	}

	result, err := fromKelvin(kelvin, to)
	if err != nil {
		return 0, err
	}

	return result, nil
}

func toKelvin(value float64, unit Unit) (float64, error) {
	var kelvin float64

	switch unit {
	case Celsius:
		kelvin = value + 273.15
	case Fahrenheit:
		kelvin = (value-32)*5/9 + 273.15
	case Kelvin:
		kelvin = value
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}

	if kelvin < 0 {
		return 0, fmt.Errorf("temperature below absolute zero: %g %s", value, unit)
	}

	return kelvin, nil
}

func fromKelvin(value float64, unit Unit) (float64, error) {
	switch unit {
	case Celsius:
		return value - 273.15, nil
	case Fahrenheit:
		return (value-273.15)*9/5 + 32, nil
	case Kelvin:
		return value, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unit)
	}
}
