package calculator

import "testing"

func TestAdd(t *testing.T) {
	got := Add(1, 2)
	want := 3
	if got != want {
		t.Errorf("Add(1, 2) = %d, want %d", got, want)
	}
}

func TestSubtract(t *testing.T) {
	got := Subtract(5, 3)
	want := 2
	if got != want {
		t.Errorf("Subtract(5, 3) = %d, want %d", got, want)
	}
}

func TestMultiply(t *testing.T) {
	got := Multiply(4, 3)
	want := 12
	if got != want {
		t.Errorf("Multiply(4, 3) = %d, want %d", got, want)
	}
}

func TestDivide(t *testing.T) {
	got, err := Divide(10, 2)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	want := 5.0
	if got != want {
		t.Errorf("Divide(10, 2) = %f, want %f", got, want)
	}
}

func TestDivideByZero(t *testing.T) {
	_, err := Divide(10, 0)
	if err == nil {
		t.Error("expected error for division by zero, got nil")
	}
}
