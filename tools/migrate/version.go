package migrate

import (
	"math"
	"strconv"
)

// Version is a migration version.
type Version int64

const (
	Latest = math.MaxInt64
	Oldest = math.MinInt64
)

func (v *Version) UnmarshalText(text []byte) error {
	switch {
	case len(text) == 0:
		fallthrough
	case string(text) == "latest":
		*v = Latest
	case string(text) == "oldest":
		*v = Oldest
	default:
		n, err := strconv.ParseInt(string(text), 10, 64)
		if err != nil {
			return err
		}
		*v = Version(n)
	}
	return nil
}
