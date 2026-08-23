package flow

import "testing"

func TestConvertMilliliterPerHourToMilliliterPerMinute(t *testing.T) {
	value := 120.0

	result, err := Convert(value, MilliliterPerHour, MilliliterPerMinute)
	if err != nil {
		t.Error("Error converting from mL/hr to mL/min: ", err)
	}

	expected := 2.0

	if result != expected {
		t.Errorf("Error converting from mL/hr to mL/min: expected %f, got %f", expected, result)
	}
}

func TestConvertLiterPerMinuteToMilliliterPerHour(t *testing.T) {
	value := 2.0

	result, err := Convert(value, LiterPerMinute, MilliliterPerHour)
	if err != nil {
		t.Error("Error converting from L/min to mL/hr: ", err)
	}

	expected := 120000.0

	if result != expected {
		t.Errorf("Error converting from L/min to mL/hr: expected %f, got %f", expected, result)
	}
}

func TestConvertLiterPerHourToLiterPerMinute(t *testing.T) {
	value := 6.0

	result, err := Convert(value, LiterPerHour, LiterPerMinute)
	if err != nil {
		t.Error("Error converting from L/hr to L/min: ", err)
	}

	expected := 0.1

	if result != expected {
		t.Errorf("Error converting from L/hr to L/min: expected %f, got %f", expected, result)
	}
}

func TestConvertFlowUnsupportedUnit(t *testing.T) {
	_, err := Convert(0, Unit("X"), MilliliterPerMinute)
	if err == nil {
		t.Error("Expected error converting from unsupported unit, got nil")
	}
}
