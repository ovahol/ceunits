package volume

import "testing"

func TestConvertLiterToMilliliter(t *testing.T) {
	value := 1.5

	result, err := Convert(value, Liter, Milliliter)
	if err != nil {
		t.Error("Error converting from L to mL: ", err)
	}

	expected := 1500.0

	if result != expected {
		t.Errorf("Error converting from L to mL: expected %f, got %f", expected, result)
	}
}

func TestConvertMilliliterToCc(t *testing.T) {
	value := 250.0

	result, err := Convert(value, Milliliter, Cc)
	if err != nil {
		t.Error("Error converting from mL to cc: ", err)
	}

	expected := 250.0

	if result != expected {
		t.Errorf("Error converting from mL to cc: expected %f, got %f", expected, result)
	}
}

func TestConvertFluidOunceToMilliliter(t *testing.T) {
	value := 1.0

	result, err := Convert(value, FluidOunce, Milliliter)
	if err != nil {
		t.Error("Error converting from USfloz to mL: ", err)
	}

	expected := 29.5735

	if result != expected {
		t.Errorf("Error converting from USfloz to mL: expected %f, got %f", expected, result)
	}
}

func TestConvertVolumeUnsupportedUnit(t *testing.T) {
	_, err := Convert(0, Unit("X"), Milliliter)
	if err == nil {
		t.Error("Expected error converting from unsupported unit, got nil")
	}
}
