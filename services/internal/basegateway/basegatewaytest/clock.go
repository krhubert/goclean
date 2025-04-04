package basegatewaytest

import "time"

// ClockStub is a stub implementation of the Clock interface for testing purposes.
type ClockStub struct {
	now func() time.Time
}

// NewClockStub creates a new ClockStub with a custom time function.
func NewClockStub(now func() time.Time) ClockStub {
	return ClockStub{now: now}
}

func (c ClockStub) Now() time.Time {
	return c.now()
}
