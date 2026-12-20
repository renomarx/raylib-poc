package assert

import "testing"

func Equal[T comparable](t *testing.T, expected T, actual T) {
	if expected != actual {
		t.Errorf("should be %v, got %v", expected, actual)
	}
}
