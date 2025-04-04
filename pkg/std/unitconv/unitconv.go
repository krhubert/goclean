// Package unitconv implements conversion functions for various units of measurement.
//
// It handles conversions to and from string to different unit types
// such as: size, time.
package unitconv

import "fmt"

// Size converts a size in bytes to a human-readable string
// with appropriate units (B, KiB, MiB, GiB, TiB).
func Size[N interface {
	~int | ~int64 | ~uint | ~uint64
}](n N) string {
	var suffix string
	var divisor int64
	switch {
	case n < 1<<10:
		suffix = "B"
		divisor = 1
	case n < 1<<20:
		suffix = "KiB"
		divisor = 1 << 10
	case n < 1<<30:
		suffix = "MiB"
		divisor = 1 << 20
	case n < 1<<40:
		suffix = "GiB"
		divisor = 1 << 30
	case n < 1<<50:
		suffix = "TiB"
		divisor = 1 << 40
	}
	if divisor == 1 {
		return fmt.Sprintf("%d %s", n, suffix)
	}
	return fmt.Sprintf("%.1f %s", float64(n)/float64(divisor), suffix)
}
