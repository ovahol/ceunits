package torque

import (
	"math"
	"testing"
)

const epsilon = 1e-6

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < epsilon
}

func TestConvertFootPoundToNewtonMeter(t *testing.T) {
	value := 1.0

	result, err := Convert(value, FootPound, NewtonMeter)
	if err != nil {
		t.Error("Error converting from ft*lb to N*m: ", err)
	}

	expected := 1.35582

	if !almostEqual(result, expected) {
		t.Errorf("Error converting from ft*lb to N*m: expected %f, got %f", expected, result)
	}
}

func TestConvertInchPoundToFootPound(t *testing.T) {
	value := 12.0

	result, err := Convert(value, InchPound, FootPound)
	if err != nil {
		t.Error("Error converting from in*lb to ft*lb: ", err)
	}

	expected := 1.0

	if !almostEqual(result, expected) {
		t.Errorf("Error converting from in*lb to ft*lb: expected %f, got %f", expected, result)
	}
}

func TestConvertKilogramForceCmToNewtonMeter(t *testing.T) {
	value := 10.0

	result, err := Convert(value, KilogramForceCm, NewtonMeter)
	if err != nil {
		t.Error("Error converting from kgf*cm to N*m: ", err)
	}

	expected := 0.980665

	if !almostEqual(result, expected) {
		t.Errorf("Error converting from kgf*cm to N*m: expected %f, got %f", expected, result)
	}
}

func TestConvertTorqueUnsupportedUnit(t *testing.T) {
	_, err := Convert(0, Unit("X"), NewtonMeter)
	if err == nil {
		t.Error("Expected error converting from unsupported unit, got nil")
	}
}
