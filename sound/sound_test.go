package sound

import (
	"math"
	"testing"
)

const epsilon = 1e-6

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < epsilon
}

func TestConvertPascalToDecibel(t *testing.T) {
	value := 1.0

	result, err := Convert(value, Pascal, Decibel)
	if err != nil {
		t.Error("Error converting from Pa to dB: ", err)
	}

	expected := 93.97940008672037

	if !almostEqual(result, expected) {
		t.Errorf("Error converting from Pa to dB: expected %f, got %f", expected, result)
	}
}

func TestConvertDecibelToPascal(t *testing.T) {
	value := 94.0

	result, err := Convert(value, Decibel, Pascal)
	if err != nil {
		t.Error("Error converting from dB to Pa: ", err)
	}

	expected := 1.0023746624231512

	if !almostEqual(result, expected) {
		t.Errorf("Error converting from dB to Pa: expected %f, got %f", expected, result)
	}
}

func TestConvertBelToDecibel(t *testing.T) {
	value := 9.4

	result, err := Convert(value, Bel, Decibel)
	if err != nil {
		t.Error("Error converting from B to dB: ", err)
	}

	expected := 94.0

	if !almostEqual(result, expected) {
		t.Errorf("Error converting from B to dB: expected %f, got %f", expected, result)
	}
}

func TestConvertNonPositivePascalToDecibel(t *testing.T) {
	_, err := Convert(0, Pascal, Decibel)
	if err == nil {
		t.Error("Expected error converting non-positive Pa to dB, got nil")
	}
}

func TestConvertSoundUnsupportedUnit(t *testing.T) {
	_, err := Convert(0, Unit("X"), Pascal)
	if err == nil {
		t.Error("Expected error converting from unsupported unit, got nil")
	}
}
