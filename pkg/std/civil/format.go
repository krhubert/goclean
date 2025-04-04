// Copyright 2010 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
package civil

import (
	"errors"
	"strconv"
	"time"
)

var durationUnitMap = map[string]uint64{
	"h": uint64(time.Hour),
	"m": uint64(time.Minute),
	"s": uint64(time.Second),
}

var durationUnitRank = map[string]int{
	"h": 0,
	"m": 1,
	"s": 2,
}

// ParseDuration is a modified version of [time.ParseDuration]
//
// A duration string is a possibly signed sequence of
// decimal numbers, each with a unit suffix,
// such as "300s", "-1h" or "2h45m".
// Valid time units are "s", "m", "h".
//
// This implementation disallows:
//   - "ns", "us", "ms" and "d" units.
//   - fractions of a unit.
//   - repeating the same unit.
//   - units out of order.
func ParseDuration(s string) (Duration, error) {
	// [-+]?([0-9]*[a-z]+)+
	orig := s
	var dtmp uint64
	var d Duration

	seen := map[string]bool{
		"s": false,
		"m": false,
		"h": false,
	}
	maxRank := -1
	neg := false

	// Consume [-+]?
	if s != "" {
		c := s[0]
		if c == '-' || c == '+' {
			neg = c == '-'
			s = s[1:]
		}
	}

	if s == "" {
		return d, errors.New("civil: invalid duration " + strconv.Quote(orig))
	}

	// Special case: if all that is left is "0"
	// then the duration is zero.
	if s == "0" {
		return d, nil
	}

	for s != "" {
		var v uint64
		var err error

		// The next character must be [0-9.]
		if '0' > s[0] || s[0] > '9' {
			return d, errors.New("civil: invalid duration " + strconv.Quote(orig))
		}
		// Consume [0-9]*
		v, s, err = leadingInt(s)
		if err != nil {
			return d, errors.New("civil: invalid duration " + strconv.Quote(orig))
		}

		// Consume unit.
		i := 0
		for ; i < len(s); i++ {
			c := s[i]
			if '0' <= c && c <= '9' {
				break
			}
		}
		if i == 0 {
			return d, errors.New("civil: missing unit in duration " + strconv.Quote(orig))
		}

		u := s[:i]
		s = s[i:]
		unit, ok := durationUnitMap[u]
		if !ok {
			return d, errors.New("civil: unknown unit " + strconv.Quote(u) + " in duration " + strconv.Quote(orig))
		}
		if seen[u] {
			return d, errors.New("civil: unit " + strconv.Quote(u) + " repeated in duration " + strconv.Quote(orig))
		}

		// make sure unit is in order h, m, s
		seenRank := durationUnitRank[u]
		if seenRank < maxRank {
			return d, errors.New("civil: unit " + strconv.Quote(u) + " must be in the order of h, m, s in duration " + strconv.Quote(orig))
		}

		maxRank = max(seenRank, maxRank)
		seen[u] = true

		if v > 1<<63/unit {
			return d, errors.New("civil: invalid duration " + strconv.Quote(orig))
		}

		switch u {
		case "h":
			d.Hour = int(v)
		case "m":
			d.Minute = int(v)
		case "s":
			d.Second = int(v)
		}
		v *= unit

		dtmp += v
		if dtmp > 1<<63 {
			return d, errors.New("civil: invalid duration " + strconv.Quote(orig))
		}
	}

	if dtmp > 1<<63-1 {
		return d, errors.New("civil: invalid duration " + strconv.Quote(orig))
	}

	if neg {
		return Duration{
			Hour:   -d.Hour,
			Minute: -d.Minute,
			Second: -d.Second,
		}, nil
	}

	return d, nil
}

// leadingInt consumes the leading [0-9]* from s.
func leadingInt[bytes []byte | string](s bytes) (x uint64, rem bytes, err error) {
	i := 0
	for ; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			break
		}
		if x > 1<<63/10 {
			// overflow
			return 0, rem, errors.New("civil: bad [0-9]*")
		}
		x = x*10 + uint64(c) - '0'
		if x > 1<<63 {
			// overflow
			return 0, rem, errors.New("civil: bad [0-9]*")
		}
	}
	return x, s[i:], nil
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
