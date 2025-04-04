package timex

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"time"
)

type Location struct {
	*time.Location
}

func (t *Location) Scan(src any) error {
	if src == nil {
		return nil
	}

	var data []byte
	switch v := src.(type) {
	case string:
		data = []byte(v)
	case []byte:
		data = v
	default:
		return fmt.Errorf("Location.Scan: unsupported type %T", src)
	}

	var err error
	*t, err = parseLocation(data, "Location.Scan: ")
	return err
}

func (t Location) Value() (driver.Value, error) {
	return t.String(), nil
}

func (t Location) MarshalJSON() ([]byte, error) {
	return []byte(`"` + t.String() + `"`), nil
}

func (t *Location) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*t = Location{Location: time.UTC}
		return nil
	}

	if len(data) < 2 || data[0] != '"' || data[len(data)-1] != '"' {
		return errors.New("Location.UnmarshalJSON: input is not a JSON string")
	}

	data = data[1 : len(data)-1]
	var err error
	*t, err = parseLocation(data, "Location.UnmarshalJSON: ")
	return err
}

func (t *Location) UnmarshalText(data []byte) error {
	var err error
	*t, err = parseLocation(data, "Location.UnmarshalText: ")
	return err
}

func parseLocation(data []byte, errPrefix string) (Location, error) {
	if len(data) == 0 {
		return Location{Location: time.UTC}, nil
	}

	if string(data) == "null" {
		return Location{Location: time.UTC}, nil
	}

	if string(data) == "Local" || string(data) == "local" {
		return Location{}, errors.New(errPrefix + "local is not a valid timezone")
	}

	location, err := time.LoadLocation(string(data))
	if err != nil {
		return Location{}, fmt.Errorf("%s%w", errPrefix, err)
	}
	return Location{Location: location}, nil
}
