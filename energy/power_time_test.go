package energy

import "testing"

func TestPower(t *testing.T) {
	result, err := Power(7200, 3600)
	if err != nil {
		t.Error("Error computing power: ", err)
	}

	expected := 2.0

	if result != expected {
		t.Errorf("Error computing power: expected %f, got %f", expected, result)
	}
}

func TestPowerZeroDuration(t *testing.T) {
	_, err := Power(7200, 0)
	if err == nil {
		t.Error("Expected error computing power with zero duration, got nil")
	}
}

func TestDelivered(t *testing.T) {
	result, err := Delivered(2, 3600)
	if err != nil {
		t.Error("Error computing delivered energy: ", err)
	}

	expected := 7200.0

	if result != expected {
		t.Errorf("Error computing delivered energy: expected %f, got %f", expected, result)
	}
}

func TestDeliveredNegativeInputs(t *testing.T) {
	_, err := Delivered(-2, 3600)
	if err == nil {
		t.Error("Expected error computing delivered energy with negative power, got nil")
	}
}
