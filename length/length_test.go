package length

import "testing"

func TestConvertInchToMillimeter(t *testing.T) {
	value := 1.0

	result, err := Convert(value, Inch, Millimeter)
	if err != nil {
		t.Error("Error converting from in to mm: ", err)
	}

	expected := 25.4

	if result != expected {
		t.Errorf("Error converting from in to mm: expected %f, got %f", expected, result)
	}
}

func TestConvertFrenchToMillimeter(t *testing.T) {
	value := 12.0

	result, err := Convert(value, French, Millimeter)
	if err != nil {
		t.Error("Error converting from Fr to mm: ", err)
	}

	expected := 4.0

	if result != expected {
		t.Errorf("Error converting from Fr to mm: expected %f, got %f", expected, result)
	}
}

func TestConvertCentimeterToFrench(t *testing.T) {
	value := 0.4

	result, err := Convert(value, Centimeter, French)
	if err != nil {
		t.Error("Error converting from cm to Fr: ", err)
	}

	expected := 12.0

	if result != expected {
		t.Errorf("Error converting from cm to Fr: expected %f, got %f", expected, result)
	}
}

func TestConvertLengthUnsupportedUnit(t *testing.T) {
	_, err := Convert(0, Unit("X"), Millimeter)
	if err == nil {
		t.Error("Expected error converting from unsupported unit, got nil")
	}
}
