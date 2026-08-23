package energy

import "testing"

func TestConvertKilojouleToJoule(t *testing.T) {
	value := 0.2

	result, err := Convert(value, Kilojoule, Joule)
	if err != nil {
		t.Error("Error converting from kJ to J: ", err)
	}

	expected := 200.0

	if result != expected {
		t.Errorf("Error converting from kJ to J: expected %f, got %f", expected, result)
	}
}

func TestConvertJouleToCalorie(t *testing.T) {
	value := 4.184

	result, err := Convert(value, Joule, Calorie)
	if err != nil {
		t.Error("Error converting from J to cal: ", err)
	}

	expected := 1.0

	if result != expected {
		t.Errorf("Error converting from J to cal: expected %f, got %f", expected, result)
	}
}

func TestConvertWattHourToJoule(t *testing.T) {
	value := 1.0

	result, err := Convert(value, WattHour, Joule)
	if err != nil {
		t.Error("Error converting from Wh to J: ", err)
	}

	expected := 3600.0

	if result != expected {
		t.Errorf("Error converting from Wh to J: expected %f, got %f", expected, result)
	}
}

func TestConvertEnergyUnsupportedUnit(t *testing.T) {
	_, err := Convert(0, Unit("X"), Joule)
	if err == nil {
		t.Error("Expected error converting from unsupported unit, got nil")
	}
}
