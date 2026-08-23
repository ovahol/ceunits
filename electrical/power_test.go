package electrical

import "testing"

func TestConvertWattToKilowatt(t *testing.T) {
	value := 1500.0

	result, err := ConvertPower(value, Watt, Kilowatt)
	if err != nil {
		t.Error("Error converting from W to kW: ", err)
	}

	expected := 1.5

	if result != expected {
		t.Errorf("Error converting from W to kW: expected %f, got %f", expected, result)
	}
}

func TestConvertMilliwattToWatt(t *testing.T) {
	value := 750.0

	result, err := ConvertPower(value, Milliwatt, Watt)
	if err != nil {
		t.Error("Error converting from mW to W: ", err)
	}

	expected := 0.75

	if result != expected {
		t.Errorf("Error converting from mW to W: expected %f, got %f", expected, result)
	}
}

func TestConvertPowerUnsupportedUnit(t *testing.T) {
	_, err := ConvertPower(0, PowerUnit("X"), Watt)
	if err == nil {
		t.Error("Expected error converting from unsupported unit, got nil")
	}
}
