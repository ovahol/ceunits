package battery

import "testing"

func TestRuntime(t *testing.T) {
	result, err := Runtime(2.2, 0.5)
	if err != nil {
		t.Error("Error computing runtime: ", err)
	}

	expected := 4.4

	if result != expected {
		t.Errorf("Error computing runtime: expected %f, got %f", expected, result)
	}
}

func TestRuntimeZeroCurrent(t *testing.T) {
	_, err := Runtime(2.2, 0)
	if err == nil {
		t.Error("Expected error computing runtime with zero current draw, got nil")
	}
}

func TestCapacity(t *testing.T) {
	result, err := Capacity(0.5, 4.4)
	if err != nil {
		t.Error("Error computing capacity: ", err)
	}

	expected := 2.2

	if result != expected {
		t.Errorf("Error computing capacity: expected %f, got %f", expected, result)
	}
}

func TestCapacityNegativeInputs(t *testing.T) {
	_, err := Capacity(-0.5, 4.4)
	if err == nil {
		t.Error("Expected error computing capacity with negative current draw, got nil")
	}
}
