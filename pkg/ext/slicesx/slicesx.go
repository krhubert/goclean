package slicesx

import (
	"slices"
)

// ContainsAny checks if the slice contains any of
// the elements in the provided value.
func ContainsAny[S ~[]E, E comparable](s S, v ...E) bool {
	return slices.ContainsFunc(s, func(arg E) bool {
		for _, e := range v {
			if arg == e {
				return true
			}
		}
		return false
	})
}
