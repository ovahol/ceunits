package radiation

import "testing"

func TestConvertSievertToRem(t *testing.T) {
	value := 0.02

	result, err := ConvertEquivalentDose(value, Sievert, Rem)
	if err != nil {
		t.Error("Error converting from Sv to rem: ", err)
	}

	expected := 2.0

	if result != expected {
		t.Errorf("Error converting from Sv to rem: expected %f, got %f", expected, result)
	}
}

func TestConvertMillisievertToSievert(t *testing.T) {
	value := 500.0

	result, err := ConvertEquivalentDose(value, Millisievert, Sievert)
	if err != nil {
		t.Error("Error converting from mSv to Sv: ", err)
	}

	expected := 0.5

	if result != expected {
		t.Errorf("Error converting from mSv to Sv: expected %f, got %f", expected, result)
	}
}

func TestConvertEquivalentDoseUnsupportedUnit(t *testing.T) {
	_, err := ConvertEquivalentDose(0, EquivalentDoseUnit("X"), Sievert)
	if err == nil {
		t.Error("Expected error converting from unsupported unit, got nil")
	}
}
