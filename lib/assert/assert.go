package assert

import "testing"

func Equal[T comparable](t *testing.T, expected T, actual T) {
	if expected != actual {
		t.Errorf("should be %v, got %v", expected, actual)
	}
}

func EqualFloat[T float32 | float64](t *testing.T, expected T, actual T) {
	if int(expected*10000) != int(actual*10000) {
		t.Errorf("should be %v, got %v", expected, actual)
	}
}
