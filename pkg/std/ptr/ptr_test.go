package ptr

import "testing"

func TestTo(t *testing.T) {
	val := 42
	ptr := To(val)
	if ptr == nil {
		t.Fatal("To() returned nil")
	}

	if *ptr != val {
		t.Errorf("To() = %v, want %v", *ptr, val)
	}
}

func TestFrom(t *testing.T) {
	val := 42
	ptr := &val

	if From(ptr) != val {
		t.Errorf("From() = %v, want %v", From(ptr), val)
	}

	var nilPtr *int
	if From(nilPtr) != 0 {
		t.Errorf("From() with nil pointer = %v, want 0", From(nilPtr))
	}

	fallback := 100
	if From(nilPtr, fallback) != fallback {
		t.Errorf("From() with nil pointer and fallback = %v, want %v", From(nilPtr, fallback), fallback)
	}
}
