package concentration

import "testing"

func TestConvertPercentToPPM(t *testing.T) {
	value := 21.0

	result, err := Convert(value, Percent, PPM)
	if err != nil {
		t.Error("Error converting from % to ppm: ", err)
	}

	expected := 210000.0

	if result != expected {
		t.Errorf("Error converting from %% to ppm: expected %f, got %f", expected, result)
	}
}

func TestConvertPPMToPercent(t *testing.T) {
	value := 400.0

	result, err := Convert(value, PPM, Percent)
	if err != nil {
		t.Error("Error converting from ppm to %: ", err)
	}

	expected := 0.04

	if result != expected {
		t.Errorf("Error converting from ppm to %%: expected %f, got %f", expected, result)
	}
}

func TestConvertPPBToPPM(t *testing.T) {
	value := 5000.0

	result, err := Convert(value, PPB, PPM)
	if err != nil {
		t.Error("Error converting from ppb to ppm: ", err)
	}

	expected := 5.0

	if result != expected {
		t.Errorf("Error converting from ppb to ppm: expected %f, got %f", expected, result)
	}
}

func TestConvertConcentrationUnsupportedUnit(t *testing.T) {
	_, err := Convert(0, Unit("X"), Percent)
	if err == nil {
		t.Error("Expected error converting from unsupported unit, got nil")
	}
}
