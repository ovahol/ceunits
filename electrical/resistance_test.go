package electrical

import "testing"

func TestConvertOhmToMilliohm(t *testing.T) {
	value := 0.15

	result, err := ConvertResistance(value, Ohm, Milliohm)
	if err != nil {
		t.Error("Error converting from Ohm to mOhm: ", err)
	}

	expected := 150.0

	if result != expected {
		t.Errorf("Error converting from Ohm to mOhm: expected %f, got %f", expected, result)
	}
}

func TestConvertKiloohmToOhm(t *testing.T) {
	value := 2.5

	result, err := ConvertResistance(value, Kiloohm, Ohm)
	if err != nil {
		t.Error("Error converting from kOhm to Ohm: ", err)
	}

	expected := 2500.0

	if result != expected {
		t.Errorf("Error converting from kOhm to Ohm: expected %f, got %f", expected, result)
	}
}

func TestConvertResistanceUnsupportedUnit(t *testing.T) {
	_, err := ConvertResistance(0, ResistanceUnit("X"), Ohm)
	if err == nil {
		t.Error("Expected error converting from unsupported unit, got nil")
	}
}
