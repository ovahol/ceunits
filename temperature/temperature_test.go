package temperature

import "testing"

func TestConvertCelsiusToFahrenheit(t *testing.T) {
	value := 100.0

	result, err := Convert(value, Celsius, Fahrenheit)
	if err != nil {
		t.Error("Error converting from Celsius to Fahrenheit: ", err)
	}

	expected := 212.0

	if result != expected {
		t.Errorf("Error converting from Celsius to Fahrenheit: expected %f, got %f", expected, result)
	}
}

func TestConvertFahrenheitToCelsius(t *testing.T) {
	value := -40.0

	result, err := Convert(value, Fahrenheit, Celsius)
	if err != nil {
		t.Error("Error converting from Fahrenheit to Celsius: ", err)
	}

	expected := -40.0

	if result != expected {
		t.Errorf("Error converting from Fahrenheit to Celsius: expected %f, got %f", expected, result)
	}
}

func TestConvertCelsiusToKelvin(t *testing.T) {
	value := 0.0

	result, err := Convert(value, Celsius, Kelvin)
	if err != nil {
		t.Error("Error converting from Celsius to Kelvin: ", err)
	}

	expected := 273.15

	if result != expected {
		t.Errorf("Error converting from Celsius to Kelvin: expected %f, got %f", expected, result)
	}
}

func TestConvertUnsupportedUnit(t *testing.T) {
	_, err := Convert(0, Unit("X"), Celsius)
	if err == nil {
		t.Error("Expected error converting from unsupported unit, got nil")
	}
}

func TestConvertBelowAbsoluteZero(t *testing.T) {
	_, err := Convert(-300, Celsius, Fahrenheit)
	if err == nil {
		t.Error("Expected error converting a temperature below absolute zero, got nil")
	}
}

func TestConvertAtAbsoluteZero(t *testing.T) {
	result, err := Convert(-273.15, Celsius, Kelvin)
	if err != nil {
		t.Error("Error converting absolute zero from Celsius to Kelvin: ", err)
	}

	expected := 0.0

	if result != expected {
		t.Errorf("Error converting absolute zero from Celsius to Kelvin: expected %f, got %f", expected, result)
	}
}
