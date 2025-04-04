// Package ptr provides more convenient way for
// getting and creating pointers.
package ptr

// To returns a pointer to any value.
func To[V any](v V) *V {
	return &v
}

// From returns a value from a pointer with optional fallback value. If the
// fallback is omitted but the pointer is nil, then it returns a zero-value
func From[V any](v *V, fallback ...V) V {
	if v != nil {
		return *v
	}

	if len(fallback) > 0 {
		return fallback[0]
	}

	var zero V
	return zero
}
