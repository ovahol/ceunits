package radiation

import "testing"

func TestConvertGrayToRad(t *testing.T) {
	value := 1.0

	result, err := ConvertAbsorbedDose(value, Gray, Rad)
	if err != nil {
		t.Error("Error converting from Gy to rad: ", err)
	}

	expected := 100.0

	if result != expected {
		t.Errorf("Error converting from Gy to rad: expected %f, got %f", expected, result)
	}
}

func TestConvertMilligrayToGray(t *testing.T) {
	value := 250.0

	result, err := ConvertAbsorbedDose(value, Milligray, Gray)
	if err != nil {
		t.Error("Error converting from mGy to Gy: ", err)
	}

	expected := 0.25

	if result != expected {
		t.Errorf("Error converting from mGy to Gy: expected %f, got %f", expected, result)
	}
}

func TestConvertAbsorbedDoseUnsupportedUnit(t *testing.T) {
	_, err := ConvertAbsorbedDose(0, AbsorbedDoseUnit("X"), Gray)
	if err == nil {
		t.Error("Expected error converting from unsupported unit, got nil")
	}
}
