package electrical

import "testing"

func TestConvertMicroampereToMilliampere(t *testing.T) {
	value := 500.0

	result, err := ConvertCurrent(value, Microampere, Milliampere)
	if err != nil {
		t.Error("Error converting from uA to mA: ", err)
	}

	expected := 0.5

	if result != expected {
		t.Errorf("Error converting from uA to mA: expected %f, got %f", expected, result)
	}
}

func TestConvertAmpereToMicroampere(t *testing.T) {
	value := 0.0001

	result, err := ConvertCurrent(value, Ampere, Microampere)
	if err != nil {
		t.Error("Error converting from A to uA: ", err)
	}

	expected := 100.0

	if result != expected {
		t.Errorf("Error converting from A to uA: expected %f, got %f", expected, result)
	}
}

func TestConvertCurrentUnsupportedUnit(t *testing.T) {
	_, err := ConvertCurrent(0, CurrentUnit("X"), Ampere)
	if err == nil {
		t.Error("Expected error converting from unsupported unit, got nil")
	}
}
