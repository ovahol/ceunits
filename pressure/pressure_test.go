package pressure

import (
	"math"
	"testing"
)

const epsilon = 1e-6

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < epsilon
}

func TestConvertPsiTokPa(t *testing.T) {
	value := 14.7

	result, err := Convert(value, PSI, Kilopascal)
	if err != nil {
		t.Error("Error converting from Psi to kPa: ", err)
	}

	expected := 101.352972

	if !almostEqual(result, expected) {
		t.Errorf("Error converting from Psi to kPa: expected %f, got %f", expected, result)
	}
}

func TestConvertPsiToBar(t *testing.T) {
	value := 14.7

	result, err := Convert(value, PSI, Bar)
	if err != nil {
		t.Error("Error converting from Psi to Bar: ", err)
	}

	expected := 1.01352972

	if !almostEqual(result, expected) {
		t.Errorf("Error converting from Psi to Bar: expected %f, got %f", expected, result)
	}
}
