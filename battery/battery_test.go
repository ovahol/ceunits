package battery

import "testing"

func TestConvertAmpHourToMilliampHour(t *testing.T) {
	value := 2.2

	result, err := Convert(value, AmpHour, MilliampHour)
	if err != nil {
		t.Error("Error converting from Ah to mAh: ", err)
	}

	expected := 2200.0

	if result != expected {
		t.Errorf("Error converting from Ah to mAh: expected %f, got %f", expected, result)
	}
}

func TestConvertMilliampHourToAmpHour(t *testing.T) {
	value := 850.0

	result, err := Convert(value, MilliampHour, AmpHour)
	if err != nil {
		t.Error("Error converting from mAh to Ah: ", err)
	}

	expected := 0.85

	if result != expected {
		t.Errorf("Error converting from mAh to Ah: expected %f, got %f", expected, result)
	}
}

func TestConvertBatteryUnsupportedUnit(t *testing.T) {
	_, err := Convert(0, Unit("X"), AmpHour)
	if err == nil {
		t.Error("Expected error converting from unsupported unit, got nil")
	}
}
