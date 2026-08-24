package electrical

import "testing"

func TestVoltage(t *testing.T) {
	result, err := Voltage(2, 60)
	if err != nil {
		t.Error("Error computing voltage: ", err)
	}

	expected := 120.0

	if result != expected {
		t.Errorf("Error computing voltage: expected %f, got %f", expected, result)
	}
}

func TestCurrent(t *testing.T) {
	result, err := Current(120, 60)
	if err != nil {
		t.Error("Error computing current: ", err)
	}

	expected := 2.0

	if result != expected {
		t.Errorf("Error computing current: expected %f, got %f", expected, result)
	}
}

func TestCurrentZeroResistance(t *testing.T) {
	_, err := Current(120, 0)
	if err == nil {
		t.Error("Expected error computing current with zero resistance, got nil")
	}
}

func TestResistance(t *testing.T) {
	result, err := Resistance(120, 2)
	if err != nil {
		t.Error("Error computing resistance: ", err)
	}

	expected := 60.0

	if result != expected {
		t.Errorf("Error computing resistance: expected %f, got %f", expected, result)
	}
}

func TestResistanceZeroCurrent(t *testing.T) {
	_, err := Resistance(120, 0)
	if err == nil {
		t.Error("Expected error computing resistance with zero current, got nil")
	}
}

func TestPowerFromVI(t *testing.T) {
	result, err := PowerFromVI(120, 2)
	if err != nil {
		t.Error("Error computing power from V and I: ", err)
	}

	expected := 240.0

	if result != expected {
		t.Errorf("Error computing power from V and I: expected %f, got %f", expected, result)
	}
}

func TestPowerFromIR(t *testing.T) {
	result, err := PowerFromIR(2, 60)
	if err != nil {
		t.Error("Error computing power from I and R: ", err)
	}

	expected := 240.0

	if result != expected {
		t.Errorf("Error computing power from I and R: expected %f, got %f", expected, result)
	}
}

func TestPowerFromVR(t *testing.T) {
	result, err := PowerFromVR(120, 60)
	if err != nil {
		t.Error("Error computing power from V and R: ", err)
	}

	expected := 240.0

	if result != expected {
		t.Errorf("Error computing power from V and R: expected %f, got %f", expected, result)
	}
}

func TestPowerFromVRZeroResistance(t *testing.T) {
	_, err := PowerFromVR(120, 0)
	if err == nil {
		t.Error("Expected error computing power from V and R with zero resistance, got nil")
	}
}
