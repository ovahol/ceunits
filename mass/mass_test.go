package mass

import "testing"

func TestConvertKilogramToPound(t *testing.T) {
	value := 1.0

	result, err := Convert(value, Kilogram, Pound)
	if err != nil {
		t.Error("Error converting from kg to lb: ", err)
	}

	expected := 2.2046226218487757

	if result != expected {
		t.Errorf("Error converting from kg to lb: expected %f, got %f", expected, result)
	}
}

func TestConvertGramToMilligram(t *testing.T) {
	value := 2.5

	result, err := Convert(value, Gram, Milligram)
	if err != nil {
		t.Error("Error converting from g to mg: ", err)
	}

	expected := 2500.0

	if result != expected {
		t.Errorf("Error converting from g to mg: expected %f, got %f", expected, result)
	}
}

func TestConvertOunceToGram(t *testing.T) {
	value := 1.0

	result, err := Convert(value, Ounce, Gram)
	if err != nil {
		t.Error("Error converting from oz to g: ", err)
	}

	expected := 28.349523125

	if result != expected {
		t.Errorf("Error converting from oz to g: expected %f, got %f", expected, result)
	}
}

func TestConvertMassUnsupportedUnit(t *testing.T) {
	_, err := Convert(0, Unit("X"), Gram)
	if err == nil {
		t.Error("Expected error converting from unsupported unit, got nil")
	}
}
