package electrical

import "testing"

func TestConvertKilovoltToVolt(t *testing.T) {
	value := 2.4

	result, err := ConvertVoltage(value, Kilovolt, Volt)
	if err != nil {
		t.Error("Error converting from kV to V: ", err)
	}

	expected := 2400.0

	if result != expected {
		t.Errorf("Error converting from kV to V: expected %f, got %f", expected, result)
	}
}

func TestConvertVoltToMillivolt(t *testing.T) {
	value := 1.5

	result, err := ConvertVoltage(value, Volt, Millivolt)
	if err != nil {
		t.Error("Error converting from V to mV: ", err)
	}

	expected := 1500.0

	if result != expected {
		t.Errorf("Error converting from V to mV: expected %f, got %f", expected, result)
	}
}

func TestConvertVoltageUnsupportedUnit(t *testing.T) {
	_, err := ConvertVoltage(0, VoltageUnit("X"), Volt)
	if err == nil {
		t.Error("Expected error converting from unsupported unit, got nil")
	}
}
