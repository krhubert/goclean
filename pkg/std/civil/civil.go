// Package civil provides types for civil time, duration, interval and weekday.

// Time is a time-zone-independent representation of time that follows
// the rules of the proleptic Gregorian calendar with exactly
// 24-hour days, 60-minute hours, and 60-second minutes.
//
// Because they lack location information, these types do not represent unique
// moments or intervals of time. Use [time.Time] for that purpose.
//
// The civil package provides it's own [Duration] and [Weekeday] types,
// similar to the time package to provide more comprahensive support for
// marshalling, scanning and parsing.
//
// It adds [Interval] type to represent spans of time between two points in time.
package civil

import (
	"fmt"
	"strconv"
	"time"
)

// A Date represents a date (year, month, day).
//
// This type does not include location information, and therefore does not
// describe a unique 24-hour timespan.
type Date struct {
	Year  int        // Year (e.g., 2014).
	Month time.Month // Month of the year (January = 1, ...).
	Day   int        // Day of the month, starting at 1.
}

// DateOf returns the Date in which a time occurs in that time's location.
func DateOf(t time.Time) Date {
	var d Date
	d.Year, d.Month, d.Day = t.Date()
	return d
}

// ParseDate parses a string in RFC3339 full-date format and returns the date
// value it represents.
func ParseDate(s string) (Date, error) {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return Date{}, err
	}
	return DateOf(t), nil
}

// String returns the date in RFC3339 full-date format.
func (d Date) String() string {
	return fmt.Sprintf("%04d-%02d-%02d", d.Year, d.Month, d.Day)
}

// IsValid reports whether the [Date] is valid.
func (d Date) IsValid() bool {
	return DateOf(d.In(time.UTC)) == d
}

// In returns the time corresponding to time 00:00:00 of the date in the location.
//
// In is always consistent with time.Date, even when time.Date returns a time
// on a different day. For example, if loc is America/Indiana/Vincennes, then both
//
//	time.Date(1955, time.May, 1, 0, 0, 0, 0, loc)
//
// and
//
//	civil.Date{Year: 1955, Month: time.May, Day: 1}.In(loc)
//
// return 23:00:00 on April 30, 1955.
//
// In panics if loc is nil.
func (d Date) In(loc *time.Location) time.Time {
	return time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, loc)
}

// AddDays returns the date that is n days in the future.
// n can also be negative to go into the past.
func (d Date) AddDays(n int) Date {
	return DateOf(d.In(time.UTC).AddDate(0, 0, n))
}

// DaysSince returns the signed number of days between the date and s, not
// including the end day. It is the inverse of AddDays.
func (d Date) DaysSince(s Date) (days int) {
	// We convert to Unix time so we do not have to worry about leap seconds:
	// Unix time increases by exactly 86400 seconds per day.
	deltaUnix := d.In(time.UTC).Unix() - s.In(time.UTC).Unix()
	return int(deltaUnix / 86400)
}

// Before reports whether d1 occurs before d2.
func (d1 Date) Before(d2 Date) bool {
	if d1.Year != d2.Year {
		return d1.Year < d2.Year
	}
	if d1.Month != d2.Month {
		return d1.Month < d2.Month
	}
	return d1.Day < d2.Day
}

// After reports whether d1 occurs after d2.
func (d1 Date) After(d2 Date) bool {
	return d2.Before(d1)
}

// MarshalText implements the encoding.TextMarshaler interface.
// The output is the result of d.String().
func (d Date) MarshalText() ([]byte, error) {
	return []byte(d.String()), nil
}

// UnmarshalText implements the encoding.TextUnmarshaler interface.
// The date is expected to be a string in a format accepted by ParseDate.
func (d *Date) UnmarshalText(data []byte) error {
	var err error
	*d, err = ParseDate(string(data))
	return err
}

// A Time represents a time with nanosecond precision.
//
// This type does not include location information, and therefore does not
// describe a unique moment in time.
//
// This type exists to represent the TIME type in database systems.
// Most operations on Times are unlikely to be meaningful. Prefer the DateTime type.
type Time struct {
	Hour       int // The hour of the day in 24-hour format; range [0-23]
	Minute     int // The minute of the hour; range [0-59]
	Second     int // The second of the minute; range [0-59]
	Nanosecond int // The nanosecond of the second; range [0-999999999]
}

// TimeOf returns the Time representing the time of day in which a time occurs
// in that time's location. It ignores the date.
func TimeOf(t time.Time) Time {
	var tm Time
	tm.Hour, tm.Minute, tm.Second = t.Clock()
	tm.Nanosecond = t.Nanosecond()
	return tm
}

// ParseTime parses a string and returns the time value it represents.
// ParseTime accepts an extended form of the RFC3339 partial-time format. After
// the HH:MM:SS part of the string, an optional fractional part may appear,
// consisting of a decimal point followed by one to nine decimal digits.
// (RFC3339 admits only one digit after the decimal point).
func ParseTime(s string) (Time, error) {
	t, err := time.Parse("15:04:05.999999999", s)
	if err != nil {
		return Time{}, err
	}
	return TimeOf(t), nil
}

// String returns the date in the format described in ParseTime. If Nanoseconds
// is zero, no fractional part will be generated. Otherwise, the result will
// end with a fractional part consisting of a decimal point and nine digits.
func (t Time) String() string {
	s := fmt.Sprintf("%02d:%02d:%02d", t.Hour, t.Minute, t.Second)
	if t.Nanosecond == 0 {
		return s
	}
	return s + fmt.Sprintf(".%09d", t.Nanosecond)
}

// IsValid reports whether the [Time] is valid.
func (t Time) IsValid() bool {
	// Construct a non-zero time.
	tm := time.Date(2, 2, 2, t.Hour, t.Minute, t.Second, t.Nanosecond, time.UTC)
	return TimeOf(tm) == t
}

// In returns the time corresponding to date 0-0-0 of the time in the location.
//
// In panics if loc is nil.
func (t Time) In(loc *time.Location) time.Time {
	return time.Date(0, 0, 0, t.Hour, t.Minute, t.Second, t.Nanosecond, loc)
}

// AppendText implements the [encoding.TextAppender] interface.
// The output is the result of t.String().
func (t Time) AppendText(b []byte) ([]byte, error) {
	s := fmt.Sprintf("%02d:%02d:%02d", t.Hour, t.Minute, t.Second)
	if t.Nanosecond != 0 {
		s += fmt.Sprintf(".%09d", t.Nanosecond)
	}
	return append(b, s...), nil
}

// MarshalText implements the [encoding.TextMarshaler] interface.
// The output matches that of calling the [Time.AppendText] method.
func (t Time) MarshalText() ([]byte, error) {
	return []byte(t.String()), nil
}

// UnmarshalText implements the [encoding.TextUnmarshaler] interface.
// The time is expected to be a string in a format accepted by ParseTime.
func (t *Time) UnmarshalText(data []byte) error {
	var err error
	*t, err = ParseTime(string(data))
	return err
}

// A DateTime represents a date and time.
//
// This type does not include location information, and therefore does not
// describe a unique moment in time.
type DateTime struct {
	Date Date
	Time Time
}

// Note: We deliberately do not embed Date into DateTime, to avoid promoting
// AddDays and DaysSince.
// DateTimeOf returns the DateTime at which a time occurs in that time's location.
func DateTimeOf(t time.Time) DateTime {
	return DateTime{
		Date: DateOf(t),
		Time: TimeOf(t),
	}
}

// ParseDateTime parses a string and returns the DateTime it represents.
// ParseDateTime accepts a variant of the RFC3339 date-time format that omits
// the time offset but includes an optional fractional time, as described in
// ParseTime. Informally, the accepted format is
//
//	YYYY-MM-DDTHH:MM:SS[.FFFFFFFFF]
//
// where the 'T' may be a lower-case 't'.
func ParseDateTime(s string) (DateTime, error) {
	t, err := time.Parse("2006-01-02T15:04:05.999999999", s)
	if err != nil {
		t, err = time.Parse("2006-01-02t15:04:05.999999999", s)
		if err != nil {
			return DateTime{}, err
		}
	}
	return DateTimeOf(t), nil
}

// String returns the date in the format described in ParseDate.
func (dt DateTime) String() string {
	return dt.Date.String() + "T" + dt.Time.String()
}

// IsValid reports whether the [DateTime] is valid.
func (dt DateTime) IsValid() bool {
	return dt.Date.IsValid() && dt.Time.IsValid()
}

// In returns the time corresponding to the DateTime in the given location.
//
// If the time is missing or ambiguous at the location, In returns the same
// result as time.Date. For example, if loc is America/Indiana/Vincennes, then
// both
//
//	time.Date(1955, time.May, 1, 0, 30, 0, 0, loc)
//
// and
//
//	civil.DateTime{
//	    civil.Date{Year: 1955, Month: time.May, Day: 1}},
//	    civil.Time{Minute: 30}}.In(loc)
//
// return 23:30:00 on April 30, 1955.
//
// In panics if loc is nil.
func (dt DateTime) In(loc *time.Location) time.Time {
	return time.Date(dt.Date.Year, dt.Date.Month, dt.Date.Day, dt.Time.Hour, dt.Time.Minute, dt.Time.Second, dt.Time.Nanosecond, loc)
}

// Before reports whether dt1 occurs before dt2.
func (dt1 DateTime) Before(dt2 DateTime) bool {
	return dt1.In(time.UTC).Before(dt2.In(time.UTC))
}

// After reports whether dt1 occurs after dt2.
func (dt1 DateTime) After(dt2 DateTime) bool {
	return dt2.Before(dt1)
}

// MarshalText implements the encoding.TextMarshaler interface.
// The output is the result of dt.String().
func (dt DateTime) MarshalText() ([]byte, error) {
	return []byte(dt.String()), nil
}

// UnmarshalText implements the encoding.TextUnmarshaler interface.
// The datetime is expected to be a string in a format accepted by ParseDateTime
func (dt *DateTime) UnmarshalText(data []byte) error {
	var err error
	*dt, err = ParseDateTime(string(data))
	return err
}

// A Weekday specifies a day of the week.
type Weekday struct {
	Weekday time.Weekday
}

// UnmarshalText implements the [encoding.TextUnmarshaler] interface.
func (w *Weekday) UnmarshalText(data []byte) error {
	var err error
	switch string(data) {
	case "Sunday":
		w.Weekday = time.Sunday
	case "Monday":
		w.Weekday = time.Monday
	case "Tuesday":
		w.Weekday = time.Tuesday
	case "Wednesday":
		w.Weekday = time.Wednesday
	case "Thursday":
		w.Weekday = time.Thursday
	case "Friday":
		w.Weekday = time.Friday
	case "Saturday":
		w.Weekday = time.Saturday
	default:
		err = fmt.Errorf("invalid weekday: %q", data)
	}
	return err
}

// MarshalText implements the [encoding.TextMarshaler] interface.
func (w Weekday) MarshalText() ([]byte, error) {
	var s string
	switch w.Weekday {
	case time.Sunday:
		s = "Sunday"
	case time.Monday:
		s = "Monday"
	case time.Tuesday:
		s = "Tuesday"
	case time.Wednesday:
		s = "Wednesday"
	case time.Thursday:
		s = "Thursday"
	case time.Friday:
		s = "Friday"
	case time.Saturday:
		s = "Saturday"
	default:
		return nil, fmt.Errorf("invalid weekday: %d", w.Weekday)
	}
	return []byte(s), nil
}

// MarshalJSON implements the [json.Marshaler] interface.
func (w Weekday) MarshalJSON() ([]byte, error) {
	b, err := w.MarshalText()
	if err != nil {
		return nil, err
	}
	return []byte(`"` + string(b) + `"`), nil
}

// UnmarshalJSON implements the [json.Unmarshaler] interface.
func (w *Weekday) UnmarshalJSON(b []byte) error {
	// strip quotes
	if len(b) < 2 {
		return fmt.Errorf("civil.Weekday %q is invalid", string(b))
	}

	b = b[1 : len(b)-1]
	return w.UnmarshalText(b)
}

// A Duration represents the elapsed time between two instants.
//
// All fields must have the same sign, or be zero, otherwise the duration
// is considered invalid and the behavior is undefined.
type Duration struct {
	Hour   int
	Minute int
	Second int
}

func DurationOf(d time.Duration) Duration {
	sign := 1
	if d < 0 {
		sign = -1
		d = -d
	}

	h := int(d / time.Hour)
	d -= time.Duration(h) * time.Hour
	m := int(d / time.Minute)
	d -= time.Duration(m) * time.Minute
	s := int(d / time.Second)
	return Duration{
		Hour:   sign * h,
		Minute: sign * m,
		Second: sign * s,
	}
}

// IsValid reports whether the [Duration] is valid.
//
// A valid [Duration] has all fields with the same sign (or zero),
// and the Minute and Second fields are in the range -59..59.
func (d Duration) IsValid() bool {
	// check if all fields have the same sign or are zero
	if !((d.Hour >= 0 && d.Minute >= 0 && d.Second >= 0) ||
		(d.Hour <= 0 && d.Minute <= 0 && d.Second <= 0)) {
		return false
	}

	if d.Second <= -60 || d.Second >= 60 {
		return false
	}

	if d.Minute <= -60 || d.Minute >= 60 {
		return false
	}

	return true
}

func (d Duration) String() string {
	// special case if all values are zero
	// return 0h0m0s for better readability
	if d.Hour == 0 && d.Minute == 0 && d.Second == 0 {
		return "0h0m0s"
	}

	var s string
	if d.Hour < 0 || d.Minute < 0 || d.Second < 0 {
		s += "-"
	}

	if d.Hour != 0 {
		s += strconv.Itoa(d.Hour) + "h"
	}
	if d.Minute != 0 {
		s += strconv.Itoa(d.Minute) + "m"
	}
	if d.Second != 0 {
		s += strconv.Itoa(d.Second) + "s"
	}
	return s
}

// IsZero reports whether d represents the zero duration.
func (d Duration) IsZero() bool {
	return d.Hour == 0 && d.Minute == 0 && d.Second == 0
}

// GoDuration returns the standard go time.Duration instance.
func (d Duration) GoDuration() time.Duration {
	neg := time.Duration(1)
	if d.Hour < 0 || d.Minute < 0 || d.Second < 0 {
		neg = -1
	}
	return neg*time.Duration(abs(d.Hour))*time.Hour +
		time.Duration(abs(d.Minute))*time.Minute +
		time.Duration(abs(d.Second))*time.Second
}

// MarshalJSON implements the [json.Marshaler] interface.
func (d Duration) MarshalJSON() ([]byte, error) {
	return []byte(`"` + d.String() + `"`), nil
}

// UnmarshalJSON implements the [json.Unmarshaler] interface.
func (d *Duration) UnmarshalJSON(b []byte) error {
	// strip quotes
	if len(b) < 2 {
		return fmt.Errorf("civil.Duration %q is invalid", string(b))
	}
	b = b[1 : len(b)-1]

	dur, err := ParseDuration(string(b))
	if err != nil {
		return err
	}

	*d = dur
	return nil
}

// MarshalText implements the [encoding.TextMarshaler] interface.
func (d Duration) MarshalText() ([]byte, error) {
	return []byte(d.String()), nil
}

// UnmarshalText implements the [encoding.TextUnmarshaler] interface.
func (d *Duration) UnmarshalText(data []byte) error {
	var err error
	*d, err = ParseDuration(string(data))
	return err
}
