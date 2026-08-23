package electrical

import "testing"

func TestConvertKilovoltAmpereToVoltAmpere(t *testing.T) {
	value := 7.5

	result, err := ConvertApparentPower(value, KilovoltAmpere, VoltAmpere)
	if err != nil {
		t.Error("Error converting from kVA to VA: ", err)
	}

	expected := 7500.0

	if result != expected {
		t.Errorf("Error converting from kVA to VA: expected %f, got %f", expected, result)
	}
}

func TestConvertVoltAmpereToKilovoltAmpere(t *testing.T) {
	value := 5000.0

	result, err := ConvertApparentPower(value, VoltAmpere, KilovoltAmpere)
	if err != nil {
		t.Error("Error converting from VA to kVA: ", err)
	}

	expected := 5.0

	if result != expected {
		t.Errorf("Error converting from VA to kVA: expected %f, got %f", expected, result)
	}
}

func TestConvertApparentPowerUnsupportedUnit(t *testing.T) {
	_, err := ConvertApparentPower(0, ApparentPowerUnit("X"), VoltAmpere)
	if err == nil {
		t.Error("Expected error converting from unsupported unit, got nil")
	}
}
