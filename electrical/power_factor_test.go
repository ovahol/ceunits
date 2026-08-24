package electrical

import (
	"math"
	"testing"
)

const powerFactorEpsilon = 1e-6

func almostEqualPowerFactor(a, b float64) bool {
	return math.Abs(a-b) < powerFactorEpsilon
}

func TestApparentPower(t *testing.T) {
	watts := 5000.0
	powerFactor := 0.85

	result, err := ApparentPower(watts, powerFactor)
	if err != nil {
		t.Error("Error computing apparent power: ", err)
	}

	expected := 5882.352941176471

	if !almostEqualPowerFactor(result, expected) {
		t.Errorf("Error computing apparent power: expected %f, got %f", expected, result)
	}
}

func TestRealPower(t *testing.T) {
	voltAmperes := 5882.352941176471
	powerFactor := 0.85

	result, err := RealPower(voltAmperes, powerFactor)
	if err != nil {
		t.Error("Error computing real power: ", err)
	}

	expected := 5000.0

	if !almostEqualPowerFactor(result, expected) {
		t.Errorf("Error computing real power: expected %f, got %f", expected, result)
	}
}

func TestRealPowerAtUnityPowerFactor(t *testing.T) {
	result, err := RealPower(1000, 1)
	if err != nil {
		t.Error("Error computing real power at unity power factor: ", err)
	}

	expected := 1000.0

	if result != expected {
		t.Errorf("Error computing real power at unity power factor: expected %f, got %f", expected, result)
	}
}

func TestApparentPowerInvalidPowerFactor(t *testing.T) {
	cases := []float64{0, -0.5, 1.1}

	for _, powerFactor := range cases {
		if _, err := ApparentPower(1000, powerFactor); err == nil {
			t.Errorf("Expected error for power factor %g, got nil", powerFactor)
		}
	}
}

func TestRealPowerInvalidPowerFactor(t *testing.T) {
	cases := []float64{0, -0.5, 1.1}

	for _, powerFactor := range cases {
		if _, err := RealPower(1000, powerFactor); err == nil {
			t.Errorf("Expected error for power factor %g, got nil", powerFactor)
		}
	}
}
