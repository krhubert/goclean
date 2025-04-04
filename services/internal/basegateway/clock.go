package basegateway

import (
	"time"

	"github.com/krhubert/goclean/services/internal/baseusecase"
)

// ClockTime provides a real clock time implementation.
type ClockTime struct{}

var _ baseusecase.Clock = ClockTime{}

// NewClockTime returns a [time.Time] generator that returns the current time in UTC.
func NewClockTime() ClockTime {
	return ClockTime{}
}

func (ClockTime) Now() time.Time {
	return time.Now().UTC()
}
