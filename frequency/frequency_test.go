package frequency

import "testing"

func TestConvertMegahertzToHertz(t *testing.T) {
	value := 2.5

	result, err := Convert(value, Megahertz, Hertz)
	if err != nil {
		t.Error("Error converting from MHz to Hz: ", err)
	}

	expected := 2500000.0

	if result != expected {
		t.Errorf("Error converting from MHz to Hz: expected %f, got %f", expected, result)
	}
}

func TestConvertHertzToPerMinute(t *testing.T) {
	value := 1.2

	result, err := Convert(value, Hertz, PerMinute)
	if err != nil {
		t.Error("Error converting from Hz to 1/min: ", err)
	}

	expected := 72.0

	if result != expected {
		t.Errorf("Error converting from Hz to 1/min: expected %f, got %f", expected, result)
	}
}

func TestConvertPerMinuteToHertz(t *testing.T) {
	value := 60.0

	result, err := Convert(value, PerMinute, Hertz)
	if err != nil {
		t.Error("Error converting from 1/min to Hz: ", err)
	}

	expected := 1.0

	if result != expected {
		t.Errorf("Error converting from 1/min to Hz: expected %f, got %f", expected, result)
	}
}

func TestConvertFrequencyUnsupportedUnit(t *testing.T) {
	_, err := Convert(0, Unit("X"), Hertz)
	if err == nil {
		t.Error("Expected error converting from unsupported unit, got nil")
	}
}
